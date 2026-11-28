package lroe

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	EsquemaAnulacionBienesAlta      = "LROE_PF_140_3_1_Bienes_Alta_AnulacionPeticion_V1_0_0.xsd"
	EsquemaAltaMejoras              = "LROE_PF_140_3_2_Bienes_Mejora_AltaModifPeticion_V1_0_0.xsd"
	EsquemaAnulacionMejoras         = "LROE_PF_140_3_2_Bienes_Mejora_AnulacionPeticion_V1_0_0.xsd"
	EsquemaAltaBajas                = "LROE_PF_140_3_3_Bienes_Baja_AltaModifPeticion_V1_0_1.xsd"
	EsquemaAnulacionBajas           = "LROE_PF_140_3_3_Bienes_Baja_AnulacionPeticion_V1_0_0.xsd"
	EsquemaAltaRegularizacion       = "LROE_PF_140_3_4_Bienes_Regularizacion_AltaModifPeticion_V1_0_1.xsd"
	EsquemaAnulacionRegularizacion  = "LROE_PF_140_3_4_Bienes_Regularizacion_AnulacionPeticion_V1_0_0.xsd"
	EsquemaRespuestaAnulacionBienes = "LROE_PF_140_3_Bienes_AnulacionRespuesta_V1_0_0.xsd"
)

type tipoBienes struct {
	sub                           Subcapitulo
	coleccion, elemento, datos    string
	raizAlta, raizAnulacion       string
	esquemaAlta, esquemaAnulacion string
	orden                         []string
}

func tipoBien(s Subcapitulo) (tipoBienes, error) {
	switch s.Codigo {
	case BienesAlta.Codigo:
		return tipoBienes{BienesAlta, "BienesAlta", "BienAlta", "DatosBienAlta", "LROEPF140BienesAltaAltaModifPeticion", "LROEPF140BienesAltaAnulacionPeticion", EsquemaAltaBienes, EsquemaAnulacionBienesAlta,
			[]string{"ReferenciaBien", "MarcaBienInversionEfectosIVA", "FechaOperacion", "FechaInicioUtilizacion", "Titulo", "TipoBien", "SubTipoBien", "DatosBien", "TerritorioAltaActividad", "Epigrafe", "PorcentajeAfectacion", "PorcentajeAfectacionIVAeIRPF", "ValorAmortizableInicial", "SistemaAmortizacion", "AmortizacionAcumulada31DiciEjercicioAnt"}}, nil
	case BienesMejora.Codigo:
		return tipoBienes{BienesMejora, "BienesMejora", "BienMejora", "DatosBienMejora", "LROEPF140BienesMejoraAltaModifPeticion", "LROEPF140BienesMejoraAnulacionPeticion", EsquemaAltaMejoras, EsquemaAnulacionMejoras,
			[]string{"ReferenciaBien", "ReferenciaBienOriginal", "FechaOperacion", "FechaInicioUtilizacion", "Titulo", "PorcentajeAfectacion", "PorcentajeAfectacionIVAeIRPF", "ValorAmortizableInicial", "SistemaAmortizacion", "AmortizacionAcumulada31DiciEjercicioAnt"}}, nil
	case BienesBaja.Codigo:
		return tipoBienes{BienesBaja, "BienesBaja", "BienBaja", "DatosBienBaja", "LROEPF140BienesBajaAltaModifPeticion", "LROEPF140BienesBajaAnulacionPeticion", EsquemaAltaBajas, EsquemaAnulacionBajas,
			[]string{"ReferenciaBien", "FechaOperacion", "Motivo", "DescripcionMotivoBaja", "IdentiFacturaJustificante", "IDFacturaJustificante", "Renta", "IVA"}}, nil
	case BienesRegularizacion.Codigo:
		return tipoBienes{BienesRegularizacion, "BienesRegularizacionAnual", "BienRegularizacionAnual", "DatosBienRegularizacionAnual", "LROEPF140BienesRegularizacionAltaModifPeticion", "LROEPF140BienesRegularizacionAnulacionPeticion", EsquemaAltaRegularizacion, EsquemaAnulacionRegularizacion,
			[]string{"ReferenciaBien", "ProrrataAnoInicio", "ProrrataAnualDefinitiva", "RegularizacionAnualDeduccion"}}, nil
	}
	return tipoBienes{}, fmt.Errorf("%s no es un subcapítulo de bienes", s.Codigo)
}

// EsquemaBienes devuelve el XSD oficial de la petición para una operación y subcapítulo del 3.x.
func EsquemaBienes(s Subcapitulo, operacion string) (string, error) {
	t, err := tipoBien(s)
	if err != nil {
		return "", err
	}
	switch operacion {
	case Alta, Modificacion:
		return t.esquemaAlta, nil
	case Anulacion:
		return t.esquemaAnulacion, nil
	}
	return "", fmt.Errorf("operación %s no admitida para bienes", operacion)
}

// BienConsultado conserva el registro íntegro de una consulta del 3.x para reescribirlo sin perder campos opcionales.
type BienConsultado struct {
	Clave       string
	Estado      string
	Huella      string
	Subcapitulo string
	Ejercicio   string
	NIF         string
	Operacion   string
	datos       *nodo
}

// Referencia devuelve la identidad inmutable que utiliza Batuz en el capítulo 3.
func (b BienConsultado) Referencia() string {
	if b.datos == nil {
		return ""
	}
	return b.datos.texto("ReferenciaBien")
}

// Campos devuelve las hojas del XML de consulta con fechas ISO y rutas separadas por barras.
func (b BienConsultado) Campos() map[string]string {
	campos := map[string]string{}
	var visitar func(*nodo, string)
	visitar = func(n *nodo, ruta string) {
		for _, h := range n.hijos {
			p := h.nombre
			if ruta != "" {
				p = ruta + "/" + p
			}
			if len(h.hijos) == 0 {
				valor := h.valor
				if h.nombre == "FechaOperacion" || h.nombre == "FechaInicioUtilizacion" || h.nombre == "FechaExpedicionFactura" {
					valor = diaISO(valor)
				}
				campos[p] = valor
			} else {
				visitar(h, p)
			}
		}
	}
	if b.datos != nil {
		visitar(b.datos, "")
	}
	return campos
}

// LeerPeticionesBienes lee la identidad y los campos enviados en una petición A00, M00 o AN0 del capítulo 3.
func LeerPeticionesBienes(peticion []byte) ([]BienConsultado, error) {
	root, err := parse(peticion)
	if err != nil {
		return nil, err
	}
	c := root.hijo("Cabecera")
	if c == nil || c.texto("Modelo") != "140" || c.texto("Capitulo") != "3" || !anyoBien.MatchString(c.texto("Ejercicio")) || c.texto("ObligadoTributario/NIF") == "" {
		return nil, fmt.Errorf("petición de bienes sin identidad de cabecera")
	}
	for _, campo := range []string{"Modelo", "Capitulo", "Subcapitulo", "Operacion", "Version", "Ejercicio", "ObligadoTributario"} {
		if len(c.todos(campo)) != 1 {
			return nil, fmt.Errorf("petición de bienes con %s ausente o repetido", campo)
		}
	}
	if obligado := c.hijo("ObligadoTributario"); obligado == nil || len(obligado.todos("NIF")) != 1 {
		return nil, fmt.Errorf("petición de bienes con NIF ausente o repetido")
	}
	sub := Subcapitulo{Codigo: c.texto("Subcapitulo")}
	t, err := tipoBien(sub)
	if err != nil {
		return nil, err
	}
	op := c.texto("Operacion")
	raiz, elemento := t.raizAlta, t.elemento
	switch op {
	case Alta, Modificacion:
	case Anulacion:
		raiz, elemento = t.raizAnulacion, "Bien"
	default:
		return nil, fmt.Errorf("operación de bienes %q desconocida", op)
	}
	if root.nombre != raiz {
		return nil, fmt.Errorf("la petición es %s y no %s", root.nombre, raiz)
	}
	coleccion := root.hijo(t.coleccion)
	if len(root.todos("Cabecera")) != 1 || len(root.todos(t.coleccion)) != 1 || coleccion == nil || len(coleccion.hijos) == 0 || len(coleccion.hijos) > 10000 {
		return nil, fmt.Errorf("petición de bienes sin registros o demasiado grande")
	}
	vistos := map[string]bool{}
	bienes := make([]BienConsultado, 0, len(coleccion.hijos))
	for _, registro := range coleccion.hijos {
		if registro.nombre != elemento {
			return nil, fmt.Errorf("elemento %s inesperado en petición de bienes", registro.nombre)
		}
		var datos *nodo
		if op == Anulacion {
			id := registro.hijo("IDBien")
			if id == nil || len(id.hijos) != 1 || id.hijos[0].nombre != "ReferenciaBien" || len(registro.hijos) != 1 {
				return nil, fmt.Errorf("identidad de anulación de bien inválida")
			}
			datos = &nodo{nombre: t.elemento, hijos: []*nodo{copiar(id.hijos[0])}}
		} else {
			datos = registro
		}
		referencia := datos.texto("ReferenciaBien")
		clave := sub.Codigo + "|" + referencia
		if referencia == "" || len([]rune(referencia)) > 10 || vistos[clave] {
			return nil, fmt.Errorf("petición repite o no identifica el bien %s", clave)
		}
		vistos[clave] = true
		bienes = append(bienes, BienConsultado{Clave: clave, Subcapitulo: sub.Codigo, Ejercicio: c.texto("Ejercicio"), NIF: c.texto("ObligadoTributario/NIF"), Operacion: op, datos: datos})
	}
	return bienes, nil
}

// LeerBienesConsultados lee registros completos del subcapítulo 3.x, incluidos opcionales y su estado.
func LeerBienesConsultados(s Subcapitulo, paginas ...[]byte) ([]BienConsultado, error) {
	t, err := tipoBien(s)
	if err != nil {
		return nil, err
	}
	if len(paginas) == 0 {
		return nil, fmt.Errorf("sin páginas de consulta del %s", s.Codigo)
	}
	var bienes []BienConsultado
	vistos := map[string]bool{}
	ejercicio, nif, total := "", "", -1
	for i, data := range paginas {
		root, err := parse(data)
		if err != nil {
			return nil, fmt.Errorf("página %d: %w", i+1, err)
		}
		if root.nombre != t.sub.respuesta {
			return nil, fmt.Errorf("página %d es %s, no una consulta del %s", i+1, root.nombre, s.Codigo)
		}
		cabecera := root.hijo("Cabecera")
		if cabecera == nil || cabecera.texto("Modelo") != "140" || cabecera.texto("Capitulo") != "3" || cabecera.texto("Subcapitulo") != s.Codigo || cabecera.texto("Operacion") != "C00" || !anyoBien.MatchString(cabecera.texto("Ejercicio")) || cabecera.texto("ObligadoTributario/NIF") == "" {
			return nil, fmt.Errorf("página %d: cabecera de consulta de bienes inválida", i+1)
		}
		if i == 0 {
			ejercicio, nif = cabecera.texto("Ejercicio"), cabecera.texto("ObligadoTributario/NIF")
		}
		if cabecera.texto("Ejercicio") != ejercicio || cabecera.texto("ObligadoTributario/NIF") != nif {
			return nil, fmt.Errorf("página %d: obligado o ejercicio diferente", i+1)
		}
		resultado := root.hijo("ResultadoConsulta")
		if resultado == nil || resultado.texto("NumPaginaConsulta") != strconv.Itoa(i+1) {
			return nil, fmt.Errorf("página %d: número de consulta incoherente", i+1)
		}
		existen := resultado.texto("ExistenRegistros")
		registros := root.camino(t.coleccion).todos(t.elemento)
		if existen == "N" {
			if len(paginas) != 1 || len(registros) != 0 {
				return nil, fmt.Errorf("página %d: consulta niega los bienes que contiene", i+1)
			}
		} else if existen == "S" {
			paginasTotal, errPaginas := strconv.Atoi(resultado.texto("Paginacion/NumPaginasTotales"))
			registrosTotal, errRegistros := strconv.Atoi(resultado.texto("Paginacion/NumRegistrosTotales"))
			mas := "N"
			if i+1 < len(paginas) {
				mas = "S"
			}
			if errPaginas != nil || errRegistros != nil || paginasTotal != len(paginas) || registrosTotal < 1 || resultado.texto("Paginacion/ExistenMasRegistros") != mas || (total >= 0 && total != registrosTotal) {
				return nil, fmt.Errorf("página %d: paginación incoherente", i+1)
			}
			total = registrosTotal
		} else {
			return nil, fmt.Errorf("página %d: ExistenRegistros inválido", i+1)
		}
		for j, registro := range registros {
			datos := registro.hijo(t.datos)
			if datos == nil || datos.texto("ReferenciaBien") == "" {
				return nil, fmt.Errorf("página %d, registro %d sin referencia", i+1, j+1)
			}
			clave := s.Codigo + "|" + datos.texto("ReferenciaBien")
			if vistos[clave] {
				return nil, fmt.Errorf("la consulta repite el bien %s", clave)
			}
			vistos[clave] = true
			var b bytes.Buffer
			escribirNodo(&b, datos)
			estado := registro.texto("SituacionRegistro/EstadoRegistro")
			huella := sha256.Sum256([]byte(nif + "|" + ejercicio + "|" + estado + "|" + b.String()))
			bienes = append(bienes, BienConsultado{Clave: clave, Estado: estado,
				Huella: fmt.Sprintf("%x", huella), Subcapitulo: s.Codigo, Ejercicio: ejercicio, NIF: nif, datos: datos})
		}
	}
	if total >= 0 && total != len(bienes) {
		return nil, fmt.Errorf("la consulta declara %d bienes y contiene %d", total, len(bienes))
	}
	return bienes, nil
}

// EscribirBienesConsultados escribe A00, M00 o AN0 a partir de registros consultados, manteniendo identidad y opcionales.
func EscribirBienesConsultados(o Obligado, ejercicio string, s Subcapitulo, operacion string, bienes []BienConsultado, cambios map[string]map[string]string) ([]byte, error) {
	t, err := tipoBien(s)
	if err != nil {
		return nil, err
	}
	if operacion != Alta && operacion != Modificacion && operacion != Anulacion {
		return nil, fmt.Errorf("operación %s no admitida", operacion)
	}
	if len(bienes) == 0 || len(bienes) > 10000 {
		return nil, fmt.Errorf("%d bienes: una petición lleva de 1 a 10.000", len(bienes))
	}
	if operacion != Modificacion && len(cambios) != 0 {
		return nil, fmt.Errorf("los cambios solo se admiten en M00")
	}
	vistos := map[string]bool{}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	raiz, esquema := t.raizAlta, t.esquemaAlta
	if operacion == Anulacion {
		raiz, esquema = t.raizAnulacion, t.esquemaAnulacion
	}
	fmt.Fprintf(&b, `<b:%s xmlns:b="%s%s">`, raiz, esquemas, esquema)
	header(&b, o, t.sub, operacion, ejercicio)
	fmt.Fprintf(&b, "<%s>", t.coleccion)
	for _, bien := range bienes {
		if bien.Subcapitulo != s.Codigo || bien.Ejercicio != ejercicio || bien.NIF != o.NIF || bien.datos == nil || bien.Referencia() == "" || bien.Clave != s.Codigo+"|"+bien.Referencia() || vistos[bien.Clave] {
			return nil, fmt.Errorf("bien consultado inválido o duplicado: %s", bien.Clave)
		}
		var bruto bytes.Buffer
		escribirNodo(&bruto, bien.datos)
		huella := sha256.Sum256([]byte(bien.NIF + "|" + bien.Ejercicio + "|" + bien.Estado + "|" + bruto.String()))
		if bien.Huella != fmt.Sprintf("%x", huella) {
			return nil, fmt.Errorf("la huella del bien %s no corresponde a su consulta", bien.Clave)
		}
		vistos[bien.Clave] = true
		if !Reescribible(bien.Estado) {
			return nil, fmt.Errorf("%s no está vigente: %s", bien.Clave, bien.Estado)
		}
		if operacion == Anulacion {
			fmt.Fprintf(&b, "<Bien><IDBien><ReferenciaBien>%s</ReferenciaBien></IDBien></Bien>", escape(bien.Referencia()))
			continue
		}
		n := copiar(bien.datos)
		if operacion == Modificacion {
			for campo, valor := range cambios[bien.Clave] {
				if campo == "ReferenciaBien" || campo == "ReferenciaBienOriginal" || !campoBienPermitido(t, campo) {
					return nil, fmt.Errorf("%s: %s no es editable", bien.Clave, campo)
				}
				base := campo[strings.LastIndex(campo, "/")+1:]
				if base == "FechaOperacion" || base == "FechaInicioUtilizacion" && valor != "" {
					if !fechaValida(valor) {
						return nil, fmt.Errorf("fecha %q inválida", valor)
					}
					valor = serviceDay(valor)
				}
				if valor != "" && (base == "ValorAmortizableInicial" || base == "RegularizacionAnualDeduccion") && !decimalBien.MatchString(valor) {
					return nil, fmt.Errorf("%s: importe %q inválido", campo, valor)
				}
				ponerRutaBien(n, t, campo, valor)
			}
			if len(diferencias(bien.datos, n)) == 0 {
				return nil, fmt.Errorf("%s: la modificación no cambia el bien", bien.Clave)
			}
		}
		n.nombre = t.elemento
		escribirNodo(&b, n)
	}
	for clave := range cambios {
		if !vistos[clave] {
			return nil, fmt.Errorf("cambios de %s sin bien seleccionado", clave)
		}
	}
	fmt.Fprintf(&b, "</%s></b:%s>", t.coleccion, raiz)
	return b.Bytes(), nil
}

func ponerBienCampo(n *nodo, orden []string, campo, valor string) {
	for i, h := range n.hijos {
		if h.nombre != campo {
			continue
		}
		if valor == "" {
			n.hijos = slices.Delete(n.hijos, i, i+1)
		} else {
			h.valor, h.bruto, h.hijos = valor, valor, nil
		}
		return
	}
	if valor == "" {
		return
	}
	pos := len(n.hijos)
	nuevoIndice := slices.Index(orden, campo)
	for i, h := range n.hijos {
		if slices.Index(orden, h.nombre) > nuevoIndice {
			pos = i
			break
		}
	}
	n.hijos = slices.Insert(n.hijos, pos, &nodo{nombre: campo, valor: valor, bruto: valor})
}

var ordenBienAnidado = map[string][]string{
	"DatosBien":                       {"Inmueble", "Vehiculo", "Telefono", "Otro"},
	"DatosBien/Otro":                  {"DescripcionAdicional"},
	"DatosBien/Vehiculo":              {"TipoVehiculo", "Matricula"},
	"DatosBien/Telefono":              {"NumeroTelefono"},
	"DatosBien/Inmueble":              {"Direccion", "MarcaReferenciaCatastralInexistente", "ReferenciaCatastral", "ImporteValorSuelo", "ImporteValorConstruccion"},
	"DatosBien/Inmueble/Direccion":    {"CodigoPais", "Siglas", "Via", "Numero", "Letra", "Piso", "Mano", "Municipio", "CodigoPostal", "CodigoProvincia"},
	"PorcentajeAfectacionIVAeIRPF":    {"PorcentajeAfectacionIVA", "PorcentajeAfectacionIRPF"},
	"IDFacturaJustificante":           {"IDJustificante", "IDFactura"},
	"IDFacturaJustificante/IDFactura": {"SerieFactura", "NumFactura", "FechaExpedicionFactura"},
	"Renta":                           {"Ganancia", "Perdida"},
	"Renta/Ganancia":                  {"GananciaTransmision", "GananciaExentaReinversion"},
	"IVA":                             {"ProrrataAnoInicio", "RegularizacionTransmisionOtros"},
}

var decimalBien = regexp.MustCompile(`^-?\d{1,12}\.\d{2}$`)
var porcentajeEnteroBien = regexp.MustCompile(`^\d{1,3}$`)

func campoBienPermitido(t tipoBienes, ruta string) bool {
	partes := strings.Split(ruta, "/")
	orden := t.orden
	camino := ""
	for i, parte := range partes {
		if !slices.Contains(orden, parte) {
			return false
		}
		if i == len(partes)-1 {
			return ordenBienAnidado[caminoConParte(camino, parte)] == nil
		}
		camino = caminoConParte(camino, parte)
		orden = ordenBienAnidado[camino]
		if orden == nil {
			return false
		}
	}
	return false
}

func caminoConParte(camino, parte string) string {
	if camino == "" {
		return parte
	}
	return camino + "/" + parte
}

func ponerRutaBien(n *nodo, t tipoBienes, ruta, valor string) {
	partes := strings.Split(ruta, "/")
	orden := t.orden
	camino := ""
	for i, parte := range partes {
		if i == len(partes)-1 {
			ponerBienCampo(n, orden, parte, valor)
			return
		}
		hijo := n.hijo(parte)
		if hijo == nil {
			ponerBienCampo(n, orden, parte, "x")
			hijo = n.hijo(parte)
			hijo.valor, hijo.bruto = "", ""
		}
		n = hijo
		camino = caminoConParte(camino, parte)
		orden = ordenBienAnidado[camino]
	}
}

func validarCamposBien(t tipoBienes, ejercicio string, campos map[string]string) error {
	if !anyoBien.MatchString(ejercicio) {
		return fmt.Errorf("ejercicio %q inválido", ejercicio)
	}
	referencia := campos["ReferenciaBien"]
	if referencia == "" || len([]rune(referencia)) > 10 {
		return fmt.Errorf("ReferenciaBien %q: de 1 a 10 caracteres", referencia)
	}
	for ruta, valor := range campos {
		if !campoBienPermitido(t, ruta) {
			return fmt.Errorf("%s no es un campo del %s", ruta, t.sub.Codigo)
		}
		base := ruta[strings.LastIndex(ruta, "/")+1:]
		switch base {
		case "FechaOperacion", "FechaInicioUtilizacion", "FechaExpedicionFactura":
			if !fechaValida(valor) {
				return fmt.Errorf("%s %q inválida", ruta, valor)
			}
		case "PorcentajeAfectacion", "PorcentajeAfectacionIVA", "PorcentajeAfectacionIRPF":
			if !porcentaje.MatchString(valor) || centimos(valor) > 10000 {
				return fmt.Errorf("%s %q inválido", ruta, valor)
			}
		case "ValorAmortizableInicial", "AmortizacionAcumulada31DiciEjercicioAnt", "GananciaTransmision", "GananciaExentaReinversion", "Perdida", "RegularizacionTransmisionOtros", "ImporteValorSuelo", "ImporteValorConstruccion", "RegularizacionAnualDeduccion":
			if !decimalBien.MatchString(valor) {
				return fmt.Errorf("%s %q no es un importe decimal", ruta, valor)
			}
		case "ProrrataAnoInicio", "ProrrataAnualDefinitiva":
			if !porcentajeEnteroBien.MatchString(valor) {
				return fmt.Errorf("%s %q no es un porcentaje entero", ruta, valor)
			}
			entero, _ := strconv.Atoi(valor)
			if entero > 100 {
				return fmt.Errorf("%s %q supera 100", ruta, valor)
			}
		}
	}
	for _, requerido := range map[string][]string{
		BienesAlta.Codigo:           {"FechaOperacion", "Titulo", "TipoBien", "Epigrafe"},
		BienesMejora.Codigo:         {"ReferenciaBienOriginal", "FechaOperacion", "Titulo"},
		BienesBaja.Codigo:           {"FechaOperacion", "Motivo"},
		BienesRegularizacion.Codigo: {"ProrrataAnoInicio", "ProrrataAnualDefinitiva", "RegularizacionAnualDeduccion"},
	}[t.sub.Codigo] {
		if campos[requerido] == "" {
			return fmt.Errorf("falta %s", requerido)
		}
	}
	if fecha := campos["FechaOperacion"]; fecha != "" && fecha[:4] > ejercicio {
		return fmt.Errorf("B4_2000160: la fecha de operación es posterior al ejercicio")
	}
	if t.sub.Codigo == BienesBaja.Codigo && campos["FechaOperacion"][:4] != ejercicio {
		return fmt.Errorf("B4_2000090: la baja debe ir en el ejercicio de la fecha de operación")
	}
	if t.sub.Codigo == BienesAlta.Codigo {
		n := 0
		for _, variante := range []string{"Inmueble", "Vehiculo", "Telefono", "Otro"} {
			for ruta := range campos {
				if strings.HasPrefix(ruta, "DatosBien/"+variante+"/") {
					n++
					break
				}
			}
		}
		if n != 1 {
			return fmt.Errorf("DatosBien exige exactamente un tipo de bien")
		}
	}
	if t.sub.Codigo == BienesBaja.Codigo {
		idFactura := false
		for ruta := range campos {
			if strings.HasPrefix(ruta, "IDFacturaJustificante/IDFactura/") {
				idFactura = true
			}
		}
		if idFactura && (campos["IDFacturaJustificante/IDFactura/NumFactura"] == "" || campos["IDFacturaJustificante/IDFactura/FechaExpedicionFactura"] == "") {
			return fmt.Errorf("IDFacturaJustificante/IDFactura exige número y fecha de expedición")
		}
		if idFactura && campos["IDFacturaJustificante/IDJustificante"] != "" {
			return fmt.Errorf("IDFacturaJustificante admite justificante o factura, no ambos")
		}
	}
	if t.sub.Codigo == BienesBaja.Codigo && campos["Motivo"] == "T" {
		factura := campos["IDFacturaJustificante/IDFactura/NumFactura"] != "" && campos["IDFacturaJustificante/IDFactura/FechaExpedicionFactura"] != ""
		if campos["IdentiFacturaJustificante"] == "" && campos["IDFacturaJustificante/IDJustificante"] == "" && !factura {
			return fmt.Errorf("B4_2000330: transmisión sin justificante")
		}
		if campos["Renta/Perdida"] == "" && campos["Renta/Ganancia/GananciaTransmision"] == "" {
			return fmt.Errorf("B4_2000330: transmisión sin renta")
		}
	}
	if t.sub.Codigo == BienesRegularizacion.Codigo {
		inicio, _ := strconv.Atoi(campos["ProrrataAnoInicio"])
		fin, _ := strconv.Atoi(campos["ProrrataAnualDefinitiva"])
		if inicio-fin <= 10 && fin-inicio <= 10 && centimos(campos["RegularizacionAnualDeduccion"]) != 0 {
			return fmt.Errorf("B4_2000210: diferencia de prorratas no superior a diez puntos exige regularización cero")
		}
	}
	return nil
}

var anyoBien = regexp.MustCompile(`^\d{4}$`)

// EscribirAltaBienDesdeCampos escribe un A00 del 3.x con campos oficiales validados y en orden XSD.
func EscribirAltaBienDesdeCampos(o Obligado, ejercicio string, s Subcapitulo, campos map[string]string) ([]byte, error) {
	t, err := tipoBien(s)
	if err != nil {
		return nil, err
	}
	if err := validarCamposBien(t, ejercicio, campos); err != nil {
		return nil, err
	}
	n := &nodo{nombre: t.elemento}
	for ruta, valor := range campos {
		if valor == "" {
			continue
		}
		base := ruta[strings.LastIndex(ruta, "/")+1:]
		if base == "FechaOperacion" || base == "FechaInicioUtilizacion" || base == "FechaExpedicionFactura" {
			valor = serviceDay(valor)
		}
		ponerRutaBien(n, t, ruta, valor)
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<b:%s xmlns:b="%s%s">`, t.raizAlta, esquemas, t.esquemaAlta)
	header(&b, o, t.sub, Alta, ejercicio)
	fmt.Fprintf(&b, "<%s>", t.coleccion)
	escribirNodo(&b, n)
	fmt.Fprintf(&b, "</%s></b:%s>", t.coleccion, t.raizAlta)
	return b.Bytes(), nil
}

// LeerRespuestaBienesOperacion lee un acuse común del capítulo 3 y atribuye cada referencia al subcapítulo esperado.
func LeerRespuestaBienesOperacion(s Subcapitulo, operacion string, data []byte) (Presentacion, []Resultado, error) {
	if _, err := EsquemaBienes(s, operacion); err != nil {
		return Presentacion{}, nil, err
	}
	root, err := parse(data)
	if err != nil {
		return Presentacion{}, nil, err
	}
	raiz := "LROEPF140BienesAltaModifRespuesta"
	if operacion == Anulacion {
		raiz = "LROEPF140BienesAnulacionRespuesta"
	}
	if root.nombre != raiz {
		return Presentacion{}, nil, fmt.Errorf("la respuesta es %s y se esperaba %s", root.nombre, raiz)
	}
	registros := root.camino("Registros").todos("Registro")
	c := root.hijo("Cabecera")
	if c == nil && len(registros) > 0 {
		return Presentacion{}, nil, fmt.Errorf("acuse de bienes con registros y sin cabecera")
	}
	if c != nil && (c.texto("Modelo") != "140" || c.texto("Capitulo") != "3" || c.texto("Subcapitulo") != s.Codigo || c.texto("Operacion") != operacion || !anyoBien.MatchString(c.texto("Ejercicio")) || c.texto("ObligadoTributario/NIF") == "") {
		return Presentacion{}, nil, fmt.Errorf("la cabecera del acuse no corresponde al %s %s", s.Codigo, operacion)
	}
	var p Presentacion
	if match := timestamp.FindStringSubmatch(root.texto("DatosPresentacion/FechaPresentacion")); match != nil {
		p.Fecha = match[3] + "-" + match[2] + "-" + match[1] + "T" + match[4]
	}
	p.NIF = root.texto("DatosPresentacion/NIFPresentador")
	var resultados []Resultado
	vistos := map[string]bool{}
	for _, r := range registros {
		referencia := r.texto("IDBien/ReferenciaBien")
		if referencia == "" || vistos[referencia] {
			return Presentacion{}, nil, fmt.Errorf("el acuse repite o no identifica una referencia")
		}
		vistos[referencia] = true
		resultados = append(resultados, Resultado{ID: s.Codigo + "|" + referencia, Estado: r.texto("SituacionRegistro/EstadoRegistro"), Codigo: r.texto("SituacionRegistro/CodigoErrorRegistro"), Descripcion: r.texto("SituacionRegistro/DescripcionErrorRegistroES")})
	}
	return p, resultados, nil
}

// VerificarBienes coteja una petición 3.x con páginas de consulta completas y exige el estado y contenido enviados.
func VerificarBienes(peticion []byte, paginas ...[]byte) ([]Discrepancia, error) {
	request, err := parse(peticion)
	if err != nil {
		return nil, err
	}
	c := request.hijo("Cabecera")
	if c == nil || c.texto("Modelo") != "140" || c.texto("Capitulo") != "3" || !anyoBien.MatchString(c.texto("Ejercicio")) || c.texto("ObligadoTributario/NIF") == "" {
		return nil, fmt.Errorf("petición de bienes sin identidad de cabecera")
	}
	sub := Subcapitulo{Codigo: c.texto("Subcapitulo")}
	t, err := tipoBien(sub)
	if err != nil {
		return nil, err
	}
	operacion := c.texto("Operacion")
	raiz := t.raizAlta
	if operacion == Anulacion {
		raiz = t.raizAnulacion
	} else if operacion != Alta && operacion != Modificacion {
		return nil, fmt.Errorf("operación de bienes desconocida")
	}
	if request.nombre != raiz {
		return nil, fmt.Errorf("la petición es %s y no %s", request.nombre, raiz)
	}
	anotados, err := LeerBienesConsultados(t.sub, paginas...)
	if err != nil {
		return nil, err
	}
	for i, data := range paginas {
		page, err := parse(data)
		if err != nil {
			return nil, err
		}
		if page.texto("Cabecera/Ejercicio") != c.texto("Ejercicio") || page.texto("Cabecera/ObligadoTributario/NIF") != c.texto("ObligadoTributario/NIF") {
			return nil, fmt.Errorf("página %d no corresponde al obligado y ejercicio de la petición", i+1)
		}
	}
	porClave := map[string]BienConsultado{}
	for _, b := range anotados {
		porClave[b.Clave] = b
	}
	var enviados []*nodo
	if operacion == Anulacion {
		enviados = request.camino(t.coleccion).todos("Bien")
	} else {
		enviados = request.camino(t.coleccion).todos(t.elemento)
	}
	if len(enviados) == 0 {
		return nil, fmt.Errorf("petición de bienes sin registros")
	}
	var discrepancias []Discrepancia
	vistos := map[string]bool{}
	for _, enviado := range enviados {
		referencia := enviado.texto("ReferenciaBien")
		if operacion == Anulacion {
			referencia = enviado.texto("IDBien/ReferenciaBien")
		}
		clave := sub.Codigo + "|" + referencia
		if referencia == "" || vistos[clave] {
			return nil, fmt.Errorf("la petición repite o no identifica el bien %s", clave)
		}
		vistos[clave] = true
		anotado, ok := porClave[clave]
		if !ok {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "no está en el LROE"})
			continue
		}
		esperado := "Correcto"
		if operacion == Anulacion {
			esperado = "Anulado"
		}
		var detalles []string
		if anotado.Estado != esperado {
			detalles = append(detalles, "está "+anotado.Estado+", no "+esperado)
		}
		if operacion != Anulacion {
			for _, cambio := range diferencias(enviado, anotado.datos) {
				detalles = append(detalles, fmt.Sprintf("%s: enviado %q, anotado %q", cambio.Campo, cambio.Antes, cambio.Despues))
			}
		}
		if len(detalles) > 0 {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: strings.Join(detalles, "; ")})
		}
	}
	return discrepancias, nil
}
