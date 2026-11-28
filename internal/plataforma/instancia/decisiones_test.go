package instancia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
)

func TestLeerDecisiones(t *testing.T) {
	root := t.TempDir()
	write := func(ruta, content string) {
		path := filepath.Join(root, filepath.FromSlash(ruta))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(content), 0o644)
	}
	write("asistencia/tratamientos.json", `{"version":1,"tratamientos":[{"objeto":"discrepancia","clave":"compra|2026-01-28|X","estado":"aceptada","nota":"n","huella":"abc","actualizado_el":"2026-10-21","historial":[{"estado":"aceptada"}]}]}`)
	write("asistencia/recurrentes.json", `{"version":1,"reglas":[{"id":"reta-2026","descripcion":"RETA","subcapitulo":"2.2","epigrafe":"276300","concepto":"64201","importe":"431.37","periodicidad":"mensual","dia":"ultimo","primer_mes":"2026-01","excepciones":{"2026-07":null},"fuentes":["a"]},{"id":"otra","subcapitulo":"2.2","importe":"-1.50","periodicidad":"mensual","dia":15,"primer_mes":"2025-01","ultimo_mes":"2025-12"}]}`)
	write("asistencia/historial/confirmaciones-2026-10-21.json", `{"version":1,"fecha":"2026-10-21","origen":"sesión","confirmaciones":[{"id":"b","hecho":"B"},{"id":"a","hecho":"A"}]}`)
	write("asistencia/historial/notas.txt", "ignorar")
	obligado := uuid.New()
	d, err := LeerDecisiones(root, obligado)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Tratamientos) != 1 || d.Tratamientos[0].Clave != "compra|2026-01-28|X" || !d.Tratamientos[0].ActualizadoEl.Valid || string(d.Tratamientos[0].Historial) != `[{"estado":"aceptada"}]` {
		t.Errorf("tratamientos: %+v", d.Tratamientos)
	}
	if len(d.Reglas) != 2 || bd.Texto(d.Reglas[0].Importe) != "431.37" || d.Reglas[0].UltimoMes.Valid || string(d.Reglas[0].Excepciones) != `{"2026-07":null}` {
		t.Errorf("reglas: %+v", d.Reglas)
	}
	if d.Reglas[1].Dia != "15" || !d.Reglas[1].UltimoMes.Valid || bd.Texto(d.Reglas[1].Importe) != "-1.50" || string(d.Reglas[1].Excepciones) != "{}" {
		t.Errorf("segunda regla: %+v", d.Reglas[1])
	}
	if len(d.Confirmaciones) != 2 || d.Confirmaciones[0].ID != "a" || d.Confirmaciones[0].Origen != "sesión" || !d.Confirmaciones[0].Fecha.Valid {
		t.Errorf("confirmaciones: %+v", d.Confirmaciones)
	}
	if d.Tratamientos[0].ObligadoID != obligado {
		t.Error("obligado")
	}
	vacias, err := LeerDecisiones(t.TempDir(), obligado)
	if err != nil || len(vacias.Tratamientos)+len(vacias.Reglas)+len(vacias.Confirmaciones) != 0 {
		t.Errorf("sin ficheros: %+v %v", vacias, err)
	}
}
