package servidor

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
)

func TestExportacion349ExigeGuardarLosDatosQueSeDescargan(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue", "1.000,00")
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	v := obtener349(t, h)
	p := map[string]any{"periodo": intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}, "huella_libro": v.HuellaLibro, "huella_revision": v.HuellaRevision, "declarante": contacto349{Telefono: "944123456", Contacto: "ANA PRUEBA"}, "clasificaciones": map[string]intracomunitarias.Clasificacion{"ue": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}, FuenteDevengo: "Factura y transporte"}}}
	datos, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	respuesta := postPanelJSON(h, "/archivo/modelos/349/exportar", string(datos))
	if respuesta.Code != http.StatusConflict {
		t.Fatalf("descargó decisiones sin guardar: %d %s", respuesta.Code, respuesta.Body)
	}
	respuesta = postPanelJSON(h, "/archivo/modelos/349", string(datos))
	if respuesta.Code != http.StatusOK {
		t.Fatal(respuesta.Body)
	}
	p["huella_revision"] = obtener349(t, h).HuellaRevision
	datos, err = json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	respuesta = postPanelJSON(h, "/archivo/modelos/349/exportar", string(datos))
	if respuesta.Code != http.StatusOK {
		t.Fatalf("no descargó decisiones guardadas: %d %s", respuesta.Code, respuesta.Body)
	}
}

func TestModelo349HeredadoSeDescargaSinCambiosFicticios(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue", "1.000,00")
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	v := obtener349(t, h)
	p := peticion349{Periodo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}, HuellaLibro: v.HuellaLibro, HuellaRevision: v.HuellaRevision, Declarante: contacto349{Telefono: "944123456", Contacto: "ANA PRUEBA"}, Clasificaciones: map[string]*intracomunitarias.Clasificacion{"ue": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}, FuenteDevengo: "Factura y transporte"}}}
	cuerpo, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(h, "/archivo/modelos/349", string(cuerpo)); r.Code != 200 {
		t.Fatal(r.Body)
	}
	v = obtener349(t, h)
	p.HuellaRevision = v.HuellaRevision
	p.DatosModelo = &v.DatosModelo
	cuerpo, err = json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(h, "/archivo/modelos/349/exportar", string(cuerpo)); r.Code != 200 {
		t.Fatalf("los valores por defecto exigieron cambios ficticios: %d %s", r.Code, r.Body)
	}
}

func horaEnFichero349(t *testing.T, fichero []byte) []byte {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(fichero), int64(len(fichero)))
	if err != nil || len(z.File) == 0 {
		t.Fatalf("el .349 no es un ZIP legible: %v", err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	contenido, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return contenido
}

func TestVersion349UsaUnSoloInstanteDelRelojInyectado(t *testing.T) {
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "1.000,00")
	tic := time.Date(2026, 7, 10, 9, 30, 0, 0, time.UTC)
	ahora := func() time.Time {
		tic = tic.Add(time.Second)
		return tic
	}
	h := Nuevo(Opciones{Raiz: raiz, Ahora: ahora, Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{"compra-a": {ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico, PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos"}}
	vista, _ := vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, clasificaciones, intracomunitarias.DatosModelo{}, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	detalle := detalleOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/expedientes/preparar", peticionPreparar349(t, detalle, "")); r.Code != 200 {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	detalle = detalleOficial349(t, h, "2T")
	if len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) < 3 || len(detalle.Versiones[0].Hechos) != len(detalle.Versiones[0].Documentos) {
		t.Fatalf("versión sin sus documentos y hechos: %+v", detalle)
	}
	version := detalle.Versiones[0].Version
	instante, err := time.Parse(time.RFC3339Nano, version.Momento)
	if err != nil {
		t.Fatal(err)
	}
	for _, hecho := range detalle.Versiones[0].Hechos {
		if hecho.Momento != version.Momento {
			t.Fatalf("hecho con instante distinto al de la versión: %s frente a %s", hecho.Momento, version.Momento)
		}
	}
	for _, doc := range detalle.Versiones[0].Documentos {
		if !strings.HasSuffix(doc.Nombre, ".349") {
			continue
		}
		descarga := get(h, doc.URL)
		if descarga.Code != 200 {
			t.Fatalf("descarga del .349: %d", descarga.Code)
		}
		xml := horaEnFichero349(t, descarga.Body.Bytes())
		hora := []byte("HORA='" + instante.Format("15:04:05") + "'")
		fecha := []byte("FECHA='" + instante.Format("02/01/2006") + "'")
		if !bytes.Contains(xml, hora) || !bytes.Contains(xml, fecha) {
			t.Fatalf("el .349 conservado no lleva el instante de la versión %s: %s", version.Momento, xml)
		}
		return
	}
	t.Fatal("la versión no conservó el .349")
}

func TestExportacion349UsaElRelojInyectado(t *testing.T) {
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "1.000,00")
	fijo := time.Date(2026, 7, 10, 9, 30, 15, 0, time.UTC)
	h := Nuevo(Opciones{Raiz: raiz, Ahora: func() time.Time { return fijo }, Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{"compra-a": {ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico, PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos"}}
	vista, _ := vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, clasificaciones, intracomunitarias.DatosModelo{}, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	vista, _ = vistaOficial349(t, h, "2T")
	r := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, vista, clasificaciones, intracomunitarias.DatosModelo{}, "349"))
	if r.Code != 200 {
		t.Fatalf("exportar: %d %s", r.Code, r.Body)
	}
	xml := horaEnFichero349(t, r.Body.Bytes())
	if !bytes.Contains(xml, []byte("HORA='09:30:15'")) || !bytes.Contains(xml, []byte("FECHA='10/07/2026'")) {
		t.Fatalf("la exportación no usó el reloj inyectado: %s", xml)
	}
}
