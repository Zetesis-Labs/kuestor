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

func TestAnulacionPreparadaPersisteSinCacheYConservaElPDF(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	ts := s.servidor(t)
	cliente := clienteWeb(t, ts, s.correo)
	consulta, err := os.ReadFile("../../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	pdf := "%PDF-1.4\nOriginal de prueba que no se borra al anular su anotación\n%%EOF"
	rutaPDF := "originales/facturas-recibidas/anulacion.pdf"
	for ruta, contenido := range map[string]string{
		"inventarios/importaciones.json":                                 `{"version":1,"importaciones":[{"fecha":"2026-10-25","archivos":[]}]}`,
		"originales/lroe/servicio/2026-10-25T120000/140-2024-2.1-p1.xml": string(consulta),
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
		Facturas []struct {
			Clave  string `json:"clave"`
			Huella string `json:"huella"`
		} `json:"facturas"`
	}
	if err := json.Unmarshal(leer("lroe/ajustes/2024"), &revision); err != nil {
		t.Fatal(err)
	}
	clave, huella := "2.1|B00000002|2024|4729|2024-10-20", ""
	for _, f := range revision.Facturas {
		if f.Clave == clave {
			huella = f.Huella
		}
	}
	if huella == "" {
		t.Fatal("falta huella de revisión")
	}
	pedido, err := json.Marshal(map[string]string{"tipo": "anulacion_2_1", "nombre": "anulacion-persistente", "ejercicio": "2024", "clave": clave, "huella": huella, "nota": "Registro duplicado documentado"})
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
	var preparada struct {
		Semilla struct {
			Carpeta string `json:"carpeta"`
		} `json:"semilla"`
		Anulacion struct {
			Carpeta string `json:"carpeta"`
		} `json:"anulacion"`
	}
	if err := json.Unmarshal(body, &preparada); err != nil {
		t.Fatal(err)
	}
	original := string(leer(preparada.Anulacion.Carpeta + "/peticion.xml"))
	if s.llamadas.Load() != 0 {
		t.Fatal("preparar llamó al servicio fiscal")
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	for _, carpeta := range []string{preparada.Semilla.Carpeta, preparada.Anulacion.Carpeta} {
		var e lroeapi.Expediente
		if err := json.Unmarshal(leer("lroe/envio/"+filepath.Base(carpeta)), &e); err != nil {
			t.Fatal(err)
		}
		if e.Estado != "preparado" || e.Real != nil || len(e.Registros) != 1 || e.Registros[0].Clave != clave {
			t.Fatalf("expediente no recuperado: %+v", e)
		}
	}
	if ficha := string(leer("lroe/envio/" + filepath.Base(preparada.Anulacion.Carpeta))); !strings.Contains(ficha, "Registro duplicado documentado") {
		t.Fatal("se perdió el motivo")
	}
	if string(leer(preparada.Anulacion.Carpeta+"/peticion.xml")) != original || string(leer(rutaPDF)) != pdf {
		t.Fatal("no se conservaron los originales")
	}
	if estado := peticionWeb(t, clienteWeb(t, ts, s.ajeno), ts, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(preparada.Anulacion.Carpeta), ""); estado != http.StatusNotFound {
		t.Fatalf("otro obligado accede: %d", estado)
	}
}
