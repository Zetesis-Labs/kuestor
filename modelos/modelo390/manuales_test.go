package modelo390

import "testing"

func TestCuotaManualConFuenteRecalculaDependientes(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{"24": {Centimos: 100000, Presente: true}, "25": {Centimos: 20000, Presente: true}, "22": {Centimos: 10000, Presente: true}}, Manuales: map[string]Procedencia{"25": {Referencia: "factura-ejemplo", Motivo: "Cuota acreditada en la factura"}}}
	r, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if r.Casillas["25"].Centimos != 20000 || r.Casillas["23"].Centimos != 1000 || r.Casillas["48"].Centimos != 21000 {
		t.Fatalf("cuota manual o dependientes incorrectos: %+v", r.Casillas)
	}
	if r.Manuales["25"].Referencia != "factura-ejemplo" {
		t.Fatal("procedencia perdida")
	}
}

func TestCasillaManualSinFuenteOValorSeRechaza(t *testing.T) {
	for _, d := range []Declaracion{
		{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{"25": {Centimos: 20000, Presente: true}}, Manuales: map[string]Procedencia{"25": {}}},
		{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Manuales: map[string]Procedencia{"25": {Referencia: "doc", Motivo: "cuota"}}},
	} {
		if len(Validar(d)) == 0 {
			t.Fatal("Validar acepta una casilla manual sin valor o fuente")
		}
		if _, err := Preparar(d); err == nil {
			t.Fatal("Preparar acepta una casilla manual sin valor o fuente")
		}
	}
}
