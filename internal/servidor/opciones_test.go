package servidor

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestNuevoSincronizaConElConectorConfigurado(t *testing.T) {
	root, dir := repository(t, true), t.TempDir()
	var askedURL string
	handler := Nuevo(Opciones{
		Raiz:           root,
		DirCertificado: func() (string, error) { return dir, nil },
		Ahora:          func() time.Time { return lroeNow },
		ConectarLROE: func(_ string, password, url string) (lroeapi.Envio, error) {
			askedURL = url
			if password != "secreta" {
				t.Error("contraseña distinta a la del panel")
			}
			return nil, errors.New("conector de pruebas")
		},
	})
	if response := upload(handler, testCertificate(t, "secreta"), "secreta", true); response.Code != http.StatusOK {
		t.Fatalf("certificado: %d %s", response.Code, response.Body)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil || holder.Guardado != lroeNow.Format(time.RFC3339) {
		t.Fatalf("momento del certificado: %+v, %v", holder, err)
	}
	response := synchronize(handler, "secreta")
	if askedURL != lroeapi.Consulta || response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "conector de pruebas") {
		t.Fatalf("consulta: URL %q, respuesta %d %s", askedURL, response.Code, response.Body)
	}
}

func TestNuevoRespetaDestinoDeConsulta(t *testing.T) {
	root, dir := repository(t, true), t.TempDir()
	var askedURL string
	handler := Nuevo(Opciones{
		Raiz:           root,
		DirCertificado: func() (string, error) { return dir, nil },
		ConsultaLROE:   lroeapi.ConsultaPruebas,
		Ahora:          func() time.Time { return lroeNow },
		ConectarLROE: func(_, _, url string) (lroeapi.Envio, error) {
			askedURL = url
			return nil, errors.New("conector de pruebas")
		},
	})
	if response := upload(handler, testCertificate(t, "secreta"), "secreta", true); response.Code != http.StatusOK {
		t.Fatalf("certificado: %d %s", response.Code, response.Body)
	}
	response := synchronize(handler, "secreta")
	if askedURL != lroeapi.ConsultaPruebas || response.Code != http.StatusBadRequest {
		t.Fatalf("consulta: URL %q, respuesta %d %s", askedURL, response.Code, response.Body)
	}
}
