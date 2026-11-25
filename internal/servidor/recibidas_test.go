package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestEntradaRecibidaConservaDocumentoBorradorYExpediente(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	ruta := "originales/facturas-recibidas/compra.pdf"
	pdf := []byte("%PDF-1.4\nFactura sintética de prueba\n%%EOF")
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(ruta)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ruta), pdf, 0600); err != nil {
		t.Fatal(err)
	}
	huella := sha256.Sum256(pdf)
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { return nil }}
	now := func() time.Time { return time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC) }
	handler := handlerWith(root, now, defaultImport, config)
	lista := get(handler, "/archivo/lroe/recibidas")
	if lista.Code != http.StatusOK || !strings.Contains(lista.Body.String(), ruta) {
		t.Fatalf("PDF pendiente: %d %s", lista.Code, lista.Body)
	}
	documento := get(handler, "/archivo/"+ruta)
	if documento.Code != http.StatusOK || documento.Body.String() != string(pdf) {
		t.Fatalf("abrir PDF antes de anotar: %d %s", documento.Code, documento.Body)
	}
	body := map[string]any{"accion": "guardar", "ruta": ruta, "sha256": hex.EncodeToString(huella[:]), "revision": "", "ejercicio": "2026",
		"factura": map[string]any{"emisor_nombre": "SUMINISTROS DE PRUEBA", "numero": "R01-1"}}
	post := func() map[string]any {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		respuesta := postPanelJSON(handler, "/archivo/lroe/recibidas", string(data))
		if respuesta.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", body["accion"], respuesta.Code, respuesta.Body)
		}
		var item map[string]any
		if err := json.Unmarshal(respuesta.Body.Bytes(), &item); err != nil {
			t.Fatal(err)
		}
		return item
	}
	guardada := post()
	if guardada["revision"] == "" || guardada["expediente"] != "" {
		t.Fatalf("borrador sin envío: %+v", guardada)
	}
	handler = handlerWith(root, now, defaultImport, config)
	lista = get(handler, "/archivo/lroe/recibidas")
	if lista.Code != http.StatusOK || !strings.Contains(lista.Body.String(), "R01-1") {
		t.Fatalf("borrador tras reconstruir: %d %s", lista.Code, lista.Body)
	}
	body["revision"] = guardada["revision"]
	body["accion"] = "preparar"
	body["factura"] = map[string]any{"emisor_nif": "B00000002", "emisor_nombre": "SUMINISTROS DE PRUEBA", "numero": "R01-1",
		"fecha_expedicion": "2026-10-01", "fecha_recepcion": "2026-10-02", "tipo_factura": "F1", "clave": "01",
		"descripcion": "Compra de prueba", "importe_total": "121.00", "lineas": []map[string]string{{"Epigrafe": "276300",
			"Concepto": "629", "BienAfectoIRPFYOIVA": "N", "InversionSujetoPasivo": "N", "BaseImponible": "100.00",
			"TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00", "CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "60.50"}}}
	data, _ := json.Marshal(body)
	if respuesta := postPanelJSON(handler, "/archivo/lroe/recibidas", string(data)); respuesta.Code != http.StatusConflict {
		t.Fatalf("preparar sin certificado: %d %s", respuesta.Code, respuesta.Body)
	}
	for nombre, contenido := range map[string]string{"certificado.p12": "sintético", "titular.json": `{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"}}`} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	preparada := post()
	carpeta, ok := preparada["expediente"].(string)
	if !ok || carpeta == "" {
		t.Fatalf("falta expediente: %+v", preparada)
	}
	ficha := get(handler, "/archivo/lroe/envio/"+filepath.Base(carpeta))
	var expediente lroeapi.Expediente
	if err := json.Unmarshal(ficha.Body.Bytes(), &expediente); err != nil || ficha.Code != http.StatusOK || expediente.Documento == nil || expediente.Documento.Ruta != ruta || expediente.Estado != "preparado" {
		t.Fatalf("ficha con PDF: %d %s", ficha.Code, ficha.Body)
	}
	if !strings.Contains(ficha.Body.String(), "60.50") || !strings.Contains(ficha.Body.String(), "0.00") {
		t.Fatalf("IRPF y deducción independientes: %s", ficha.Body)
	}
	if err := os.WriteFile(filepath.Join(root, ruta), []byte("%PDF-1.4\notro contenido\n%%EOF"), 0600); err != nil {
		t.Fatal(err)
	}
	if respuesta := get(handler, "/archivo/"+ruta); respuesta.Code != http.StatusConflict {
		t.Fatalf("no se sirve como original un PDF alterado: %d", respuesta.Code)
	}
}
