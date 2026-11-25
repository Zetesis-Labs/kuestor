package estructurar

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func arbolSinFactura(t *testing.T, estado string) (string, string) {
	t.Helper()
	raiz := t.TempDir()
	if err := libro.Sembrar(raiz); err != nil {
		t.Fatal(err)
	}
	consulta, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	ruta := "originales/lroe/servicio/2026-10-22T142654/140-2026-2.2-p1.xml"
	escribir(t, raiz, ruta, string(consulta))
	filas := 1
	if err := inventario.Escribir(raiz, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{
		Fecha: "2026-10-24", Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos,
			SHA256: archivos.Digest(filepath.Join(raiz, ruta)), Filas: &filas}},
	}}}); err != nil {
		t.Fatal(err)
	}
	justificante := "originales/gastos-sin-factura/wallapop.png"
	escribir(t, raiz, justificante, "\x89PNG\r\n\x1a\ncaptura")
	ficha := `{"version":1,"nombre":"sin-factura","momento":"2026-10-24T10:00:00Z","subcapitulo":"2.2","operacion":"A00","ejercicio":"2026","peticion":"peticion.xml","estado":"preparado","registros":[{"clave":"2.2|2026-01-28|276300|631|1","titulo":"Cintas LTO"}],"justificantes":[{"ruta":"` + justificante + `","sha256":"` + archivos.Digest(filepath.Join(raiz, justificante)) + `"}]}`
	carpeta := "originales/lroe/envios/2026-10-24T100000-sin-factura"
	escribir(t, raiz, carpeta+"/envio.json", ficha)
	escribir(t, raiz, carpeta+"/peticion.xml", "<peticion/>")
	if estado == "retirado" {
		escribir(t, raiz, carpeta+"/retirada.json", `{"momento":"2026-10-24T11:00:00Z","motivo":"mal tecleado"}`)
	}
	return raiz, justificante
}

func enlacesDeLinea(t *testing.T, raiz, linea string) (map[string]any, []any) {
	t.Helper()
	productos := productosRecibidas(t, raiz)
	fuentes := productos["fuentes.json"].(map[string]any)["fuentes"].(map[string]any)
	for _, valor := range productos["ejercicios/2026/lroe.json"].(map[string]any)["registros"].([]any) {
		registro := valor.(map[string]any)
		campos := registro["campos_origen"].(map[string]any)
		if campos["Línea 1"] == linea {
			documentos, _ := registro["documentos_originales"].([]any)
			return fuentes, documentos
		}
	}
	t.Fatalf("sin la anotación de la línea %s", linea)
	return nil, nil
}

func TestElJustificanteDeUnGastoSinFacturaSeEnlazaASuAnotacion(t *testing.T) {
	raiz, justificante := arbolSinFactura(t, "preparado")
	fuentes, documentos := enlacesDeLinea(t, raiz, "1")
	if len(documentos) != 1 {
		t.Fatalf("documentos del gasto: %v", documentos)
	}
	enlace := documentos[0].(map[string]any)
	fuente := fuentes[enlace["fuente"].(string)].(map[string]any)
	if fuente["ruta"] != justificante || fuente["tipo"] != "justificante_gasto_sin_factura" || enlace["emparejamiento"] != "justificante_gasto_sin_factura" {
		t.Fatalf("enlace %v con fuente %v", enlace, fuente)
	}
}

func TestUnExpedienteRetiradoNoEnlazaSuJustificante(t *testing.T) {
	raiz, _ := arbolSinFactura(t, "retirado")
	if _, documentos := enlacesDeLinea(t, raiz, "1"); len(documentos) != 0 {
		t.Fatalf("enlazó el justificante de un expediente retirado: %v", documentos)
	}
}
