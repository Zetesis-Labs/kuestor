package servidor

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"errors"
	"math/big"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

var lroeNow = time.Date(2026, 10, 21, 1, 30, 0, 0, time.Local)

func testCertificate(t *testing.T, password string) []byte {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: lroeNow.AddDate(-1, 0, 0), NotAfter: lroeNow.AddDate(1, 0, 0),
		Subject: pkix.Name{CommonName: "ARRIOLA LEJARDI ANE - 79732487C", SerialNumber: "IDCES-79732487C",
			ExtraNames: []pkix.AttributeTypeAndValue{{Type: asn1.ObjectIdentifier{2, 5, 4, 42}, Value: "ANE"},
				{Type: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: "ARRIOLA LEJARDI"}}},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	data, err := pkcs12.Modern.Encode(key, leaf, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func upload(handler http.Handler, p12 []byte, password string, panel bool) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("archivo", "certificado.p12")
	part.Write(p12)
	form.WriteField("contrasena", password)
	form.Close()
	request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/certificado", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	if panel {
		request.Header.Set("X-Archivo-Panel", "1")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func synchronize(handler http.Handler, password string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/sincronizar", strings.NewReader(`{"contrasena": "`+password+`"}`))
	request.Header.Set("X-Archivo-Panel", "1")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

const emptyAnswer = `<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x">` +
	`<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta>` +
	`</r:LROEPF140GastosConFacturaConsultaRespuesta>`

func respuestaVaciaConCabecera(peticion []byte) []byte {
	texto := string(peticion)
	raiz := strings.Replace(strings.SplitN(strings.SplitN(texto, ":", 3)[1], " ", 2)[0], "Peticion", "Respuesta", 1)
	cabecera := texto[strings.Index(texto, "<Cabecera>") : strings.Index(texto, "</Cabecera>")+len("</Cabecera>")]
	return []byte(`<?xml version="1.0" encoding="UTF-8"?><r:` + raiz + ` xmlns:r="x">` + cabecera +
		`<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:` + raiz + `>`)
}

func TestElPanelSubeElCertificadoYSincronizaConLaContrasena(t *testing.T) {
	root, dir := repository(t, true), t.TempDir()
	var imported int
	var asked []string
	config := lroeConfig{
		dir: func() (string, error) { return dir, nil },
		connect: func(_ string, password string) (lroeapi.Envio, error) {
			if password != "secreta" {
				return nil, errors.New("contraseña incorrecta")
			}
			return func(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
				asked = append(asked, cabecera)
				return lroeapi.Respuesta{Tipo: "Correcto", XML: respuestaVaciaConCabecera(peticion)}, nil
			}, nil
		},
		run: func(string) (string, error) { imported++; return "Importación del 2026-10-21 registrada.", nil },
	}
	handler := handlerWith(root, func() time.Time { return lroeNow }, defaultImport, config)

	if response := get(handler, "/archivo/lroe/certificado"); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"certificado": null`) {
		t.Fatalf("sin certificado: %d %s", response.Code, response.Body)
	}
	if code := synchronize(handler, "secreta").Code; code != http.StatusConflict {
		t.Errorf("sincronizar sin certificado: %d", code)
	}
	p12 := testCertificate(t, "secreta")
	if code := upload(handler, p12, "secreta", false).Code; code != http.StatusForbidden {
		t.Errorf("subida sin la cabecera del panel: %d", code)
	}
	if response := upload(handler, p12, "mala", true); response.Code != http.StatusBadRequest {
		t.Errorf("contraseña incorrecta: %d %s", response.Code, response.Body)
	}
	response := upload(handler, p12, "secreta", true)
	var state certificateState
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &state) != nil || state.Certificado == nil ||
		state.Certificado.Obligado.NIF != "79732487C" {
		t.Fatalf("subida: %d %s", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String(), "secreta") {
		t.Error("la respuesta no devuelve la contraseña")
	}
	if code := synchronize(handler, "mala").Code; code != http.StatusBadRequest {
		t.Errorf("sincronizar con otra contraseña: %d", code)
	}
	response = synchronize(handler, "secreta")
	if response.Code != http.StatusOK || imported != 1 || !strings.Contains(response.Body.String(), "LROE consultado") {
		t.Fatalf("sincronizar: %d %s, importaciones %d", response.Code, response.Body, imported)
	}
	if len(asked) != 8 || !strings.Contains(asked[0], `"ejer":"2026"`) {
		t.Errorf("consultas %v", asked)
	}
	if _, err := os.Stat(filepath.Join(root, "originales/lroe/servicio/2026-10-21T013000/140-2026-2.1-p1.xml")); err != nil {
		t.Error(err)
	}
	if response = synchronize(handler, "secreta"); response.Code != http.StatusOK || imported != 1 ||
		!strings.Contains(response.Body.String(), "sin cambios") {
		t.Errorf("sin cambios no importa: %d %s", response.Code, response.Body)
	}
	request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/sincronizar", strings.NewReader(`{"contrasena": "secreta"}`))
	request.Header.Set("X-Archivo-Panel", "1")
	request.Header.Set("Origin", "https://otra.web")
	forbidden := httptest.NewRecorder()
	handler.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Errorf("otro origen: %d", forbidden.Code)
	}
}

func TestLaSincronizacionConsultaDesdeElEjercicioElegido(t *testing.T) {
	root, dir := repository(t, true), t.TempDir()
	var asked []string
	config := lroeConfig{
		dir: func() (string, error) { return dir, nil },
		connect: func(string, string) (lroeapi.Envio, error) {
			return func(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
				asked = append(asked, cabecera)
				return lroeapi.Respuesta{Tipo: "Correcto", XML: respuestaVaciaConCabecera(peticion)}, nil
			}, nil
		},
		run: func(string) (string, error) { return "Importación del 2026-10-21 registrada.", nil },
	}
	handler := handlerWith(root, func() time.Time { return lroeNow }, defaultImport, config)
	if code := upload(handler, testCertificate(t, "secreta"), "secreta", true).Code; code != http.StatusOK {
		t.Fatalf("subida: %d", code)
	}
	sincronizarDesde := func(cuerpo string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/sincronizar", strings.NewReader(cuerpo))
		request.Header.Set("X-Archivo-Panel", "1")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	if response := sincronizarDesde(`{"contrasena": "secreta", "desde": 2030}`); response.Code != http.StatusBadRequest || len(asked) != 0 {
		t.Fatalf("un ejercicio futuro: %d %s, %d consultas", response.Code, response.Body, len(asked))
	}
	if response := sincronizarDesde(`{"contrasena": "secreta", "desde": 2024}`); response.Code != http.StatusOK {
		t.Fatalf("sincronizar desde 2024: %d %s", response.Code, response.Body)
	}
	porAño := map[string]int{}
	for _, cabecera := range asked {
		for _, año := range []string{"2023", "2024", "2025", "2026"} {
			if strings.Contains(cabecera, `"ejer":"`+año+`"`) {
				porAño[año]++
			}
		}
	}
	if len(asked) != 24 || porAño["2024"] != 8 || porAño["2025"] != 8 || porAño["2026"] != 8 || porAño["2023"] != 0 {
		t.Errorf("consultas por ejercicio %v de %d", porAño, len(asked))
	}
}
