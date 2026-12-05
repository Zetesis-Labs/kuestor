package programa

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const (
	variableHijo      = "KUESTOR_PROGRAMA"
	maximoMensaje     = 32 << 20
	maximoErrores     = 4 << 10
	margenDelHijo     = time.Second
	memoriaDelRuntime = 256 << 20
)

// Ejecutable es el binario que corre los programas; por defecto, este mismo. Tiene que llamar a Hijo al arrancar.
var Ejecutable = os.Executable

type inicio struct {
	Codigo    string              `json:"codigo"`
	Funciones map[string][]string `json:"funciones"`
	Tiempo    time.Duration       `json:"tiempo"`
	Memoria   uint64              `json:"memoria"`
}

type llamadaDelHijo struct {
	Objeto  string            `json:"objeto"`
	Funcion string            `json:"funcion"`
	Args    []json.RawMessage `json:"args"`
}

type respuestaAlHijo struct {
	Valor json.RawMessage `json:"valor,omitempty"`
	Error string          `json:"error,omitempty"`
}

type finDelHijo struct {
	Valor    json.RawMessage `json:"valor,omitempty"`
	Registro []string        `json:"registro"`
	Fallo    *Fallo          `json:"fallo,omitempty"`
}

type mensajeDelHijo struct {
	Llamada *llamadaDelHijo `json:"llamada,omitempty"`
	Fin     *finDelHijo     `json:"fin,omitempty"`
}

// Ejecutar corre el programa como el cuerpo de una función asíncrona (puede usar await y return) en un proceso hijo
// de este mismo binario, que se mata si se pasa de tiempo y tiene su propio tope de memoria: un programa que agota
// la memoria o se cuelga en una operación que el intérprete no puede interrumpir tumba su proceso, no el servidor.
// Las funciones de los objetos corren aquí, cuando el programa las llama. Solo corre un programa a la vez.
func Ejecutar(ctx context.Context, codigo string, objetos map[string]map[string]Funcion, limites Limites) (Resultado, error) {
	espera, cancelarEspera := context.WithTimeout(ctx, limites.Espera)
	select {
	case turno <- struct{}{}:
		cancelarEspera()
		defer func() { <-turno }()
	case <-espera.Done():
		cancelarEspera()
		return Resultado{}, &Fallo{Clase: Ocupado, Mensaje: "Hay otro programa en marcha; repite en unos segundos"}
	}
	binario, err := Ejecutable()
	if err != nil {
		return Resultado{}, err
	}
	conPlazo, cancelar := context.WithTimeout(ctx, limites.Tiempo+margenDelHijo)
	defer cancelar()
	hijo := exec.CommandContext(conPlazo, binario)
	hijo.Env = []string{variableHijo + "=1"}
	errores := &limitado{maximo: maximoErrores}
	hijo.Stderr = errores
	entrada, err := hijo.StdinPipe()
	if err != nil {
		return Resultado{}, err
	}
	salida, err := hijo.StdoutPipe()
	if err != nil {
		return Resultado{}, err
	}
	if err := hijo.Start(); err != nil {
		return Resultado{}, fmt.Errorf("arrancar el proceso del programa: %w", err)
	}
	funciones := map[string][]string{}
	for objeto, lista := range objetos {
		for nombre := range lista {
			funciones[objeto] = append(funciones[objeto], nombre)
		}
	}
	fin, falloDeEnlace := atenderAlHijo(ctx, entrada, salida, objetos, inicio{Codigo: codigo, Funciones: funciones, Tiempo: limites.Tiempo, Memoria: limites.Memoria})
	entrada.Close()
	if fin == nil {
		hijo.Process.Kill()
	}
	esperado := hijo.Wait()
	if fin != nil {
		resultado := Resultado{Valor: fin.Valor, Registro: fin.Registro}
		if fin.Fallo != nil {
			return resultado, fin.Fallo
		}
		return resultado, nil
	}
	switch {
	case conPlazo.Err() != nil && ctx.Err() == nil:
		return Resultado{}, &Fallo{Clase: Tiempo, Mensaje: fmt.Sprintf("El programa superó los %s que tiene para terminar y se detuvo; evita operaciones enormes de una vez (repeat, fill, Array de millones)", limites.Tiempo)}
	case ctx.Err() != nil:
		return Resultado{}, &Fallo{Clase: Tiempo, Mensaje: "La petición se canceló antes de que el programa terminara"}
	case strings.Contains(errores.String(), "out of memory") || strings.Contains(errores.String(), "cannot allocate memory") || strings.Contains(errores.String(), "failed to allocate"):
		return Resultado{}, &Fallo{Clase: Memoria, Mensaje: fmt.Sprintf("El programa superó la memoria que tiene (%d MB) y se detuvo; guarda menos datos a la vez", limites.Memoria>>20)}
	case falloDeEnlace != nil:
		return Resultado{}, falloDeEnlace
	default:
		return Resultado{}, fmt.Errorf("el proceso del programa terminó sin responder (%v): %s", esperado, strings.TrimSpace(errores.String()))
	}
}

// atenderAlHijo envía el programa y atiende sus llamadas hasta que termina. Devuelve su fin, o nil si el hijo murió o
// habló mal, con el motivo cuando es del enlace.
func atenderAlHijo(ctx context.Context, entrada io.Writer, salida io.Reader, objetos map[string]map[string]Funcion, primero inicio) (*finDelHijo, error) {
	codificador := json.NewEncoder(entrada)
	if err := codificador.Encode(primero); err != nil {
		return nil, nil
	}
	lector := bufio.NewScanner(salida)
	lector.Buffer(make([]byte, 64<<10), maximoMensaje)
	for lector.Scan() {
		var mensaje mensajeDelHijo
		if err := json.Unmarshal(lector.Bytes(), &mensaje); err != nil {
			return nil, fmt.Errorf("el proceso del programa respondió algo ilegible: %w", err)
		}
		if mensaje.Fin != nil {
			return mensaje.Fin, nil
		}
		if mensaje.Llamada == nil {
			return nil, errors.New("el proceso del programa envió un mensaje vacío")
		}
		respuesta := respuestaAlHijo{}
		funcion := objetos[mensaje.Llamada.Objeto][mensaje.Llamada.Funcion]
		if funcion == nil {
			respuesta.Error = "esa función no existe"
		} else if valor, err := funcion(ctx, mensaje.Llamada.Args); err != nil {
			respuesta.Error = err.Error()
		} else if respuesta.Valor, err = json.Marshal(valor); err != nil {
			respuesta.Error = "la respuesta no se puede entregar: " + err.Error()
		}
		if err := codificador.Encode(respuesta); err != nil {
			return nil, nil
		}
	}
	if errors.Is(lector.Err(), bufio.ErrTooLong) {
		return nil, &Fallo{Clase: Memoria, Mensaje: fmt.Sprintf("El programa devolvió más de %d MB de una vez; devuelve menos", maximoMensaje>>20)}
	}
	return nil, nil
}

// Hijo atiende el programa que le envía el proceso padre si este proceso se lanzó para eso, y termina; si no, no hace
// nada. El binario que corre los programas tiene que llamarlo al arrancar, antes que nada.
func Hijo() {
	if os.Getenv(variableHijo) != "1" {
		return
	}
	if err := atenderComoHijo(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func atenderComoHijo(entrada io.Reader, salida io.Writer) error {
	lector := json.NewDecoder(bufio.NewReader(entrada))
	escritor := bufio.NewWriter(salida)
	codificador := json.NewEncoder(escritor)
	enviar := func(mensaje mensajeDelHijo) error {
		if err := codificador.Encode(mensaje); err != nil {
			return err
		}
		return escritor.Flush()
	}
	var primero inicio
	if err := lector.Decode(&primero); err != nil {
		return fmt.Errorf("programa sin inicio: %w", err)
	}
	if primero.Memoria > 0 && !conDetectorDeCarreras {
		debug.SetMemoryLimit(int64(primero.Memoria + memoriaDelRuntime))
		limitarMemoria(primero.Memoria + memoriaDelRuntime)
	}
	var mu sync.Mutex
	objetos := map[string]map[string]Funcion{}
	for objeto, nombres := range primero.Funciones {
		objetos[objeto] = map[string]Funcion{}
		for _, nombre := range nombres {
			objetos[objeto][nombre] = func(_ context.Context, args []json.RawMessage) (any, error) {
				mu.Lock()
				defer mu.Unlock()
				if err := enviar(mensajeDelHijo{Llamada: &llamadaDelHijo{Objeto: objeto, Funcion: nombre, Args: args}}); err != nil {
					return nil, err
				}
				var respuesta respuestaAlHijo
				if err := lector.Decode(&respuesta); err != nil {
					return nil, fmt.Errorf("sin respuesta de Kuestor: %w", err)
				}
				if respuesta.Error != "" {
					return nil, errors.New(respuesta.Error)
				}
				return respuesta.Valor, nil
			}
		}
	}
	resultado, err := ejecutarAqui(context.Background(), primero.Codigo, objetos, Limites{Tiempo: primero.Tiempo, Memoria: primero.Memoria})
	fin := &finDelHijo{Valor: resultado.Valor, Registro: resultado.Registro}
	if err != nil {
		var fallo *Fallo
		if !errors.As(err, &fallo) {
			fallo = &Fallo{Clase: Ejecucion, Mensaje: err.Error()}
		}
		fin.Fallo = fallo
	}
	if len(fin.Valor) > maximoMensaje/2 {
		fin.Valor = nil
		fin.Fallo = &Fallo{Clase: Memoria, Mensaje: fmt.Sprintf("El programa devolvió más de %d MB; devuelve menos", maximoMensaje>>21)}
	}
	return enviar(mensajeDelHijo{Fin: fin})
}

type limitado struct {
	mu     sync.Mutex
	buffer bytes.Buffer
	maximo int
}

func (l *limitado) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if resto := l.maximo - l.buffer.Len(); resto > 0 {
		l.buffer.Write(p[:min(len(p), resto)])
	}
	return len(p), nil
}

func (l *limitado) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buffer.String()
}
