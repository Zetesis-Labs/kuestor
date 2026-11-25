package vies_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

const respuestaValida = `<?xml version="1.0"?><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><ns:checkVatResponse xmlns:ns="urn:ec.europa.eu:taxud:vies:services:checkVat:types"><ns:countryCode>FR</ns:countryCode><ns:vatNumber>11123456782</ns:vatNumber><ns:requestDate>2026-10-24</ns:requestDate><ns:valid>true</ns:valid><ns:name>IGNORAR</ns:name><ns:address>IGNORAR</ns:address></ns:checkVatResponse></soap:Body></soap:Envelope>`

func TestConsultaValidaEnContratoSOAP(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "text/xml; charset=utf-8" || r.Header.Get("SOAPAction") != `""` {
			t.Errorf("cabeceras SOAP inesperadas: %s, %v", r.Method, r.Header)
		}
		contenido, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(contenido), "<countryCode>FR</countryCode>") || !strings.Contains(string(contenido), "<vatNumber>11123456782</vatNumber>") || strings.Contains(string(contenido), "IGNORAR") {
			t.Errorf("petición VIES inesperada: %s", contenido)
		}
		w.Header().Set("Content-Type", "text/xml")
		io.WriteString(w, respuestaValida)
	}))
	defer servidor.Close()

	resultado, err := vies.Nuevo(servidor.Client(), servidor.URL).Consultar(context.Background(), "fr", "FR11123456782")
	if err != nil {
		t.Fatal(err)
	}
	if resultado.Estado != vies.Valido || resultado.Pais != "FR" || resultado.NIFIVA != "FR11123456782" || resultado.FechaRespuesta != "2026-10-24" || resultado.Referencia != "" || resultado.Motivo != "" {
		t.Fatalf("respuesta inesperada: %+v", resultado)
	}
	if _, err := time.Parse(time.RFC3339, resultado.ConsultadoEl); err != nil {
		t.Fatalf("instante de consulta inválido: %q", resultado.ConsultadoEl)
	}
}

func TestConsultaDistingueNumeroNoValidoDeServicioNoDisponible(t *testing.T) {
	casos := []struct {
		nombre, cuerpo string
		codigo         int
		estado         vies.Estado
		fecha          string
	}{
		{"negativa explícita", strings.Replace(respuestaValida, "<ns:valid>true</ns:valid>", "<ns:valid>false</ns:valid>", 1), 200, vies.NoValido, "2026-10-24"},
		{"fecha XML con zona", strings.Replace(respuestaValida, "<ns:requestDate>2026-10-24</ns:requestDate>", "<ns:requestDate>2026-10-24+02:00</ns:requestDate>", 1), 200, vies.Valido, "2026-10-24+02:00"},
		{"fecha XML UTC", strings.Replace(respuestaValida, "<ns:requestDate>2026-10-24</ns:requestDate>", "<ns:requestDate>2026-10-24Z</ns:requestDate>", 1), 200, vies.Valido, "2026-10-24Z"},
		{"sin valid", strings.Replace(respuestaValida, "<ns:valid>true</ns:valid>", "", 1), 200, vies.NoDisponible, ""},
		{"otra identidad", strings.Replace(respuestaValida, "<ns:vatNumber>11123456782</ns:vatNumber>", "<ns:vatNumber>99999999999</ns:vatNumber>", 1), 200, vies.NoDisponible, ""},
		{"valid de otro contrato", strings.Replace(respuestaValida, "<ns:valid>true</ns:valid>", `<otro:valid xmlns:otro="urn:ejemplo:ajeno">true</otro:valid>`, 1), 200, vies.NoDisponible, ""},
		{"XML truncado", respuestaValida[:80], 200, vies.NoDisponible, ""},
		{"fallo SOAP", `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault><faultstring>MS_UNAVAILABLE</faultstring></soap:Fault></soap:Body></soap:Envelope>`, 500, vies.NoDisponible, ""},
		{"HTTP 503", "secreto ajeno", 503, vies.NoDisponible, ""},
		{"respuesta excesiva", strings.Repeat("X", 140<<10), 200, vies.NoDisponible, ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(caso.codigo)
				io.WriteString(w, caso.cuerpo)
			}))
			defer servidor.Close()
			resultado, err := vies.Nuevo(servidor.Client(), servidor.URL).Consultar(context.Background(), "FR", "11123456782")
			if err != nil || resultado.Estado != caso.estado || resultado.FechaRespuesta != caso.fecha {
				t.Fatalf("resultado %s: %+v, %v", caso.nombre, resultado, err)
			}
			if caso.estado == vies.NoDisponible && (resultado.Motivo == "" || strings.Contains(resultado.Motivo, "secreto ajeno") || strings.Contains(resultado.Motivo, "MS_UNAVAILABLE")) {
				t.Fatalf("motivo externo expuesto o ausente: %q", resultado.Motivo)
			}
		})
	}
}

func TestNormalizarYRechazarArgumentosSinConsultar(t *testing.T) {
	pais, numero, err := vies.Normalizar("gr", " GR 123456789 ")
	if err != nil || pais != "EL" || numero != "123456789" {
		t.Fatalf("Grecia no normalizada: %q %q %v", pais, numero, err)
	}
	for _, caso := range []struct{ pais, numero string }{{"GB", "123456789"}, {"FR", ""}, {"FR", "FR1112345678<"}, {"ZZ", "123456789"}} {
		if _, _, err := vies.Normalizar(caso.pais, caso.numero); err == nil {
			t.Errorf("identidad admitida: %q %q", caso.pais, caso.numero)
		}
	}
	cliente := vies.Nuevo(&http.Client{Transport: transporteProhibido{}}, "https://ejemplo.test")
	if _, err := cliente.Consultar(context.Background(), "FR", "<mal>"); err == nil {
		t.Fatal("no rechazó el argumento inválido antes de usar la red")
	}
}

type transporteProhibido struct{}

func (transporteProhibido) RoundTrip(*http.Request) (*http.Response, error) {
	panic("no se debe consultar VIES con argumentos inválidos")
}

func TestConsultaCanceladaNoInventaUnNumeroNoValido(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer servidor.Close()
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	resultado, err := vies.Nuevo(servidor.Client(), servidor.URL).Consultar(ctx, "FR", "11123456782")
	if err != nil || resultado.Estado != vies.NoDisponible || resultado.Motivo == "" {
		t.Fatalf("consulta cancelada: %+v, %v", resultado, err)
	}
}
