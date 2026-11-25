package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
)

func TestAgenda349AbreBimestreSinCambiarRevisionGuardada(t *testing.T) {
	raiz := t.TempDir()
	actual, err := configuracionfiscal.Leer(raiz)
	if err != nil {
		t.Fatal(err)
	}
	datos := actual.Datos
	datos.Agenda = json.RawMessage(`{"territorio":"bizkaia","obligaciones":[{"modelo":"349","periodicidad":"bimestre_truncado","primer_periodo":"2026-02","ultimo_periodo":"2026-02","fuente":"Censo de prueba"}]}`)
	if _, err := configuracionfiscal.Guardar(raiz, actual.Huella, datos, "2026-10-25T10:00:00Z", "titular", "Revisar periodicidad"); err != nil {
		t.Fatal(err)
	}
	handler := Nuevo(Opciones{Raiz: raiz})
	consultar := func() vista349 {
		t.Helper()
		r := httptest.NewRecorder()
		handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/archivo/modelos/349?ejercicio=2026&periodo=02", nil))
		if r.Code != 200 {
			t.Fatalf("GET: %d %s", r.Code, r.Body)
		}
		var v vista349
		if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	vista := consultar()
	if !vista.Borrador.Periodo.BimestreTruncado {
		t.Fatal("la agenda no abre enero-febrero")
	}
	estado, err := leerArchivo349(raiz)
	if err != nil {
		t.Fatal(err)
	}
	periodo := vista.Borrador.Periodo
	periodo.BimestreTruncado = false
	estado.Periodos[clavePeriodo349(periodo)] = periodo
	if err := guardarArchivo349(raiz, estado); err != nil {
		t.Fatal(err)
	}
	if consultar().Borrador.Periodo.BimestreTruncado {
		t.Fatal("reescribió decisión anterior del borrador")
	}
}
