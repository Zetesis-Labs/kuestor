package estructurar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func arbolRecibidas(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	if err := libro.Sembrar(raiz); err != nil {
		t.Fatal(err)
	}
	ruta := "originales/lroe/consulta.csv"
	escribir(t, raiz, ruta, "Fecha expedición;ID Emisor;Serie factura;Número factura;Estado\n"+
		"15/10/2026;B00000001;A;7;Correcto\n15/10/2026;B00000002;A;7;Correcto\n")
	filas := 2
	if err := inventario.Escribir(raiz, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{
		Fecha: "2026-10-24", Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos,
			SHA256: archivos.Digest(filepath.Join(raiz, ruta)), Filas: &filas, Ejercicios: []string{"2026"}}},
	}}}); err != nil {
		t.Fatal(err)
	}
	return raiz
}

func ponerRecibida(t *testing.T, raiz string) string {
	t.Helper()
	ruta := "originales/facturas-recibidas/factura-7.pdf"
	escribir(t, raiz, ruta, "%PDF-1.4\ncontenido de prueba\n")
	ficha := `{"version":1,"nombre":"recibida","momento":"2026-10-24T10:00:00Z","subcapitulo":"2.1","operacion":"A00","ejercicio":"2026","peticion":"peticion.xml","estado":"preparado","registros":[{"clave":"2.1|B00000001|A|7|2026-10-15","titulo":"Proveedor uno · 7"}],"documento":{"ruta":"` + ruta + `","sha256":"` + archivos.Digest(filepath.Join(raiz, ruta)) + `"}}`
	carpeta := "originales/lroe/envios/2026-10-24T100000-recibida"
	escribir(t, raiz, carpeta+"/envio.json", ficha)
	escribir(t, raiz, carpeta+"/peticion.xml", "<peticion/>")
	return ruta
}

func productosRecibidas(t *testing.T, raiz string) map[string]any {
	t.Helper()
	productos, err := Build(raiz)
	if err != nil {
		t.Fatal(err)
	}
	resultado := map[string]any{}
	for _, producto := range productos {
		var valor any
		if err := json.Unmarshal(jsonorden.Marshal(producto.Value), &valor); err != nil {
			t.Fatal(err)
		}
		resultado[producto.Name] = valor
	}
	return resultado
}

func TestRecibidaEnlazaSoloLaAnotacionDelMismoEmisor(t *testing.T) {
	raiz := arbolRecibidas(t)
	ruta := ponerRecibida(t, raiz)
	productos := productosRecibidas(t, raiz)
	registros := productos["ejercicios/2026/lroe.json"].(map[string]any)["registros"].([]any)
	fuentes := productos["fuentes.json"].(map[string]any)["fuentes"].(map[string]any)
	var pdf, ficha string
	for clave, valor := range fuentes {
		fuente := valor.(map[string]any)
		if fuente["ruta"] == ruta {
			pdf = clave
		}
		if fuente["ruta"] == "originales/lroe/envios/2026-10-24T100000-recibida/envio.json" {
			ficha = clave
		}
	}
	if pdf == "" || ficha == "" {
		t.Fatalf("faltan fuentes: pdf=%q ficha=%q", pdf, ficha)
	}
	for i, valor := range registros {
		documentos, _ := valor.(map[string]any)["documentos_originales"].([]any)
		if i == 0 {
			if len(documentos) != 2 || documentos[0].(map[string]any)["fuente"] != pdf || documentos[1].(map[string]any)["fuente"] != ficha {
				t.Errorf("factura del emisor correcto: %v", documentos)
			}
		}
		if i == 1 && len(documentos) != 0 {
			t.Errorf("mismo número de otro emisor: %v", documentos)
		}
	}
}

func TestRecibidaConHuellaAlteradaFalla(t *testing.T) {
	raiz := arbolRecibidas(t)
	ruta := ponerRecibida(t, raiz)
	if err := os.WriteFile(filepath.Join(raiz, ruta), []byte("alterado"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(raiz); err == nil || !strings.Contains(err.Error(), "Fuente modificada respecto al inventario") {
		t.Fatalf("se esperaba un error explícito por huella alterada, hubo %v", err)
	}
}

func TestRecibidaSinAnotacionPermaneceComoFuente(t *testing.T) {
	raiz := arbolRecibidas(t)
	ruta := ponerRecibida(t, raiz)
	if err := inventario.Escribir(raiz, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{Fecha: "2026-10-24"}}}); err != nil {
		t.Fatal(err)
	}
	productos := productosRecibidas(t, raiz)
	fuentes := productos["fuentes.json"].(map[string]any)["fuentes"].(map[string]any)
	for _, valor := range fuentes {
		if valor.(map[string]any)["ruta"] == ruta {
			return
		}
	}
	t.Fatal("el PDF desapareció de fuentes porque aún no existe la anotación real")
}

func TestRecibidaRetiradaNoEnlazaSuIdentidadAnterior(t *testing.T) {
	raiz := arbolRecibidas(t)
	ruta := ponerRecibida(t, raiz)
	primera := "originales/lroe/envios/2026-10-24T100000-recibida"
	escribir(t, raiz, primera+"/retirada.json", `{"momento":"2026-10-24T10:05:00Z","motivo":"emisor equivocado"}`)
	segunda := "originales/lroe/envios/2026-10-24T101000-recibida-correcta"
	ficha := `{"version":1,"nombre":"recibida-correcta","momento":"2026-10-24T10:10:00Z","subcapitulo":"2.1","operacion":"A00","ejercicio":"2026","peticion":"peticion.xml","estado":"preparado","registros":[{"clave":"2.1|B00000002|A|7|2026-10-15","titulo":"Proveedor dos · 7"}],"documento":{"ruta":"` + ruta + `","sha256":"` + archivos.Digest(filepath.Join(raiz, ruta)) + `"}}`
	escribir(t, raiz, segunda+"/envio.json", ficha)
	escribir(t, raiz, segunda+"/peticion.xml", "<peticion/>")
	productos := productosRecibidas(t, raiz)
	registros := productos["ejercicios/2026/lroe.json"].(map[string]any)["registros"].([]any)
	if docs, _ := registros[0].(map[string]any)["documentos_originales"].([]any); len(docs) != 0 {
		t.Errorf("el expediente retirado enlazó la identidad incorrecta: %v", docs)
	}
	if docs, _ := registros[1].(map[string]any)["documentos_originales"].([]any); len(docs) != 2 {
		t.Errorf("el expediente activo no enlazó PDF y ficha: %v", docs)
	}
	fuentes := productos["fuentes.json"].(map[string]any)["fuentes"].(map[string]any)
	registradas := map[string]bool{}
	for _, valor := range fuentes {
		registradas[valor.(map[string]any)["ruta"].(string)] = true
	}
	for _, fuente := range []string{ruta, primera + "/envio.json", segunda + "/envio.json", primera + "/retirada.json"} {
		if !registradas[fuente] {
			t.Errorf("fuente histórica ausente: %s", fuente)
		}
	}
}

func TestRecibidaNoEnlazaUnGastoIdentificadoComoOtroSubcapitulo(t *testing.T) {
	raiz := arbolRecibidas(t)
	ruta := "originales/lroe/consulta.csv"
	escribir(t, raiz, ruta, "Fecha expedición;ID Emisor;Serie factura;Número factura;Estado;Subcapítulo\n"+
		"15/10/2026;B00000001;A;7;Correcto;2.2 - Gastos sin factura\n")
	filas := 1
	if err := inventario.Escribir(raiz, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{
		Fecha: "2026-10-24", Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos,
			SHA256: archivos.Digest(filepath.Join(raiz, ruta)), Filas: &filas, Ejercicios: []string{"2026"}}},
	}}}); err != nil {
		t.Fatal(err)
	}
	ponerRecibida(t, raiz)
	productos := productosRecibidas(t, raiz)
	registros := productos["ejercicios/2026/lroe.json"].(map[string]any)["registros"].([]any)
	if docs, _ := registros[0].(map[string]any)["documentos_originales"].([]any); len(docs) != 0 {
		t.Errorf("un gasto 2.2 recibió un PDF del 2.1: %v", docs)
	}
}
