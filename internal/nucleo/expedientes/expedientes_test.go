package expedientes

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
)

func str(s string) *string { return &s }

func TestEstadosDerivados(t *testing.T) {
	vencimientos := []calendario.Vencimiento{
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2026, Periodo: "1T", PlazoInicio: "2026-04-01", PlazoFin: "2026-04-25", Estado: "presentada", Documento: "src-1t", Justificante: "src-1t-j", Registro: "G1"},
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2026, Periodo: "2T", PlazoInicio: "2026-07-01", PlazoFin: "2026-07-25", Estado: "presentada", Documento: "src-2t"},
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2026, Periodo: "3T", PlazoInicio: "2026-10-01", PlazoFin: "2026-10-25", Estado: "en_plazo"},
		{Modelo: "390", Nombre: "Resumen", Ejercicio: 2026, Periodo: "ANUAL", PlazoInicio: "2027-01-01", PlazoFin: "2027-01-31", Estado: "en_curso"},
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2025, Periodo: "3T", PlazoInicio: "2025-10-01", PlazoFin: "2025-10-25", Estado: "vencida"},
		{Modelo: "IRPF", Nombre: "Renta", Ejercicio: 2025, Periodo: "ANUAL", PlazoInicio: "2026-04-01", PlazoFin: "2026-06-30", Estado: "presentada", Documento: "src-renta"},
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2024, Periodo: "1T", PlazoInicio: "2024-04-01", PlazoFin: "2024-04-25", Estado: "en_plazo"},
		{Modelo: "303", Nombre: "IVA", Ejercicio: 2025, Periodo: "1T", PlazoInicio: "2025-04-01", PlazoFin: "2025-04-25", Estado: "presentada", Documento: "src-25", Justificante: "src-25-j", Registro: "G25"},
		{Modelo: "390", Nombre: "Resumen", Ejercicio: 2023, Periodo: "ANUAL", PlazoInicio: "2024-01-01", PlazoFin: "2024-01-31", Estado: "presentada", Documento: "src-390"},
	}
	periodos := []Periodo{
		{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Estado: "cuadra", Declaracion: "src-1t", ResultadoDeclarado: str("4318.79"), ResultadoLibro: str("4318.79")},
		{Modelo: "303", Ejercicio: 2026, Periodo: "2T", Estado: "difiere", Declaracion: "src-2t", ResultadoDeclarado: str("100.00"), ResultadoLibro: str("90.00"), Diferencias: 2, AvisosMedios: 2, AvisosPendientes: 2},
		{Modelo: "303", Ejercicio: 2026, Periodo: "3T", Estado: "sin_303", ResultadoLibro: str("-54.60")},
		{Modelo: "303", Ejercicio: 2024, Periodo: "1T", Estado: "sin_303", ResultadoLibro: str("10.00"), AvisosAltos: 1},
		{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "difiere", Declaracion: "src-25", Diferencias: 1, AvisosMedios: 1, AvisosAceptados: 1},
		{Modelo: "390", Ejercicio: 2023, Periodo: "ANUAL", Estado: "difiere", Declaracion: "src-390", Diferencias: 2},
	}
	items := Componer(vencimientos, periodos)
	if len(items) != len(vencimientos) {
		t.Fatalf("%d expedientes", len(items))
	}
	want := []struct{ estado, siguiente string }{
		{"presentado", "Falta contrastar"},
		{"presentado_difiere", "difieren en 2 casillas"},
		{"preparado", "antes del 25/10/2026"},
		{"en_curso", "del 01/01/2027 al 31/01/2027"},
		{"vencido", "vencido el 25/10/2025"},
		{"presentado", "Falta el justificante"},
		{"en_preparacion", "1 aviso alto"},
		{"presentado", "están aceptadas en la cola"},
		{"presentado", "sin aviso que tratar"},
	}
	for i, w := range want {
		if items[i].Estado != w.estado || !contains(items[i].Siguiente, w.siguiente) {
			t.Errorf("%d %s %s: %s / %q", i, items[i].Modelo, items[i].Periodo, items[i].Estado, items[i].Siguiente)
		}
	}
	if items[0].Justificante != "src-1t-j" || items[0].Registro != "G1" || *items[0].ResultadoLibro != "4318.79" {
		t.Errorf("%+v", items[0])
	}
	if items[1].Justificante != "" || items[1].Diferencias != 2 || items[1].AvisosMedios != 2 {
		t.Errorf("%+v", items[1])
	}
	if items[2].ResultadoDeclarado != nil || *items[2].ResultadoLibro != "-54.60" {
		t.Errorf("%+v", items[2])
	}
}

func TestImporteNoExtraidoNoSePresentaComoDiferenciaConfirmada(t *testing.T) {
	due := calendario.Vencimiento{Modelo: "303", Nombre: "IVA", Ejercicio: 2026, Periodo: "3T", Estado: "presentada", Documento: "src-3t", Justificante: "src-j", Registro: "G3"}
	period := Periodo{Modelo: "303", Ejercicio: 2026, Periodo: "3T", Estado: "difiere", Declaracion: "src-3t", Diferencias: 1, ComparacionesSinDato: 1, AvisosMedios: 1, AvisosPendientes: 1}
	item := Componer([]calendario.Vencimiento{due}, []Periodo{period})[0]
	if item.Estado != "presentado" || !contains(item.Siguiente, "comparación pendiente") || contains(item.Siguiente, "difieren") {
		t.Errorf("sin dato pendiente: %+v", item)
	}
	period.AvisosPendientes = 0
	period.AvisosAceptados = 1
	item = Componer([]calendario.Vencimiento{due}, []Periodo{period})[0]
	if item.Estado != "presentado" || !contains(item.Siguiente, "comparación pendiente") || contains(item.Siguiente, "diferencias con el libro") {
		t.Errorf("aviso tratado sin dato: %+v", item)
	}
}

func contains(text, part string) bool {
	return len(part) == 0 || (len(text) >= len(part) && indexOf(text, part) >= 0)
}

func indexOf(text, part string) int {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}

func TestVerificadoSoloConElLibroCuadradoYElRegistroDelJustificante(t *testing.T) {
	presentado := func(periodo string, registro string) calendario.Vencimiento {
		return calendario.Vencimiento{Modelo: "303", Nombre: "IVA", Ejercicio: 2024, Periodo: periodo, PlazoInicio: "2024-07-01",
			PlazoFin: "2024-07-25", Estado: "presentada", Documento: "src-" + periodo, Justificante: "src-j-" + periodo, Registro: registro}
	}
	vencimientos := []calendario.Vencimiento{presentado("1T", "G1"), presentado("2T", "G2"), presentado("3T", ""),
		{Modelo: "IRPF", Nombre: "Renta", Ejercicio: 2024, Periodo: "ANUAL", PlazoInicio: "2025-04-01", PlazoFin: "2025-06-30",
			Estado: "presentada", Documento: "src-renta", Justificante: "src-renta-j", Registro: "G4"}}
	periodos := []Periodo{
		{Modelo: "303", Ejercicio: 2024, Periodo: "1T", Estado: "cuadra", Declaracion: "src-1T", Diferencias: 2, AvisosMedios: 3,
			AvisosPendientes: 3, DiferenciasPendientes: 2},
		{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "cuadra", Declaracion: "src-2T", AvisosMedios: 1, AvisosPendientes: 1},
		{Modelo: "303", Ejercicio: 2024, Periodo: "3T", Estado: "cuadra", Declaracion: "src-3T"},
	}
	items := Componer(vencimientos, periodos)
	want := []struct{ estado, siguiente string }{
		{"presentado_difiere", "difieren en 2 casillas"},
		{"presentado", "1 aviso del libro por tratar en la cola"},
		{"presentado", "sin número de registro"},
		{"presentado", "la renta no se recompone desde el libro"},
	}
	for i, w := range want {
		if items[i].Estado != w.estado || !contains(items[i].Siguiente, w.siguiente) {
			t.Errorf("%d %s %s: %s / %q", i, items[i].Modelo, items[i].Periodo, items[i].Estado, items[i].Siguiente)
		}
	}
	if contains(items[3].Siguiente, "el libro cuadra") {
		t.Errorf("la renta no se compara con el libro: %q", items[3].Siguiente)
	}
}

func TestElExpedienteDiceSiSePresentoFueraDePlazo(t *testing.T) {
	items := Componer([]calendario.Vencimiento{{Modelo: "303", Nombre: "IVA", Ejercicio: 2025, Periodo: "1T", PlazoInicio: "2025-04-01",
		PlazoFin: "2025-04-25", Estado: "presentada", Documento: "d", Justificante: "j", Registro: "G1",
		FechaPresentacion: "2025-04-28 10:00:00", FueraDePlazo: true}},
		[]Periodo{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "cuadra", Declaracion: "d"}})
	if items[0].Estado != "presentado" || !contains(items[0].Siguiente, "fuera de plazo, el 28/04/2025") ||
		items[0].FechaPresentacion != "2025-04-28 10:00:00" || !items[0].FueraDePlazo {
		t.Errorf("%+v", items[0])
	}
}

func TestUnPlazoProvisionalLoDiceElExpediente(t *testing.T) {
	items := Componer([]calendario.Vencimiento{{Modelo: "390", Nombre: "Resumen", Ejercicio: 2026, Periodo: "ANUAL",
		PlazoInicio: "2027-01-01", PlazoFin: "2027-02-01", Estado: "en_curso", PlazoProvisional: true}}, nil)
	if !contains(items[0].Siguiente, "provisionales") {
		t.Errorf("%+v", items[0])
	}
}

func TestUnaDiferenciaDeDesgloseNoHaceQueElExpedienteDifiera(t *testing.T) {
	due := calendario.Vencimiento{Modelo: "303", Nombre: "IVA", Ejercicio: 2024, Periodo: "2T", Estado: "presentada", Documento: "src-2t", Justificante: "src-j", Registro: "G2"}
	period := Periodo{Modelo: "303", Ejercicio: 2024, Periodo: "2T", Estado: "difiere", Declaracion: "src-2t", ResultadoDeclarado: str("10.00"),
		ResultadoLibro: str("10.00"), Diferencias: 6, DiferenciasDesglose: 6, AvisosMedios: 1}
	item := Componer([]calendario.Vencimiento{due}, []Periodo{period})[0]
	if item.Estado != "presentado" || contains(item.Siguiente, "difieren") || !contains(item.Siguiente, "6 diferencias de desglose") {
		t.Errorf("%+v", item)
	}
}
