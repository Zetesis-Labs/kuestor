package web

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestOperaciones22PreparadasPersistenSinCacheYConservanJustificante(t *testing.T) {
	for _, tipo := range []string{"modificacion_2_2", "anulacion_2_2", "lote"} {
		t.Run(tipo, func(t *testing.T) { comprobarPersistencia22(t, tipo) })
	}
}

func comprobarPersistencia22(t *testing.T, tipo string) {
	s := nuevoEscenarioWeb(t)
	ts := s.servidor(t)
	cliente := clienteWeb(t, ts, s.correo)
	consulta, err := os.ReadFile("../../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	consulta = []byte(strings.ReplaceAll(string(consulta), "<Linea>1</Linea>", "<Linea>9</Linea>"))
	pdf := "%PDF-1.4\nOriginal de prueba que no se borra al modificar su anotación\n%%EOF"
	rutaPDF := "originales/facturas-recibidas/modificacion.pdf"
	for ruta, contenido := range map[string]string{
		"inventarios/importaciones.json":                                 `{"version":1,"importaciones":[{"fecha":"2026-10-25","archivos":[]}]}`,
		"originales/lroe/servicio/2026-10-25T120000/140-2026-2.2-p1.xml": string(consulta),
		rutaPDF: pdf,
	} {
		if estado, cuerpo := subirEntrada(t, cliente, ts, ruta, contenido); estado != http.StatusOK {
			t.Fatalf("subir %s: %d %s", ruta, estado, cuerpo)
		}
	}
	leer := func(ruta string) []byte {
		t.Helper()
		r, err := cliente.Get(ts.URL + "/archivo/" + ruta)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		body, err := io.ReadAll(r.Body)
		if err != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("leer %s: %d %v %s", ruta, r.StatusCode, err, body)
		}
		return body
	}
	var revision struct {
		Gastos []struct {
			Clave  string `json:"clave"`
			Huella string `json:"huella"`
		} `json:"gastos"`
	}
	if err := json.Unmarshal(leer("lroe/gastos-sin-factura/2026"), &revision); err != nil {
		t.Fatal(err)
	}
	clave, huella := "2.2|2026-01-28|276300|631|9", ""
	for _, f := range revision.Gastos {
		if f.Clave == clave {
			huella = f.Huella
		}
	}
	if huella == "" {
		t.Fatal("falta huella de revisión")
	}
	payload := map[string]any{"tipo": tipo, "nombre": "actuacion-persistente", "ejercicio": "2026", "clave": clave, "huella": huella, "importe": "400.00", "nota": "Cotejado con justificante"}
	if tipo == "lote" {
		payload["operacion_lote"] = "modificacion_2_2"
		payload["seleccion"] = []lroeapi.SeleccionLote{{Clave: clave, Huella: huella, Importe: "400.00"}}
	}
	pedido, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if estado := peticionWeb(t, clienteWeb(t, ts, s.lector), ts, http.MethodPost, "/archivo/lroe/preparar", string(pedido)); estado != http.StatusForbidden {
		t.Fatalf("lector prepara: %d", estado)
	}
	peticion, err := http.NewRequest(http.MethodPost, ts.URL+"/archivo/lroe/preparar", strings.NewReader(string(pedido)))
	if err != nil {
		t.Fatal(err)
	}
	peticion.Header.Set("X-Archivo-Panel", "1")
	peticion.Header.Set("Content-Type", "application/json")
	r, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("preparar: %d %v %s", r.StatusCode, err, body)
	}
	var preparada map[string]struct {
		Carpeta string `json:"carpeta"`
	}
	if err := json.Unmarshal(body, &preparada); err != nil {
		t.Fatal(err)
	}
	campo := "modificacion"
	if tipo == "anulacion_2_2" {
		campo = "anulacion"
	} else if tipo == "lote" {
		campo = "expediente"
	}
	carpetaPrincipal, carpetaSemilla := preparada[campo].Carpeta, preparada["semilla"].Carpeta
	original := string(leer(carpetaPrincipal + "/peticion.xml"))
	if tipo != "anulacion_2_2" && !strings.Contains(original, "<ImporteGastoIRPF>400.00</ImporteGastoIRPF>") {
		t.Fatal("importe no actualizado")
	}
	if s.llamadas.Load() != 0 {
		t.Fatal("preparar llamó al servicio fiscal")
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	for _, carpeta := range []string{carpetaSemilla, carpetaPrincipal} {
		var e lroeapi.Expediente
		if err := json.Unmarshal(leer("lroe/envio/"+filepath.Base(carpeta)), &e); err != nil {
			t.Fatal(err)
		}
		if e.Estado != "preparado" || e.Real != nil || len(e.Registros) != 1 || e.Registros[0].Clave != clave {
			t.Fatalf("expediente no recuperado: %+v", e)
		}
	}
	if ficha := string(leer("lroe/envio/" + filepath.Base(carpetaPrincipal))); !strings.Contains(ficha, "Cotejado con justificante") {
		t.Fatal("se perdió el motivo")
	}
	if string(leer(carpetaPrincipal+"/peticion.xml")) != original || string(leer(rutaPDF)) != pdf {
		t.Fatal("no se conservaron los originales")
	}
	if estado := peticionWeb(t, clienteWeb(t, ts, s.ajeno), ts, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(carpetaPrincipal), ""); estado != http.StatusNotFound {
		t.Fatalf("otro obligado accede: %d", estado)
	}
}
