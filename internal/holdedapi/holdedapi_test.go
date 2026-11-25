package holdedapi

import "testing"

func TestClaveDelEntornoODelFicheroYVaciaSiNoHay(t *testing.T) {
	t.Setenv("HOLDED_API_KEY", "")
	t.Setenv("HOME", t.TempDir())
	if key, err := Clave(); key != "" || err != nil {
		t.Errorf("%q %v", key, err)
	}
	t.Setenv("HOLDED_API_KEY", " desde-entorno \n")
	if key, _ := Clave(); key != "desde-entorno" {
		t.Errorf("%q", key)
	}
}
