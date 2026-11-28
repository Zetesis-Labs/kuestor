package expedientes_test

import (
	"encoding/json"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

func TestHechoPreparadoIVAAdmiteSoloFormatosDelModelo(t *testing.T) {
	for _, caso := range []struct {
		modelo, periodo, extension string
		admitido                   bool
	}{
		{"303", "1T", ".303", true},
		{"303", "1T", ".json", true},
		{"303", "1T", ".pdf", true},
		{"303", "1T", ".390", false},
		{"390", "ANUAL", ".390", true},
		{"390", "ANUAL", ".json", true},
		{"390", "ANUAL", ".303", false},
	} {
		clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: caso.modelo, Ejercicio: 2025, Periodo: caso.periodo}
		version, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"resultado": "0.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
		if err != nil {
			t.Fatal(err)
		}
		doc := expedientes.DocumentoDeclaracion{Ruta: "originales/preparado" + caso.extension, SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Clase: "preparado"}
		_, err = expedientes.RegistrarHecho(version, expedientes.HechoDeclaracion{Tipo: "documento_preparado", VersionID: version.ID, Momento: "2026-04-01T12:00:01Z", Actor: "titular", Documento: &doc})
		if (err == nil) != caso.admitido {
			t.Errorf("%s%s admitido=%t, error=%v", caso.modelo, caso.extension, caso.admitido, err)
		}
	}
}

func TestVersionIVADetectaCambioDocumentalSinCambioDeImporte(t *testing.T) {
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}
	instantanea := expedientes.Instantanea{Cifras: map[string]string{"36": "0.00"}, CalculoOriginal: json.RawMessage(`{}`), HuellaDocumento: "codigo-postal-1"}
	v, err := expedientes.PrepararVersion(clave, instantanea, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	actual := instantanea
	actual.HuellaDocumento = "codigo-postal-2"
	if !expedientes.EstadoVersion(v, nil, &actual).ActualDifiere {
		t.Fatal("el cambio de datos de impresión no desfasó la versión")
	}
}

func TestPagoQueNoProcedeRechazaImporteInformado(t *testing.T) {
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"36": "0.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "pago", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Pago: &expedientes.PagoDeclaracion{Estado: "no_procede", Importe: "10.00"}})
	if err == nil {
		t.Fatal("no_procede con importe fue aceptado")
	}
}
