package importaciones

import (
	"reflect"
	"slices"
	"testing"
)

func TestClasificaLasExportacionesPorNombre(t *testing.T) {
	cases := []struct {
		ruta  string
		tipo  string
		fecha string
	}{
		{"originales/lroe/2026 10 18 Bienes.csv", LroeBienes, "2026-10-18"},
		{"originales/lroe/2026 10 18 Gastos y facturas recibidas (3).csv", LroeGastos, "2026-10-18"},
		{"originales/lroe/2026 11 05 Ingresos y facturas emitidas.csv", LroeIngresos, "2026-11-05"},
	}
	for _, c := range cases {
		got, ok := Clasificar(c.ruta)
		if !ok || got.Tipo != c.tipo || got.Fecha != c.fecha || got.Ruta != c.ruta {
			t.Errorf("%s: %+v %v", c.ruta, got, ok)
		}
	}
	service := []struct {
		ruta, tipo, ejercicio string
	}{
		{"originales/lroe/servicio/2026-10-21T005231/140-2026-2.1-p1.xml", LroeGastos, "2026"},
		{"originales/lroe/servicio/2026-10-21T005231/140-2025-1.1-p3.xml", LroeIngresos, "2025"},
		{"originales/lroe/servicio/2026-10-21T005231/140-2024-3.1-p1.xml", LroeBienes, "2024"},
	}
	for _, c := range service {
		got, ok := Clasificar(c.ruta)
		if !ok || got.Tipo != c.tipo || got.Fecha != "2026-10-21" || !reflect.DeepEqual(got.Ejercicios, []string{c.ejercicio}) {
			t.Errorf("%s: %+v %v", c.ruta, got, ok)
		}
	}
	for _, ruta := range []string{"originales/holded/invoice.pdf", "originales/holded/Compras.xlsx", "originales/lroe/2026 13 40 Bienes.csv",
		"originales/holded/Titular Ejemplo - Compras 01_01_2000-18_10_2026.xlsx", "originales/holded/cuadro-cuentas-2023-07-20_2026-10-18.tsv",
		"originales/holded/api/2026-10-21/Compras.json", "originales/holded/api/2026-10-21/Diario.json",
		"originales/lroe/servicio/2026-10-21/140-2026-2.1-p1.xml", "originales/lroe/servicio/2026-10-21T005231/240-2026-2.1-p1.xml",
		"originales/lroe/servicio/2026-10-21T005231/140-2026-4.1-p1.xml"} {
		if _, ok := Clasificar(ruta); ok {
			t.Errorf("%s no es una exportación", ruta)
		}
	}
}

func lroe(ruta, tipo, fecha string, ejercicios ...string) Archivo {
	return Archivo{ruta, tipo, fecha, ejercicios}
}

func TestSeleccionaElLroeMasRecienteDeCadaEjercicio(t *testing.T) {
	candidatos := []Archivo{
		lroe("originales/lroe/2026 10 18 Gastos y facturas recibidas.csv", LroeGastos, "2026-10-18", "2026"),
		lroe("originales/lroe/2026 10 18 Gastos y facturas recibidas (1).csv", LroeGastos, "2026-10-18", "2025"),
		lroe("originales/lroe/2026 10 18 Ingresos y facturas emitidas.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("originales/lroe/2026 10 18 Bienes.csv", LroeBienes, "2026-10-18", "2023"),
		lroe("originales/lroe/2026 11 05 Gastos y facturas recibidas.csv", LroeGastos, "2026-11-05", "2026"),
		lroe("originales/lroe/2026 11 05 Bienes.csv", LroeBienes, "2026-11-05"),
	}
	lote, err := Seleccionar(candidatos)
	if err != nil {
		t.Fatal(err)
	}
	want := Lote{Fecha: "2026-11-05", Archivos: []Archivo{
		lroe("originales/lroe/2026 10 18 Gastos y facturas recibidas (1).csv", LroeGastos, "2026-10-18", "2025"),
		lroe("originales/lroe/2026 11 05 Gastos y facturas recibidas.csv", LroeGastos, "2026-11-05", "2026"),
		lroe("originales/lroe/2026 10 18 Ingresos y facturas emitidas.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("originales/lroe/2026 10 18 Bienes.csv", LroeBienes, "2026-10-18", "2023"),
		lroe("originales/lroe/2026 11 05 Bienes.csv", LroeBienes, "2026-11-05"),
	}}
	if !reflect.DeepEqual(lote, want) {
		t.Errorf("\n got %+v\nwant %+v", lote, want)
	}
}

func TestDosExportacionesLroeDelMismoDiaParaUnEjercicioEsError(t *testing.T) {
	base := []Archivo{
		lroe("n.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("b.csv", LroeBienes, "2026-10-18", "2023"),
	}
	_, err := Seleccionar(append(base, lroe("g.csv", LroeGastos, "2026-11-05", "2026"), lroe("g (1).csv", LroeGastos, "2026-11-05", "2026")))
	if err == nil {
		t.Error("dos CSV del mismo día para el mismo ejercicio y no falla")
	}
	lote, err := Seleccionar(append(base, lroe("g.csv", LroeGastos, "2026-11-05", "2026"), lroe("g-viejo.csv", LroeGastos, "2026-10-18", "2026"),
		lroe("vacio-viejo.csv", LroeGastos, "2026-10-18"), lroe("vacio.csv", LroeGastos, "2026-11-05")))
	if err != nil {
		t.Fatal(err)
	}
	var gastos []string
	for _, file := range lote.Archivos {
		if file.Tipo == LroeGastos {
			gastos = append(gastos, file.Ruta)
		}
	}
	if !reflect.DeepEqual(gastos, []string{"g.csv", "vacio.csv"}) {
		t.Errorf("gastos: %v", gastos)
	}
}

func TestUnaExportacionLroeQueCubreVariosEjerciciosSustituyeALasAnteriores(t *testing.T) {
	base := []Archivo{
		lroe("n.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("b.csv", LroeBienes, "2026-10-18", "2023"),
	}
	lote, err := Seleccionar(append(base, lroe("g24.csv", LroeGastos, "2026-10-18", "2024"), lroe("g25.csv", LroeGastos, "2026-10-18", "2025"),
		lroe("g-todo.csv", LroeGastos, "2026-12-01", "2024", "2025")))
	if err != nil {
		t.Fatal(err)
	}
	var gastos []string
	for _, file := range lote.Archivos {
		if file.Tipo == LroeGastos {
			gastos = append(gastos, file.Ruta)
		}
	}
	if !reflect.DeepEqual(gastos, []string{"g-todo.csv"}) {
		t.Errorf("gastos: %v", gastos)
	}
	_, err = Seleccionar(append(base, lroe("g24.csv", LroeGastos, "2026-10-18", "2024", "2025"), lroe("g25.csv", LroeGastos, "2026-12-01", "2025")))
	if err == nil {
		t.Error("solape parcial de ejercicios y no falla")
	}
}

func TestLoteIncompletoODuplicadoEsError(t *testing.T) {
	if _, err := Seleccionar([]Archivo{lroe("g.csv", LroeGastos, "2026-10-18", "2026")}); err == nil {
		t.Error("faltan tipos y no falla")
	}
	completo := []Archivo{
		lroe("g.csv", LroeGastos, "2026-10-18", "2026"),
		lroe("n.csv", LroeIngresos, "2026-10-18", "2026"), lroe("b.csv", LroeBienes, "2026-10-18", "2023"),
	}
	if _, err := Seleccionar(completo); err != nil {
		t.Error(err)
	}
	if _, err := Seleccionar(append(completo, lroe("g2.csv", LroeGastos, "2026-10-18", "2026"))); err == nil {
		t.Error("dos exportaciones de gastos del mismo día para el mismo ejercicio y no falla")
	}
}

func TestComparaRegistrosPorClaveDeNegocio(t *testing.T) {
	fila := func(clave string, campos ...string) Fila {
		f := Fila{Clave: clave}
		for i := 0; i+1 < len(campos); i += 2 {
			f.Campos = append(f.Campos, Campo{campos[i], campos[i+1]})
		}
		return f
	}
	anteriores := []Fila{
		fila("compra|F1|Acme|2026-01-10", "total", "100.00", "estado", "Pagado"),
		fila("compra|F2|Acme|2026-01-12", "total", "50.00"),
		fila("ingreso|A1|Beta|2026-02-01", "total", "10.00"),
		fila("ingreso|A1|Beta|2026-02-01", "total", "-10.00"),
	}
	actuales := []Fila{
		fila("compra|F1|Acme|2026-01-10", "total", "100.00", "estado", "Pendiente"),
		fila("compra|F3|Acme|2026-03-01", "total", "70.00"),
		fila("ingreso|A1|Beta|2026-02-01", "total", "10.00"),
		fila("ingreso|A1|Beta|2026-02-01", "total", "-10.00"),
	}
	got := Comparar(anteriores, actuales)
	want := Diferencias{
		Nuevos:        []string{"compra|F3|Acme|2026-03-01"},
		Desaparecidos: []string{"compra|F2|Acme|2026-01-12"},
		Modificados:   []Modificado{{"compra|F1|Acme|2026-01-10", []Cambio{{"estado", "Pagado", "Pendiente"}}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestClavesRepetidasSeNumeranYUnCampoNuevoCuentaComoCambio(t *testing.T) {
	anteriores := []Fila{{Clave: "k", Campos: []Campo{{"a", "1"}}}, {Clave: "k", Campos: []Campo{{"a", "2"}}}}
	actuales := []Fila{{Clave: "k", Campos: []Campo{{"a", "1"}, {"b", "x"}}}}
	got := Comparar(anteriores, actuales)
	want := Diferencias{Nuevos: []string{}, Desaparecidos: []string{"k#2"}, Modificados: []Modificado{{"k", []Cambio{{"b", "", "x"}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestUnaConsultaDelServicioSustituyeAlCsvDeSuEjercicioYLaMasRecienteDelDiaGana(t *testing.T) {
	base := []Archivo{
		lroe("n.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("b.csv", LroeBienes, "2026-10-18", "2023"),
		lroe("g25.csv", LroeGastos, "2026-10-18", "2025"), lroe("g26.csv", LroeGastos, "2026-10-18", "2026"),
	}
	consulta := func(momento string, paginas ...string) []Archivo {
		var files []Archivo
		for _, page := range paginas {
			file, ok := Clasificar("originales/lroe/servicio/2026-10-21T" + momento + "/140-2026-2.1-" + page + ".xml")
			if !ok {
				t.Fatalf("%s %s sin clasificar", momento, page)
			}
			files = append(files, file)
		}
		return files
	}
	gastos := func(lote Lote) []string {
		var rutas []string
		for _, file := range lote.Archivos {
			if file.Tipo == LroeGastos {
				rutas = append(rutas, file.Ruta)
			}
		}
		return rutas
	}
	candidates := append(append(slices.Clone(base), consulta("005231", "p1", "p2")...), consulta("101500", "p1")...)
	lote, err := Seleccionar(candidates)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"g25.csv", "originales/lroe/servicio/2026-10-21T101500/140-2026-2.1-p1.xml"}
	if !reflect.DeepEqual(gastos(lote), want) || lote.Fecha != "2026-10-21" {
		t.Errorf("gastos %v, fecha %s", gastos(lote), lote.Fecha)
	}
	lote, err = Seleccionar(append(slices.Clone(base), consulta("005231", "p1", "p2")...))
	if err != nil {
		t.Fatal(err)
	}
	if got := gastos(lote); len(got) != 3 || got[0] != "g25.csv" {
		t.Errorf("las dos páginas de una consulta van juntas: %v", got)
	}
	if _, err := Seleccionar(append(append(slices.Clone(base), consulta("005231", "p1")...),
		lroe("g26-hoy.csv", LroeGastos, "2026-10-21", "2026"))); err == nil {
		t.Error("una consulta y un CSV del mismo día para el mismo ejercicio y no falla")
	}
}

func TestLaConsultaDeBienesDelServicioSustituyeAlCsvDeSuEjercicio(t *testing.T) {
	base := []Archivo{
		lroe("n.csv", LroeIngresos, "2026-10-18", "2026"),
		lroe("g.csv", LroeGastos, "2026-10-18", "2026"),
		lroe("b.csv", LroeBienes, "2026-10-18", "2023"),
	}
	var servicio []Archivo
	for _, ruta := range []string{"originales/lroe/servicio/2026-10-22T090000/140-2023-3.1-p1.xml", "originales/lroe/servicio/2026-10-22T090000/140-2023-3.2-p1.xml"} {
		file, ok := Clasificar(ruta)
		if !ok || file.Tipo != LroeBienes {
			t.Fatalf("%s: %+v %v", ruta, file, ok)
		}
		servicio = append(servicio, file)
	}
	lote, err := Seleccionar(append(base, servicio...))
	if err != nil {
		t.Fatal(err)
	}
	var bienes []string
	for _, file := range lote.Archivos {
		if file.Tipo == LroeBienes {
			bienes = append(bienes, file.Ruta)
		}
	}
	if len(bienes) != 2 || bienes[0] == "b.csv" || bienes[1] == "b.csv" {
		t.Errorf("bienes: %v", bienes)
	}
}
