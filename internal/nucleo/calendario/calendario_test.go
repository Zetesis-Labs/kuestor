package calendario

import (
	"strings"
	"testing"
)

var obligaciones = []Obligacion{
	{Modelo: "303", Nombre: "IVA trimestral", Periodicidad: "trimestral", Desde: "2023-3T"},
	{Modelo: "390", Nombre: "Resumen anual de IVA", Periodicidad: "anual", Desde: "2023"},
	{Modelo: "IRPF", Nombre: "Renta", Periodicidad: "anual", Desde: "2023"},
}

func find(items []Vencimiento, modelo string, ejercicio int, periodo string) *Vencimiento {
	for i := range items {
		if items[i].Modelo == modelo && items[i].Ejercicio == ejercicio && items[i].Periodo == periodo {
			return &items[i]
		}
	}
	return nil
}

func TestPlazosDeBizkaia(t *testing.T) {
	items, err := Vencimientos("bizkaia", obligaciones, nil, "2026-10-22")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		modelo    string
		ejercicio int
		periodo   string
		inicio    string
		fin       string
	}{
		{"303", 2023, "3T", "2023-10-01", "2023-10-25"},
		{"303", 2026, "1T", "2026-04-01", "2026-04-27"},
		{"303", 2026, "2T", "2026-07-01", "2026-07-27"},
		{"303", 2026, "3T", "2026-10-01", "2026-10-26"},
		{"390", 2025, "ANUAL", "2026-01-01", "2026-02-02"},
		{"390", 2026, "ANUAL", "2027-01-01", "2027-02-01"},
		{"IRPF", 2024, "ANUAL", "2025-04-10", "2025-06-30"},
		{"IRPF", 2025, "ANUAL", "2026-04-15", "2026-06-30"},
	}
	for _, c := range cases {
		item := find(items, c.modelo, c.ejercicio, c.periodo)
		if item == nil {
			t.Errorf("falta %s %d %s", c.modelo, c.ejercicio, c.periodo)
			continue
		}
		if item.PlazoInicio != c.inicio || item.PlazoFin != c.fin {
			t.Errorf("%s %d %s: %s a %s", c.modelo, c.ejercicio, c.periodo, item.PlazoInicio, item.PlazoFin)
		}
	}
	if find(items, "303", 2023, "2T") != nil {
		t.Error("el 2T de 2023 es anterior al alta")
	}
	if find(items, "303", 2026, "4T") != nil {
		t.Error("en Bizkaia el cuarto trimestre del IVA se liquida en el 390, no hay 303 4T")
	}
	if find(items, "303", 2027, "1T") != nil {
		t.Error("no se adelantan periodos que no han empezado")
	}
	for i := 1; i < len(items); i++ {
		if items[i-1].PlazoFin > items[i].PlazoFin {
			t.Fatalf("desordenado: %s después de %s", items[i].PlazoFin, items[i-1].PlazoFin)
		}
	}
}

func TestEstados(t *testing.T) {
	presentadas := []Presentada{
		{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Documento: "src-1t"},
		{Modelo: "303", Ejercicio: 2026, Periodo: "3T", Justificante: "src-3t-j", Registro: "G88"},
		{Modelo: "303", Ejercicio: 2026, Periodo: "3T", Documento: "src-3t"},
		{Modelo: "IRPF", Ejercicio: 2025, Periodo: "ANUAL", Documento: "src-renta"},
	}
	items, err := Vencimientos("bizkaia", obligaciones, presentadas, "2026-10-22")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"303|2026|1T":     "presentada",
		"303|2026|2T":     "vencida",
		"303|2026|3T":     "presentada",
		"390|2025|ANUAL":  "vencida",
		"390|2026|ANUAL":  "en_curso",
		"IRPF|2025|ANUAL": "presentada",
		"IRPF|2026|ANUAL": "en_curso",
	}
	for key, estado := range want {
		parts := strings.Split(key, "|")
		item := find(items, parts[0], atoi(parts[1]), parts[2])
		if item == nil || item.Estado != estado {
			t.Errorf("%s: %+v", key, item)
		}
	}
	tercero := find(items, "303", 2026, "3T")
	if tercero.Documento != "src-3t" || tercero.Justificante != "src-3t-j" || tercero.Registro != "G88" || tercero.Dias != 4 {
		t.Errorf("%+v", tercero)
	}
	if segundo := find(items, "303", 2026, "2T"); segundo.Dias != -87 {
		t.Errorf("días del 2T: %d", segundo.Dias)
	}
	enPlazo, _ := Vencimientos("bizkaia", obligaciones, nil, "2026-10-10")
	if item := find(enPlazo, "303", 2026, "3T"); item.Estado != "en_plazo" || item.Dias != 16 {
		t.Errorf("en plazo: %+v", item)
	}
	pendiente, _ := Vencimientos("bizkaia", obligaciones, nil, "2026-07-15")
	if item := find(pendiente, "390", 2025, "ANUAL"); item.Estado != "vencida" {
		t.Errorf("390 de 2025 en julio de 2026: %+v", item)
	}
	if item := find(pendiente, "303", 2026, "2T"); item.Estado != "en_plazo" {
		t.Errorf("2T en julio: %+v", item)
	}
	antes, _ := Vencimientos("bizkaia", obligaciones, nil, "2026-09-30")
	if item := find(antes, "303", 2026, "3T"); item.Estado != "en_curso" {
		t.Errorf("3T el último día: %+v", item)
	}
}

func TestHastaYErrores(t *testing.T) {
	cerrada := []Obligacion{{Modelo: "303", Periodicidad: "trimestral", Desde: "2024-1T", Hasta: "2024-2T"}}
	items, err := Vencimientos("bizkaia", cerrada, nil, "2026-10-22")
	if err != nil || len(items) != 2 {
		t.Fatalf("%v %+v", err, items)
	}
	if _, err := Vencimientos("bizkaia", []Obligacion{{Modelo: "999", Periodicidad: "anual", Desde: "2024"}}, nil, "2026-10-22"); err == nil {
		t.Error("un modelo sin plazo conocido debe fallar")
	}
	if _, err := Vencimientos("gipuzkoa", obligaciones, nil, "2026-10-22"); err == nil {
		t.Error("un territorio sin plazos debe fallar")
	}
	if _, err := Vencimientos("bizkaia", []Obligacion{{Modelo: "303", Periodicidad: "trimestral", Desde: "2024"}}, nil, "2026-10-22"); err == nil {
		t.Error("una trimestral necesita trimestre de inicio")
	}
	mensual := []Obligacion{{Modelo: "110", Nombre: "Retenciones", Periodicidad: "trimestral", Desde: "2026-1T"}}
	items, err = Vencimientos("bizkaia", mensual, nil, "2027-01-10")
	if err != nil {
		t.Fatal(err)
	}
	if item := find(items, "110", 2026, "4T"); item == nil || item.PlazoFin != "2027-02-01" || item.Estado != "en_plazo" {
		t.Errorf("110 4T: %+v", item)
	}
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

func TestElPlazoQueAcabaEnInhabilPasaAlSiguienteHabil(t *testing.T) {
	items, err := Vencimientos("bizkaia", append(obligaciones, Obligacion{Modelo: "130", Nombre: "Pago fraccionado",
		Periodicidad: "trimestral", Desde: "2026-1T"}), nil, "2026-10-23")
	if err != nil {
		t.Fatal(err)
	}
	third := find(items, "303", 2026, "3T")
	if third.PlazoFin != "2026-10-26" || third.Dias != 3 || third.Estado != "en_plazo" || third.PlazoProvisional {
		t.Errorf("el 25/10/2026 es domingo: %+v", third)
	}
	if annual := find(items, "390", 2026, "ANUAL"); annual.PlazoFin != "2027-02-01" || annual.PlazoProvisional {
		t.Errorf("los días inhábiles de 2027 están publicados: %+v", annual)
	}
	if renta := find(items, "IRPF", 2026, "ANUAL"); !renta.PlazoProvisional {
		t.Errorf("la campaña de 2027 no está publicada: %+v", renta)
	}
	if fourth := find(items, "130", 2025, "4T"); fourth != nil {
		t.Errorf("el 130 empieza en 2026: %+v", fourth)
	}
	items, _ = Vencimientos("bizkaia", []Obligacion{{Modelo: "130", Nombre: "Pago fraccionado", Periodicidad: "trimestral", Desde: "2025-4T"}},
		nil, "2026-03-01")
	if fourth := find(items, "130", 2025, "4T"); fourth == nil || fourth.PlazoFin != "2026-02-02" {
		t.Errorf("las periódicas que vencen en enero acaban el 31 (DF 112/2009, disposición adicional primera): %+v", fourth)
	}
	if !strings.Contains(strings.Join(third.Notas, " "), "LROE") {
		t.Errorf("el 303 recuerda que antes hay que tener anotado el LROE: %v", third.Notas)
	}
	if renta := find(items, "IRPF", 2025, "ANUAL"); renta != nil {
		t.Errorf("solo se desarrollan las obligaciones declaradas: %+v", renta)
	}
}

func TestLaRentaRecuerdaElCorteDelLroeParaElBorrador(t *testing.T) {
	items, _ := Vencimientos("bizkaia", obligaciones, nil, "2026-10-23")
	renta := find(items, "IRPF", 2026, "ANUAL")
	if renta == nil || !strings.Contains(strings.Join(renta.Notas, " "), "01/03/2027") {
		t.Errorf("%+v", renta)
	}
}

func TestDiceSiSePresentoFueraDePlazo(t *testing.T) {
	presentadas := []Presentada{
		{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Justificante: "j1", Registro: "G1", Presentacion: "2025-04-28 10:00:00"},
		{Modelo: "303", Ejercicio: 2025, Periodo: "2T", Justificante: "j2", Registro: "G2", Presentacion: "2025-07-11 10:00:00"},
		{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Justificante: "j3", Registro: "G3", Presentacion: "2026-04-27 10:00:00"},
	}
	items, _ := Vencimientos("bizkaia", obligaciones, presentadas, "2026-10-23")
	late, onTime, monday := find(items, "303", 2025, "1T"), find(items, "303", 2025, "2T"), find(items, "303", 2026, "1T")
	if !late.FueraDePlazo || late.FechaPresentacion != "2025-04-28 10:00:00" || onTime.FueraDePlazo || monday.FueraDePlazo {
		t.Errorf("%+v\n%+v\n%+v", late, onTime, monday)
	}
}

func Test349MensualYBimestreTruncado(t *testing.T) {
	obligaciones := []Obligacion{
		{Modelo: "349", Periodicidad: "bimestre_truncado", Desde: "2026-08", Hasta: "2026-08"},
		{Modelo: "349", Periodicidad: "mensual", Desde: "2026-09", Hasta: "2026-09"},
	}
	items, err := Vencimientos("bizkaia", obligaciones, nil, "2026-10-25")
	if err != nil {
		t.Fatal(err)
	}
	if item := find(items, "349", 2026, "08"); item == nil || item.PlazoFin != "2026-09-25" || !item.BimestreTruncado {
		t.Errorf("bimestre truncado: %+v", item)
	}
	if item := find(items, "349", 2026, "09"); item == nil || item.PlazoFin != "2026-10-26" {
		t.Errorf("septiembre: %+v", item)
	}
	if len(items) != 2 {
		t.Errorf("vencimientos: %+v", items)
	}
}

func Test349MensualJulioAgostoYDiciembre(t *testing.T) {
	items, err := Vencimientos("bizkaia", []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2026-07", Hasta: "2026-12"}}, nil, "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []struct{ period, inicio, fin string }{{"07", "2026-08-01", "2026-09-25"}, {"08", "2026-09-01", "2026-09-25"}, {"12", "2027-01-01", "2027-02-01"}} {
		item := find(items, "349", 2026, expected.period)
		if item == nil || item.PlazoInicio != expected.inicio || item.PlazoFin != expected.fin || item.PlazoProvisional {
			t.Errorf("periodo %s: %+v", expected.period, item)
		}
	}
	if fin, ok := FinDePlazo("bizkaia", "349", 2026, "12"); !ok || fin != "2027-02-01" {
		t.Errorf("fin de plazo diciembre: %q, %v", fin, ok)
	}
}

func TestElCuartoTrimestreDelIVASeLiquidaEnEl390(t *testing.T) {
	if anual, ok := LiquidadoEn("Bizkaia", "303", "4T"); !ok || anual != "390" {
		t.Fatalf("4T del 303: %q, %v", anual, ok)
	}
	if _, ok := FinDePlazo("bizkaia", "303", 2026, "4T"); ok {
		t.Fatal("el 303 del 4T no tiene plazo propio en Bizkaia")
	}
	for _, caso := range [][3]string{{"bizkaia", "303", "3T"}, {"bizkaia", "130", "4T"}, {"bizkaia", "303", "ANUAL"}, {"gipuzkoa", "303", "4T"}, {"bizkaia", "303", "4"}} {
		if anual, ok := LiquidadoEn(caso[0], caso[1], caso[2]); ok {
			t.Errorf("%v se liquida en %q", caso, anual)
		}
	}
}

func TestValidarObligacionesSolapesYLimites(t *testing.T) {
	cases := [][]Obligacion{
		{{Modelo: "349", Periodicidad: "trimestral", Desde: "2026-3T", Hasta: "2026-3T"}, {Modelo: "349", Periodicidad: "mensual", Desde: "2026-08", Hasta: "2026-08"}},
		{{Modelo: "349", Periodicidad: "mensual", Desde: "2026-08", Hasta: "2026-07"}},
		{{Modelo: "349", Periodicidad: "bimestre_truncado", Desde: "2026-07", Hasta: "2026-07"}},
		{{Modelo: "303", Periodicidad: "mensual", Desde: "2026-01"}},
	}
	for _, obligations := range cases {
		if err := ValidarObligaciones("bizkaia", obligations, "2026-10-25"); err == nil {
			t.Errorf("debe rechazar %+v", obligations)
		}
	}
	items, err := Vencimientos("bizkaia", []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2026-01", Hasta: "2027-12"}}, nil, "2026-10-25")
	if err != nil {
		t.Fatal(err)
	}
	if find(items, "349", 2026, "10") == nil || find(items, "349", 2026, "11") != nil {
		t.Errorf("hasta futuro se limita al mes actual: %+v", items)
	}
}

func TestCalendarioEjercicioPlazoEspecificoYProcedencia(t *testing.T) {
	obligations := []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2026-12", Hasta: "2026-12"}}
	calendar := CalendarioEjercicio{Territorio: "bizkaia", Ejercicio: 2027, Fuente: "calendario aportado", Confirmado: true,
		DiasInhabiles:    []string{"2027-01-01", "2027-01-06"},
		PlazosEspeciales: []PlazoEspecial{{Modelo: "349", EjercicioDeclaracion: 2026, Periodo: "12", PlazoInicio: "2027-01-02", PlazoFin: "2027-02-03", Fuente: "orden aportada", Confirmado: false}}}
	items, err := VencimientosConCalendarios("bizkaia", obligations, nil, "2027-01-10", []CalendarioEjercicio{calendar})
	if err != nil {
		t.Fatal(err)
	}
	item := find(items, "349", 2026, "12")
	if item == nil || item.PlazoInicio != "2027-01-02" || item.PlazoFin != "2027-02-03" || !item.PlazoProvisional || item.PlazoFuente != "orden aportada" || item.Estado != "en_plazo" {
		t.Errorf("plazo específico: %+v", item)
	}
}

func TestObligacionFuturaYTrimestreTruncadoUnico(t *testing.T) {
	if err := ValidarObligaciones("bizkaia", []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2027-01"}}, "2026-10-25"); err != nil {
		t.Fatal(err)
	}
	items, err := Vencimientos("bizkaia", []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2027-01"}}, nil, "2026-10-25")
	if err != nil || len(items) != 0 {
		t.Errorf("vigencia futura: %+v, %v", items, err)
	}
	for _, o := range []Obligacion{{Modelo: "349", Periodicidad: "bimestre_truncado", Desde: "2026-02"}, {Modelo: "349", Periodicidad: "bimestre_truncado", Desde: "2026-02", Hasta: "2026-05"}} {
		if err := ValidarObligaciones("bizkaia", []Obligacion{o}, "2026-10-25"); err == nil {
			t.Errorf("bimestre no singular: %+v", o)
		}
	}
	if err := ValidarObligaciones("bizkaia", []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2027-01"}, {Modelo: "349", Periodicidad: "mensual", Desde: "2027-02"}}, "2026-10-25"); err == nil {
		t.Error("obligaciones futuras abiertas solapadas")
	}
}

func TestCalendarioRechazaFuenteYTiemposIncoherentes(t *testing.T) {
	o := []Obligacion{{Modelo: "349", Periodicidad: "mensual", Desde: "2026-10", Hasta: "2026-10"}}
	base := CalendarioEjercicio{Territorio: "bizkaia", Ejercicio: 2026, Fuente: "   ", Confirmado: true}
	if _, err := VencimientosConCalendarios("bizkaia", o, nil, "2026-10-25", []CalendarioEjercicio{base}); err == nil {
		t.Error("fuente en blanco")
	}
	base.Territorio = "gipuzkoa"
	base.Fuente = "fuente"
	if _, err := VencimientosConCalendarios("bizkaia", o, nil, "2026-10-25", []CalendarioEjercicio{base}); err == nil {
		t.Error("territorio distinto")
	}
	base.Territorio = "bizkaia"
	base.PlazosEspeciales = []PlazoEspecial{{Modelo: "999", EjercicioDeclaracion: 2026, Periodo: "10", PlazoInicio: "2026-11-01", PlazoFin: "2026-11-25", Fuente: "fuente", Confirmado: true}}
	if _, err := VencimientosConCalendarios("bizkaia", o, nil, "2026-10-25", []CalendarioEjercicio{base}); err == nil {
		t.Error("modelo/periodo imposible")
	}
}
