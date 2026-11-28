package copia

import (
	"reflect"
	"testing"
	"time"
)

func TestSeConservanLasCincoCopiasAutomaticasMasRecientes(t *testing.T) {
	nombres := []string{"kuestor-automatica-20261101-090000.age", "kuestor-automatica-20261105-090000.age", "notas.txt",
		"kuestor-20260101-000000.age", "kuestor-automatica-20261103-090000.age", "kuestor-automatica-20261102-090000.age",
		"kuestor-automatica-20261106-090000.age", "kuestor-automatica-20261104-090000.age", ".copia-kuestor-123"}
	if sobran := Sobrantes(nombres, CopiasAutomaticas); !reflect.DeepEqual(sobran, []string{"kuestor-automatica-20261101-090000.age"}) {
		t.Fatalf("sobrantes inesperados: %v", sobran)
	}
	if sobran := Sobrantes(nombres[:3], CopiasAutomaticas); sobran != nil {
		t.Fatalf("con tres copias no sobra ninguna: %v", sobran)
	}
}

func TestLaCopiaAutomaticaSeHaceComoMuchoUnaVezAlDia(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skip("sin base de zonas horarias")
	}
	ahora := time.Date(2026, 11, 28, 0, 30, 0, 0, madrid)
	casos := map[string]bool{
		"":         true,
		"ilegible": true,
		ahora.Add(-10 * time.Minute).UTC().Format(time.RFC3339): false,
		ahora.Add(-40 * time.Minute).UTC().Format(time.RFC3339): true,
		ahora.Add(-24 * time.Hour).Format(time.RFC3339):         true,
	}
	for ultima, toca := range casos {
		if Toca(ultima, ahora) != toca {
			t.Errorf("Toca(%q) = %v, se esperaba %v", ultima, !toca, toca)
		}
	}
	if NombreAutomatico(ahora) != "kuestor-automatica-20261128-003000.age" || NombreManual(ahora) != "kuestor-20261128-003000.age" {
		t.Fatalf("nombres inesperados: %s, %s", NombreAutomatico(ahora), NombreManual(ahora))
	}
}
