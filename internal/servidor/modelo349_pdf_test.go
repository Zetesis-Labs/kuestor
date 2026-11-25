package servidor

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
)

func TestModelo349PDFOficialYPlantillaNoDisponible(t *testing.T) {
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "3.455,25", "2.841,91")
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{}
	for _, id := range []string{"compra-a", "compra-b"} {
		clasificaciones[id] = intracomunitarias.Clasificacion{ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico, PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Transporte sintético"}
	}
	v, _ := vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, v, clasificaciones, intracomunitarias.DatosModelo{}, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	v, _ = vistaOficial349(t, h, "2T")
	if !v.PDFDisponible {
		t.Fatal("La suite requiere la plantilla oficial fijada en el devcontainer")
	}
	r := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, v, clasificaciones, intracomunitarias.DatosModelo{}, "pdf"))
	if r.Code != 200 || r.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(r.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("PDF: %d %s", r.Code, r.Body)
	}
	ruta := filepath.Join(t.TempDir(), "borrador.pdf")
	if err := os.WriteFile(ruta, r.Body.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	texto, err := exec.Command("pdftotext", "-layout", ruta, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(texto), "6.297,16") || !strings.Contains(strings.Join(strings.Fields(string(texto)), ""), "Ejemplarnoválidoparasupresentación") {
		t.Fatalf("PDF sin importe oficial o sin marca de borrador: %s", texto)
	}
	detalle := detalleOficial349(t, h, "2T")
	peticion, err := json.Marshal(map[string]any{"modelo": "349", "ejercicio": 2026, "periodo": "2T", "huella_actual": detalle.HuellaActual})
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(h, "/archivo/expedientes/preparar", string(peticion)); r.Code != 200 {
		t.Fatal(r.Body)
	}
	detalle = detalleOficial349(t, h, "2T")
	encontrado := false
	for _, doc := range detalle.Versiones[0].Documentos {
		if strings.HasSuffix(doc.Nombre, ".pdf") {
			encontrado = true
			descarga := get(h, doc.URL)
			if descarga.Code != 200 || descarga.Header().Get("Content-Type") != "application/pdf" {
				t.Fatal("borrador PDF no recuperable")
			}
		}
	}
	if !encontrado {
		t.Fatal("el expediente no conservó el borrador PDF")
	}
	huellaConPlantilla := detalle.HuellaActual
	t.Setenv("KUESTOR_PLANTILLA_349", filepath.Join(t.TempDir(), "ausente.pdf"))
	for _, alterada := range []bool{false, true} {
		if alterada {
			if err := os.WriteFile(os.Getenv("KUESTOR_PLANTILLA_349"), []byte("%PDF-1.4 ajeno"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if sinPlantilla := detalleOficial349(t, h, "2T"); sinPlantilla.HuellaActual != huellaConPlantilla {
			t.Fatal("La disponibilidad técnica del PDF cambió las cifras aceptadas")
		}
		v, _ = vistaOficial349(t, h, "2T")
		if v.PDFDisponible {
			t.Fatal("plantilla ausente/ajena anunciada como disponible")
		}
		r := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, v, clasificaciones, intracomunitarias.DatosModelo{}, "pdf"))
		if r.Code != http.StatusUnprocessableEntity {
			t.Fatalf("plantilla ausente/ajena no rechazada: %d", r.Code)
		}
	}
}
