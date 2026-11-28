package servidor

import (
	"encoding/json"
	"net/http"
	"testing"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func preparar349ParaPresentacion(t *testing.T) (string, http.Handler, intracomunitarias.Periodo, map[string]intracomunitarias.Clasificacion, archivo.Detalle) {
	t.Helper()
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "1.000,00")
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{"compra-a": {ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico, PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos"}}
	vista, _ := vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, clasificaciones, intracomunitarias.DatosModelo{}, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	detalle := detalleOficial349(t, h, "2T")
	r := postPanelJSON(h, "/archivo/expedientes/preparar", peticionPreparar349(t, detalle, ""))
	if r.Code != 200 {
		t.Fatalf("preparar ordinaria: %d %s", r.Code, r.Body)
	}
	detalle = detalleOficial349(t, h, "2T")
	if len(detalle.Versiones) != 1 {
		t.Fatalf("no conservó preparación: %+v", detalle)
	}
	return raiz, h, p, clasificaciones, detalle
}

func peticionPreparar349(t *testing.T, d archivo.Detalle, corrige string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"modelo": "349", "ejercicio": 2026, "periodo": "2T", "huella_actual": d.HuellaActual, "corrige_version_id": corrige})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func verificar349Preparado(t *testing.T, raiz string, v expedientes.VersionPreparacion) {
	t.Helper()
	o := &expedientes.DatosDeclaracion{NIF: v.Clave.NIF, Modelo: "349", Ejercicio: 2026, Periodo: "2T", Registro: "REGISTRO349PRUEBA", FechaPresentacion: "2026-07-20", Cifras: v.Instantanea.Cifras}
	d, err := archivo.GuardarDocumento(raiz, v.Clave, v.ID, "declaracion", "declaracion.pdf", []byte("%PDF-1.4 declaración sintética para probar el estado del expediente"), o)
	if err != nil {
		t.Fatal(err)
	}
	j, err := archivo.GuardarDocumento(raiz, v.Clave, v.ID, "justificante", "justificante.pdf", []byte("%PDF-1.4 justificante sintético para probar el estado del expediente"), o)
	if err != nil {
		t.Fatal(err)
	}
	hecho, err := archivo.Registrar(raiz, v.Clave, v.ID, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-07-20T10:00:00Z", Actor: "titular", Declaracion: &d.Documento, Justificante: &j.Documento})
	if err != nil || hecho.Contraste == nil || !hecho.Contraste.Verificado {
		t.Fatalf("no verificó la evidencia sintética: %+v %v", hecho, err)
	}
}

func TestPresentar349NoAlteraElCalculoYBloqueaOtraOrdinaria(t *testing.T) {
	raiz, h, p, clasificaciones, antes := preparar349ParaPresentacion(t)
	anterior := antes.Versiones[0].Version
	verificar349Preparado(t, raiz, anterior)
	despues := detalleOficial349(t, h, "2T")
	if despues.Actual == nil || despues.Actual.Incompleta || despues.HuellaActual != antes.HuellaActual || despues.Versiones[0].Estado.ActualDifiere || despues.VigenteID != anterior.ID {
		t.Fatalf("registrar presentación alteró el cálculo o la vigencia: antes=%+v; después=%+v", antes, despues)
	}
	vista, _ := vistaOficial349(t, h, "2T")
	exportada := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, vista, clasificaciones, intracomunitarias.DatosModelo{}, "txt"))
	if exportada.Code != http.StatusConflict {
		t.Fatalf("se exportó otra ordinaria: %d %s", exportada.Code, exportada.Body)
	}
	preparada := postPanelJSON(h, "/archivo/expedientes/preparar", peticionPreparar349(t, despues, anterior.ID))
	if preparada.Code != http.StatusConflict {
		t.Fatalf("vincular versión anterior permitió ordinaria duplicada: %d %s", preparada.Code, preparada.Body)
	}
}

func TestSustitutiva349DocumentadaConservaLaPresentacionAnteriorYExigeVinculo(t *testing.T) {
	raiz, h, p, clasificaciones, detalle := preparar349ParaPresentacion(t)
	anterior := detalle.Versiones[0].Version
	verificar349Preparado(t, raiz, anterior)
	p.DeclaracionNoPresentada = false
	datos := intracomunitarias.DatosModelo{Sustitutiva: true}
	vista, _ := vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, clasificaciones, datos, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	vista, _ = vistaOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, vista, clasificaciones, datos, "txt")); r.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sustitutiva sin antecedente exportada: %d %s", r.Code, r.Body)
	}
	datos.ReferenciaAnterior = "REGISTRO349PRUEBA"
	datos.Motivo = "Sustitución revisada con documentación de las operaciones"
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, vista, clasificaciones, datos, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	vista, _ = vistaOficial349(t, h, "2T")
	exportada := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, p, vista, clasificaciones, datos, "txt"))
	if exportada.Code != 200 {
		t.Fatalf("sustitutiva documentada bloqueada: %d %s", exportada.Code, exportada.Body)
	}
	soporte, err := modelo349.LeerSoporte(exportada.Body.Bytes())
	if err != nil || !soporte.Modalidad.Sustitutiva {
		t.Fatalf("falta marca sustitutiva: %+v %v", soporte, err)
	}
	detalle = detalleOficial349(t, h, "2T")
	if r := postPanelJSON(h, "/archivo/expedientes/preparar", peticionPreparar349(t, detalle, "")); r.Code != http.StatusConflict {
		t.Fatalf("nueva versión sin vínculo aceptada: %d %s", r.Code, r.Body)
	}
	if r := postPanelJSON(h, "/archivo/expedientes/preparar", peticionPreparar349(t, detalle, anterior.ID)); r.Code != 200 {
		t.Fatalf("sustitutiva vinculada: %d %s", r.Code, r.Body)
	}
	despues := detalleOficial349(t, h, "2T")
	if len(despues.Versiones) != 2 || despues.VigenteID != anterior.ID {
		t.Fatalf("preparar sustitutiva sustituyó presentación vigente: %+v", despues)
	}
	encontrada := false
	for _, version := range despues.Versiones {
		if version.Version.ID != anterior.ID {
			encontrada = version.Version.CorrigeVersionID == anterior.ID && len(version.Documentos) >= 3
		}
	}
	if !encontrada {
		t.Fatalf("no conservó vínculo y documentos de sustitutiva: %+v", despues.Versiones)
	}
}
