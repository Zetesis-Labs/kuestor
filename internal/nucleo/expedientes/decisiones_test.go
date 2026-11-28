package expedientes

import (
	"strings"
	"testing"
)

func TestRegistrarYAplicar(t *testing.T) {
	var decisiones []Decision
	if _, err := Registrar(decisiones, Peticion{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "cerrado"}, "2026-10-22"); err == nil {
		t.Fatal("cerrar sin nota debe fallar")
	}
	if _, err := Registrar(decisiones, Peticion{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "listo", Nota: "x"}, "2026-10-22"); err == nil {
		t.Fatal("estado desconocido debe fallar")
	}
	decisiones, err := Registrar(decisiones, Peticion{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "cerrado", Nota: "diferencias asumidas"}, "2026-10-22")
	if err != nil || len(decisiones) != 1 || len(decisiones[0].Historial) != 1 {
		t.Fatalf("%v %+v", err, decisiones)
	}
	decisiones, err = Registrar(decisiones, Peticion{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "abierto", Nota: "revisar"}, "2026-10-23")
	if err != nil || len(decisiones) != 1 || decisiones[0].Estado != "abierto" || len(decisiones[0].Historial) != 2 || decisiones[0].Historial[0].Nota != "diferencias asumidas" {
		t.Fatalf("%v %+v", err, decisiones)
	}
	decisiones, _ = Registrar(decisiones, Peticion{Modelo: "390", Ejercicio: 2024, Periodo: "ANUAL", Estado: "cerrado", Nota: "asumido"}, "2026-10-23")
	expedientes := []Expediente{
		{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "presentado_difiere", Siguiente: "difieren"},
		{Modelo: "390", Ejercicio: 2024, Periodo: "ANUAL", Estado: "presentado_difiere", Siguiente: "difieren"},
		{Modelo: "303", Ejercicio: 2026, Periodo: "3T", Estado: "verificado", Siguiente: "cerrado"},
	}
	applied := Aplicar(expedientes, decisiones)
	if applied[0].Estado != "presentado_difiere" || applied[0].Decision != "abierto" || applied[0].NotaDecision != "revisar" || applied[0].EstadoDerivado != "presentado_difiere" {
		t.Errorf("abierto: %+v", applied[0])
	}
	if applied[1].Estado != "cerrado" || applied[1].EstadoDerivado != "presentado_difiere" || applied[1].Siguiente != "Cerrado por el titular el 23/10/2026: asumido" {
		t.Errorf("cerrado: %+v", applied[1])
	}
	if !applied[1].Presentado || !applied[2].Presentado {
		t.Errorf("el servidor dice qué expedientes están presentados: %+v", applied)
	}
	if applied[2].Estado != "verificado" || applied[2].Decision != "" || applied[2].EstadoDerivado != "verificado" {
		t.Errorf("sin decisión: %+v", applied[2])
	}
	if expedientes[1].Estado != "presentado_difiere" {
		t.Error("Aplicar no debe modificar la lista recibida")
	}
}

func TestUnCierreGuardaElResultadoDelLibroYQuedaDesfasadoSiCambia(t *testing.T) {
	libro := "-41.17"
	decisiones, err := Registrar(nil, Peticion{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "cerrado", Nota: "se asume lo presentado",
		ResultadoLibro: &libro}, "2026-10-25")
	if err != nil || decisiones[0].ResultadoLibro == nil || *decisiones[0].ResultadoLibro != "-41.17" {
		t.Fatalf("%v %+v", err, decisiones)
	}
	expediente := Expediente{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "presentado_difiere", ResultadoLibro: &libro}
	if got := Aplicar([]Expediente{expediente}, decisiones)[0]; got.Estado != "cerrado" || got.CierreDesfasado {
		t.Errorf("mismo resultado: el cierre vale: %+v", got)
	}
	cambiado := "-30.00"
	expediente.ResultadoLibro = &cambiado
	got := Aplicar([]Expediente{expediente}, decisiones)[0]
	if got.Estado != "presentado_difiere" || !got.CierreDesfasado || got.Decision != "cerrado" ||
		!strings.Contains(got.Siguiente, "-41,17 €") || !strings.Contains(got.Siguiente, "-30,00 €") {
		t.Errorf("resultado distinto: el cierre queda desfasado y vuelve el estado deducido: %+v", got)
	}
	reabierto, _ := Registrar(decisiones, Peticion{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "abierto", Nota: "revisar"}, "2026-10-26")
	if reabierto[0].ResultadoLibro != nil {
		t.Errorf("reabrir olvida el resultado del cierre: %+v", reabierto[0])
	}
}

func TestCierreVigente(t *testing.T) {
	cifra := func(v string) *string { return &v }
	cerrado := func(guardado *string) Decision { return Decision{Estado: "cerrado", ResultadoLibro: guardado} }
	for _, c := range []struct {
		nombre   string
		decision Decision
		actual   *string
		vigente  bool
	}{
		{"abierto no vale como cierre", Decision{Estado: "abierto", ResultadoLibro: cifra("10.00")}, cifra("10.00"), false},
		{"sin cifra ni antes ni ahora", cerrado(nil), nil, true},
		{"misma cifra", cerrado(cifra("-41.17")), cifra("-41.17"), true},
		{"misma cifra con otra escritura", cerrado(cifra("1234.5")), cifra("1234.50"), true},
		{"cero y cero negativo", cerrado(cifra("0.00")), cifra("-0.00"), true},
		{"un céntimo de diferencia", cerrado(cifra("10.00")), cifra("10.01"), false},
		{"se cerró sin cifra y ahora la hay", cerrado(nil), cifra("500.00"), false},
		{"se cerró con cifra y ya no la hay", cerrado(cifra("100.00")), nil, false},
		{"cifra guardada ilegible", cerrado(cifra("abc")), cifra("10.00"), false},
		{"cifra guardada vacía", cerrado(cifra("")), cifra("10.00"), false},
		{"cifra actual ilegible", cerrado(cifra("10.00")), cifra("1,5"), false},
	} {
		if got := CierreVigente(c.decision, c.actual); got != c.vigente {
			t.Errorf("%s: %v", c.nombre, got)
		}
	}
}

func TestUnCierreDesfasadoSinCifraNoRompeElTexto(t *testing.T) {
	decisiones, _ := Registrar(nil, Peticion{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "cerrado", Nota: "antiguo"}, "2026-10-20")
	libro := "500.00"
	got := Aplicar([]Expediente{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "presentado", ResultadoLibro: &libro}}, decisiones)[0]
	if !got.CierreDesfasado || got.Estado != "presentado" || !strings.Contains(got.Siguiente, "sin cifra") || !strings.Contains(got.Siguiente, "500,00 €") {
		t.Errorf("%+v", got)
	}
	decisiones[0].ResultadoLibro = &libro
	got = Aplicar([]Expediente{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "presentado"}}, decisiones)[0]
	if !got.CierreDesfasado || !strings.Contains(got.Siguiente, "500,00 €") || !strings.Contains(got.Siguiente, "sin cifra") {
		t.Errorf("%+v", got)
	}
}

func TestValidarPeticion(t *testing.T) {
	for _, p := range []Peticion{
		{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "listo", Nota: "x"},
		{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "cerrado"},
		{Modelo: "", Ejercicio: 2025, Periodo: "1T", Estado: "abierto"},
	} {
		if p.Validar() == nil {
			t.Errorf("%+v debería fallar", p)
		}
	}
	if err := (Peticion{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "abierto"}).Validar(); err != nil {
		t.Error(err)
	}
}

func TestPresentado(t *testing.T) {
	for estado, want := range map[string]bool{"presentado": true, "presentado_difiere": true, "presentado_pendiente": true, "verificado": true,
		"preparado": false, "en_preparacion": false, "en_curso": false, "vencido": false, "cerrado": false, "solo_borrador": false, "": false} {
		if Presentado(estado) != want {
			t.Errorf("%s: %v", estado, !want)
		}
	}
}
