package modelo303

import "testing"

func TestCuotaManualConFuenteRecalculaDependientes(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{"07": {Centimos: 100000, Presente: true}, "08": {Centimos: 20000, Presente: true}, "05": {Centimos: 10000, Presente: true}}, Manuales: map[string]Procedencia{"08": {Referencia: "factura-ejemplo", Motivo: "Cuota acreditada en la factura"}}}
	r, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if r.Casillas["08"].Centimos != 20000 || r.Casillas["06"].Centimos != 1000 || r.Casillas["23"].Centimos != 21000 {
		t.Fatalf("cuota manual o dependientes incorrectos: %+v", r.Casillas)
	}
	if r.Manuales["08"].Referencia != "factura-ejemplo" {
		t.Fatal("procedencia perdida")
	}
}

func TestCasillaManualSinFuenteOValorSeRechaza(t *testing.T) {
	for _, d := range []Declaracion{
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{"08": {Centimos: 20000, Presente: true}}, Manuales: map[string]Procedencia{"08": {}}},
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Manuales: map[string]Procedencia{"08": {Referencia: "doc", Motivo: "cuota"}}},
	} {
		if len(Validar(d)) == 0 {
			t.Fatal("Validar acepta una casilla manual sin valor o fuente")
		}
		if _, err := Preparar(d); err == nil {
			t.Fatal("Preparar acepta una casilla manual sin valor o fuente")
		}
	}
}
