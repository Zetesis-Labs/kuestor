package modelo390

import "testing"

func TestSalidasRechazanPorcentajesCalculadosInvalidos(t *testing.T) {
	for _, caso := range []struct {
		codigo string
		valor  Milesimas
	}{{"88", 200000}, {"92", -1}, {"999", 1000}, {"088", 1000}} {
		d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, PorcentajesCalculados: map[string]Milesimas{caso.codigo: caso.valor}}
		c := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}
		if len(Validar(d)) == 0 {
			t.Errorf("Validar aceptó porcentaje calculado %s=%d", caso.codigo, caso.valor)
		}
		if _, err := GenerarPresentacion(d, "ensayo.zip", "C", c); err == nil {
			t.Errorf("ZIP aceptó porcentaje calculado %s=%d", caso.codigo, caso.valor)
		}
		if _, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: c}); err == nil {
			t.Errorf("RIM aceptó porcentaje calculado %s=%d", caso.codigo, caso.valor)
		}
	}
}
