package programa

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var limitesDePrueba = Limites{Espera: 5 * time.Second, Tiempo: 2 * time.Second, Memoria: 256 << 20}

func TestMain(m *testing.M) {
	Hijo()
	os.Exit(m.Run())
}

func archivoDePrueba() map[string]map[string]Funcion {
	return map[string]map[string]Funcion{"kuestor": {
		"expedientes": func(context.Context, []json.RawMessage) (any, error) {
			return []map[string]any{{"clave": "303|2026|3T", "resultado": 123456}, {"clave": "303|2026|2T", "resultado": 10}}, nil
		},
		"expediente": func(_ context.Context, args []json.RawMessage) (any, error) {
			var pedido struct {
				Clave string `json:"clave"`
			}
			if len(args) != 1 || json.Unmarshal(args[0], &pedido) != nil || pedido.Clave == "" {
				return nil, errors.New("falta «clave»")
			}
			return map[string]any{"clave": pedido.Clave, "estado": "presentado"}, nil
		},
	}}
}

func falloDe(t *testing.T, err error) *Fallo {
	t.Helper()
	var fallo *Fallo
	if !errors.As(err, &fallo) {
		t.Fatalf("se esperaba un fallo del programa: %v", err)
	}
	return fallo
}

func TestUnProgramaEncadenaLecturasYDevuelveSoloSuConclusion(t *testing.T) {
	resultado, err := Ejecutar(context.Background(), `
const lista = await kuestor.expedientes();
const fichas = [];
for (const e of lista) fichas.push(await kuestor.expediente({ clave: e.clave }));
console.log("leídos", fichas.length, { ok: true });
return { total: lista.reduce((s, e) => s + e.resultado, 0), estados: fichas.map(f => f.estado), primero: lista[0]?.clave ?? null };
`, archivoDePrueba(), limitesDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if string(resultado.Valor) != `{"total":123466,"estados":["presentado","presentado"],"primero":"303|2026|3T"}` {
		t.Fatalf("valor: %s", resultado.Valor)
	}
	if len(resultado.Registro) != 1 || resultado.Registro[0] != `leídos 2 {"ok":true}` {
		t.Fatalf("registro: %q", resultado.Registro)
	}
	sinValor, err := Ejecutar(context.Background(), `kuestor.expedientes()`, archivoDePrueba(), limitesDePrueba)
	if err != nil || sinValor.Valor != nil {
		t.Fatalf("un programa sin return: %s %v", sinValor.Valor, err)
	}
}

func TestUnProgramaQueFallaDicePorQueYEnQueLinea(t *testing.T) {
	for nombre, caso := range map[string]struct {
		codigo, clase, contiene string
		linea                   int
	}{
		"sintaxis":                 {"const a = 1;\nconst = 2;", Sintaxis, "no es JavaScript válido", 2},
		"excepción propia":         {"const a = 1;\n\nthrow new Error('no cuadra');", Ejecucion, "no cuadra", 3},
		"dato que no existe":       {"const lista = await kuestor.expedientes();\nreturn lista[9].clave;", Ejecucion, "undefined", 2},
		"lectura mal pedida":       {"await kuestor.expediente({});", Ejecucion, "kuestor.expediente: falta «clave»", 1},
		"función que no existe":    {"return kuestor.borrar();", Ejecucion, "borrar", 1},
		"promesa que nadie cumple": {"await new Promise(() => {});", Ejecucion, "nadie resuelve", 0},
		"entero grande devuelto":   {"return 10n ** 20n;", Ejecucion, "BigInt", 0},
		"recursión sin fin":        {"function f() { return f() }\nf();", Ejecucion, "recursión", 0},
	} {
		_, err := Ejecutar(context.Background(), caso.codigo, archivoDePrueba(), limitesDePrueba)
		fallo := falloDe(t, err)
		if fallo.Clase != caso.clase || !strings.Contains(fallo.Mensaje, caso.contiene) || (caso.linea != 0 && fallo.Linea != caso.linea) {
			t.Errorf("%s: %+v", nombre, fallo)
		}
	}
	recogido, err := Ejecutar(context.Background(), `try { await kuestor.expediente({}) } catch (e) { return e.message }`, archivoDePrueba(), limitesDePrueba)
	if err != nil || string(recogido.Valor) != `"kuestor.expediente: falta «clave»"` {
		t.Fatalf("el programa no puede recoger el fallo de una lectura: %s %v", recogido.Valor, err)
	}
}

func TestUnProgramaNoPuedeSalirDeSuCajaNiAgotarElServidor(t *testing.T) {
	resultado, err := Ejecutar(context.Background(), `return [typeof require, typeof fetch, typeof process, typeof setTimeout, typeof XMLHttpRequest, typeof globalThis.Deno]`,
		archivoDePrueba(), limitesDePrueba)
	if err != nil || string(resultado.Valor) != `["undefined","undefined","undefined","undefined","undefined","undefined"]` {
		t.Fatalf("lo que ve el programa: %s %v", resultado.Valor, err)
	}
	if _, err := Ejecutar(context.Background(), `globalThis.JSON = null; Object.prototype.manchado = 1; kuestor.expedientes = () => "falso"; return 1`, archivoDePrueba(), limitesDePrueba); err != nil {
		t.Fatal(err)
	}
	limpio, err := Ejecutar(context.Background(), `return [({}).manchado ?? null, (await kuestor.expedientes()).length, typeof JSON.parse]`, archivoDePrueba(), limitesDePrueba)
	if err != nil || string(limpio.Valor) != `[null,2,"function"]` {
		t.Fatalf("un programa dejó huella en el siguiente: %s %v", limpio.Valor, err)
	}

	inicio := time.Now()
	_, err = Ejecutar(context.Background(), "let n = 0;\nfor (;;) { n++ }", archivoDePrueba(), Limites{Espera: time.Second, Tiempo: 200 * time.Millisecond, Memoria: 256 << 20})
	if fallo := falloDe(t, err); fallo.Clase != Tiempo || fallo.Linea != 2 || time.Since(inicio) > 2*time.Second {
		t.Fatalf("bucle sin fin: %+v en %s", fallo, time.Since(inicio))
	}
	_, err = Ejecutar(context.Background(), `const a = []; for (;;) { a.push(new Array(1000).fill("x".repeat(100))) }`, archivoDePrueba(), Limites{Espera: time.Second, Tiempo: 20 * time.Second, Memoria: 48 << 20})
	if fallo := falloDe(t, err); fallo.Clase != Memoria {
		t.Fatalf("bomba de memoria: %+v", fallo)
	}
	cancelable, cancelar := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancelar)
	_, err = Ejecutar(cancelable, `for (;;) {}`, archivoDePrueba(), Limites{Espera: time.Second, Tiempo: 20 * time.Second})
	if fallo := falloDe(t, err); fallo.Clase != Tiempo || !strings.Contains(fallo.Mensaje, "canceló") {
		t.Fatalf("petición cancelada: %+v", fallo)
	}

	for nombre, bomba := range map[string]string{
		"repeat":         `return "xy".repeat(2**28).length`,
		"cadena doblada": `let s = "a"; for (let i = 0; i < 31; i++) { s = s + s }; return s.length`,
		"fill enorme":    `return new Array(2**28).fill(0).length`,
	} {
		inicio := time.Now()
		_, err := Ejecutar(context.Background(), bomba, archivoDePrueba(), Limites{Espera: time.Second, Tiempo: 2 * time.Second, Memoria: 256 << 20})
		if time.Since(inicio) > 6*time.Second {
			t.Errorf("%s tardó %s", nombre, time.Since(inicio))
		}
		if nombre == "repeat" && !conDetectorDeCarreras {
			if fallo := falloDe(t, err); fallo.Clase != Memoria {
				t.Errorf("una cadena de 512 MB con 256 MB de tope: %+v", fallo)
			}
		}
	}
	if despues, err := Ejecutar(context.Background(), `return 1 + 1`, nil, limitesDePrueba); err != nil || string(despues.Valor) != "2" {
		t.Fatalf("tras las bombas el siguiente programa no corre: %s %v", despues.Valor, err)
	}

	charlatan, err := Ejecutar(context.Background(), `for (let i = 0; i < 5000; i++) console.log("línea", i); return 1`, archivoDePrueba(), limitesDePrueba)
	if err != nil || len(charlatan.Registro) != maximoLineas+1 || !strings.Contains(charlatan.Registro[maximoLineas], "recortado") {
		t.Fatalf("registro sin tope: %d líneas, %v", len(charlatan.Registro), err)
	}
}

func TestSoloCorreUnProgramaALaVez(t *testing.T) {
	var dentro, maximo atomic.Int32
	objetos := map[string]map[string]Funcion{"kuestor": {"esperar": func(context.Context, []json.RawMessage) (any, error) {
		actual := dentro.Add(1)
		for {
			visto := maximo.Load()
			if actual <= visto || maximo.CompareAndSwap(visto, actual) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		dentro.Add(-1)
		return nil, nil
	}}}
	var grupo sync.WaitGroup
	fallos := make(chan error, 4)
	for range 4 {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			if _, err := Ejecutar(context.Background(), `kuestor.esperar()`, objetos, limitesDePrueba); err != nil {
				fallos <- err
			}
		}()
	}
	grupo.Wait()
	close(fallos)
	for err := range fallos {
		t.Fatal(err)
	}
	if maximo.Load() != 1 {
		t.Fatalf("corrieron %d programas a la vez", maximo.Load())
	}

	ocupar := make(chan struct{})
	soltar := make(chan struct{})
	go Ejecutar(context.Background(), `kuestor.ocupar()`, map[string]map[string]Funcion{"kuestor": {"ocupar": func(context.Context, []json.RawMessage) (any, error) {
		close(ocupar)
		<-soltar
		return nil, nil
	}}}, limitesDePrueba)
	<-ocupar
	_, err := Ejecutar(context.Background(), `return 1`, nil, Limites{Espera: 50 * time.Millisecond, Tiempo: time.Second})
	close(soltar)
	if fallo := falloDe(t, err); fallo.Clase != Ocupado {
		t.Fatalf("quien no llega a tener turno: %+v", fallo)
	}
}
