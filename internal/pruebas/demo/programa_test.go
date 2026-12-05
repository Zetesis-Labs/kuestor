package demo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/programa"
)

func TestMain(m *testing.M) {
	programa.Hijo()
	os.Exit(m.Run())
}

var bloqueDeCodigo = regexp.MustCompile("(?s)```([^\n]*)\n(.*?)```")

type conToken struct{ token string }

func (c conToken) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// TestUnAgenteCalculaConLosDatosDeLaDemostracion recorre la herramienta «calcular» (ADR 0024) sobre la instancia de
// demostración: las colecciones cuadran con lo que calcula el producto, la simulación sin hipótesis da el IVA del
// libro y con un gasto lo mueve lo que debe, y la lectora también puede usarla.
func TestUnAgenteCalculaConLosDatosDeLaDemostracion(t *testing.T) {
	e := nuevoEntorno(t)
	ts := httptest.NewServer(e.Handler())
	t.Cleanup(ts.Close)
	e.Publicar(ts.URL)
	ctx := context.Background()
	conectar := func(correo string) *mcp.ClientSession {
		t.Helper()
		token, err := e.TokenDeAgente(correo)
		if err != nil {
			t.Fatal(err)
		}
		sesion, err := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil).Connect(ctx,
			&mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp", DisableStandaloneSSE: true, HTTPClient: &http.Client{Transport: conToken{token}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { sesion.Close() })
		return sesion
	}
	titular := conectar(CorreoTitular)
	ejecutar := func(t *testing.T, sesion *mcp.ClientSession, codigo string, destino any) string {
		t.Helper()
		resultado, err := sesion.CallTool(ctx, &mcp.CallToolParams{Name: "calcular", Arguments: map[string]any{"codigo": codigo}})
		if err != nil {
			t.Fatal(err)
		}
		texto := resultado.Content[0].(*mcp.TextContent).Text
		if resultado.IsError {
			if destino != nil {
				t.Fatalf("el programa falló: %s", texto)
			}
			return texto
		}
		if destino != nil {
			cuerpo, _, _ := strings.Cut(texto, "\n\nconsole.log:")
			if err := json.Unmarshal([]byte(cuerpo), destino); err != nil {
				t.Fatalf("respuesta ilegible %q: %v", texto, err)
			}
		}
		return texto
	}

	t.Run("el libro entero, de todos los ejercicios", func(t *testing.T) {
		var cuentas map[string]int
		ejecutar(t, titular, `
const [ingresos, gastos, bienes] = [await kuestor.ingresos(), await kuestor.gastos(), await kuestor.bienes()];
const cuenta = {};
for (const a of [...ingresos.map(i => ["ingreso", i]), ...gastos.map(g => ["gasto", g]), ...bienes.map(b => ["bien", b])])
  cuenta[a[1].ejercicio + " " + a[0]] = (cuenta[a[1].ejercicio + " " + a[0]] ?? 0) + 1;
return cuenta;`, &cuentas)
		for clave, n := range map[string]int{"2025 ingreso": 24, "2025 gasto": 54, "2025 bien": 2, "2026 ingreso": 19, "2026 gasto": 47, "2026 bien": 3} {
			if cuentas[clave] != n {
				t.Errorf("%s: %d y se esperaban %d (%v)", clave, cuentas[clave], n, cuentas)
			}
		}
	})

	t.Run("las colecciones cuadran con el IVA del producto", func(t *testing.T) {
		var comparacion []struct {
			Trimestre                          string
			DeducibleColeccion, DeducibleLibro int64
			DevengadaColeccion, DevengadaLibro int64
		}
		ejecutar(t, titular, `
const iva = await kuestor.iva({ ejercicio: 2026 });
const gastos = (await kuestor.gastos()).filter(g => g.computa && g.fecha_iva.startsWith("2026"));
const ingresos = (await kuestor.ingresos()).filter(i => i.computa && i.fecha_iva.startsWith("2026"));
return iva.trimestres.map(t => ({
  Trimestre: t.trimestre,
  DeducibleColeccion: gastos.filter(g => calc.trimestre(g.fecha_iva) === t.trimestre).flatMap(g => g.lineas).reduce((s, l) => s + l.cuota_deducible, 0),
  DeducibleLibro: t.cifras.iva_deducible.libro,
  DevengadaColeccion: ingresos.filter(i => calc.trimestre(i.fecha_iva) === t.trimestre).flatMap(i => i.iva).reduce((s, l) => s + l.cuota, 0),
  DevengadaLibro: t.cifras.cuota_devengada.libro,
}));`, &comparacion)
		if len(comparacion) != 4 {
			t.Fatalf("trimestres: %+v", comparacion)
		}
		for _, c := range comparacion {
			if c.DeducibleColeccion != c.DeducibleLibro || c.DevengadaColeccion != c.DevengadaLibro || c.DevengadaLibro == 0 {
				t.Errorf("%s no cuadra: %+v", c.Trimestre, c)
			}
		}
	})

	t.Run("simular sin hipótesis da el IVA del libro y un gasto lo mueve", func(t *testing.T) {
		var simulacion struct {
			Igual          bool
			Antes, Despues int64
			Cuota          int64
			Casilla        int64
		}
		ejecutar(t, titular, `
const iva = await kuestor.iva({ ejercicio: 2026 });
const igual = await kuestor.simular({ ejercicio: 2026, anotaciones: [] });
const con = await kuestor.simular({ ejercicio: 2026, anotaciones: [{ tipo: "gasto", fecha: "2026-11-20", base: 123457, tipo_iva: "21", concepto: "621", epigrafe: "276300", nombre: "Hipótesis SL", nif: "B00000099" }] });
const cuarto = (x) => x.trimestres.find(t => t.trimestre === "4T");
return {
  Igual: JSON.stringify(igual) === JSON.stringify(iva),
  Antes: cuarto(iva).cifras.iva_deducible.libro,
  Despues: cuarto(con).cifras.iva_deducible.libro,
  Cuota: calc.cuota(123457, "21"),
  Casilla: cuarto(con).calculo_303.casillas.find(c => c.anotaciones.includes("hipotesis-1"))?.importe ?? null,
};`, &simulacion)
		if !simulacion.Igual {
			t.Fatal("simular sin anotaciones no da lo mismo que el IVA guardado del ejercicio")
		}
		if simulacion.Cuota != 25926 || simulacion.Despues-simulacion.Antes != simulacion.Cuota || simulacion.Casilla == 0 {
			t.Fatalf("simulación con un gasto: %+v", simulacion)
		}
	})

	t.Run("documentos con su texto", func(t *testing.T) {
		var documentos struct {
			Total, ConTexto int
			Muestra         string
		}
		ejecutar(t, titular, `
const documentos = await kuestor.documentos();
const conTexto = documentos.filter(d => d.texto === "extraido");
const muestra = conTexto.length ? await kuestor.texto({ ruta: conTexto[0].ruta }) : "";
return { Total: documentos.length, ConTexto: conTexto.length, Muestra: (muestra ?? "").slice(0, 200) };`, &documentos)
		if documentos.Total == 0 || documentos.ConTexto == 0 || strings.TrimSpace(documentos.Muestra) == "" {
			t.Fatalf("documentos: %+v", documentos)
		}
	})

	t.Run("expedientes, vencimientos, perfil y declaraciones", func(t *testing.T) {
		var resumen struct {
			Expedientes, Vencimientos, Secciones, Obligaciones, Declaraciones int
			Plazo                                                             string
		}
		ejecutar(t, titular, `
return {
  Expedientes: (await kuestor.expedientes()).length,
  Vencimientos: (await kuestor.vencimientos()).length,
  Secciones: (await kuestor.perfil()).secciones.length,
  Obligaciones: (await kuestor.perfil()).obligaciones.length,
  Declaraciones: (await kuestor.declaraciones()).length,
  Plazo: calc.plazo("303", 2026, "3T"),
};`, &resumen)
		if resumen.Expedientes == 0 || resumen.Vencimientos == 0 || resumen.Secciones == 0 || resumen.Obligaciones == 0 || resumen.Declaraciones == 0 ||
			resumen.Plazo != "2026-10-26" {
			t.Fatalf("resumen: %+v", resumen)
		}
	})

	t.Run("los fallos llegan con su motivo", func(t *testing.T) {
		if texto := ejecutar(t, titular, `return (await kuestor.gastos({ ejercicio: 2026, proveedor: "x" })).length`, nil); !strings.Contains(texto, "no admite «proveedor»") {
			t.Fatalf("opción desconocida: %s", texto)
		}
		if texto := ejecutar(t, titular, `return await kuestor.ingresos({ obligado: "99999999R" })`, nil); !strings.Contains(texto, "no perteneces") {
			t.Fatalf("obligado ajeno: %s", texto)
		}
		if texto := ejecutar(t, titular, `return await kuestor.leer({ ruta: "../../etc/passwd" })`, nil); !strings.Contains(texto, "no es una ruta válida") {
			t.Fatalf("ruta fuera del archivo: %s", texto)
		}
	})

	t.Run("un agente interpreta un documento y el titular lo ve y lo borra", func(t *testing.T) {
		const factura = "originales/facturas-recibidas/gestoria-noviembre.pdf"
		llamar := func(sesion *mcp.ClientSession, nombre string, args map[string]any) (string, bool) {
			t.Helper()
			resultado, err := sesion.CallTool(ctx, &mcp.CallToolParams{Name: nombre, Arguments: args})
			if err != nil {
				t.Fatal(err)
			}
			return resultado.Content[0].(*mcp.TextContent).Text, resultado.IsError
		}
		if texto, fallo := llamar(titular, "interpretar_documento", map[string]any{"ruta": factura,
			"texto": "Factura G/26/11 de GESTORÍA MODELO SL del 17/11/2026: 180,00 € de base y 217,80 € de total. Aún no está en el libro."}); fallo {
			t.Fatalf("interpretar: %s", texto)
		}
		var vista struct{ Agente, Correo, Texto string }
		ejecutar(t, titular, `
const d = (await kuestor.documentos()).find(d => d.ruta === "`+factura+`");
return { Agente: d.interpretacion.autor.agente, Correo: d.interpretacion.autor.correo, Texto: d.interpretacion.texto };`, &vista)
		if vista.Correo != CorreoTitular || vista.Agente == "" || !strings.Contains(vista.Texto, "G/26/11") {
			t.Fatalf("la interpretación en la colección: %+v", vista)
		}
		if texto, fallo := llamar(titular, "subir_texto", map[string]any{"destino": "analisis/interpretaciones/x.json", "contenido": "{}"}); !fallo || !strings.Contains(texto, "interpretar_documento") {
			t.Fatalf("subir_texto escribió una interpretación sin validar: %s", texto)
		}
		if texto, fallo := llamar(titular, "interpretar_documento", map[string]any{"ruta": "originales/no-existe.pdf", "texto": "nada"}); !fallo {
			t.Fatalf("interpretó un documento que no existe: %s", texto)
		}
		if r, err := conectar(CorreoLectura).CallTool(ctx, &mcp.CallToolParams{Name: "interpretar_documento",
			Arguments: map[string]any{"ruta": factura, "texto": "lectura"}}); err == nil && !r.IsError {
			t.Fatal("la lectora escribió una interpretación")
		}
		panel, err := e.Titular()
		if err != nil {
			t.Fatal(err)
		}
		consulta := "/archivo/interpretaciones?ruta=" + url.QueryEscape(factura)
		if r, err := panel.Get(consulta); err != nil || r.Estado != http.StatusOK || !strings.Contains(string(r.Cuerpo), "G/26/11") {
			t.Fatalf("el panel no ve la interpretación: %v %+v", err, r)
		}
		if r, err := panel.PostJSON("/archivo/interpretaciones", map[string]any{"ruta": factura, "texto": "falsa",
			"autor": map[string]string{"correo": "otra@demo.test", "agente": "Suplantado"}}); err != nil || r.Estado != http.StatusForbidden {
			t.Fatalf("el panel escribió una interpretación con un autor cualquiera: %v %+v", err, r)
		}
		if r, err := panel.Borrar(consulta); err != nil || r.Estado != http.StatusOK {
			t.Fatalf("el panel no la borra: %v %+v", err, r)
		}
		if r, err := panel.Get(consulta); err != nil || !strings.Contains(string(r.Cuerpo), `"interpretacion": null`) && !strings.Contains(string(r.Cuerpo), `"interpretacion":null`) {
			t.Fatalf("tras borrarla: %v %s", err, r.Cuerpo)
		}
	})

	t.Run("el 4T del IVA remite al 390", func(t *testing.T) {
		if texto := ejecutar(t, titular, `return calc.plazo("303", 2026, "4T")`, nil); !strings.Contains(texto, "se liquida en el 390 de 2026, que vence el 2027-02-01") {
			t.Fatalf("plazo del 4T: %s", texto)
		}
	})

	t.Run("un PDF sin texto legible da null", func(t *testing.T) {
		cliente, err := e.Titular()
		if err != nil {
			t.Fatal(err)
		}
		const ruta = "originales/facturas-recibidas/ilegible.pdf"
		if r, err := cliente.Subir("/ficheros/subir", "fichero", "ilegible.pdf", []byte("%PDF-1.7\nroto"), map[string]string{"destino": ruta}); err != nil || r.Estado != http.StatusOK {
			t.Fatalf("subir: %v %v", r, err)
		}
		var leido struct {
			Estado string
			Texto  *string
		}
		ejecutar(t, titular, `const ruta = "`+ruta+`";
return { Estado: (await kuestor.documentos()).find(d => d.ruta === ruta)?.texto ?? "", Texto: await kuestor.texto({ ruta }) };`, &leido)
		if leido.Estado != "fallo" || leido.Texto != nil {
			t.Fatalf("PDF ilegible: %+v", leido)
		}
	})

	t.Run("lo que daban las consultas retiradas sale de calcular", func(t *testing.T) {
		var vista struct {
			Hoy                    string
			Expedientes, Derivados int
			ConVigente, Decididos  int
			Cerrados, Vencimientos int
			EjerciciosDelIndice    int
		}
		ejecutar(t, titular, `
const expedientes = await kuestor.expedientes();
const indice = await kuestor.leer({ ruta: "datos/indice.json" });
return {
  Hoy: await kuestor.hoy(),
  Expedientes: expedientes.length,
  Derivados: expedientes.filter(e => e.estado_derivado !== "").length,
  ConVigente: expedientes.filter(e => e.version_vigente_id !== "" && e.version_id !== "").length,
  Decididos: expedientes.filter(e => e.decision === "cerrado" && e.decidido_el !== "").length,
  Cerrados: expedientes.filter(e => e.decision === "cerrado").length,
  Vencimientos: (await kuestor.vencimientos()).length,
  EjerciciosDelIndice: indice.ejercicios.length,
};`, &vista)
		hoy, err := Hoy()
		if err != nil {
			t.Fatal(err)
		}
		if vista.Hoy != hoy.Format(time.DateOnly) {
			t.Errorf("kuestor.hoy() da %s y la instancia vive el %s", vista.Hoy, hoy.Format(time.DateOnly))
		}
		if vista.Expedientes == 0 || vista.Derivados != vista.Expedientes || vista.ConVigente == 0 || vista.Cerrados == 0 || vista.Decididos != vista.Cerrados ||
			vista.Vencimientos == 0 || vista.EjerciciosDelIndice == 0 {
			t.Fatalf("vista: %+v", vista)
		}
	})

	t.Run("los programas de los manuales funcionan", func(t *testing.T) {
		ficheros, err := filepath.Glob(filepath.Join("..", "..", "plataforma", "web", "manuales", "*", "*.md"))
		if err != nil || len(ficheros) == 0 {
			t.Fatalf("manuales: %v %v", ficheros, err)
		}
		programas := 0
		for _, fichero := range ficheros {
			contenido, err := os.ReadFile(fichero)
			if err != nil {
				t.Fatal(err)
			}
			for _, bloque := range bloqueDeCodigo.FindAllStringSubmatch(string(contenido), -1) {
				if bloque[1] != "js" {
					t.Errorf("%s: un bloque de código en %q; en un manual, todo bloque es un programa de calcular en js", fichero, bloque[1])
					continue
				}
				programas++
				resultado, err := titular.CallTool(ctx, &mcp.CallToolParams{Name: "calcular", Arguments: map[string]any{"codigo": bloque[2]}})
				if err != nil {
					t.Fatal(err)
				}
				if resultado.IsError {
					t.Errorf("%s: un programa falla:\n%s\n%s", fichero, bloque[2], resultado.Content[0].(*mcp.TextContent).Text)
				}
			}
		}
		if programas < 8 {
			t.Errorf("solo hay %d programas en los manuales", programas)
		}
	})

	t.Run("la lectora también calcula", func(t *testing.T) {
		var n int
		ejecutar(t, conectar(CorreoLectura), `return (await kuestor.gastos({ ejercicio: 2026 })).length`, &n)
		if n != 47 {
			t.Fatalf("la lectora ve %d gastos de 2026", n)
		}
	})
}
