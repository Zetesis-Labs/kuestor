package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func subirEntrada(t *testing.T, cliente *http.Client, ts *httptest.Server, destino, contenido string) (int, []byte) {
	t.Helper()
	var cuerpo bytes.Buffer
	tipo := multipartWriter(&cuerpo, destino, filepath.Base(destino), contenido)
	peticion, err := http.NewRequest(http.MethodPost, ts.URL+"/ficheros/subir", &cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	peticion.Header.Set("X-Archivo-Panel", "1")
	peticion.Header.Set("Content-Type", tipo)
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	datos, err := io.ReadAll(respuesta.Body)
	if err != nil {
		t.Fatal(err)
	}
	return respuesta.StatusCode, datos
}

func TestEntradaPDFPersisteEnBDYS3YSeRecuperaSinCache(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	ts := s.servidor(t)
	cliente := clienteWeb(t, ts, s.correo)
	ruta := "originales/facturas-recibidas/compra.pdf"
	if estado, cuerpo := subirEntrada(t, cliente, ts, ruta, "esto no es un PDF"); estado != http.StatusBadRequest {
		t.Fatalf("falso PDF: %d %s", estado, cuerpo)
	}
	pdf := "%PDF-1.4\nDocumento sintético R01\n%%EOF"
	estado, cuerpo := subirEntrada(t, cliente, ts, ruta, pdf)
	if estado != http.StatusOK {
		t.Fatalf("subir: %d %s", estado, cuerpo)
	}
	var subida struct {
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal(cuerpo, &subida); err != nil {
		t.Fatal(err)
	}
	if estado, cuerpo := subirEntrada(t, cliente, ts, "inventarios/importaciones.json", `{"version":1,"importaciones":[{"fecha":"2026-10-24","archivos":[]}]}`); estado != http.StatusOK {
		t.Fatalf("inventario de prueba: %d %s", estado, cuerpo)
	}
	pedido := struct {
		Accion string `json:"accion"`
		lroeapi.SolicitudRecibida
	}{Accion: "guardar", SolicitudRecibida: lroeapi.SolicitudRecibida{Ruta: ruta, SHA256: subida.SHA256, Ejercicio: "2026",
		Factura: lroe.FacturaRecibida{EmisorNIF: "B00000002", EmisorNombre: "SUMINISTROS PRUEBA", Numero: "WEB-R01",
			FechaExpedicion: "2026-10-01", FechaRecepcion: "2026-10-02", TipoFactura: "F1", Clave: "01", Descripcion: "Material", ImporteTotal: "121.00",
			Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N", "Concepto": "629", "InversionSujetoPasivo": "N",
				"BaseImponible": "100.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00", "CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "60.50"}}}}}
	post := func() lroeapi.FacturaEntrada {
		t.Helper()
		datos, err := json.Marshal(pedido)
		if err != nil {
			t.Fatal(err)
		}
		peticion, err := http.NewRequest(http.MethodPost, ts.URL+"/archivo/lroe/recibidas", bytes.NewReader(datos))
		if err != nil {
			t.Fatal(err)
		}
		peticion.Header.Set("X-Archivo-Panel", "1")
		peticion.Header.Set("Content-Type", "application/json")
		respuesta, err := cliente.Do(peticion)
		if err != nil {
			t.Fatal(err)
		}
		defer respuesta.Body.Close()
		contenido, err := io.ReadAll(respuesta.Body)
		if err != nil || respuesta.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d %v %s", pedido.Accion, respuesta.StatusCode, err, contenido)
		}
		var entrada lroeapi.FacturaEntrada
		if err := json.Unmarshal(contenido, &entrada); err != nil {
			t.Fatal(err)
		}
		return entrada
	}
	guardada := post()
	pedido.Revision = guardada.Revision
	pedido.Accion = "preparar"
	preparada := post()
	if preparada.Expediente == "" || s.llamadas.Load() != 0 {
		t.Fatal("preparar debe conservar el expediente sin llamar a Hacienda")
	}
	lector := clienteWeb(t, ts, s.lector)
	if estado, _ := subirEntrada(t, lector, ts, "originales/facturas-recibidas/otra.pdf", pdf); estado != http.StatusForbidden {
		t.Fatalf("lector sube: %d", estado)
	}
	if estado := peticionWeb(t, lector, ts, http.MethodPost, "/archivo/lroe/recibidas", `{}`); estado != http.StatusForbidden {
		t.Fatalf("lector prepara: %d", estado)
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	leer := func(ruta string) []byte {
		t.Helper()
		respuesta, err := cliente.Get(ts.URL + ruta)
		if err != nil {
			t.Fatal(err)
		}
		defer respuesta.Body.Close()
		contenido, err := io.ReadAll(respuesta.Body)
		if err != nil || respuesta.StatusCode != http.StatusOK {
			t.Fatalf("leer: %d %v %s", respuesta.StatusCode, err, contenido)
		}
		return contenido
	}
	if string(leer("/archivo/"+ruta)) != pdf {
		t.Fatal("el PDF original no se recuperó de S3")
	}
	var lista struct {
		Facturas []lroeapi.FacturaEntrada `json:"facturas"`
	}
	if err := json.Unmarshal(leer("/archivo/lroe/recibidas"), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Facturas) != 1 || lista.Facturas[0].Expediente != preparada.Expediente || lista.Facturas[0].Factura.Lineas[0]["ImporteGastoIRPF"] != "60.50" {
		t.Fatalf("entrada desde PostgreSQL/S3: %+v", lista)
	}
	if !strings.Contains(string(leer("/archivo/lroe/envio/"+filepath.Base(preparada.Expediente))), subida.SHA256) {
		t.Fatal("el expediente perdió la identidad del PDF")
	}
	ajeno := clienteWeb(t, ts, s.ajeno)
	if estado := peticionWeb(t, ajeno, ts, http.MethodGet, "/archivo/"+ruta, ""); estado != http.StatusNotFound {
		t.Fatalf("otro obligado accede al PDF: %d", estado)
	}
}
