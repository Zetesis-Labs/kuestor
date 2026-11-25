package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func panelR02(t *testing.T) (http.Handler, string, *int) {
	t.Helper()
	root, dir := repository(t, false), t.TempDir()
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-25T140000")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for file, fixture := range map[string]string{"140-2024-2.1-p1.xml": "consulta-2.1-2024.xml", "140-2026-2.2-p1.xml": "consulta-2.2-oepm.xml"} {
		data, err := os.ReadFile("../nucleo/lroe/testdata/" + fixture)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, file), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range map[string]string{"titular.json": `{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"}}`, "certificado.p12": "certificado de prueba"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	llamadas := 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { return nil }, connectTo: func(_, _, _ string) (lroeapi.Envio, error) { llamadas++; return nil, nil }}
	return handlerWith(root, func() time.Time { return time.Date(2026, 10, 25, 14, 0, 0, 0, time.UTC) }, defaultImport, config), root, &llamadas
}

func TestPanelR02CorrigeImportesYPreparaSoloSeleccion(t *testing.T) {
	handler, root, llamadas := panelR02(t)
	clave := "2.1|B00000002|2024|4729|2024-10-20"
	pedido := `{"clave":"` + clave + `","correccion":true,"importe_total":"121.00","nota":"Cotejado con factura","lineas":[{"linea":1,"campos":{"BaseImponible":"100.00","TipoImpositivo":"21.00","CuotaIVASoportada":"21.00"}}]}`
	if r := postPanelJSON(handler, "/archivo/lroe/ajustes/2024", pedido); r.Code != http.StatusOK {
		t.Fatalf("guardar: %d %s", r.Code, r.Body)
	}
	var revision lroeapi.RevisionAjustes
	if err := json.Unmarshal(get(handler, "/archivo/lroe/ajustes/2024").Body.Bytes(), &revision); err != nil {
		t.Fatal(err)
	}
	huella := ""
	for _, f := range revision.Facturas {
		if f.Clave == clave {
			huella = f.Huella
		}
	}
	data, err := json.Marshal(prepareRequest{Tipo: "lote", Nombre: "importes-revisados", Ejercicio: "2024", Nota: "Cotejado con factura", OperacionLote: "ajustes_2_1", Seleccion: []lroeapi.SeleccionLote{{Clave: clave, Huella: huella}}})
	if err != nil {
		t.Fatal(err)
	}
	r := postPanelJSON(handler, "/archivo/lroe/preparar", string(data))
	var preparada struct {
		Expediente prepareResult `json:"expediente"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &preparada); r.Code != http.StatusOK || err != nil {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	xml, err := os.ReadFile(filepath.Join(root, preparada.Expediente.Carpeta, "peticion.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{"<BaseImponible>100.00</BaseImponible>", "<CuotaIVASoportada>21.00</CuotaIVASoportada>", "<ImporteTotalFactura>121.00</ImporteTotalFactura>"} {
		if !strings.Contains(string(xml), campo) {
			t.Fatalf("corrección perdida: %s", campo)
		}
	}
	if *llamadas != 0 {
		t.Fatal("preparar hizo envío fiscal")
	}
}

func TestPanelR02Anula22YPreparaTrasladoConBloqueoDeDestino(t *testing.T) {
	for _, tipo := range []string{"anulacion_2_2", "traslado_2_1"} {
		t.Run(tipo, func(t *testing.T) {
			handler, root, llamadas := panelR02(t)
			pedido := prepareRequest{Tipo: tipo, Nombre: "actuacion-r02", Nota: "Cotejado con justificante"}
			if tipo == "anulacion_2_2" {
				r, err := lroeapi.RevisarGastosSinFactura(root, "2026")
				if err != nil {
					t.Fatal(err)
				}
				pedido.Ejercicio, pedido.Clave, pedido.Huella = "2026", r.Gastos[0].Clave, r.Gastos[0].Huella
			} else {
				r, err := lroeapi.RevisarAjustes(root, "2024")
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range r.Facturas {
					if f.Factura.Numero == "4729" {
						pedido.Ejercicio, pedido.Clave, pedido.Huella = "2024", f.Clave, f.Huella
					}
				}
				pedido.FechaRecepcionDestino = "2025-01-15"
			}
			data, err := json.Marshal(pedido)
			if err != nil {
				t.Fatal(err)
			}
			r := postPanelJSON(handler, "/archivo/lroe/preparar", string(data))
			var preparada map[string]prepareResult
			if err := json.Unmarshal(r.Body.Bytes(), &preparada); r.Code != http.StatusOK || err != nil {
				t.Fatalf("preparar: %d %s", r.Code, r.Body)
			}
			if preparada["anulacion"].Operacion != "AN0" || len(preparada["anulacion"].Registros) != 1 {
				t.Fatal("anulación ausente")
			}
			if tipo == "traslado_2_1" {
				alta := preparada["alta"]
				ficha := get(handler, "/archivo/lroe/envio/"+filepath.Base(alta.Carpeta))
				if !strings.Contains(ficha.Body.String(), "bloqueo_real") {
					t.Fatal("no informa del bloqueo de origen")
				}
				send := `{"carpeta":"` + alta.Carpeta + `","pruebas":false,"contrasena":"prueba"}`
				if r := postPanelJSON(handler, "/archivo/lroe/enviar", send); r.Code != http.StatusConflict {
					t.Fatalf("alta prematura: %d %s", r.Code, r.Body)
				}
			}
			if *llamadas != 0 {
				t.Fatal("preparar o bloquear llamó al servicio fiscal")
			}
		})
	}
}
