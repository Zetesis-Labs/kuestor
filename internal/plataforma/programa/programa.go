// Package programa ejecuta el código que escribe un agente en un intérprete de JavaScript embebido (ADR 0024). El
// programa no tiene red, ficheros ni temporizadores: solo ve las funciones que quien lo ejecuta le pone delante.
package programa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"time"

	"github.com/dop251/goja"
)

const (
	nombreFuente    = "programa"
	maximoPila      = 2000
	maximoLineas    = 200
	maximoRegistro  = 20000
	pasoDeVigilante = 20 * time.Millisecond
	medidaDeMemoria = "/memory/classes/heap/objects:bytes"
)

// Clases de fallo de un programa.
const (
	Sintaxis  = "sintaxis"
	Ejecucion = "ejecucion"
	Tiempo    = "tiempo"
	Memoria   = "memoria"
	Ocupado   = "ocupado"
)

var (
	turno    = make(chan struct{}, 1)
	posicion = regexp.MustCompile(nombreFuente + `:(\d+):\d+`)
)

// Funcion es lo que un programa puede llamar: recibe sus argumentos en JSON y devuelve un valor que se le entrega
// también como JSON. Un error llega al programa como una excepción con ese mensaje.
type Funcion func(ctx context.Context, args []json.RawMessage) (any, error)

// Limites acota una ejecución: cuánto puede esperar su turno, cuánto puede durar y cuánta memoria puede usar.
type Limites struct {
	Espera  time.Duration
	Tiempo  time.Duration
	Memoria uint64
}

// Resultado es lo que deja un programa: el valor que devuelve, en JSON (nil si no devuelve nada), y lo que escribió
// con console.log.
type Resultado struct {
	Valor    json.RawMessage
	Registro []string
}

// Fallo dice por qué un programa no terminó bien y, si se sabe, en qué línea.
type Fallo struct {
	Clase   string
	Mensaje string
	Linea   int
}

func (f *Fallo) Error() string {
	if f.Linea > 0 {
		return fmt.Sprintf("%s (línea %d)", f.Mensaje, f.Linea)
	}
	return f.Mensaje
}

type registro struct {
	lineas    []string
	ocupado   int
	recortado bool
}

func (r *registro) anotar(linea string) {
	if r.recortado {
		return
	}
	if len(r.lineas) >= maximoLineas || r.ocupado+len(linea) > maximoRegistro {
		r.recortado = true
		r.lineas = append(r.lineas, "… (registro recortado)")
		return
	}
	r.ocupado += len(linea)
	r.lineas = append(r.lineas, linea)
}

// ejecutarAqui corre el programa en este proceso como el cuerpo de una función asíncrona: puede usar await y return.
// Los objetos son los globales que ve, cada uno con sus funciones.
func ejecutarAqui(ctx context.Context, codigo string, objetos map[string]map[string]Funcion, limites Limites) (Resultado, error) {
	compilado, err := goja.Compile(nombreFuente, "(async () => {"+codigo+"\n})()", true)
	if err != nil {
		return Resultado{}, falloDeSintaxis(err)
	}
	vm := goja.New()
	vm.SetMaxCallStackSize(maximoPila)
	json_ := vm.Get("JSON").ToObject(vm)
	analizar, _ := goja.AssertFunction(json_.Get("parse"))
	escribir, _ := goja.AssertFunction(json_.Get("stringify"))
	lanzar := func(mensaje string) {
		excepcion, err := vm.New(vm.Get("Error"), vm.ToValue(mensaje))
		if err != nil {
			panic(vm.ToValue(mensaje))
		}
		panic(excepcion)
	}
	enJSON := func(valor goja.Value) (json.RawMessage, error) {
		texto, err := escribir(goja.Undefined(), valor)
		if err != nil {
			return nil, err
		}
		if texto == nil || goja.IsUndefined(texto) {
			return nil, nil
		}
		return json.RawMessage(texto.String()), nil
	}
	for nombre, funciones := range objetos {
		objeto := vm.NewObject()
		for nombreFuncion, funcion := range funciones {
			completo := nombre + "." + nombreFuncion
			if err := objeto.Set(nombreFuncion, func(llamada goja.FunctionCall) goja.Value {
				args := make([]json.RawMessage, len(llamada.Arguments))
				for i, argumento := range llamada.Arguments {
					crudo, err := enJSON(argumento)
					if err != nil {
						lanzar(fmt.Sprintf("%s: el argumento %d no se puede pasar como JSON (convierte los BigInt con Number()): %v", completo, i+1, err))
					}
					if crudo == nil {
						crudo = json.RawMessage("null")
					}
					args[i] = crudo
				}
				valor, err := funcion(ctx, args)
				if err != nil {
					lanzar(completo + ": " + err.Error())
				}
				datos, err := json.Marshal(valor)
				if err != nil {
					lanzar(completo + ": la respuesta no se puede entregar: " + err.Error())
				}
				entregado, err := analizar(goja.Undefined(), vm.ToValue(string(datos)))
				if err != nil {
					lanzar(completo + ": la respuesta no se puede entregar: " + err.Error())
				}
				return entregado
			}); err != nil {
				return Resultado{}, err
			}
		}
		if err := vm.Set(nombre, objeto); err != nil {
			return Resultado{}, err
		}
	}
	anotado := &registro{}
	consola := vm.NewObject()
	for _, nivel := range []string{"log", "info", "warn", "error", "debug"} {
		if err := consola.Set(nivel, func(llamada goja.FunctionCall) goja.Value {
			partes := make([]string, len(llamada.Arguments))
			for i, argumento := range llamada.Arguments {
				if _, esTexto := argumento.Export().(string); esTexto {
					partes[i] = argumento.String()
				} else if crudo, err := enJSON(argumento); err == nil && crudo != nil {
					partes[i] = string(crudo)
				} else {
					partes[i] = argumento.String()
				}
			}
			anotado.anotar(strings.Join(partes, " "))
			return goja.Undefined()
		}); err != nil {
			return Resultado{}, err
		}
	}
	if err := vm.Set("console", consola); err != nil {
		return Resultado{}, err
	}

	fin := make(chan struct{})
	defer close(fin)
	go vigilar(ctx, vm, limites, fin)
	valor, err := vm.RunProgram(compilado)
	resultado := Resultado{Registro: anotado.lineas}
	if err != nil {
		return resultado, falloDeEjecucion(err)
	}
	promesa, ok := valor.Export().(*goja.Promise)
	if !ok {
		return resultado, &Fallo{Clase: Ejecucion, Mensaje: "El programa no devolvió una promesa"}
	}
	switch promesa.State() {
	case goja.PromiseStateRejected:
		return resultado, falloDeExcepcion(promesa.Result())
	case goja.PromiseStatePending:
		return resultado, &Fallo{Clase: Ejecucion, Mensaje: "El programa terminó esperando una promesa que nadie resuelve; las funciones de Kuestor ya devuelven el dato y no hay temporizadores"}
	}
	final := promesa.Result()
	if final == nil || goja.IsUndefined(final) {
		return resultado, nil
	}
	texto, err := escribir(goja.Undefined(), final)
	if err != nil {
		fallo := falloDeEjecucion(err)
		fallo.Mensaje = "El resultado no se puede entregar como JSON (convierte los BigInt con Number() o String()): " + fallo.Mensaje
		return resultado, fallo
	}
	if texto != nil && !goja.IsUndefined(texto) {
		resultado.Valor = json.RawMessage(texto.String())
	}
	return resultado, nil
}

func vigilar(ctx context.Context, vm *goja.Runtime, limites Limites, fin <-chan struct{}) {
	plazo := time.NewTimer(limites.Tiempo)
	defer plazo.Stop()
	paso := time.NewTicker(pasoDeVigilante)
	defer paso.Stop()
	base := memoriaEnUso()
	for {
		select {
		case <-fin:
			return
		case <-ctx.Done():
			vm.Interrupt(&Fallo{Clase: Tiempo, Mensaje: "La petición se canceló antes de que el programa terminara"})
			return
		case <-plazo.C:
			vm.Interrupt(&Fallo{Clase: Tiempo, Mensaje: fmt.Sprintf("El programa superó los %s que tiene para terminar; pide menos datos o calcula en menos pasos", limites.Tiempo)})
			return
		case <-paso.C:
			if limites.Memoria == 0 || !excede(base, limites.Memoria) {
				continue
			}
			runtime.GC()
			if excede(base, limites.Memoria) {
				vm.Interrupt(&Fallo{Clase: Memoria, Mensaje: fmt.Sprintf("El programa superó los %d MB de memoria que tiene; guarda menos datos a la vez", limites.Memoria>>20)})
				return
			}
		}
	}
}

func memoriaEnUso() uint64 {
	muestra := []metrics.Sample{{Name: medidaDeMemoria}}
	metrics.Read(muestra)
	if muestra[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return muestra[0].Value.Uint64()
}

func excede(base, limite uint64) bool {
	actual := memoriaEnUso()
	return actual > base && actual-base > limite
}

func falloDeSintaxis(err error) *Fallo {
	mensaje := strings.TrimPrefix(err.Error(), "SyntaxError: ")
	if corte := strings.Index(mensaje, " at "+nombreFuente+":"); corte >= 0 {
		mensaje = mensaje[:corte]
	}
	return &Fallo{Clase: Sintaxis, Mensaje: "El programa no es JavaScript válido: " + mensaje, Linea: lineaDe(err.Error())}
}

func falloDeEjecucion(err error) *Fallo {
	var interrumpido *goja.InterruptedError
	if errors.As(err, &interrumpido) {
		if fallo, ok := interrumpido.Value().(*Fallo); ok {
			copia := *fallo
			copia.Linea = lineaDe(interrumpido.String())
			return &copia
		}
		return &Fallo{Clase: Tiempo, Mensaje: "El programa se interrumpió"}
	}
	var desbordada *goja.StackOverflowError
	if errors.As(err, &desbordada) {
		return &Fallo{Clase: Ejecucion, Mensaje: "El programa se llama a sí mismo sin fin (recursión demasiado profunda)", Linea: lineaDe(desbordada.String())}
	}
	var excepcion *goja.Exception
	if errors.As(err, &excepcion) {
		return &Fallo{Clase: Ejecucion, Mensaje: mensajeDe(excepcion.Value()), Linea: lineaDe(excepcion.String())}
	}
	return &Fallo{Clase: Ejecucion, Mensaje: err.Error()}
}

func falloDeExcepcion(valor goja.Value) *Fallo {
	fallo := &Fallo{Clase: Ejecucion, Mensaje: mensajeDe(valor)}
	if objeto, ok := valor.(*goja.Object); ok {
		if pila := objeto.Get("stack"); pila != nil && !goja.IsUndefined(pila) {
			fallo.Linea = lineaDe(pila.String())
		}
	}
	return fallo
}

func mensajeDe(valor goja.Value) string {
	if valor == nil {
		return "El programa falló sin decir por qué"
	}
	return strings.TrimSpace(valor.String())
}

func lineaDe(pila string) int {
	encontrado := posicion.FindStringSubmatch(pila)
	if encontrado == nil {
		return 0
	}
	linea, _ := strconv.Atoi(encontrado[1])
	return linea
}
