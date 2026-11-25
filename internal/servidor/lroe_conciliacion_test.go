package servidor

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestConciliarDesdeElPanelSoloConsultaYConservaElIntentoSinRespuesta(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	now := time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC)
	obligado := lroe.Obligado{NIF: "12345678Z", Nombre: "ANA", Apellido1: "PRUEBA", Apellido2: "GOMEZ"}
	gasto := lroe.GastoSinFactura{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Linea: 1, Importe: "371.51"}
	e, err := lroeapi.Preparar(root, now, "conciliar-http", obligado, "2026", lroe.Alta, []lroe.GastoSinFactura{gasto}, nil)
	if err != nil {
		t.Fatal(err)
	}
	respuesta, err := os.ReadFile("../nucleo/lroe/testdata/respuesta-alta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(root, e, now.Add(time.Second), func(string, []byte) (lroeapi.Respuesta, error) {
		return lroeapi.Respuesta{Tipo: "Correcto", XML: respuesta}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(root, e, now.Add(2*time.Second), func(string, []byte) (lroeapi.Respuesta, error) { return lroeapi.Respuesta{}, lroeapi.ErrSinRespuesta }, false); err == nil {
		t.Fatal("se esperaba pérdida del acuse")
	}
	if err := archivos.WriteJSON(filepath.Join(dir, "titular.json"), lroeapi.Titular{Obligado: obligado}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "certificado.p12"), []byte("certificado sintético"), 0o600); err != nil {
		t.Fatal(err)
	}
	consulta, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	fallar := true
	llamadas, regeneraciones := 0, 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { regeneraciones++; return nil },
		connectTo: func(_, password, destino string) (lroeapi.Envio, error) {
			if destino != lroeapi.Consulta {
				t.Fatalf("se intentó presentar: %s", destino)
			}
			if password != "clave-local" {
				return nil, errors.New("contraseña no válida")
			}
			return func(_ string, peticion []byte) (lroeapi.Respuesta, error) {
				llamadas++
				if !strings.Contains(string(peticion), "<Operacion>C00</Operacion>") {
					t.Fatal("no es una consulta")
				}
				if fallar {
					return lroeapi.Respuesta{}, errors.New("consulta no disponible")
				}
				return lroeapi.Respuesta{Tipo: "Correcto", XML: consulta}, nil
			}, nil
		}}
	h := handlerWith(root, func() time.Time { return now.Add(time.Minute) }, defaultImport, config)
	cuerpo, err := json.Marshal(map[string]string{"carpeta": e.Carpeta(), "contrasena": "clave-local"})
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/archivo/lroe/conciliar"
	sinCabecera := httptest.NewRecorder()
	h.ServeHTTP(sinCabecera, httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(string(cuerpo))))
	if sinCabecera.Code != http.StatusForbidden {
		t.Fatalf("sin cabecera: %d", sinCabecera.Code)
	}
	if r := postPanelJSON(h, ruta, string(cuerpo)); r.Code != http.StatusBadGateway {
		t.Fatalf("fallo consulta: %d %s", r.Code, r.Body)
	}
	guardado, err := lroeapi.LeerExpediente(root, e.Carpeta())
	if err != nil || guardado.Estado != "sin_respuesta" {
		t.Fatalf("tras el fallo: %+v %v", guardado, err)
	}
	fallar = false
	r := postPanelJSON(h, ruta, string(cuerpo))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"estado": "confirmado_por_consulta"`) {
		t.Fatalf("conciliar: %d %s", r.Code, r.Body)
	}
	if strings.Contains(r.Body.String(), "clave-local") || regeneraciones != 1 || llamadas != 2 {
		t.Fatalf("respuesta o llamadas incorrectas: %s / %d / %d", r.Body, regeneraciones, llamadas)
	}
	guardado, err = lroeapi.LeerExpediente(root, e.Carpeta())
	if err != nil || guardado.Real.Tipo != "SinRespuesta" || guardado.Real.Identificativo != "" || guardado.Real.Presentacion.Fecha != "" {
		t.Fatalf("se inventó un acuse: %+v %v", guardado, err)
	}
	r = postPanelJSON(h, "/archivo/lroe/enviar", string(cuerpo))
	if r.Code != http.StatusConflict || llamadas != 2 {
		t.Fatalf("reenviar: %d %s", r.Code, r.Body)
	}
}
