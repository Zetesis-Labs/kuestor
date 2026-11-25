package lroeapi

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTransporteComprimePeticionYLeeRespuesta(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Accept-Encoding") != "gzip" ||
			r.Header.Get("Content-Encoding") != "gzip" || r.Header.Get("Content-Type") != "application/octet-stream" ||
			r.Header.Get("eus-bizkaia-n3-version") != "1.0" || r.Header.Get("eus-bizkaia-n3-content-type") != "application/xml" ||
			r.Header.Get("eus-bizkaia-n3-data") != `{"ejer":"2026"}` {
			t.Errorf("petición inesperada: %s %v", r.Method, r.Header)
		}
		reader, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Errorf("petición no comprimida: %v", err)
			return
		}
		body, err := io.ReadAll(reader)
		if err != nil || string(body) != "<peticion/>" {
			t.Errorf("petición: %q, %v", body, err)
		}
		w.Header().Set("eus-bizkaia-n3-tipo-respuesta", "Correcto")
		w.Header().Set("eus-bizkaia-n3-codigo-respuesta", "0")
		w.Header().Set("eus-bizkaia-n3-mensaje-respuesta", "Aceptada")
		w.Header().Set("eus-bizkaia-n3-identificativo", "registro-1")
		w.Header().Set("Content-Encoding", "gzip")
		writer := gzip.NewWriter(w)
		writer.Write([]byte("<respuesta/>"))
		writer.Close()
	}))
	defer server.Close()

	result, err := send(server.Client(), server.URL, `{"ejer":"2026"}`, []byte("<peticion/>"))
	if err != nil || result.Tipo != "Correcto" || result.Codigo != "0" || result.Mensaje != "Aceptada" ||
		result.Identificativo != "registro-1" || !bytes.Equal(result.XML, []byte("<respuesta/>")) {
		t.Fatalf("respuesta: %+v, %v", result, err)
	}
}

func TestTransporteDevuelveErrorHTTPConCabeceras(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("eus-bizkaia-n3-codigo-respuesta", "B123")
		w.Header().Set("eus-bizkaia-n3-mensaje-respuesta", "Rechazado")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("<error/>"))
	}))
	defer server.Close()

	result, err := send(server.Client(), server.URL, "{}", []byte("<peticion/>"))
	if err == nil || !strings.Contains(err.Error(), "HTTP 400 B123 Rechazado") || result.Codigo != "B123" || string(result.XML) != "<error/>" {
		t.Fatalf("respuesta: %+v, %v", result, err)
	}
}

func TestTransporteRechazaRespuestaGzipTruncada(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte{0x1f, 0x8b, 0x08, 0x00})
	}))
	defer server.Close()

	_, err := send(server.Client(), server.URL, "{}", []byte("<peticion/>"))
	if err == nil {
		t.Fatal("se aceptó una respuesta gzip truncada")
	}
}
