package lroe

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	EsquemaAltaBienes      = "LROE_PF_140_3_1_Bienes_Alta_AltaModifPeticion_V1_0_1.xsd"
	EsquemaRespuestaBienes = "LROE_PF_140_3_Bienes_AltaModifRespuesta_V1_0_1.xsd"
)

// AltaBien es el alta de un bien afecto o de inversión en el subcapítulo 3.1. Se identifica por su referencia, la
// misma que llevan las líneas del 2.1 que lo adquieren. Los datos del bien van siempre como «otro» (DatosBien/Otro),
// que admite los tipos G, H, I, J, K, L, M y O; la amortización acumulada no se informa, así que el inicio de
// utilización, si lo hay, es del propio ejercicio.
type AltaBien struct {
	Referencia              string `json:"referencia"`
	InversionIVA            string `json:"inversion_iva"`
	FechaOperacion          string `json:"fecha_operacion"`
	FechaInicioUtilizacion  string `json:"fecha_inicio_utilizacion,omitempty"`
	Titulo                  string `json:"titulo"`
	TipoBien                string `json:"tipo_bien"`
	Descripcion             string `json:"descripcion"`
	Epigrafe                string `json:"epigrafe"`
	PorcentajeAfectacion    string `json:"porcentaje_afectacion,omitempty"`
	ValorAmortizableInicial string `json:"valor_amortizable_inicial,omitempty"`
	SistemaAmortizacion     string `json:"sistema_amortizacion,omitempty"`
}

// ID es la clave del bien en el LROE, precedida del subcapítulo.
func (b AltaBien) ID() string { return BienesAlta.Codigo + "|" + b.Referencia }

var (
	porcentaje = regexp.MustCompile(`^\d{1,3}\.\d{2}$`)
	tiposOtro  = "GHIJKLMO"
)

// Validar comprueba las reglas de Batuz del alta de bienes (Batuz_LROE_Validaciones_Errores_V1_0_13, 3.2.4.1) que
// dependen de lo que se informa.
func (b AltaBien) Validar(ejercicio string) error {
	operacion := isoDay.FindStringSubmatch(b.FechaOperacion)
	inicio := isoDay.FindStringSubmatch(b.FechaInicioUtilizacion)
	switch {
	case b.Referencia == "" || utf8.RuneCountInString(b.Referencia) > 10:
		return fmt.Errorf("Referencia %q: de 1 a 10 caracteres", b.Referencia)
	case b.InversionIVA != "S" && b.InversionIVA != "N":
		return fmt.Errorf("InversionIVA %q: S o N", b.InversionIVA)
	case operacion == nil:
		return fmt.Errorf("fecha de operación %q no es aaaa-mm-dd", b.FechaOperacion)
	case operacion[1] > ejercicio:
		return fmt.Errorf("B4_2000160: la fecha de operación %s es posterior al ejercicio %s", b.FechaOperacion, ejercicio)
	case b.FechaInicioUtilizacion != "" && inicio == nil:
		return fmt.Errorf("fecha de inicio de utilización %q no es aaaa-mm-dd", b.FechaInicioUtilizacion)
	case inicio != nil && b.FechaInicioUtilizacion < b.FechaOperacion:
		return fmt.Errorf("B4_2000161: el inicio de utilización %s es anterior a la operación %s", b.FechaInicioUtilizacion, b.FechaOperacion)
	case inicio != nil && inicio[1] != ejercicio:
		return fmt.Errorf("inicio de utilización en %s: un inicio anterior al ejercicio %s exige amortización acumulada, que no se informa", inicio[1], ejercicio)
	case descripciones()["TituloEnum"][b.Titulo] == "":
		return fmt.Errorf("Titulo %q no está en TituloEnum", b.Titulo)
	case b.InversionIVA == "S" && b.Titulo == "A":
		return fmt.Errorf("B4_2000162: un bien de inversión del IVA no puede ser de alquiler")
	case b.TipoBien == "" || len(b.TipoBien) != 1 || !strings.Contains(tiposOtro, b.TipoBien):
		return fmt.Errorf("B4_2000167: el tipo de bien %q no admite datos de «otro» (G, H, I, J, K, L, M u O)", b.TipoBien)
	case b.InversionIVA == "S" && b.TipoBien == "K":
		return fmt.Errorf("B4_2000163: un bien de inversión del IVA no puede ser inmovilizado intangible")
	case b.Descripcion == "" || utf8.RuneCountInString(b.Descripcion) > 50:
		return fmt.Errorf("Descripcion %q: de 1 a 50 caracteres", b.Descripcion)
	case !epigrafe.MatchString(b.Epigrafe):
		return fmt.Errorf("Epigrafe %q: hasta 7 cifras", b.Epigrafe)
	case b.PorcentajeAfectacion != "" && (!porcentaje.MatchString(b.PorcentajeAfectacion) || centimos(b.PorcentajeAfectacion) > 10000):
		return fmt.Errorf("PorcentajeAfectacion %q: de 0.00 a 100.00", b.PorcentajeAfectacion)
	case b.ValorAmortizableInicial != "" && !importe.MatchString(b.ValorAmortizableInicial):
		return fmt.Errorf("ValorAmortizableInicial %q no es un importe con punto y dos decimales", b.ValorAmortizableInicial)
	case centimos(b.ValorAmortizableInicial) != 0 && b.Titulo == "A":
		return fmt.Errorf("B4_2000183: un bien en alquiler no tiene valor amortizable")
	case centimos(b.ValorAmortizableInicial) != 0 && b.FechaInicioUtilizacion == "":
		return fmt.Errorf("B4_2000184: el valor amortizable exige la fecha de inicio de utilización")
	case b.ValorAmortizableInicial != "" && b.PorcentajeAfectacion == "":
		return fmt.Errorf("B4_2000182: el valor amortizable exige el porcentaje de afectación")
	case b.ValorAmortizableInicial != "" && b.SistemaAmortizacion == "":
		return fmt.Errorf("B4_2000187: el valor amortizable exige el sistema de amortización")
	case b.ValorAmortizableInicial == "" && b.SistemaAmortizacion != "":
		return fmt.Errorf("B4_2000188: sin valor amortizable no se informa el sistema de amortización")
	case b.SistemaAmortizacion != "" && descripciones()["SistemaAmortizacionEnum"][b.SistemaAmortizacion] == "":
		return fmt.Errorf("SistemaAmortizacion %q no está en SistemaAmortizacionEnum", b.SistemaAmortizacion)
	}
	return nil
}

func header(b *bytes.Buffer, o Obligado, s Subcapitulo, operacion, ejercicio string) {
	fmt.Fprintf(b, "<Cabecera><Modelo>140</Modelo><Capitulo>%s</Capitulo><Subcapitulo>%s</Subcapitulo>", s.Capitulo, s.Codigo)
	fmt.Fprintf(b, "<Operacion>%s</Operacion><Version>1.0</Version><Ejercicio>%s</Ejercicio>", operacion, escape(ejercicio))
	fmt.Fprintf(b, "<ObligadoTributario><NIF>%s</NIF><ApellidosNombreRazonSocial>%s</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>",
		escape(o.NIF), escape(o.NombreCompleto()))
}

// EscribirAltaBienes es la petición de alta (A00) de bienes afectos o de inversión del 3.1 de un ejercicio.
func EscribirAltaBienes(o Obligado, ejercicio string, bienes []AltaBien) ([]byte, error) {
	if len(bienes) == 0 || len(bienes) > 10000 {
		return nil, fmt.Errorf("%d bienes: una petición lleva de 1 a 10.000", len(bienes))
	}
	vistos := map[string]bool{}
	for i, bien := range bienes {
		if err := bien.Validar(ejercicio); err != nil {
			return nil, fmt.Errorf("bien %d (%s): %w", i+1, bien.Referencia, err)
		}
		if vistos[bien.Referencia] {
			return nil, fmt.Errorf("bien %d: referencia %s repetida", i+1, bien.Referencia)
		}
		vistos[bien.Referencia] = true
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfbaamp:LROEPF140BienesAltaAltaModifPeticion xmlns:lrpfbaamp="%s%s">`, esquemas, EsquemaAltaBienes)
	header(&b, o, BienesAlta, Alta, ejercicio)
	b.WriteString("<BienesAlta>")
	campo := func(nombre, valor string) {
		if valor != "" {
			fmt.Fprintf(&b, "<%s>%s</%s>", nombre, escape(valor), nombre)
		}
	}
	for _, bien := range bienes {
		b.WriteString("<BienAlta>")
		campo("ReferenciaBien", bien.Referencia)
		campo("MarcaBienInversionEfectosIVA", bien.InversionIVA)
		campo("FechaOperacion", serviceDay(bien.FechaOperacion))
		if bien.FechaInicioUtilizacion != "" {
			campo("FechaInicioUtilizacion", serviceDay(bien.FechaInicioUtilizacion))
		}
		campo("Titulo", bien.Titulo)
		campo("TipoBien", bien.TipoBien)
		fmt.Fprintf(&b, "<DatosBien><Otro><DescripcionAdicional>%s</DescripcionAdicional></Otro></DatosBien>", escape(bien.Descripcion))
		campo("Epigrafe", bien.Epigrafe)
		campo("PorcentajeAfectacion", bien.PorcentajeAfectacion)
		campo("ValorAmortizableInicial", bien.ValorAmortizableInicial)
		campo("SistemaAmortizacion", bien.SistemaAmortizacion)
		b.WriteString("</BienAlta>")
	}
	b.WriteString("</BienesAlta></lrpfbaamp:LROEPF140BienesAltaAltaModifPeticion>")
	return b.Bytes(), nil
}

// LeerRespuestaBienes lee la respuesta de un alta o modificación del capítulo 3, con cada bien por su clave.
func LeerRespuestaBienes(data []byte) (Presentacion, []Resultado, error) {
	root, err := parse(data)
	if err != nil {
		return Presentacion{}, nil, err
	}
	if root.nombre != "LROEPF140BienesAltaModifRespuesta" {
		return Presentacion{}, nil, fmt.Errorf("la respuesta es %s y no es de escritura de bienes", root.nombre)
	}
	var presentation Presentacion
	if match := timestamp.FindStringSubmatch(root.texto("DatosPresentacion/FechaPresentacion")); match != nil {
		presentation.Fecha = match[3] + "-" + match[2] + "-" + match[1] + "T" + match[4]
	}
	presentation.NIF = root.texto("DatosPresentacion/NIFPresentador")
	var results []Resultado
	for _, record := range root.hijo("Registros").todos("Registro") {
		results = append(results, Resultado{ID: BienesAlta.Codigo + "|" + record.texto("IDBien/ReferenciaBien"),
			Estado: record.texto("SituacionRegistro/EstadoRegistro"), Codigo: record.texto("SituacionRegistro/CodigoErrorRegistro"),
			Descripcion: record.texto("SituacionRegistro/DescripcionErrorRegistroES")})
	}
	return presentation, results, nil
}

// BienAnotado es un alta de bien tal como la tiene el LROE en el 3.1.
type BienAnotado struct {
	Clave  string
	Estado string
	datos  *nodo
}

// LeerBienesAnotados lee las páginas de una consulta del 3.1 con cada alta entera.
func LeerBienesAnotados(paginas ...[]byte) ([]BienAnotado, error) {
	var bienes []BienAnotado
	for i, pagina := range paginas {
		root, err := parse(pagina)
		if err != nil {
			return nil, fmt.Errorf("página %d: %w", i+1, err)
		}
		if root.nombre != BienesAlta.respuesta {
			return nil, fmt.Errorf("página %d es %s y no una consulta del 3.1", i+1, root.nombre)
		}
		for j, record := range root.camino("BienesAlta").todos("BienAlta") {
			datos := record.hijo("DatosBienAlta")
			if datos == nil {
				return nil, fmt.Errorf("página %d, bien %d sin DatosBienAlta", i+1, j+1)
			}
			bienes = append(bienes, BienAnotado{Clave: BienesAlta.Codigo + "|" + datos.texto("ReferenciaBien"),
				Estado: record.texto("SituacionRegistro/EstadoRegistro"), datos: datos})
		}
	}
	return bienes, nil
}

// VerificarAltaBienes compara cada bien de una petición de alta con lo que una consulta posterior dice que está
// anotado: tiene que estar, Correcto y sin ninguna diferencia.
func VerificarAltaBienes(peticion []byte, anotados []BienAnotado) ([]Discrepancia, error) {
	root, err := parse(peticion)
	if err != nil {
		return nil, err
	}
	if root.nombre != "LROEPF140BienesAltaAltaModifPeticion" {
		return nil, fmt.Errorf("la petición es %s y no es un alta de bienes", root.nombre)
	}
	porClave := map[string]BienAnotado{}
	for _, b := range anotados {
		porClave[b.Clave] = b
	}
	var discrepancias []Discrepancia
	for _, enviado := range root.camino("BienesAlta").todos("BienAlta") {
		clave := BienesAlta.Codigo + "|" + enviado.texto("ReferenciaBien")
		anotado, ok := porClave[clave]
		if !ok {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "no está en el LROE"})
			continue
		}
		var detalles []string
		if anotado.Estado != "Correcto" {
			detalles = append(detalles, "está "+anotado.Estado)
		}
		for _, c := range diferencias(enviado, anotado.datos) {
			detalles = append(detalles, fmt.Sprintf("%s: enviado %q, anotado %q", c.Campo, c.Antes, c.Despues))
		}
		if len(detalles) > 0 {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: strings.Join(detalles, "; ")})
		}
	}
	return discrepancias, nil
}
