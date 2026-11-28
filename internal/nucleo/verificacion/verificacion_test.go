package verificacion

import (
	"reflect"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

var sources = NewSources(mustObject(`{
	"renta_2025": {"tipo": "documento_original", "ruta": "originales/bizkaia/renta.pdf", "sha256": "aaa"},
	"registro_iva": {"tipo": "justificante_presentacion", "ruta": "originales/bizkaia/j.pdf", "sha256": "bbb"},
	"calculo": {"tipo": "calculo_propuesto", "ruta": "analisis/c.json"},
	"informe": {"tipo": "analisis_con_fuentes", "ruta": "analisis/i.md"}
}`))

func mustObject(text string) *jsonorden.Object {
	value, err := jsonorden.Decode([]byte(text))
	if err != nil {
		panic(err)
	}
	return value.(*jsonorden.Object)
}

func doc(t *testing.T, text string) any {
	t.Helper()
	value, err := jsonorden.Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func check(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestArchivoInexistenteOFueraDelRepositorio(t *testing.T) {
	facts := map[string]Fact{
		"renta_2025":   {Exists: false, Inside: true},
		"registro_iva": {Exists: true, Inside: false, SHA256: "bbb"},
		"calculo":      {Exists: true, Inside: true},
		"informe":      {Exists: true, Inside: true},
	}
	check(t, SourceErrors(sources, facts), []string{"Fuente renta_2025: archivo inexistente",
		"Fuente registro_iva: ruta fuera del repositorio"})
}

func TestSoloLosOriginalesExigenSuSHA(t *testing.T) {
	facts := map[string]Fact{}
	for _, key := range sources.Keys {
		facts[key] = Fact{Exists: true, Inside: true, SHA256: "otro"}
	}
	check(t, SourceErrors(sources, facts), []string{"Fuente renta_2025: SHA-256 ausente o distinto del archivo",
		"Fuente registro_iva: SHA-256 ausente o distinto del archivo"})
}

func TestVersionObligatoria(t *testing.T) {
	check(t, DocumentErrors("x.json", doc(t, `{"version": 2}`), sources), []string{"x.json: objeto con version=1 requerido"})
}

func TestImportesFechasReferenciasEIban(t *testing.T) {
	value := doc(t, `{"version": 1, "importe_eur": "58.3", "actualizado_el": "18/10/2026",
		"fuentes": ["renta_2025", "nada"], "nota": "Cuenta ES1234567890123456789012"}`)
	check(t, DocumentErrors("estado.json", value, sources), []string{
		"estado.json.importe_eur: importe requiere cadena decimal de dos posiciones",
		"estado.json.actualizado_el: fecha ISO inválida",
		"estado.json.fuentes: referencia desconocida 'nada'",
		"estado.json.nota: IBAN fuera del alcance del perfil"})
}

func TestImporteNuloPermitido(t *testing.T) {
	check(t, DocumentErrors("e.json", doc(t, `{"version": 1, "remanente_eur": null}`), sources), nil)
}

func TestFechasISOQueAceptaPython(t *testing.T) {
	for value, want := range map[string]bool{"2026-10-18": true, "20261018": true, "2026-W42-1": true, "2026W421": true,
		"2026-W53": true, "2025-W53": false, "2026-02-30": false, "0000-01-01": false, "2026-1018": false,
		"2026-W421": false, "18/10/2026": false} {
		if isoDate(value) != want {
			t.Errorf("%s: %v", value, !want)
		}
	}
}

func TestPeriodoIncompletoEIncoherente(t *testing.T) {
	value := doc(t, `{"version": 1, "id": "iva-2026-4t", "impuesto": "IVA", "ejercicio": 2026, "periodo": "4T",
		"desde": "2026-12-31", "hasta": "2026-10-01", "estado": "inventado"}`)
	check(t, DocumentErrors("periodos/iva.json", value, sources), []string{
		"periodos/iva.json: estado desconocido", "periodos/iva.json: intervalo incoherente con ejercicio"})
}

func TestPresentacionVerificadaExigeJustificante(t *testing.T) {
	value := doc(t, `{"version": 1, "id": "i", "impuesto": "IVA", "ejercicio": 2026, "periodo": "3T",
		"desde": "2026-07-01", "hasta": "2026-09-30", "estado": "presentado_verificado",
		"presentacion": {"fecha": "2026-10-18", "numero_registro": "G88", "fuentes": ["renta_2025"]}}`)
	check(t, DocumentErrors("periodos/i.json", value, sources), []string{"periodos/i.json: presentación sin justificante registrado"})
}

func TestUnBorradorNoEsSaldoUtilizable(t *testing.T) {
	value := doc(t, `{"version": 1, "id": "i", "impuesto": "IRPF", "ejercicio": 2026, "periodo": "anual",
		"desde": "2026-01-01", "hasta": "2026-12-31", "estado": "sin_preparar",
		"saldos": {"origenes": [{"fuente": "calculo", "estado": "utilizable"}, {"fuente": "falta"}]}}`)
	check(t, DocumentErrors("periodos/i.json", value, sources), []string{
		"periodos/i.json: un borrador o propuesta no es saldo utilizable",
		"periodos/i.json: origen de saldo desconocido"})
}

const fact = `{"valor": "x", "estado": "documentado", "verificado_el": "2026-10-18", "fuentes": ["renta_2025"]}`

func profile(t *testing.T, nif, roi string) any {
	text := `{"identidad": {"valor": {"nif": "` + nif + `"}, "estado": "documentado", "verificado_el": "2026-10-18", "fuentes": ["renta_2025"]}`
	for _, name := range []string{"domicilio_ultimo_declarado", "actividad", "irpf", "iva", "roi", "vivienda", "seguridad_social"} {
		value := fact
		if name == "roi" {
			value = roi
		}
		text += `, "` + name + `": ` + value
	}
	return doc(t, text+"}")
}

func TestLetraDelNIF(t *testing.T) {
	check(t, ProfileErrors(profile(t, "00000000T", fact)), nil)
	check(t, ProfileErrors(profile(t, "00000000A", fact)), []string{"perfil-fiscal.json: NIF o letra inválidos"})
}

func TestHechoSinEvidenciaMinima(t *testing.T) {
	check(t, ProfileErrors(profile(t, "00000000T", `{"valor": "x", "estado": "documentado", "verificado_el": "2026-10-18"}`)), []string{"perfil-fiscal.json: roi sin evidencia mínima"})
}

func TestUltimoIVAPresentadoExigeRegistroYJustificante(t *testing.T) {
	check(t, StateErrors(doc(t, `{"iva": {"estado": "presentado_verificado", "registro": "G88", "fuentes": ["registro_iva"]}}`), sources), nil)
	check(t, StateErrors(doc(t, `{"iva": {"estado": "presentado_verificado", "fuentes": ["renta_2025"]}}`), sources),
		[]string{"estado-fiscal.json: último IVA sin registro/justificante"})
}

func TestArchivosObligatorios(t *testing.T) {
	check(t, RequiredErrors(map[string]bool{"perfil-fiscal.json": true, "estado-fiscal.json": true, "fuentes.json": true}), []string{"Falta plantillas/declaracion.json"})
}

func TestOriginalesSinJSONPorCarpeta(t *testing.T) {
	files := []string{"facturas-compra/a.pdf", "facturas-compra/.DS_Store", "originales/smb/Zetesis/b.pdf",
		"originales/bizkaia/España.pdf", "originales/holded/c.pdf"}
	linked := []string{"originales/holded/c.pdf", "originales/bizkaia/España.pdf"}
	got := PendingOriginals(files, linked)
	if !reflect.DeepEqual(got, map[string]int{"facturas-compra": 1, "originales/smb": 1}) {
		t.Errorf("%v", got)
	}
}
