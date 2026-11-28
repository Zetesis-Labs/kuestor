package modelo110

import (
	"strings"
	"testing"
)

func TestElIntercambioConservaElEstadoCompletoYRechazaLoAjeno(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true, GranEmpresa: true},
		Filas:          map[Concepto]Fila{Profesionales: {Contribuyentes: 2, Abonadas: 100000, Retenciones: 15000}, Trabajo: {Contribuyentes: 1, Abonadas: 200000, Retenciones: 30000}},
		Complementaria: true, CuentaIBAN: "ES9121000418450200051332", NombreEntidad: "ENTIDAD SINTETICA"}
	b, err := GenerarIntercambio(d)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(b)
	if !strings.Contains(texto, `"modelo": "110"`) || strings.Index(texto, `"trabajo"`) > strings.Index(texto, `"profesionales"`) {
		t.Fatalf("%s", texto)
	}
	leida, err := LeerIntercambio(b)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Declarante != d.Declarante || leida.Periodo != d.Periodo || len(leida.Filas) != 2 || leida.Filas[Profesionales] != d.Filas[Profesionales] || !leida.Complementaria || leida.CuentaIBAN != d.CuentaIBAN {
		t.Fatalf("%+v", leida)
	}
	preparada := Preparar(d)
	b, _ = GenerarIntercambio(preparada)
	leida, _ = LeerIntercambio(b)
	if leida.Totales != preparada.Totales {
		t.Fatalf("%+v", leida.Totales)
	}
	for _, malo := range []string{
		strings.Replace(texto, `"modelo": "110"`, `"modelo": "303"`, 1),
		strings.Replace(texto, `"concepto": "trabajo"`, `"concepto": "nominas"`, 1),
		strings.Replace(texto, `"concepto": "trabajo"`, `"concepto": "profesionales"`, 1),
		strings.Replace(texto, `"nombre_entidad"`, `"entidad"`, 1),
	} {
		if _, err := LeerIntercambio([]byte(malo)); err == nil {
			t.Fatalf("aceptado: %s", malo)
		}
	}
	if _, err := GenerarIntercambio(Declaracion{Filas: map[Concepto]Fila{"nominas": {}}}); err == nil {
		t.Fatal("concepto desconocido aceptado")
	}
}
