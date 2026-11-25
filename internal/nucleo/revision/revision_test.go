package revision

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

func s(value string) *string { return &value }

func warning(code, severity, box string) modelos.Aviso {
	aviso := modelos.Aviso{Codigo: code, Gravedad: severity, Texto: "texto " + code}
	if box != "" {
		aviso.Casilla = &box
	}
	return aviso
}

func TestLaColaConservaElImpactoSinCambiarLaIdentidadDelAviso(t *testing.T) {
	box := "24"
	aviso := modelos.Aviso{Codigo: "casilla_difiere", Gravedad: "alta", Impacto: "liquidacion", Casilla: &box,
		Texto: "Casilla 24: declarado 16,07 €, según el libro 7,81 €", Fondo: []string{"16.07", "7.81"}}
	item := AvisoPeriodo{Ejercicio: 2024, Periodo: "3T", Modelo: "303", Aviso: aviso}
	queue := Revisar(Entradas{Avisos: []AvisoPeriodo{item}})
	if len(queue.Elementos) != 1 || queue.Elementos[0].Impacto != "liquidacion" || queue.Elementos[0].Clave != ClaveAviso(item) || queue.Elementos[0].Huella != tratamientos.HuellaAviso(aviso) {
		t.Errorf("%+v", queue.Elementos)
	}
	aviso.Impacto = "sin_determinar"
	if tratamientos.HuellaAviso(aviso) != queue.Elementos[0].Huella {
		t.Error("el impacto es metadato y no cambia la huella de un aviso ya tratado")
	}
}

func TestUnaComparacionPendienteNoEntraEnLaCola(t *testing.T) {
	aviso := modelos.Aviso{Codigo: "comparacion_pendiente", Gravedad: "baja", Impacto: "sin_determinar", Fondo: []string{"56", "57"},
		Texto: "Comparación pendiente en las casillas 56 y 57"}
	queue := Revisar(Entradas{Avisos: []AvisoPeriodo{{Ejercicio: 2025, Periodo: "1T", Modelo: "303", Aviso: aviso}}})
	if len(queue.Elementos) != 0 || queue.Resumen.SinTratar != 0 {
		t.Errorf("no saber lo declarado no es una diferencia: %+v", queue.Elementos)
	}
}

func TestActualizarHuellasConservaLasAceptacionesVigentesDeLaVersionAnterior(t *testing.T) {
	vigente := warning("casilla_difiere", "alta", "24")
	vigente.Fondo = []string{"16.07", "7.81"}
	cambiado := warning("casilla_difiere", "media", "98")
	cambiado.Fondo = []string{"590.35", "819.65"}
	warnings := []AvisoPeriodo{{Ejercicio: 2024, Periodo: "3T", Modelo: "303", Aviso: vigente},
		{Ejercicio: 2024, Periodo: "2T", Modelo: "303", Aviso: cambiado}}
	ram := annotation("2026100001", "118,42 €")
	cambiadoAntes := cambiado
	cambiadoAntes.Texto = "texto de cuando se aceptó"
	treatments := []tratamientos.Tratamiento{
		{Objeto: "aviso", Clave: "2024|3T|303|casilla_difiere|24", Estado: "aceptada", Huella: tratamientos.HuellaAvisoV1(vigente)},
		{Objeto: "aviso", Clave: "2024|2T|303|casilla_difiere|98", Estado: "aceptada", Huella: tratamientos.HuellaAvisoV1(cambiadoAntes)},
		{Objeto: "anotacion", Clave: tratamientos.ClaveAnotacion(ram), Estado: "aceptada", Huella: tratamientos.HuellaAnotacionV1(ram)},
		{Objeto: "discrepancia", Clave: "compra|2025-05-05|F1|Proveedor", Estado: "aceptada", Huella: "x"},
	}
	before := Revisar(Entradas{Avisos: warnings, Anotaciones: []*registros.Lroe{ram}, Tratamientos: treatments})
	if before.Resumen.Desfasadas != 3 {
		t.Fatalf("con la huella antigua todo sale desfasado: %+v", before.Resumen)
	}
	updated, changed := ActualizarHuellas(treatments, before)
	if changed != 2 || len(updated) != len(treatments) {
		t.Fatalf("%d %+v", changed, updated)
	}
	if updated[1].Huella != treatments[1].Huella || updated[3].Huella != treatments[3].Huella {
		t.Errorf("lo que no coincide con la huella antigua se queda como estaba: %+v", updated)
	}
	if len(updated[0].Historial) != len(treatments[0].Historial) {
		t.Error("actualizar la huella no es una decisión del titular: no va al historial")
	}
	after := Revisar(Entradas{Avisos: warnings, Anotaciones: []*registros.Lroe{ram}, Tratamientos: updated})
	if after.Resumen.Desfasadas != 1 || after.Elementos[0].Desfasado || !after.Elementos[1].Desfasado || after.Elementos[2].Desfasado {
		t.Errorf("%+v", after.Elementos)
	}
	if _, again := ActualizarHuellas(updated, after); again != 0 {
		t.Error("una segunda pasada no cambia nada")
	}
}

func TestLaColaSoloLlevaRaicesYMarcaLoTratadoYLoDesfasado(t *testing.T) {
	warnings := []AvisoPeriodo{
		{Ejercicio: 2025, Periodo: "2T", Modelo: "303", Aviso: warning("casilla_difiere", "alta", "24")},
		{Ejercicio: 2025, Periodo: "2T", Modelo: "303", Aviso: warning("casilla_arrastre", "media", "36")},
		{Ejercicio: 2025, Periodo: "2T", Modelo: "303", Aviso: warning("rectificativas", "baja", "21")},
		{Ejercicio: 2025, Periodo: "390", Modelo: "390", Aviso: warning("redondeo", "baja", "25")},
		{Ejercicio: 2025, Periodo: "3T", Modelo: "303", Aviso: warning("bien_sin_factura", "media", "24")},
		{Ejercicio: 2025, Periodo: "4T", Modelo: "303", Aviso: warning("sin_declaracion", "alta", "")},
	}
	treatments := []tratamientos.Tratamiento{
		{Objeto: "aviso", Clave: "2025|2T|303|casilla_difiere|24", Estado: "corregir", Huella: tratamientos.HuellaAviso(warnings[0].Aviso), ActualizadoEl: "2026-10-19"},
		{Objeto: "aviso", Clave: "2025|3T|303|bien_sin_factura|24", Estado: "pendiente", Huella: "vieja", ActualizadoEl: "2026-10-19"},
		{Objeto: "discrepancia", Clave: "compra|2025-05-05|F1|Proveedor", Estado: "aceptada", Huella: "x", ActualizadoEl: "2026-10-19"},
	}
	queue := Revisar(Entradas{Avisos: warnings, Tratamientos: treatments})
	var keys []string
	for _, item := range queue.Elementos {
		keys = append(keys, item.Objeto+":"+item.Clave)
	}
	want := []string{"aviso:2025|2T|303|casilla_difiere|24", "aviso:2025|3T|303|bien_sin_factura|24", "aviso:2025|4T|303|sin_declaracion|"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("%v", keys)
	}
	first, second := queue.Elementos[0], queue.Elementos[1]
	if first.Tratamiento == nil || first.Tratamiento.Estado != "corregir" || first.Desfasado || first.Ejercicio != 2025 || first.Periodo != "2T" ||
		first.Casilla == nil || *first.Casilla != "24" {
		t.Errorf("%+v", first)
	}
	if second.Tratamiento == nil || !second.Desfasado {
		t.Errorf("%+v", second)
	}
	if len(queue.Resueltas) != 1 || queue.Resueltas[0].Objeto != "discrepancia" {
		t.Errorf("una discrepancia con Holded tratada antes pasa a resueltas: %+v", queue.Resueltas)
	}
	if !reflect.DeepEqual(queue.Resumen, Resumen{SinTratar: 1, Corregir: 1, Pendiente: 1, Desfasadas: 1}) {
		t.Errorf("%+v", queue.Resumen)
	}
}

func TestClaveDeAviso(t *testing.T) {
	if got := ClaveAviso(AvisoPeriodo{Ejercicio: 2026, Periodo: "1T", Modelo: "303", Aviso: warning("casilla_difiere", "media", "98")}); got != "2026|1T|303|casilla_difiere|98" {
		t.Error(got)
	}
	if got := ClaveAviso(AvisoPeriodo{Ejercicio: 2026, Periodo: "2T", Modelo: "303", Aviso: warning("sin_declaracion", "alta", "")}); got != "2026|2T|303|sin_declaracion|" {
		t.Error(got)
	}
}

func annotation(numero, deducible string) *registros.Lroe {
	fields := &jsonorden.Object{}
	fields.Set("ID Emisor", "DE111222333")
	fields.Set("Apellidos y Nombre o Razón Social Emisor", "TIENDA EXTRANJERA GMBH")
	fields.Set("Serie factura", "2026")
	fields.Set("Número factura", numero)
	fields.Set("Cuota IVA deducible 1", deducible)
	return &registros.Lroe{ID: "src-1", Tipo: "gasto", EjercicioDerivadoFecha: 2026, Fecha: "2026-03-14", Serie: s("2026"),
		Numero: s(numero), EstadoLroe: s("Correcto"), CamposOrigen: fields, DocumentosOriginales: []registros.Link{{Fuente: "src-pdf"}}}
}

func TestUnaAnotacionSinPDFOConElNumeroRepetidoEntraEnLaCola(t *testing.T) {
	sinPDF := annotation("A1", "1,00 €")
	sinPDF.DocumentosOriginales = nil
	repetida, otraVez := annotation("B2", "1,00 €"), annotation("B2", "1,00 €")
	otraVez.Fecha = "2026-03-20"
	otroProveedor := annotation("B2", "1,00 €")
	otroProveedor.CamposOrigen.Set("ID Emisor", "B00000001")
	anulada := annotation("C3", "0,00 €")
	anulada.DocumentosOriginales, anulada.EstadoLroe = nil, s("Anulado")
	reanotada := annotation("C3", "0,00 €")
	sinFactura := &registros.Lroe{Tipo: "gasto", Fecha: "2026-03-31", EstadoLroe: s("Correcto")}
	bien := &registros.Lroe{Tipo: "bien", Fecha: "2026-03-31", Numero: s("REF"), EstadoLroe: s("Correcto")}
	queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{sinPDF, repetida, otraVez, otroProveedor, anulada, reanotada, sinFactura, bien}})
	var got []string
	for _, item := range queue.Elementos {
		got = append(got, item.Objeto+":"+item.Estado+":"+item.Fecha+":"+item.Gravedad)
	}
	want := []string{"justificante:sin_pdf:2026-03-14:media", "numero:numero_repetido:2026-03-14:media", "numero:numero_repetido:2026-03-20:media"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if !strings.Contains(queue.Elementos[1].Detalle, "2 anotaciones") || !strings.Contains(queue.Elementos[1].Detalle, "20/03/2026") ||
		queue.Elementos[0].Titulo != "Gasto 2026 A1 · TIENDA EXTRANJERA GMBH" {
		t.Errorf("%+v", queue.Elementos)
	}
	treatments, _ := tratamientos.Registrar(nil, tratamientos.Peticion{Objeto: "justificante", Clave: tratamientos.ClaveAnotacion(sinPDF), Estado: "aceptada", Nota: "se perdió"},
		queue.Elementos[0].Huella, "2026-10-23")
	if queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{sinPDF}, Tratamientos: treatments}); queue.Elementos[0].Desfasado || queue.Resumen.Aceptada != 1 {
		t.Errorf("aceptar una anotación sin PDF la deja tratada: %+v", queue)
	}
	sinPDF.DocumentosOriginales = []registros.Link{{Fuente: "src-pdf"}}
	if queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{sinPDF}, Tratamientos: treatments}); len(queue.Elementos) != 0 || len(queue.Resueltas) != 1 {
		t.Errorf("con el PDF enlazado deja de estar en la cola: %+v", queue)
	}
}

func TestUnaFacturaDelArchivoSinAnotacionEntraEnLaCola(t *testing.T) {
	queue := Revisar(Entradas{FacturasSinAnotacion: []FacturaSinAnotacion{{Ruta: "facturas-compra/X-9 Proveedor SL.pdf", SHA256: "abc"}}})
	if len(queue.Elementos) != 1 {
		t.Fatalf("%+v", queue)
	}
	item := queue.Elementos[0]
	if item.Objeto != "factura" || item.Clave != "facturas-compra/X-9 Proveedor SL.pdf" || item.Estado != "sin_anotacion" || item.Gravedad != "alta" ||
		item.Titulo != "Factura X-9 Proveedor SL" || !strings.Contains(item.Detalle, "no consta en el LROE") {
		t.Errorf("%+v", item)
	}
}

func TestUnaAnotacionDelLroeMarcadaEntraEnLaColaYSeDesfasaSiCambia(t *testing.T) {
	ram, other := annotation("2026100001", "118,42 €"), annotation("2026-100001", "118,42 €")
	key := tratamientos.ClaveAnotacion(ram)
	if key != "gasto|DE111222333||2026|2026100001||2026-03-14" {
		t.Fatalf("clave %q", key)
	}
	if found := tratamientos.Anotacion([]*registros.Lroe{other, ram}, key); found != ram {
		t.Errorf("Anotacion no encuentra la marcada: %+v", found)
	}
	treatments, err := tratamientos.Registrar(nil, tratamientos.Peticion{Objeto: "anotacion", Clave: key, Estado: "aceptada", Nota: "IVA asumido"},
		tratamientos.HuellaAnotacion(ram), "2026-10-21")
	if err != nil {
		t.Fatal(err)
	}
	queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{ram, other}, Tratamientos: treatments})
	if len(queue.Elementos) != 1 || queue.Elementos[0].Objeto != "anotacion" || queue.Elementos[0].Tratamiento == nil ||
		queue.Elementos[0].Desfasado || queue.Resumen.Aceptada != 1 || queue.Resumen.SinTratar != 0 {
		t.Fatalf("cola %+v", queue)
	}
	if got := queue.Elementos[0].Titulo; got != "Gasto 2026 2026100001 · TIENDA EXTRANJERA GMBH" {
		t.Errorf("título %q", got)
	}
	changed := annotation("2026100001", "0,00 €")
	if queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{changed}, Tratamientos: treatments}); !queue.Elementos[0].Desfasado {
		t.Error("si la anotación cambia, la marca queda desfasada")
	}
	if queue := Revisar(Entradas{Tratamientos: treatments}); len(queue.Resueltas) != 1 {
		t.Error("si la anotación desaparece, la marca pasa a resueltas")
	}
}

func TestLasAnotacionesEsperadasQueNoCuadranEntranEnLaCola(t *testing.T) {
	gasto := func(date, importe string) lroe.GastoSinFactura {
		return lroe.GastoSinFactura{FechaOperacion: date, Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: importe}
	}
	existing := gasto("2026-02-28", "400.00")
	missing := []recurrentes.Comparada{
		{Esperada: recurrentes.Esperada{Regla: "reta", Descripcion: "Cuota de autónomos", Mes: "2026-01", Gasto: gasto("2026-01-31", "431.37")}, Estado: recurrentes.Cuadra},
		{Esperada: recurrentes.Esperada{Regla: "reta", Descripcion: "Cuota de autónomos", Mes: "2026-02", Gasto: gasto("2026-02-28", "431.37")},
			Estado: recurrentes.Difiere, Existente: &existing, EstadoLroe: "Correcto"},
		{Esperada: recurrentes.Esperada{Regla: "reta", Descripcion: "Cuota de autónomos", Mes: "2026-03", Gasto: gasto("2026-03-31", "431.37")}, Estado: recurrentes.Falta},
	}
	accepted := []tratamientos.Tratamiento{{Objeto: "falta", Clave: "2.2|2026-03-31|276300|64201|1", Estado: "aceptada", Huella: tratamientos.HuellaFalta(missing[2])}}
	queue := Revisar(Entradas{Faltas: missing, Tratamientos: accepted})
	if len(queue.Elementos) != 2 || queue.Elementos[0].Objeto != "falta" || queue.Elementos[0].Clave != "2.2|2026-02-28|276300|64201|1" ||
		queue.Elementos[0].Estado != "difiere" || queue.Elementos[0].Ejercicio != 2026 || queue.Elementos[0].Periodo != "2026-02" ||
		!strings.Contains(queue.Elementos[0].Detalle, "400.00 €") || queue.Elementos[0].Titulo != "Cuota de autónomos · 2026-02" {
		t.Errorf("%+v", queue.Elementos)
	}
	if queue.Resumen.SinTratar != 1 || queue.Resumen.Aceptada != 1 || queue.Elementos[1].Desfasado {
		t.Errorf("%+v", queue.Resumen)
	}
	if skip := tratamientos.FaltasAceptadas(accepted, missing); len(skip) != 1 || !skip["2.2|2026-03-31|276300|64201|1"] {
		t.Errorf("aceptadas %v", skip)
	}
	missing[2].Gasto.Importe = "430.00"
	if queue := Revisar(Entradas{Faltas: missing, Tratamientos: accepted}); !queue.Elementos[1].Desfasado {
		t.Error("cambiar el importe esperado no desfasó la aceptación")
	}
	if skip := tratamientos.FaltasAceptadas(accepted, missing); len(skip) != 0 {
		t.Errorf("una aceptación desfasada sigue valiendo: %v", skip)
	}
}

func TestUnAvisoAceptadoSoloCuentaMientrasSuHuellaSigueVigente(t *testing.T) {
	aviso := warning("casilla_difiere", "media", "98")
	aviso.Fondo = []string{"590.35", "819.65"}
	item := AvisoPeriodo{Ejercicio: 2024, Periodo: "2T", Modelo: "303", Aviso: aviso}
	accepted := AvisosAceptados([]tratamientos.Tratamiento{{Objeto: "aviso", Clave: ClaveAviso(item), Estado: "aceptada", Huella: tratamientos.HuellaAviso(aviso)}})
	if !accepted(item) {
		t.Error("con la huella al día cuenta como aceptado")
	}
	changed := item
	changed.Aviso.Fondo = []string{"590.35", "700.00"}
	if accepted(changed) {
		t.Error("una aceptación desfasada no cuenta")
	}
	pending := AvisosAceptados([]tratamientos.Tratamiento{{Objeto: "aviso", Clave: ClaveAviso(item), Estado: "pendiente", Huella: tratamientos.HuellaAviso(aviso)}})
	if pending(item) {
		t.Error("pendiente no es aceptado")
	}
}

func TestUnaPresentacionSinJustificanteOFueraDePlazoEntraEnLaCola(t *testing.T) {
	due := []calendario.Vencimiento{
		{Modelo: "303", Nombre: "IVA trimestral", Ejercicio: 2025, Periodo: "3T", PlazoFin: "2025-10-27", Estado: "presentada", Documento: "d"},
		{Modelo: "303", Nombre: "IVA trimestral", Ejercicio: 2025, Periodo: "1T", PlazoFin: "2025-04-25", Estado: "presentada", Documento: "d",
			Justificante: "j", Registro: "G1", FechaPresentacion: "2025-04-28 10:00:00", FueraDePlazo: true},
		{Modelo: "IRPF", Nombre: "Renta", Ejercicio: 2025, Periodo: "ANUAL", PlazoFin: "2026-06-30", Estado: "presentada", Documento: "d"},
		{Modelo: "303", Nombre: "IVA trimestral", Ejercicio: 2026, Periodo: "3T", PlazoFin: "2026-10-26", Estado: "en_plazo"},
	}
	queue := Revisar(Entradas{Presentaciones: due})
	var got []string
	for _, item := range queue.Elementos {
		got = append(got, item.Objeto+":"+item.Clave+":"+item.Gravedad)
	}
	want := []string{"presentacion:303|2025|3T|sin_justificante:media", "presentacion:303|2025|1T|fuera_de_plazo:media",
		"presentacion:IRPF|2025|ANUAL|sin_justificante:media"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if late := queue.Elementos[1]; !strings.Contains(late.Detalle, "28/04/2025 a las 10:00") || !strings.Contains(late.Detalle, "25/04/2025") ||
		late.Periodo != "1T" || late.Modelo != "303" || late.Ejercicio != 2025 {
		t.Errorf("%+v", late)
	}
	if renta := queue.Elementos[2]; renta.Titulo != "Renta 2025" || renta.Periodo != "ANUAL" {
		t.Errorf("%+v", renta)
	}
}

func TestLaColaDescribeUnaPresentacionTardiaConSoloFecha(t *testing.T) {
	obligaciones := []calendario.Obligacion{{Modelo: "303", Nombre: "IVA trimestral", Periodicidad: "trimestral", Desde: "2025-1T"}}
	presentadas := []calendario.Presentada{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Documento: "d",
		Justificante: "j", Registro: "G1", Presentacion: "2025-04-28"}}
	vencimientos, err := calendario.Vencimientos("bizkaia", obligaciones, presentadas, "2025-04-29")
	if err != nil {
		t.Fatal(err)
	}
	cola := Revisar(Entradas{Presentaciones: vencimientos})
	for _, item := range cola.Elementos {
		if item.Clave == "303|2025|1T|fuera_de_plazo" {
			if item.Fecha != "2025-04-28" || item.Detalle != "Presentada el 28/04/2025, después del fin de plazo (25/04/2025): comprobar en la sede si hay recargo o sanción notificados." {
				t.Fatalf("la fecha sin hora quedó alterada: %+v", item)
			}
			return
		}
	}
	t.Fatalf("falta la presentación tardía en la cola: %+v", cola.Elementos)
}

func invoiceRow(fecha, numero, total, rect string, pdf bool) *registros.Lroe {
	fields := &jsonorden.Object{}
	fields.Set("ID Emisor", "B00000000")
	fields.Set("Número factura", numero)
	fields.Set("Importe total", total)
	if rect != "" {
		fields.Set("Código rectificativa", rect)
	}
	record := &registros.Lroe{ID: fecha + numero, Tipo: "gasto", Fecha: fecha, EjercicioDerivadoFecha: 2024, Serie: s("2024"),
		Numero: s(numero), EstadoLroe: s("Correcto"), CamposOrigen: fields}
	if pdf {
		record.DocumentosOriginales = []registros.Link{{Fuente: "src-pdf"}}
	}
	return record
}

// Holded no deja repetir número: para corregir una factura la anula con una rectificativa por el importe en negativo
// y la da de alta de nuevo. Esa cadena no es una factura anotada dos veces.

func TestLaFacturaYLaRectificativaQueLaAnulaNoSonNumeroRepetido(t *testing.T) {
	queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{
		invoiceRow("2024-12-21", "T9-100", "110,00 €", "", true),
		invoiceRow("2024-12-25", "T9-100", "-110,00 €", "R1 - Factura rectificativa", false),
		invoiceRow("2024-12-26", "T9-100_v2", "100,00 €", "", true)}})
	for _, element := range queue.Elementos {
		if element.Objeto == "numero" {
			t.Errorf("%s: %s", element.Clave, element.Detalle)
		}
		if element.Objeto == "justificante" {
			t.Errorf("la rectificativa que anula exactamente una factura con PDF no necesita otro: %s", element.Clave)
		}
	}
	count := func(queue Revision) int {
		repeated := 0
		for _, element := range queue.Elementos {
			if element.Objeto == "numero" {
				repeated++
			}
		}
		return repeated
	}
	twice := Revisar(Entradas{Anotaciones: []*registros.Lroe{invoiceRow("2024-12-21", "T9-100", "110,00 €", "", true),
		invoiceRow("2024-12-22", "T9-100", "110,00 €", "", true)}})
	if count(twice) != 2 {
		t.Errorf("dos altas del mismo número sí son repetidas: %d", count(twice))
	}
	netted := Revisar(Entradas{Anotaciones: []*registros.Lroe{invoiceRow("2024-12-21", "T9-100", "110,00 €", "", true),
		invoiceRow("2024-12-22", "T9-100", "110,00 €", "", true),
		invoiceRow("2024-12-25", "T9-100", "-110,00 €", "R1 - Factura rectificativa", false)}})
	if count(netted) != 0 {
		t.Errorf("si una de las dos está anulada, queda una sola viva: %d", count(netted))
	}
}

func TestLaRectificativaConSufijoQueAnulaOtraHeredaSuJustificante(t *testing.T) {
	queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{
		invoiceRow("2025-04-12", "000111/1/25/000001", "60,00 €", "", true),
		invoiceRow("2025-04-12", "000111/1/25/000001-r", "-60,00 €", "R1 - Factura rectificativa", false),
		invoiceRow("2025-04-12", "OTRA-r", "-10,00 €", "R1 - Factura rectificativa", false)}})
	if len(queue.Elementos) != 1 || queue.Elementos[0].Clave != tratamientos.ClaveAnotacion(invoiceRow("2025-04-12", "OTRA-r", "-10,00 €", "R1", false)) {
		t.Errorf("solo la rectificativa que no anula ninguna factura con PDF queda sin justificante: %+v", queue.Elementos)
	}
}

// La huella de la versión 1 se calculó con los rótulos de entonces: el paso a la versión 2 la reconoce aunque el
// texto del aviso ya lleve el rótulo nuevo.

func TestUnaRectificativaSoloAnulaLaFacturaDeSuNumero(t *testing.T) {
	queue := Revisar(Entradas{Anotaciones: []*registros.Lroe{
		invoiceRow("2025-04-10", "1", "60,00 €", "", true),
		invoiceRow("2025-04-12", "12-r", "-60,00 €", "R1 - Factura rectificativa", false)}})
	if len(queue.Elementos) != 1 || queue.Elementos[0].Objeto != "justificante" {
		t.Errorf("«12-r» no anula la «1»: %+v", queue.Elementos)
	}
}

func TestUnaDiferenciaDeDesgloseNoEntraEnLaCola(t *testing.T) {
	aviso := modelos.Aviso{Codigo: "diferencia_desglose", Gravedad: "media", Impacto: "desglose", GrupoComparacion: "gastos",
		Texto: "Diferencia de desglose en las casillas 74 y 75"}
	queue := Revisar(Entradas{Avisos: []AvisoPeriodo{{Ejercicio: 2024, Periodo: "2T", Modelo: "303", Aviso: aviso}}})
	if len(queue.Elementos) != 0 {
		t.Errorf("una casilla informativa distinta se revisa en el expediente, no pide decisión: %+v", queue.Elementos)
	}
}

func TestUnExpedienteCerradoCubreLosAvisosDeSuCalculo(t *testing.T) {
	resultado := warning("casilla_difiere", "alta", "36")
	resultado.Fondo = []string{"0.00", "-41.17"}
	cuota := warning("casilla_difiere", "alta", "48")
	abierto := warning("casilla_difiere", "alta", "24")
	avisos := []AvisoPeriodo{
		{Ejercicio: 2025, Periodo: "1T", Modelo: "303", Aviso: resultado},
		{Ejercicio: 2023, Periodo: "390", Modelo: "390", Aviso: cuota},
		{Ejercicio: 2026, Periodo: "4T", Modelo: "303", Aviso: abierto},
	}
	presentaciones := []calendario.Vencimiento{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "presentada", PlazoFin: "2025-04-25"}}
	tratamientos := []tratamientos.Tratamiento{{Objeto: "aviso", Clave: "2025|1T|303|casilla_difiere|36", Estado: "pendiente", Huella: "h"}}
	cierres := []Cierre{{Modelo: "303", Ejercicio: 2025, Periodo: "1T"}, {Modelo: "390", Ejercicio: 2023, Periodo: "ANUAL"}}
	queue := Revisar(Entradas{Avisos: avisos, Presentaciones: presentaciones, Tratamientos: tratamientos, Cierres: cierres})
	var keys []string
	for _, item := range queue.Elementos {
		keys = append(keys, item.Objeto+":"+item.Clave)
	}
	want := []string{"aviso:2026|4T|303|casilla_difiere|24", "presentacion:303|2025|1T|sin_justificante"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("sin confirmación, la presentación sigue pidiendo justificante: %v", keys)
	}
	if queue.Resumen.CubiertosPorCierre != 2 || queue.Resumen.SinTratar != 2 {
		t.Errorf("%+v", queue.Resumen)
	}
	if len(queue.Resueltas) != 1 || queue.Resueltas[0].Clave != "2025|1T|303|casilla_difiere|36" {
		t.Errorf("el tratamiento de un aviso cubierto pasa a resueltas con su historial: %+v", queue.Resueltas)
	}
}

func TestUnExpedienteQueElTitularCerroNoPideJustificanteAunqueSuCierreEsteDesfasado(t *testing.T) {
	presentaciones := []calendario.Vencimiento{
		{Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL", Estado: "presentada", PlazoFin: "2026-01-30"},
		{Modelo: "303", Ejercicio: 2025, Periodo: "3T", Estado: "presentada", PlazoFin: "2025-10-25"},
		{Modelo: "303", Ejercicio: 2025, Periodo: "2T", Estado: "presentada", PlazoFin: "2025-07-25", Justificante: "j",
			FueraDePlazo: true, FechaPresentacion: "2025-07-28 10:00:00"},
	}
	confirmadas := []Cierre{{Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL"}, {Modelo: "303", Ejercicio: 2025, Periodo: "2T"}}
	got := Revisar(Entradas{Presentaciones: presentaciones, Confirmadas: confirmadas})
	var keys []string
	for _, item := range got.Elementos {
		keys = append(keys, item.Objeto+":"+item.Clave)
	}
	want := []string{"presentacion:303|2025|3T|sin_justificante", "presentacion:303|2025|2T|fuera_de_plazo"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("cerrar confirma la presentación, pero no la deja en plazo: %v", keys)
	}
	if got.Resumen.CubiertosPorCierre != 1 {
		t.Errorf("%+v", got.Resumen)
	}
}

func TestLaRevisionResumePorPeriodoLoPendienteLoAceptadoYLoCerrado(t *testing.T) {
	aceptado := warning("casilla_difiere", "alta", "24")
	pendiente := warning("casilla_difiere", "media", "36")
	cerrado := warning("casilla_difiere", "alta", "48")
	desglose := modelos.Aviso{Codigo: "diferencia_desglose", Gravedad: "media", Texto: "desglose"}
	avisos := []AvisoPeriodo{
		{Ejercicio: 2024, Periodo: "3T", Modelo: "303", Aviso: aceptado},
		{Ejercicio: 2024, Periodo: "3T", Modelo: "303", Aviso: pendiente},
		{Ejercicio: 2024, Periodo: "3T", Modelo: "303", Aviso: desglose},
		{Ejercicio: 2023, Periodo: "390", Modelo: "390", Aviso: cerrado},
	}
	tratados := []tratamientos.Tratamiento{{Objeto: "aviso", Clave: "2024|3T|303|casilla_difiere|24", Estado: "aceptada", Huella: tratamientos.HuellaAviso(aceptado)}}
	got := Revisar(Entradas{Avisos: avisos, Tratamientos: tratados, Cierres: []Cierre{{Modelo: "390", Ejercicio: 2023, Periodo: "ANUAL"}, {Modelo: "303", Ejercicio: 2025, Periodo: "1T"}}})
	want := []EstadoPeriodo{
		{Modelo: "390", Ejercicio: 2023, Periodo: "ANUAL", Cubiertos: 1, Cerrado: true},
		{Modelo: "303", Ejercicio: 2024, Periodo: "3T", Pendientes: 1, Medias: 1, Aceptados: 1, Primero: "texto casilla_difiere"},
		{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Cerrado: true},
	}
	if !reflect.DeepEqual(got.Periodos, want) {
		t.Errorf("%+v", got.Periodos)
	}
}

func TestUnCierreNoCubreLoQueNoEsDelCalculo(t *testing.T) {
	sinPDF := annotation("A1", "1,00 €")
	sinPDF.DocumentosOriginales = nil
	sinPDF.Fecha, sinPDF.EjercicioDerivadoFecha = "2025-02-10", 2025
	got := Revisar(Entradas{
		Anotaciones:          []*registros.Lroe{sinPDF},
		FacturasSinAnotacion: []FacturaSinAnotacion{{Ruta: "facturas-compra/2025/f.pdf", SHA256: "abc"}},
		Presentaciones: []calendario.Vencimiento{{Modelo: "303", Ejercicio: 2025, Periodo: "1T", Estado: "presentada", PlazoFin: "2025-04-25",
			Justificante: "j", FueraDePlazo: true, FechaPresentacion: "2025-04-28 10:00:00"}},
		Cierres: []Cierre{{Modelo: "303", Ejercicio: 2025, Periodo: "1T"}},
	})
	var objetos []string
	for _, item := range got.Elementos {
		objetos = append(objetos, item.Objeto+":"+item.Estado)
	}
	want := []string{"justificante:sin_pdf", "presentacion:fuera_de_plazo", "factura:sin_anotacion"}
	if !reflect.DeepEqual(objetos, want) {
		t.Errorf("un cierre solo cubre los avisos del cálculo: %v", objetos)
	}
}

func TestLosTratamientosDeAvisosCubiertosVuelvenIntactosSiElCierreDejaDeValer(t *testing.T) {
	aviso := warning("casilla_difiere", "alta", "36")
	aviso.Fondo = []string{"0.00", "-41.17"}
	item := AvisoPeriodo{Ejercicio: 2025, Periodo: "1T", Modelo: "303", Aviso: aviso}
	tratado := tratamientos.Tratamiento{Objeto: "aviso", Clave: ClaveAviso(item), Estado: "aceptada", Nota: "se asume", Huella: tratamientos.HuellaAviso(aviso),
		Historial: []tratamientos.Paso{{Estado: "aceptada", Nota: "se asume", Fecha: "2026-10-21"}}}
	cubierto := Revisar(Entradas{Avisos: []AvisoPeriodo{item}, Tratamientos: []tratamientos.Tratamiento{tratado},
		Cierres: []Cierre{{Modelo: "303", Ejercicio: 2025, Periodo: "1T"}}})
	if len(cubierto.Elementos) != 0 || len(cubierto.Resueltas) != 1 || cubierto.Resumen.Aceptada != 0 {
		t.Fatalf("%+v", cubierto)
	}
	reabierto := Revisar(Entradas{Avisos: []AvisoPeriodo{item}, Tratamientos: cubierto.Resueltas})
	if len(reabierto.Elementos) != 1 || reabierto.Elementos[0].Desfasado || reabierto.Elementos[0].Tratamiento == nil ||
		reabierto.Elementos[0].Tratamiento.Nota != "se asume" || len(reabierto.Elementos[0].Tratamiento.Historial) != 1 {
		t.Errorf("%+v", reabierto.Elementos)
	}
}

func TestUnaPropuestaDePagosNoEsUnaDiscrepanciaEnLaCola(t *testing.T) {
	for _, gravedad := range []string{"baja", "alta"} {
		aviso := modelos.Aviso{Codigo: "comparacion_propuesta_pendiente", Gravedad: gravedad, Impacto: "sin_determinar", Texto: "Pagos por comprobar", Fondo: []string{"99", "110"}}
		queue := Revisar(Entradas{Avisos: []AvisoPeriodo{{Ejercicio: 2025, Periodo: "ANUAL", Modelo: "390", Aviso: aviso}}})
		if len(queue.Elementos) != 0 || queue.Resumen.SinTratar != 0 {
			t.Fatal("un pago desconocido no es una discrepancia acreditada", queue)
		}
	}
}
