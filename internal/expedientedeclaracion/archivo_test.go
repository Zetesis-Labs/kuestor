package expedientedeclaracion

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

func TestVersionConservaCifrasYRechazaSustitucionOClaveAjena(t *testing.T) {
	raiz := t.TempDir()
	clave := expedientes.ClaveDeclaracion{NIF: "12345678Z", Modelo: "303", Ejercicio: 2026, Periodo: "3T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"36": "21.00"}, CalculoOriginal: json.RawMessage(`{"resultado":"21.00"}`)}, "2026-10-20T10:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := GuardarVersion(raiz, v); err != nil {
		t.Fatal(err)
	}
	if err := GuardarVersion(raiz, v); err == nil {
		t.Fatal("sobrescribe original")
	}
	v.Instantanea.Cifras["36"] = "999.00"
	detalle, err := Leer(raiz, clave, nil)
	if err != nil || len(detalle.Versiones) != 1 || detalle.Versiones[0].Version.Instantanea.Cifras["36"] != "21.00" {
		t.Fatal(detalle, err)
	}
	clave.NIF = "00000000T"
	if _, err := Leer(raiz, clave, nil); err == nil {
		t.Fatal("acepta obligado ajeno")
	}
	if err := filepath.WalkDir(raiz, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			data, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if string(data) == "" {
				t.Fatal("original vacío")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func guardarPreparacionPrueba(t *testing.T, raiz, momento, corrige string, resolucion bool) expedientes.VersionPreparacion {
	t.Helper()
	v, err := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "3T"}, expedientes.Instantanea{Cifras: map[string]string{"36": "21.00"}, CalculoOriginal: json.RawMessage(`{"resultado":"21.00"}`)}, momento, "titular", corrige, resolucion)
	if err != nil {
		t.Fatal(err)
	}
	if err := GuardarVersion(raiz, v); err != nil {
		t.Fatal(err)
	}
	return v
}

func presentacionPrueba(t *testing.T, raiz string, v expedientes.VersionPreparacion, momento string) (Documento, expedientes.HechoDeclaracion) {
	t.Helper()
	observado := &expedientes.DatosDeclaracion{NIF: v.Clave.NIF, Modelo: v.Clave.Modelo, Ejercicio: v.Clave.Ejercicio, Periodo: v.Clave.Periodo, Registro: "REGISTRO-PRUEBA", FechaPresentacion: "2026-10-21", Cifras: map[string]string{"36": "21.00"}}
	d, err := GuardarDocumento(raiz, v.Clave, v.ID, "declaracion", "presentacion.pdf", []byte("%PDF-1.4 documento de prueba"), observado)
	if err != nil {
		t.Fatal(err)
	}
	return d, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: momento, Actor: "titular", Declaracion: &d.Documento, Justificante: &d.Documento}
}

func TestCorreccionConResolucionMantieneAnteriorYAdmiteSuPagoHistorico(t *testing.T) {
	raiz := t.TempDir()
	v := guardarPreparacionPrueba(t, raiz, "2026-10-20T10:00:00Z", "", false)
	_, h := presentacionPrueba(t, raiz, v, "2026-10-21T10:00:00Z")
	if _, err := Registrar(raiz, v.Clave, v.ID, h); err != nil {
		t.Fatal(err)
	}
	c := guardarPreparacionPrueba(t, raiz, "2026-10-22T10:00:00Z", v.ID, true)
	_, h = presentacionPrueba(t, raiz, c, "2026-10-23T10:00:00Z")
	if _, err := Registrar(raiz, c.Clave, c.ID, h); err != nil {
		t.Fatal(err)
	}
	detalle, err := Leer(raiz, v.Clave, nil)
	if err != nil || detalle.VigenteID != v.ID {
		t.Fatalf("corrección sin resolución sustituyó anterior: %+v %v", detalle, err)
	}
	d, err := GuardarDocumento(raiz, c.Clave, c.ID, "resolucion", "resolucion.pdf", []byte("%PDF-1.4 resolucion de prueba"), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Registrar(raiz, c.Clave, c.ID, expedientes.HechoDeclaracion{Tipo: "resolucion", VersionID: c.ID, Momento: "2026-10-24T10:00:00Z", Actor: "titular", Resolucion: &expedientes.ResolucionDeclaracion{Resultado: "aceptada", Documento: d.Documento}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Registrar(raiz, v.Clave, v.ID, expedientes.HechoDeclaracion{Tipo: "pago", VersionID: v.ID, Momento: "2026-10-25T10:00:00Z", Actor: "titular", Pago: &expedientes.PagoDeclaracion{Estado: "pagado", Importe: "21.00", Fecha: "2026-10-25"}})
	if err != nil {
		t.Fatal(err)
	}
	detalle, err = Leer(raiz, v.Clave, nil)
	if err != nil || detalle.VigenteID != c.ID {
		t.Fatalf("pago histórico alteró efectiva: %+v %v", detalle, err)
	}
	if len(detalle.Versiones) != 2 || detalle.Versiones[0].Estado.Efectiva || !detalle.Versiones[1].Estado.Efectiva || detalle.Versiones[0].Estado.Pago.Estado != "pagado" || detalle.Versiones[0].Estado.Estado != "verificado" {
		t.Fatalf("historia de corrección o pago perdida: %+v", detalle)
	}
}

func TestSegundaPreparacionSinVinculoNoCorrompeExpedienteAlVerificar(t *testing.T) {
	raiz := t.TempDir()
	v := guardarPreparacionPrueba(t, raiz, "2026-10-20T10:00:00Z", "", false)
	otra := guardarPreparacionPrueba(t, raiz, "2026-10-20T11:00:00Z", "", false)
	_, h := presentacionPrueba(t, raiz, v, "2026-10-21T10:00:00Z")
	if _, err := Registrar(raiz, v.Clave, v.ID, h); err != nil {
		t.Fatal(err)
	}
	_, h = presentacionPrueba(t, raiz, otra, "2026-10-22T10:00:00Z")
	if _, err := Registrar(raiz, otra.Clave, otra.ID, h); err == nil {
		t.Fatal("segunda presentación efectiva sin vínculo admitida")
	}
	detalle, err := Leer(raiz, v.Clave, nil)
	if err != nil || detalle.VigenteID != v.ID || len(detalle.Versiones) != 2 || len(detalle.Versiones[1].Hechos) != 0 {
		t.Fatalf("rechazo dejó archivo corrupto o hecho inválido: %+v %v", detalle, err)
	}
}

func TestDocumentoAlteradoNoSeSirveNiVerifica(t *testing.T) {
	raiz := t.TempDir()
	v := guardarPreparacionPrueba(t, raiz, "2026-10-20T10:00:00Z", "", false)
	d, h := presentacionPrueba(t, raiz, v, "2026-10-21T10:00:00Z")
	if err := os.WriteFile(filepath.Join(raiz, filepath.FromSlash(d.Documento.Ruta)), []byte("%PDF-1.4 sustituido"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ObtenerDocumento(raiz, v.Clave, v.ID, d.ID); err == nil {
		t.Fatal("se sirvió original alterado")
	}
	if _, err := Registrar(raiz, v.Clave, v.ID, h); err == nil {
		t.Fatal("se verificó original alterado")
	}
	if _, err := Leer(raiz, v.Clave, nil); err == nil {
		t.Fatal("lectura ocultó alteración")
	}
}
