package modelo349_test

import (
	"encoding/csv"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func TestNIFPorPaisFrenteAlModuloBILA(t *testing.T) {
	f, err := os.Open("testdata/nif-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		want, err := strconv.ParseBool(fila[2])
		if err != nil {
			t.Fatal(err)
		}
		if got := modelo349.NIFComunitarioValido(fila[0], fila[1]); got != want {
			t.Errorf("%s%s: Go=%v BILA=%v", fila[0], fila[1], got, want)
		}
	}
}

func TestNIFDeclaranteFrenteABILA(t *testing.T) {
	f, err := os.Open("testdata/nif-declarante-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		want, err := strconv.ParseBool(fila[1])
		if err != nil {
			t.Fatal(err)
		}
		d := declaracionValida()
		d.Declarante.NIF = fila[0]
		got := !contiene(modelo349.Validar(d), "nif_declarante")
		if got != want {
			t.Errorf("%s: Go=%v BILA=%v", fila[0], got, want)
		}
	}
}

func TestNombreDeclaranteSegunNIFFrenteABILA(t *testing.T) {
	f, err := os.Open("testdata/nombre-declarante-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		d := declaracionValida()
		d.Declarante.NIF = fila[0]
		d.Declarante.NombreCompleto = fila[1]
		got := contiene(modelo349.Validar(d), "nombre_segun_nif")
		want := fila[2] != "0"
		if got != want {
			t.Errorf("%s %q: Go inválido=%v, BILA código=%s", fila[0], fila[1], got, fila[2])
		}
	}
}

func TestClavesHistoricasDeRectificacionFrenteABILA(t *testing.T) {
	f, err := os.Open("testdata/claves-historicas-rectificacion-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		d := declaracionValida()
		d.Periodo = "2T"
		ejer, err := strconv.Atoi(fila[1])
		if err != nil {
			t.Fatal(err)
		}
		r := modelo349.Rectificacion{Ejercicio: ejer, Periodo: fila[2], Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true}
		r.Original.Clave = fila[0]
		r.Rectificada.Clave = fila[0]
		r.Rectificada.Base++
		d.Rectificaciones = []modelo349.Rectificacion{r}
		got := contiene(modelo349.Validar(d), "clave_ejercicio")
		want := fila[3] != "0"
		if got != want {
			t.Errorf("%s/%s/%s: Go inválido=%v, BILA errores=%s", fila[0], fila[1], fila[2], got, fila[3])
		}
	}
}

func TestComparacionDePeriodosFrenteABILA(t *testing.T) {
	f, err := os.Open("testdata/periodos-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		d := declaracionValida()
		d.Periodo = fila[0]
		if d.Periodo == "2B" {
			d.CambioPeriodo = "X"
		}
		r := modelo349.Rectificacion{Ejercicio: 2026, Periodo: fila[1], Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true}
		r.Rectificada.Base = 1
		d.Rectificaciones = []modelo349.Rectificacion{r}
		got := contiene(modelo349.Validar(d), "periodo_rectificacion")
		want := fila[2] != "ANTERIOR"
		if got != want {
			t.Errorf("%s/%s: Go inválido=%v, Java %s", fila[0], fila[1], got, fila[2])
		}
	}
}

func declaracionValida() modelo349.Declaracion {
	return modelo349.Declaracion{
		Ejercicio: 2026, Periodo: "1T",
		Declarante:  modelo349.Declarante{NIF: "12345678Z", NombreCompleto: "Titular Ejemplo Segundo"},
		Operaciones: []modelo349.Operacion{{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "Entreprise"}, Clave: "A", Base: 12345}},
	}
}

func TestCalcularTotalesIncluyeBaseRectificada(t *testing.T) {
	d := declaracionValida()
	d.Operaciones = append(d.Operaciones, modelo349.Operacion{Operador: modelo349.Operador{Pais: "DE", NIF: "123456789", Nombre: "Firma"}, Clave: "S", Base: 300})
	d.Rectificaciones = []modelo349.Rectificacion{{Ejercicio: 2025, Periodo: "4T", Original: modelo349.Operacion{Base: 1500}, Rectificada: modelo349.Operacion{Base: 1800}, PorImporte: true}}
	got, err := modelo349.CalcularTotales(d)
	if err != nil {
		t.Fatal(err)
	}
	if got.NumeroOperaciones != 2 || got.BaseOperaciones != 12645 || got.NumeroRectificaciones != 1 || got.BaseRectificaciones != 1800 {
		t.Fatalf("totales del original: %+v", got)
	}
}

func TestValidarRectificacionSoloImporteYPeriodoAnterior(t *testing.T) {
	d := declaracionValida()
	d.Rectificaciones = []modelo349.Rectificacion{{Ejercicio: 2026, Periodo: "1T", Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true, PorOtrosDatos: true}}
	got := modelo349.Validar(d)
	for _, code := range []string{"periodo_rectificacion", "sin_cambios"} {
		if !contiene(got, code) {
			t.Errorf("falta %s: %+v", code, got)
		}
	}
}

func TestValidarSustitutoExclusivoClaveC(t *testing.T) {
	d := declaracionValida()
	d.Operaciones[0].Sustituto = &modelo349.Operador{Pais: "FR", NIF: "98765432109", Nombre: "Otro"}
	if !contiene(modelo349.Validar(d), "sustituto_no_permitido") {
		t.Fatal("se aceptó sustituto fuera de C")
	}
	d.Operaciones[0].Clave = "C"
	d.Operaciones[0].Sustituto = nil
	if !contiene(modelo349.Validar(d), "sustituto_obligatorio") {
		t.Fatal("se aceptó C sin sustituto")
	}
}

func TestValidarPeriodoBimestralYRechazarAnual2026(t *testing.T) {
	d := declaracionValida()
	d.Periodo = "2B"
	d.CambioPeriodo = "X"
	if contiene(modelo349.Validar(d), "periodo") {
		t.Fatal("2B con marca X pertenece al catálogo MBT")
	}
	d.CambioPeriodo = ""
	if !contiene(modelo349.Validar(d), "cambio_periodo") {
		t.Fatal("2B requiere marca de cambio")
	}
	d.CambioPeriodo = "X"
	d.Periodo = "0A"
	if !contiene(modelo349.Validar(d), "periodo") {
		t.Fatal("0A no corresponde a 2026")
	}
}

func TestBimestreDosIncluyeEneroAlCompararRectificacion(t *testing.T) {
	d := declaracionValida()
	d.Periodo = "2B"
	d.CambioPeriodo = "X"
	d.Rectificaciones = []modelo349.Rectificacion{{Ejercicio: 2026, Periodo: "1M", Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true}}
	if !contiene(modelo349.Validar(d), "periodo_rectificacion") {
		t.Fatal("1M está contenido en 2B, no es un período anterior")
	}
}

func TestNIFFrancesConVectoresAceptadosYRechazadosPorBILA(t *testing.T) {
	for _, tc := range []struct {
		nif    string
		valido bool
	}{
		{"11123456782", true}, {"15345678901", true}, {"12345678901", false},
		{"AB12CD34EF5", false}, {"12000000000", false},
	} {
		if got := modelo349.NIFComunitarioValido("FR", tc.nif); got != tc.valido {
			t.Errorf("FR%s: válido=%v, quería %v", tc.nif, got, tc.valido)
		}
	}
}

func TestNIFHolandesAdmiteLaRamaModulo97DelOriginal(t *testing.T) {
	if !modelo349.NIFComunitarioValido("NL", "AB1234567C31") {
		t.Fatal("el original admite NL con módulo 97 igual a uno")
	}
	if modelo349.NIFComunitarioValido("NL", "AB1234567C32") {
		t.Fatal("módulo 97 distinto de uno")
	}
}

func TestValidarClavesYBasesDelCatalogo2026(t *testing.T) {
	for _, clave := range []string{"A", "E", "H", "I", "M", "S", "T", "R", "D"} {
		d := declaracionValida()
		d.Operaciones[0].Clave = clave
		d.Operaciones[0].Operador.NIF = "11123456782"
		if tieneCampo(modelo349.Validar(d), "operaciones[0].clave") {
			t.Errorf("clave %s rechazada", clave)
		}
	}
	d := declaracionValida()
	d.Operaciones[0].Clave = "Z"
	if !contiene(modelo349.Validar(d), "clave") {
		t.Fatal("clave desconocida aceptada")
	}
	d.Operaciones[0].Clave = "A"
	d.Operaciones[0].Base = -1
	if !contiene(modelo349.Validar(d), "base_negativa") {
		t.Fatal("base negativa aceptada")
	}
}

func TestValidarPaisYClaveSinDistinguirMayusculas(t *testing.T) {
	d := declaracionValida()
	d.Operaciones[0].Operador.Pais = "fr"
	d.Operaciones[0].Clave = "a"
	got := modelo349.Validar(d)
	if contiene(got, "pais") || contiene(got, "clave") || contiene(got, "nif_comunitario") {
		t.Fatalf("original compara país y clave sin distinguir mayúsculas: %+v", got)
	}
}

func TestValidarDuplicadoPorPaisNIFClavePeroPermitirOtraClave(t *testing.T) {
	d := declaracionValida()
	d.Operaciones[0].Operador.NIF = "11123456782"
	d.Operaciones = append(d.Operaciones, d.Operaciones[0])
	if !contiene(modelo349.Validar(d), "duplicada") {
		t.Fatal("duplicado de la clave primaria aceptado")
	}
	d.Operaciones[1].Clave = "I"
	if contiene(modelo349.Validar(d), "duplicada") {
		t.Fatal("dos claves distintas deben coexistir")
	}
}

func TestValidarOtrosDatosSinCambioYBaseCero(t *testing.T) {
	d := declaracionValida()
	d.Rectificaciones = []modelo349.Rectificacion{{
		Ejercicio: 2025, Periodo: "4T", Original: d.Operaciones[0],
		Rectificada: d.Operaciones[0], PorOtrosDatos: true,
		BaseRectificada: modelo349.Importe{Centimos: 0, Presente: true},
	}}
	got := modelo349.Validar(d)
	if !contiene(got, "base_rectificada_cero") || !contiene(got, "solo_cambia_importe") {
		t.Fatalf("faltan reglas de rectificación de otros datos: %+v", got)
	}
}

func TestTotalRectificacionesCuentaDosRegistrosSiCambianOtrosDatos(t *testing.T) {
	d := declaracionValida()
	d.Rectificaciones = []modelo349.Rectificacion{{
		Ejercicio: 2025, Periodo: "4T", Original: d.Operaciones[0],
		Rectificada: d.Operaciones[0], PorImporte: true, PorOtrosDatos: true,
		BaseRectificada: modelo349.Importe{Centimos: 700, Presente: true},
	}}
	got, err := modelo349.CalcularTotales(d)
	if err != nil {
		t.Fatal(err)
	}
	if got.NumeroRectificaciones != 2 || got.BaseRectificaciones != 700 {
		t.Fatalf("totales de presentación para otros datos: %+v", got)
	}
}

func TestValidarTotalesPresentesFrenteAlDetalle(t *testing.T) {
	d := declaracionValida()
	d.TotalesPresentes = true
	d.Totales = modelo349.Totales{NumeroOperaciones: 1, BaseOperaciones: 12344}
	if !contiene(modelo349.Validar(d), "totales") {
		t.Fatal("total de cabecera distinto del detalle aceptado")
	}
	d, err := modelo349.Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if contiene(modelo349.Validar(d), "totales") {
		t.Fatal("totales calculados rechazados")
	}
}

func TestValidarDosRepresentacionesDeBaseRectificada(t *testing.T) {
	d := declaracionValida()
	d.Rectificaciones = []modelo349.Rectificacion{{Ejercicio: 2025, Periodo: "4T", Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true, BaseRectificada: modelo349.Importe{Centimos: 200, Presente: true}}}
	if !contiene(modelo349.Validar(d), "base_rectificada_incoherente") {
		t.Fatal("dos valores distintos de la misma base")
	}
}

func TestCalcularTotalesRechazaTotalNoRepresentableEnCabecera(t *testing.T) {
	d := declaracionValida()
	d.Operaciones = []modelo349.Operacion{{Base: 999_999_999_999_999}, {Base: 1}}
	if _, err := modelo349.CalcularTotales(d); err == nil {
		t.Fatal("total de más de quince cifras aceptado")
	}
	if !contiene(modelo349.Validar(d), "totales_desbordados") {
		t.Fatal("Validar no informa el total fuera de rango")
	}
}

func TestRectificacionExigeTipoYRespetaFronteraDeCuatroEjercicios(t *testing.T) {
	d := declaracionValida()
	d.Periodo = "2T"
	r := modelo349.Rectificacion{Ejercicio: 2022, Periodo: "1T", Original: d.Operaciones[0], Rectificada: d.Operaciones[0]}
	r.Rectificada.Base = 1
	d.Rectificaciones = []modelo349.Rectificacion{r}
	got := modelo349.Validar(d)
	if !contiene(got, "tipo_rectificacion") || !contiene(got, "periodo_prescrito") {
		t.Fatalf("falta tipo o prescripción: %+v", got)
	}
	d.Rectificaciones[0].PorImporte = true
	d.Rectificaciones[0].Periodo = "2T"
	got = modelo349.Validar(d)
	if contiene(got, "tipo_rectificacion") || contiene(got, "periodo_prescrito") {
		t.Fatalf("rectificación 2T/2022 permitida: %+v", got)
	}
}

func TestRectificacionDeImporteAdmiteBaseNuevaCero(t *testing.T) {
	d := declaracionValida()
	d.Rectificaciones = []modelo349.Rectificacion{{Ejercicio: 2025, Periodo: "4T", Original: d.Operaciones[0], Rectificada: modelo349.Operacion{Operador: d.Operaciones[0].Operador, Clave: "A"}, PorImporte: true, BaseRectificada: modelo349.Importe{Centimos: 0, Presente: true}}}
	got := modelo349.Validar(d)
	for _, c := range []string{"base_cero", "base_rectificada_cero", "sin_cambios", "tipo_rectificacion"} {
		if contiene(got, c) {
			t.Fatalf("baja completa de importe rechazada por %s: %+v", c, got)
		}
	}
}

func TestReglasDeNegocioContraEnsayoJavaDirecto(t *testing.T) {
	operaciones, err := os.Open("testdata/negocio-operacion-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer operaciones.Close()
	lectorOperaciones := csv.NewReader(operaciones)
	lectorOperaciones.FieldsPerRecord = -1
	filas, err := lectorOperaciones.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		caso := fila[0]
		if caso == "base_negativa" {
			continue
		}
		d := declaracionValida()
		d.Operaciones[0].Base = 15000
		if len(caso) == 1 {
			d.Operaciones[0].Clave = caso
		}
		switch caso {
		case "C", "C_mismo_nif", "A_con_sustituto":
			d.Operaciones[0].Sustituto = &modelo349.Operador{Pais: "FR", NIF: "15345678901", Nombre: "SUSTITUTO PRUEBA"}
			if caso == "C_mismo_nif" {
				d.Operaciones[0].Clave = "C"
				d.Operaciones[0].Sustituto.NIF = d.Operaciones[0].Operador.NIF
			}
		case "C_sin_sustituto":
			d.Operaciones[0].Clave = "C"
		case "GB_2026":
			d.Operaciones[0].Operador.Pais = "GB"
			d.Operaciones[0].Operador.NIF = "GD000"
		case "XI_servicio":
			d.Operaciones[0].Clave = "I"
			d.Operaciones[0].Operador.Pais = "XI"
			d.Operaciones[0].Operador.NIF = "GD000"
		case "base_cero":
			d.Operaciones[0].Base = 0
		case "I_2009", "I_2010", "H_2011_1T", "H_2011_3T", "R_2019", "R_2020":
			partes := strings.Split(caso, "_")
			d.Operaciones[0].Clave = partes[0]
			d.Ejercicio, _ = strconv.Atoi(partes[1])
			if len(partes) > 2 {
				d.Periodo = partes[2]
			} else {
				d.Periodo = "1T"
			}
		}
		got := modelo349.Validar(d)
		wantError := len(fila) > 1
		hasError := false
		for _, e := range got {
			if strings.HasPrefix(e.Campo, "operaciones[0]") {
				hasError = true
				break
			}
		}
		if hasError != wantError {
			t.Errorf("%s: Go incidencias=%+v, BILA=%v", caso, got, fila)
		}
	}

	rectificaciones, err := os.Open("testdata/negocio-rectificacion-bila.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer rectificaciones.Close()
	lectorRectificaciones := csv.NewReader(rectificaciones)
	lectorRectificaciones.FieldsPerRecord = -1
	filas, err = lectorRectificaciones.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas {
		caso := fila[0]
		d := declaracionValida()
		d.Periodo = "2T"
		r := modelo349.Rectificacion{Ejercicio: 2025, Periodo: "4T", Original: d.Operaciones[0], Rectificada: d.Operaciones[0], PorImporte: true}
		r.Original.Base = 15000
		r.Rectificada.Base = 20000
		switch caso {
		case "sin_cambios":
			r.Rectificada.Base = 15000
		case "otros_solo_importe":
			r.PorImporte = false
			r.PorOtrosDatos = true
		case "otros_nombre":
			r.PorImporte = false
			r.PorOtrosDatos = true
			r.Rectificada.Operador.Nombre = "NOMBRE NUEVO"
		case "otros_base_cero":
			r.PorImporte = false
			r.PorOtrosDatos = true
			r.Rectificada.Base = 0
		case "cuatro_anos_fuera":
			r.Ejercicio = 2022
			r.Periodo = "1T"
		case "cuatro_anos_dentro":
			r.Ejercicio = 2022
			r.Periodo = "4T"
		case "mismo_periodo":
			r.Ejercicio = 2026
			r.Periodo = "2T"
		case "sin_flags":
			r.PorImporte = false
		case "ambos_flags":
			r.PorOtrosDatos = true
		}
		d.Rectificaciones = []modelo349.Rectificacion{r}
		got := modelo349.Validar(d)
		hasError := false
		for _, e := range got {
			if strings.HasPrefix(e.Campo, "rectificaciones[") {
				hasError = true
				break
			}
		}
		if hasError != (len(fila) > 1) {
			t.Errorf("%s: Go incidencias=%+v, BILA=%v", caso, got, fila)
		}
	}
}

func TestClaveCValidaOperadorSustitutoYDetectaCoincidencia(t *testing.T) {
	d := declaracionValida()
	d.Operaciones[0].Clave = "C"
	d.Operaciones[0].Sustituto = &modelo349.Operador{Pais: "FR", NIF: "15345678901", Nombre: "Sociedad Nueva"}
	got := modelo349.Validar(d)
	for _, c := range []string{"sustituto_obligatorio", "pais_sustituto", "nif_sustituto", "nif_comunitario"} {
		if contiene(got, c) {
			t.Fatalf("C válida rechazada por %s: %+v", c, got)
		}
	}
	d.Operaciones[0].Sustituto.NIF = d.Operaciones[0].Operador.NIF
	if !contiene(modelo349.Validar(d), "nif_sustituto") {
		t.Fatal("sustituto igual al operador aceptado")
	}
}

func TestValidarLongitudesYContacto(t *testing.T) {
	d := declaracionValida()
	d.Declarante.NombreCompleto = "Nombre muy largo que excede los cuarenta caracteres permitidos"
	d.Declarante.Telefono = "123"
	d.Declarante.Contacto = &modelo349.Persona{Correo: "direccion-sin-arroba", Telefono: "abc"}
	got := modelo349.Validar(d)
	for _, code := range []string{"nombre_declarante_largo", "telefono", "correo"} {
		if !contiene(got, code) {
			t.Errorf("falta %s: %+v", code, got)
		}
	}
}

func TestValidarLimiteBaseDeRegistro(t *testing.T) {
	d := declaracionValida()
	d.Operaciones[0].Base = 999_999_999_999_999
	if contiene(modelo349.Validar(d), "base_fuera_de_rango") {
		t.Fatal("límite oficial 9999999999999,99 rechazado")
	}
	d.Operaciones[0].Base = 1_000_000_000_000_000
	if !contiene(modelo349.Validar(d), "base_fuera_de_rango") {
		t.Fatal("base mayor que límite del original aceptada")
	}
	d.Operaciones[0].Base = 0
	if !contiene(modelo349.Validar(d), "base_cero") {
		t.Fatal("operación con base cero aceptada")
	}
}

func TestValidarIdentidadDelDeclaranteEnSustitutiva(t *testing.T) {
	d := declaracionValida()
	d.Declarante.NIF = "12345678A"
	d.Modalidad = modelo349.Modalidad{Sustitutiva: true}
	got := modelo349.Validar(d)
	if !contiene(got, "nif_declarante") {
		t.Fatalf("faltan controles de cabecera: %+v", got)
	}
	d.Declarante.NIF = "12345678Z"
	d.Modalidad.NumeroAnterior = "3492601000001"
	got = modelo349.Validar(d)
	if contiene(got, "nif_declarante") {
		t.Fatalf("cabecera válida rechazada: %+v", got)
	}
}

func tieneCampo(in []modelo349.Incidencia, campo string) bool {
	for _, x := range in {
		if x.Campo == campo {
			return true
		}
	}
	return false
}

func contiene(in []modelo349.Incidencia, code string) bool {
	for _, x := range in {
		if x.Codigo == code {
			return true
		}
	}
	return false
}

func TestNIFChecoNoConsultaElRelojParaElAnioDeNacimiento(t *testing.T) {
	if !modelo349.NIFComunitarioValido("CZ", "2601150002") {
		t.Fatal("rechaza un número checo de 10 dígitos nacido en el ejercicio del modelo")
	}
	if modelo349.NIFComunitarioValido("CZ", "2701150001") {
		t.Fatal("acepta un número checo con año de nacimiento posterior al ejercicio del modelo")
	}
	if modelo349.NIFComunitarioValido("CZ", "2601150003") {
		t.Fatal("acepta un número checo con dígito de control erróneo")
	}
}
