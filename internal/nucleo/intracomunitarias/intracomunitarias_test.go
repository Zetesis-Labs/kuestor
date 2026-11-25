package intracomunitarias_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func apunte(id, tipo, numero, fecha, estado string, campos ...string) *registros.Lroe {
	origen := &jsonorden.Object{}
	for i := 0; i < len(campos); i += 2 {
		origen.Set(campos[i], campos[i+1])
	}
	return &registros.Lroe{ID: id, Tipo: tipo, Numero: &numero, Fecha: fecha, EstadoLroe: &estado, CamposOrigen: origen}
}

func TestExportaSoporte349BizkaiaConLongitudesYCentimosExactos(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{"a1": {
		ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{compra("a1", "F-1", "100,01 €")}, periodo, clasificaciones)
	soporte, err := intracomunitarias.Exportar(borrador, intracomunitarias.Declarante{
		NIF: "00000000T", Nombre: "PRUEBA GÓMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA"})
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSuffix(string(soporte), "\r\n"), "\r\n")
	if len(lineas) != 3 || len(lineas[0]) != 500 || len(lineas[1]) != 400 || len(lineas[2]) != 500 {
		t.Fatalf("soporte de 500 posiciones: %d líneas, longitudes %d/%d", len(lineas), len(lineas[0]), len(lineas[1]))
	}
	declarante, operador := lineas[0], lineas[2]
	if declarante[0:8] != "13492026" || declarante[8:17] != "00000000T" ||
		strings.TrimSpace(declarante[17:57]) != "PRUEBA GOMEZ ANA" || declarante[57:58] != "T" ||
		declarante[58:67] != "944123456" || strings.TrimSpace(declarante[67:107]) != "ANA PRUEBA" ||
		declarante[107:120] != "0000000000000" || declarante[122:135] != "0000000000000" ||
		declarante[135:137] != "02" || declarante[137:146] != "000000001" || declarante[146:161] != "000000000010001" {
		t.Fatalf("cabecera 349 fuera de posiciones oficiales")
	}
	if operador[0:8] != "23492026" || operador[8:17] != "00000000T" || operador[75:77] != "FR" ||
		strings.TrimSpace(operador[77:92]) != "11123456782" || strings.TrimSpace(operador[92:132]) != "PROVEEDOR FRANCES" ||
		operador[132:133] != "A" || operador[133:146] != "0000000010001" {
		t.Fatalf("operador 349 fuera de posiciones oficiales")
	}
}

func TestNoExportaBorradorBloqueadoNiIdentidadesOImportesInvalidos(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	fila := compra("a1", "F-1", "100,00 €")
	clasificaciones := map[string]intracomunitarias.Clasificacion{"a1": {
		ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "transporte"}}
	declarante := intracomunitarias.Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA"}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, nil)
	if _, err := intracomunitarias.Exportar(borrador, declarante); err == nil {
		t.Fatal("un candidato sin clasificar no puede exportarse")
	}
	borrador = intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, clasificaciones)
	declarante.NIF = "00000000A"
	if _, err := intracomunitarias.Exportar(borrador, declarante); err == nil {
		t.Fatal("NIF con letra incorrecta")
	}
	declarante.NIF = "00000000T"
	borrador.Operaciones[0].Base = -1
	if _, err := intracomunitarias.Exportar(borrador, declarante); err == nil {
		t.Fatal("base negativa no representable en soporte oficial")
	}
	borrador.Operaciones[0].Base = 10000
	borrador.Operaciones[0].NIFIVA = "FR1234567890"
	if _, err := intracomunitarias.Exportar(borrador, declarante); err == nil {
		t.Fatal("NIF-IVA francés incompleto en borrador construido directamente")
	}
}

func compra(id, numero, base string) *registros.Lroe {
	return apunte(id, "gasto", numero, "2026-02-10", "Correcto",
		"Tipo ID Emisor", "02-NIF-IVA", "ID Emisor", "FR11123456782", "Cod. país Emisor", "FR",
		"Apellidos y Nombre o Razón Social Emisor", "PROVEEDOR FRANCÉS",
		"Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias",
		"Base imponible 1", base, "Fecha recepción", "10/02/2026")
}

func avisos(b intracomunitarias.Borrador) []string {
	var codigos []string
	for _, aviso := range b.Avisos {
		codigos = append(codigos, aviso.Codigo)
	}
	return codigos
}

func TestAgrupaAdquisicionesPorOperadorYClaveSinPerderCentimos(t *testing.T) {
	filas := []*registros.Lroe{compra("a1", "F-1", "100,01 €"), compra("a2", "F-2", "49,99 €"), compra("i1", "S-1", "20,02 €")}
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{
		"a1": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "transporte-1"},
		"a2": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "transporte-2"},
		"i1": {ClaveOperacion: "I", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "contrato-1"},
	}
	borrador := intracomunitarias.Preparar(filas, periodo, clasificaciones)
	if borrador.Bloqueado || len(borrador.Avisos) != 0 || len(borrador.Candidatos) != 3 {
		t.Fatalf("borrador inesperado: %+v", borrador)
	}
	esperadas := []intracomunitarias.Operacion{
		{ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS", Base: importes.Cents(15000), Registros: []string{"a1", "a2"}},
		{ClaveOperacion: "I", Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS", Base: importes.Cents(2002), Registros: []string{"i1"}},
	}
	if !reflect.DeepEqual(borrador.Operaciones, esperadas) || borrador.Total != 17002 {
		t.Fatalf("agrupación: %+v, total %s; esperado %+v y 170.02", borrador.Operaciones, borrador.Total, esperadas)
	}
}

func TestNoOcultaCandidatosUEYExcluyeInteriorYAnulado(t *testing.T) {
	interior := apunte("es", "gasto", "E-1", "2026-02-11", "Correcto", "Tipo ID Emisor", "NIF", "ID Emisor", "A48766695",
		"Clave régimen de IVA 1", "01 - Régimen general", "Base imponible 1", "500,00 €")
	anulado := compra("anulado", "F-3", "70,00 €")
	estado := "Anulado"
	anulado.EstadoLroe = &estado
	ingreso := apunte("venta", "ingreso", "V-1", "2026-02-12", "Correcto",
		"Tipo ID Destinatario", "02-NIF-IVA", "ID Destinatario", "DE123456789", "Cod. país Destinatario", "DE",
		"D.Prest.Servicios: No sujeta.Causa no sujeción 1", "RL - No sujeto por reglas de localización", "D.Prest.Servicios: No sujeta.Importe 1", "80,00 €")
	borrador := intracomunitarias.Preparar([]*registros.Lroe{interior, anulado, compra("sin_clasificar", "F-4", "30,00 €"), ingreso},
		intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}, nil)
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"falta_clasificacion", "falta_clasificacion"}) ||
		len(borrador.Candidatos) != 2 || len(borrador.Operaciones) != 0 {
		t.Fatalf("candidatos y bloqueos: %+v", borrador)
	}
}

func TestAbonoMismoPeriodoNeteaYRectificacionAnteriorBloquea(t *testing.T) {
	original := compra("alta", "F-1", "100,00 €")
	abono := compra("abono", "R-1", "-20,00 €")
	abono.CamposOrigen.Set("Código rectificativa", "R1 - Rectificativa")
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	clasificaciones := map[string]intracomunitarias.Clasificacion{
		"alta":  {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "transporte-1"},
		"abono": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "abono-1", PeriodoRectificado: &periodo},
	}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{original, abono}, periodo, clasificaciones)
	if borrador.Bloqueado || len(borrador.Operaciones) != 1 || borrador.Operaciones[0].Base != 8000 {
		t.Fatalf("abono del mismo período: %+v", borrador)
	}
	clasificacion := clasificaciones["abono"]
	clasificacion.PeriodoRectificado = &intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "01"}
	clasificaciones["abono"] = clasificacion
	borrador = intracomunitarias.Preparar([]*registros.Lroe{original, abono}, periodo, clasificaciones)
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"rectificacion_periodo_anterior"}) {
		t.Fatalf("rectificación anterior: %+v", borrador)
	}
	trimestre := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	borrador = intracomunitarias.Preparar([]*registros.Lroe{original, abono}, trimestre, clasificaciones)
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"rectificacion_periodo_anterior"}) {
		t.Fatalf("enero ya declarado no se confunde con el trimestre completo: %+v", borrador)
	}
}

func TestDevengoMensualConfirmadoEntraEnTrimestreOBimestre(t *testing.T) {
	fila := compra("enero", "F-1", "100,00 €")
	clasificacion := map[string]intracomunitarias.Clasificacion{"enero": {
		ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", FuenteDevengo: "documento transporte",
		PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "01"}}}
	trimestre := intracomunitarias.Preparar([]*registros.Lroe{fila},
		intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}, clasificacion)
	if trimestre.Bloqueado || trimestre.Total != 10000 {
		t.Fatalf("enero en primer trimestre: %+v", trimestre)
	}
	bimestre := intracomunitarias.Preparar([]*registros.Lroe{fila},
		intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", BimestreTruncado: true, DeclaracionNoPresentada: true}, clasificacion)
	if bimestre.Bloqueado || bimestre.Total != 10000 {
		t.Fatalf("enero en bimestre truncado: %+v", bimestre)
	}
	febrero := intracomunitarias.Preparar([]*registros.Lroe{fila}, intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}, clasificacion)
	if febrero.Bloqueado || febrero.Total != 0 || len(febrero.Operaciones) != 0 {
		t.Fatalf("enero no pertenece a febrero ordinario: %+v", febrero)
	}
	clasificacion["enero"] = intracomunitarias.Clasificacion{ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
		PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "01"}}
	sinFuente := intracomunitarias.Preparar([]*registros.Lroe{fila},
		intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}, clasificacion)
	if !sinFuente.Bloqueado || !reflect.DeepEqual(avisos(sinFuente), []string{"fuente_devengo_faltante"}) {
		t.Fatalf("devengo sin procedencia: %+v", sinFuente)
	}
}

func TestIdentidadDelPaisYNumeroSeparadosNoSeDuplica(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	for _, caso := range []struct{ paisLroe, numeroLroe, nif349 string }{{"FR", "11123456782", "FR11123456782"}, {"GR", "123456789", "EL123456789"}, {"GR", "GR123456789", "EL123456789"}} {
		fila := compra("a1", "F-1", "1.000,00 €")
		fila.CamposOrigen.Set("Cod. país Emisor", caso.paisLroe)
		fila.CamposOrigen.Set("ID Emisor", caso.numeroLroe)
		borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo,
			map[string]intracomunitarias.Clasificacion{"a1": {ClaveOperacion: "A", Pais: caso.nif349[:2], NIFIVA: caso.nif349,
				PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
		if borrador.Bloqueado || len(borrador.Operaciones) != 1 || borrador.Operaciones[0].NIFIVA != caso.nif349 ||
			borrador.Candidatos[0].NIFIVA != caso.nif349 {
			t.Fatalf("país %s e ID separados: %+v", caso.paisLroe, borrador)
		}
	}
}

func TestProveedorUEConClaveInteriorNoSeExportaComoIntracomunitario(t *testing.T) {
	fila := compra("no09", "F-1", "100,00 €")
	fila.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	fila.CamposOrigen.Set("Tipo factura", "F1")
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, nil)
	if borrador.Bloqueado || len(borrador.Candidatos) != 0 || len(borrador.Posibles) != 1 || len(borrador.Operaciones) != 0 ||
		!reflect.DeepEqual(avisos(borrador), []string{"posible_intracomunitaria"}) || borrador.Avisos[0].Bloquea {
		t.Fatalf("proveedor UE con compra interior: %+v", borrador)
	}
	borrador = intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo,
		map[string]intracomunitarias.Clasificacion{"no09": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"posible_intracomunitaria", "clave_lroe_no_09"}) {
		t.Fatalf("selección manual no transforma clave 01 en 09: %+v", borrador)
	}
}

func TestGastosSinClave09ConIndiciosQuedanSoloParaRevision(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	servicio := compra("servicio", "S-1", "100,00 €")
	servicio.CamposOrigen.Set("Tipo factura", "F1")
	servicio.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	servicio.CamposOrigen.Set("Cuota IVA deducible 1", "0,00 €")
	marketplace := compra("marketplace", "M-1", "121,00 €")
	marketplace.CamposOrigen.Set("Tipo factura", "F1")
	marketplace.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	marketplace.CamposOrigen.Set("Tipo ID Emisor", "NIF")
	marketplace.CamposOrigen.Set("Cod. país Emisor", "IE")
	marketplace.CamposOrigen.Set("ID Emisor", "B12345678")
	otros := compra("otros", "O-1", "50,00 €")
	otros.CamposOrigen.Set("Tipo factura", "F1")
	otros.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	otros.CamposOrigen.Set("Tipo ID Emisor", "03 - Pasaporte")
	otros.CamposOrigen.Set("Cod. país Emisor", "DE")
	otros.CamposOrigen.Set("ID Emisor", "123456789")
	b := intracomunitarias.Preparar([]*registros.Lroe{servicio, marketplace, otros}, periodo, nil)
	if b.Bloqueado || len(b.Candidatos) != 0 || len(b.Operaciones) != 0 || len(b.Posibles) != 3 ||
		!reflect.DeepEqual(avisos(b), []string{"posible_intracomunitaria", "posible_intracomunitaria", "posible_intracomunitaria"}) {
		t.Fatalf("indicios sin reclasificación automática: %+v", b)
	}
	if b.Posibles[1].NIFIVA != "B12345678" || b.Posibles[1].Pais != "IE" || b.Posibles[1].Motivo == "" || b.Posibles[2].Motivo == "" {
		t.Fatalf("identidad de marketplace y motivo de revisión: %+v", b.Posibles)
	}
}

func TestNIFComunitarioSinPaisOContradictorioSoloGeneraPosible(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	sinPais := compra("sin-pais", "P-1", "30,00 €")
	sinPais.CamposOrigen.Set("Tipo factura", "F1")
	sinPais.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	sinPais.CamposOrigen.Set("Cod. país Emisor", "")
	contradictorio := compra("contradictorio", "P-2", "40,00 €")
	contradictorio.CamposOrigen.Set("Tipo factura", "F1")
	contradictorio.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	contradictorio.CamposOrigen.Set("Cod. país Emisor", "DE")
	esConNIFUE := compra("es-fr", "P-3", "50,00 €")
	esConNIFUE.CamposOrigen.Set("Tipo factura", "F1")
	esConNIFUE.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	esConNIFUE.CamposOrigen.Set("Cod. país Emisor", "ES")
	b := intracomunitarias.Preparar([]*registros.Lroe{sinPais, contradictorio, esConNIFUE}, periodo, nil)
	if b.Bloqueado || len(b.Posibles) != 3 || len(b.Candidatos) != 0 || b.Posibles[0].Pais != "FR" ||
		b.Posibles[1].Pais != "DE" || b.Posibles[1].NIFIVA != "FR11123456782" ||
		b.Posibles[2].Pais != "ES" || b.Posibles[2].NIFIVA != "FR11123456782" {
		t.Fatalf("prefijo UE sin país o contradictorio: %+v", b)
	}
}

func TestIndiciosNoIncluyenDomesticoPaisTerceroAnuladoONoFactura(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	domestico := compra("domestico", "D-1", "10,00 €")
	domestico.CamposOrigen.Set("Tipo factura", "F1")
	domestico.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	domestico.CamposOrigen.Set("Cod. país Emisor", "ES")
	domestico.CamposOrigen.Set("ID Emisor", "B12345678")
	tercero := compra("tercero", "T-1", "20,00 €")
	tercero.CamposOrigen.Set("Tipo factura", "F1")
	tercero.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	tercero.CamposOrigen.Set("Cod. país Emisor", "CH")
	china := compra("china", "C-1", "25,00 €")
	china.CamposOrigen.Set("Tipo factura", "F1")
	china.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	china.CamposOrigen.Set("Cod. país Emisor", "CN")
	anulado := compra("anulado", "A-1", "30,00 €")
	anulado.CamposOrigen.Set("Tipo factura", "F1")
	anulado.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	estado := "Anulado"
	anulado.EstadoLroe = &estado
	sinFactura := compra("sin-factura", "X-1", "40,00 €")
	sinFactura.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	b := intracomunitarias.Preparar([]*registros.Lroe{domestico, tercero, china, anulado, sinFactura}, periodo, nil)
	if b.Bloqueado || len(b.Posibles) != 0 || len(b.Candidatos) != 0 || len(b.Avisos) != 0 {
		t.Fatalf("sin indicios comunitarios declarables: %+v", b)
	}
}

func TestXIEnFacturaSinClave09SoloAdvierteQueHayQueComprobarBienes(t *testing.T) {
	fila := compra("xi-sin09", "XI-1", "100,00 €")
	fila.CamposOrigen.Set("Tipo factura", "F1")
	fila.CamposOrigen.Set("Clave régimen de IVA 1", "01 - Régimen general")
	fila.CamposOrigen.Set("Cod. país Emisor", "XI")
	fila.CamposOrigen.Set("ID Emisor", "XI123456789")
	b := intracomunitarias.Preparar([]*registros.Lroe{fila},
		intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}, nil)
	if b.Bloqueado || len(b.Candidatos) != 0 || len(b.Posibles) != 1 || len(b.Operaciones) != 0 ||
		!strings.Contains(b.Posibles[0].Motivo, "bienes") {
		t.Fatalf("XI requiere comprobación de bienes: %+v", b)
	}
}

func TestClavesMixtasNoPermitenAsignarTodasLasBasesA349(t *testing.T) {
	fila := compra("mixta", "F-1", "100,00 €")
	fila.CamposOrigen.Set("Clave régimen de IVA 2", "01 - Régimen general")
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo,
		map[string]intracomunitarias.Clasificacion{"mixta": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"claves_lroe_mixtas"}) || len(borrador.Operaciones) != 0 {
		t.Fatalf("bases sin vínculo a clave 09: %+v", borrador)
	}
}

func TestIdentidadFaltanteYClaveNoSoportadaBloquean(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	sinIdentidad := compra("sin_id", "F-1", "100,00 €")
	sinIdentidad.CamposOrigen.Set("ID Emisor", "")
	borrador := intracomunitarias.Preparar([]*registros.Lroe{sinIdentidad}, periodo,
		map[string]intracomunitarias.Clasificacion{"sin_id": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"identidad_incompleta"}) {
		t.Fatalf("identidad de operador ausente: %+v", borrador)
	}
	borrador = intracomunitarias.Preparar([]*registros.Lroe{compra("triangular", "F-2", "100,00 €")}, periodo,
		map[string]intracomunitarias.Clasificacion{"triangular": {ClaveOperacion: "T", Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"operacion_no_soportada"}) {
		t.Fatalf("operación triangular no soportada: %+v", borrador)
	}
}

func TestNoExportaSiNoSeConfirmaQueLaDeclaracionEsOrdinaria(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{compra("a1", "F-1", "100,00 €")}, periodo,
		map[string]intracomunitarias.Clasificacion{"a1": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
	if !borrador.Bloqueado || avisos(borrador)[0] != "declaracion_previa_no_descartada" {
		t.Fatalf("declaración previa no descartada: %+v", borrador)
	}
	borrador.Bloqueado = false
	borrador.Avisos = nil
	if _, err := intracomunitarias.Exportar(borrador, intracomunitarias.Declarante{
		NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA"}); err == nil {
		t.Fatal("exportación forzada sin confirmar que es ordinaria")
	}
}

func TestIrlandaDelNorteXIExcluyeServicios(t *testing.T) {
	fila := compra("xi", "S-1", "100,00 €")
	fila.CamposOrigen.Set("Cod. país Emisor", "XI")
	fila.CamposOrigen.Set("ID Emisor", "XI123456789")
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo,
		map[string]intracomunitarias.Clasificacion{"xi": {ClaveOperacion: "I", Pais: "XI", NIFIVA: "XI123456789",
			PeriodoDevengo: periodo, FuenteDevengo: "contrato"}})
	if !borrador.Bloqueado || !reflect.DeepEqual(avisos(borrador), []string{"xi_servicios_no_soportados"}) {
		t.Fatalf("servicio XI no declarable en I: %+v", borrador)
	}
	borrador.Bloqueado = false
	borrador.Avisos = nil
	borrador.Operaciones = []intracomunitarias.Operacion{{ClaveOperacion: "I", Pais: "XI", NIFIVA: "XI123456789",
		Nombre: "PROVEEDOR XI", Base: 10000, Registros: []string{"xi"}}}
	borrador.Total = 10000
	if _, err := intracomunitarias.Exportar(borrador, intracomunitarias.Declarante{
		NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA"}); err == nil {
		t.Fatal("exportación forzada de servicio XI")
	}
}

func TestFormatoNIFIVA349PorPais(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	casos := []struct {
		nif  string
		vale bool
	}{
		{"FRAB12CD34EF5", false}, {"FR1234567890", false},
		{"DE123456789", true}, {"DE12345678A", false},
		{"BE1234567890", true}, {"BE123456789", false},
		{"BG123456789", true}, {"BG1234567890", true},
		{"RO12", true}, {"RO12345678901", false},
		{"XIABCDE", true}, {"XI12345678", false},
		{"NLABCDEFGHIJKL", true},
		{"IE1234567A", true}, {"IE1Z23456A", true}, {"IE1234567AB", true}, {"IE123456789", false},
	}
	for _, caso := range casos {
		t.Run(caso.nif, func(t *testing.T) {
			fila := compra("f", "F-1", "100,00 €")
			fila.CamposOrigen.Set("Cod. país Emisor", caso.nif[:2])
			fila.CamposOrigen.Set("ID Emisor", caso.nif[2:])
			borrador := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo,
				map[string]intracomunitarias.Clasificacion{"f": {ClaveOperacion: "A", Pais: caso.nif[:2], NIFIVA: caso.nif,
					PeriodoDevengo: periodo, FuenteDevengo: "documento transporte"}})
			if borrador.Bloqueado == caso.vale {
				t.Fatalf("NIF-IVA %s: bloqueado %v; esperado %v", caso.nif, borrador.Bloqueado, !caso.vale)
			}
		})
	}
}

func TestExportacionRechazaNIFFrancesQueBILARechaza(t *testing.T) {
	for _, caso := range []struct {
		nif    string
		valido bool
	}{
		{"FR11123456782", true},
		{"FR15345678901", true},
		{"FR12345678901", false},
		{"FRAB12CD34EF5", false},
		{"FR12000000000", false},
	} {
		t.Run(caso.nif, func(t *testing.T) {
			borrador := intracomunitarias.Borrador{
				Periodo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true},
				Operaciones: []intracomunitarias.Operacion{{ClaveOperacion: "A", Pais: "FR", NIFIVA: caso.nif,
					Nombre: "PROVEEDOR SINTETICO", Base: 10000}},
				Total: 10000,
			}
			_, err := intracomunitarias.Exportar(borrador, intracomunitarias.Declarante{
				NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA",
			})
			if (err == nil) != caso.valido {
				t.Fatalf("NIF %s: error %v; exportación admitida esperada %v", caso.nif, err, caso.valido)
			}
		})
	}
}

func venta(id string, campos ...string) *registros.Lroe {
	base := []string{"Tipo ID Destinatario", "02-NIF-IVA", "ID Destinatario", "FR11123456782", "Cod. país Destinatario", "FR",
		"Apellidos y Nombre o Razón Social Destinatario", "CLIENTE FRANCÉS"}
	return apunte(id, "ingreso", "V-"+id, "2026-02-12", "Correcto", append(base, campos...)...)
}

const (
	articulo25   = "E5 - Exenta por el artículo 25 de la Norma Foral del IVA"
	localizacion = "RL - No sujeto por reglas de localización"
)

func TestLaBaseDeUnaVentaSaleDeSuDesglose(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	for _, caso := range []struct {
		nombre, clave string
		campos        []string
		base          importes.Cents
	}{
		{"servicio no sujeto por localización", "S", []string{"D.Prest.Servicios: No sujeta.Causa no sujeción 1", localizacion, "D.Prest.Servicios: No sujeta.Importe 1", "1.800,00 €"}, 180000},
		{"entrega exenta", "E", []string{"D.Entr.Bienes: Sujeta exenta.Causa 1", articulo25, "D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "1.000,00 €"}, 100000},
		{"entrega exenta con desglose de factura", "E", []string{"D.Fact.: Sujeta exenta.Causa 1", articulo25, "D.Fact.: Sujeta exenta.Base imponible exenta 1", "250,10 €"}, 25010},
		{"entrega en dos líneas", "T", []string{"D.Entr.Bienes: Sujeta exenta.Causa 1", articulo25, "D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "300,00 €",
			"D.Entr.Bienes: Sujeta exenta.Causa 2", articulo25, "D.Entr.Bienes: Sujeta exenta.Base imponible exenta 2", "700,50 €"}, 100050},
		{"servicio en dos líneas", "S", []string{"D.Prest.Servicios: No sujeta.Causa no sujeción 1", localizacion, "D.Prest.Servicios: No sujeta.Importe 1", "40,00 €",
			"D.Prest.Servicios: No sujeta.Causa no sujeción 2", localizacion, "D.Prest.Servicios: No sujeta.Importe 2", "60,00 €"}, 10000},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			fila := venta("v", caso.campos...)
			sinClasificar := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, nil)
			if len(sinClasificar.Candidatos) != 1 || sinClasificar.Candidatos[0].Base != caso.base.String() {
				t.Fatalf("el candidato no enseña la base de su desglose: %+v", sinClasificar.Candidatos)
			}
			b := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, map[string]intracomunitarias.Clasificacion{"v": {
				ClaveOperacion: caso.clave, Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "factura"}})
			if b.Bloqueado || len(b.Operaciones) != 1 || b.Operaciones[0].Base != caso.base || b.Total != caso.base {
				t.Fatalf("la venta no entró con su base: %+v", b)
			}
		})
	}
}

func TestUnaVentaCuyaCausaNoCorrespondeASuClaveNoEntraEnEl349(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	servicio := []string{"D.Prest.Servicios: No sujeta.Causa no sujeción 1", localizacion, "D.Prest.Servicios: No sujeta.Importe 1", "1.800,00 €"}
	entrega := []string{"D.Entr.Bienes: Sujeta exenta.Causa 1", articulo25, "D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "1.000,00 €"}
	for _, caso := range []struct {
		nombre, clave string
		campos        []string
	}{
		{"servicio declarado como entrega", "E", servicio},
		{"entrega declarada como servicio", "S", entrega},
		{"exenta por otro artículo", "E", []string{"D.Entr.Bienes: Sujeta exenta.Causa 1", "E1 - Exenta por el artículo 20 de la Norma Foral del IVA", "D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "1.000,00 €"}},
		{"no sujeta por otro supuesto", "S", []string{"D.Prest.Servicios: No sujeta.Causa no sujeción 1", "OT - No sujeto por el artículo 7 de la Norma Foral de IVA Otros supuestos de no sujeción", "D.Prest.Servicios: No sujeta.Importe 1", "1.800,00 €"}},
		{"no sujeta con impuesto de otro Estado", "S", []string{"D.Prest.Servicios: No sujeta.Causa no sujeción 1", "IE - No sujeto en el TAI por reglas de localización, pero repercute impuesto extranjero, IPSI/IGIC o IVA de otro estado miembro UE", "D.Prest.Servicios: No sujeta.Importe 1", "1.800,00 €"}},
		{"sin causa", "E", []string{"D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "1.000,00 €"}},
		{"entrega y servicio en la misma factura", "E", append(append([]string{}, entrega...), servicio...)},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := intracomunitarias.Preparar([]*registros.Lroe{venta("v", caso.campos...)}, periodo, map[string]intracomunitarias.Clasificacion{"v": {
				ClaveOperacion: caso.clave, Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "factura"}})
			if !b.Bloqueado || len(b.Operaciones) != 0 || !reflect.DeepEqual(avisos(b), []string{"causa_no_corresponde"}) {
				t.Fatalf("la venta entró o se bloqueó por otro motivo: %+v", b)
			}
		})
	}
}

func TestUnaVentaSinBaseLegibleEnSuDesgloseBloquea(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	for nombre, campos := range map[string][]string{
		"sin desglose":     nil,
		"importe ilegible": {"D.Prest.Servicios: No sujeta.Causa no sujeción 1", localizacion, "D.Prest.Servicios: No sujeta.Importe 1", "mil ochocientos"},
	} {
		t.Run(nombre, func(t *testing.T) {
			b := intracomunitarias.Preparar([]*registros.Lroe{venta("v", campos...)}, periodo, map[string]intracomunitarias.Clasificacion{"v": {
				ClaveOperacion: "S", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "factura"}})
			if !b.Bloqueado || len(b.Operaciones) != 0 || !reflect.DeepEqual(avisos(b), []string{"base_invalida"}) {
				t.Fatalf("venta sin base legible: %+v", b)
			}
		})
	}
}

func TestElAbonoDeUnaVentaPideSuPeriodoOriginal(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	abono := venta("abono", "D.Prest.Servicios: No sujeta.Causa no sujeción 1", localizacion, "D.Prest.Servicios: No sujeta.Importe 1", "-200,00 €")
	b := intracomunitarias.Preparar([]*registros.Lroe{abono}, periodo, map[string]intracomunitarias.Clasificacion{"abono": {
		ClaveOperacion: "S", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "abono"}})
	if !reflect.DeepEqual(avisos(b), []string{"rectificacion_sin_periodo"}) {
		t.Fatalf("un abono de venta debe tratarse como rectificación: %+v", b)
	}
}

func TestVentaConIVARepercutidoOMixtaNoEntraEnEl349SinDesglose(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	clasificacion := intracomunitarias.Clasificacion{ClaveOperacion: "E", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: periodo, FuenteDevengo: "factura y transporte"}
	repercutida := venta("iva", "D.Fact.: Sujeta no exenta.Tipo no exenta 1", "S1 - Sin inversión del sujeto pasivo",
		"D.Fact.: Sujeta no exenta.Base imponible 1", "1.000,00 €", "D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %",
		"D.Fact.: Sujeta no exenta.Cuota impuesto 1", "210,00 €")
	mixta := venta("mixta", "D.Prest.Servicios: Sujeta exenta.Causa 1", "E5 - Exenta por el artículo 25 de la Norma Foral del IVA",
		"D.Prest.Servicios: Sujeta exenta.Base imponible exenta 1", "700,00 €",
		"D.Prest.Servicios: Sujeta no exenta.Tipo no exenta 1", "S2 - Con inversión del sujeto pasivo",
		"D.Prest.Servicios: Sujeta no exenta.Base imponible 1", "300,00 €")
	exenta := venta("exenta", "D.Entr.Bienes: Sujeta exenta.Causa 1", "E5 - Exenta por el artículo 25 de la Norma Foral del IVA",
		"D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "1.000,00 €")
	for _, fila := range []*registros.Lroe{repercutida, mixta} {
		sinClasificar := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, nil)
		conClasificar := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, map[string]intracomunitarias.Clasificacion{fila.ID: clasificacion})
		for _, b := range []intracomunitarias.Borrador{sinClasificar, conClasificar} {
			if len(b.Operaciones) != 0 || b.Total != 0 || len(b.Candidatos) != 1 || len(b.Avisos) != 1 {
				t.Fatalf("%s: la venta entró en el 349 sin decisión: %+v", fila.ID, b)
			}
		}
		if !conClasificar.Bloqueado || !conClasificar.Avisos[0].Bloquea {
			t.Fatalf("%s: la clasificación no bloqueó la venta: %+v", fila.ID, conClasificar)
		}
	}
	sinDecision := intracomunitarias.Preparar([]*registros.Lroe{repercutida}, periodo, nil)
	if sinDecision.Bloqueado || !reflect.DeepEqual(avisos(sinDecision), []string{"cuota_repercutida"}) {
		t.Fatalf("venta con IVA repercutido sin clasificar debe avisar sin bloquear: %+v", sinDecision)
	}
	if codigos := avisos(intracomunitarias.Preparar([]*registros.Lroe{repercutida}, periodo, map[string]intracomunitarias.Clasificacion{"iva": clasificacion})); !reflect.DeepEqual(codigos, []string{"cuota_repercutida"}) {
		t.Fatalf("venta con IVA repercutido clasificada: %v", codigos)
	}
	for _, clasificaciones := range []map[string]intracomunitarias.Clasificacion{nil, {"mixta": clasificacion}} {
		b := intracomunitarias.Preparar([]*registros.Lroe{mixta}, periodo, clasificaciones)
		if !b.Bloqueado || !reflect.DeepEqual(avisos(b), []string{"desglose_venta_mixto"}) {
			t.Fatalf("venta mixta: %+v", b)
		}
	}
	b := intracomunitarias.Preparar([]*registros.Lroe{exenta}, periodo, map[string]intracomunitarias.Clasificacion{"exenta": clasificacion})
	if b.Bloqueado || len(b.Operaciones) != 1 || b.Total != 100000 {
		t.Fatalf("una entrega exenta sin cuota quedó bloqueada: %+v", b)
	}
}
