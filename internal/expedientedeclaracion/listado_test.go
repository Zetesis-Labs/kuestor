package expedientedeclaracion

import (
	"encoding/json"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"testing"
)

func TestListadoRecuperaClaveConIdentidadDeVersion(t *testing.T) {
	raiz := t.TempDir()
	claves, err := ListarClaves(raiz)
	if err != nil || len(claves) != 0 {
		t.Fatal(claves, err)
	}
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "349", Ejercicio: 2026, Periodo: "1T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"total": "10.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := GuardarVersion(raiz, v); err != nil {
		t.Fatal(err)
	}
	claves, err = ListarClaves(raiz)
	if err != nil || len(claves) != 1 || claves[0] != clave {
		t.Fatal(claves, err)
	}
}
