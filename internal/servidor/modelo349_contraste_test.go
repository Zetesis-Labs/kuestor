package servidor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/phpdave11/gofpdf"
)

func pdf349SinteticoParaContraste(t *testing.T, baseRectificada string) []byte {
	t.Helper()
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 11)
	traducir := pdf.UnicodeTranslatorFromDescriptor("")
	for _, linea := range []string{
		"Modelo 349",
		"Ejercicio 2026",
		"Período 3T",
		"NIF declarante: 00000000T",
		"Número de operadores: 0",
		"Importe total de operaciones: 0,00",
		"Nº total de operadores intracomunitarios con rectificaciones: 1",
		"Importe de las rectificaciones: " + baseRectificada,
		"Número de registro: G123456789E",
		"Fecha y hora de presentación: 20/10/2026 10:00:00",
	} {
		pdf.CellFormat(0, 8, traducir(linea), "", 1, "L", false, 0, "")
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func subirPDF349ParaContraste(t *testing.T, h http.Handler, version, clase string, data []byte) archivo.Documento {
	t.Helper()
	var cuerpo bytes.Buffer
	form := multipart.NewWriter(&cuerpo)
	for campo, valor := range map[string]string{"modelo": "349", "ejercicio": "2026", "periodo": "3T", "version_id": version, "clase": clase} {
		if err := form.WriteField(campo, valor); err != nil {
			t.Fatal(err)
		}
	}
	nombre := clase + "-349-sintetico.pdf"
	fichero, err := form.CreateFormFile("fichero", nombre)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fichero.Write(data); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/archivo/expedientes/documento", &cuerpo)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-Archivo-Panel", "1")
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, req)
	if respuesta.Code != 200 {
		t.Fatalf("subir %s: %d %s", clase, respuesta.Code, respuesta.Body)
	}
	detalle := detalleOficial349(t, h, "3T")
	for _, v := range detalle.Versiones {
		if v.Version.ID == version {
			for _, doc := range v.Documentos {
				if doc.Nombre == nombre {
					return doc
				}
			}
		}
	}
	t.Fatalf("no conservó %s: %+v", nombre, detalle)
	return archivo.Documento{}
}

func TestContrasteHTTP349LeePDFRealYCompruebaLaBaseRectificada(t *testing.T) {
	for _, caso := range []struct {
		nombre, base string
		verificado   bool
	}{{"coincide", "2.841,91", true}, {"difiere un céntimo", "2.841,92", false}} {
		t.Run(caso.nombre, func(t *testing.T) {
			h := Nuevo(Opciones{Raiz: t.TempDir(), Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
			p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "3T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
			operador := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: nifProveedor349Sintetico, Nombre: "PROVEEDOR FRANCES"}
			datos := intracomunitarias.DatosModelo{Rectificaciones: []intracomunitarias.RectificacionAdicional{{ID: "devolucion-oficial-adaptada", Periodo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T"}, Fuente: "Declaración y devolución sintéticas con importes del ejemplo publicado", PorImporte: true,
				Original: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 629716}, Rectificada: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 284191},
			}}}
			vista, _ := vistaOficial349(t, h, "3T")
			if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, nil, datos, "")); r.Code != 200 {
				t.Fatal(r.Body)
			}
			detalle := detalleOficial349(t, h, "3T")
			preparar, err := json.Marshal(map[string]any{"modelo": "349", "ejercicio": 2026, "periodo": "3T", "huella_actual": detalle.HuellaActual})
			if err != nil {
				t.Fatal(err)
			}
			if r := postPanelJSON(h, "/archivo/expedientes/preparar", string(preparar)); r.Code != 200 {
				t.Fatalf("preparar: %d %s", r.Code, r.Body)
			}
			detalle = detalleOficial349(t, h, "3T")
			if len(detalle.Versiones) != 1 {
				t.Fatalf("falta versión: %+v", detalle)
			}
			version := detalle.Versiones[0].Version.ID
			declaracion := subirPDF349ParaContraste(t, h, version, "declaracion", pdf349SinteticoParaContraste(t, caso.base))
			justificante := subirPDF349ParaContraste(t, h, version, "justificante", pdf349SinteticoParaContraste(t, caso.base))
			observado := declaracion.Documento.Observado
			esperado := "2841.91"
			if !caso.verificado {
				esperado = "2841.92"
			}
			if observado == nil || observado.Cifras["rectificaciones"] != "1" || observado.Cifras["base_rectificaciones"] != esperado || observado.Cifras["operadores"] != "0" || observado.Cifras["total"] != "0.00" || len(observado.Bloqueos) > 0 {
				t.Fatalf("lectura PDF no extrajo el resumen: %+v", observado)
			}
			peticion := fmt.Sprintf(`{"modelo":"349","ejercicio":2026,"periodo":"3T","version_id":%q,"declaracion_id":%q,"justificante_id":%q}`, version, declaracion.ID, justificante.ID)
			if r := postPanelJSON(h, "/archivo/expedientes/presentacion", peticion); r.Code != 200 {
				t.Fatalf("registrar: %d %s", r.Code, r.Body)
			}
			despues := detalleOficial349(t, h, "3T")
			estado := despues.Versiones[0].Estado
			if estado.Contraste == nil || estado.Contraste.Verificado != caso.verificado {
				t.Fatalf("contraste incorrecto: %+v", estado)
			}
			if caso.verificado && (estado.Estado != "verificado" || despues.VigenteID != version) {
				t.Fatalf("no verificó coincidencia: %+v", despues)
			}
			if !caso.verificado && (estado.Estado != "presentado_pendiente" || despues.VigenteID != "" || len(estado.Contraste.Pendientes) == 0) {
				t.Fatalf("verificó una rectificación distinta: %+v", despues)
			}
		})
	}
}
