package modelo349

import (
	"fmt"
	"regexp"
	"strings"
)

var claves = map[string]bool{"A": true, "E": true, "H": true, "I": true, "M": true, "S": true, "T": true, "R": true, "D": true, "C": true}
var correoValido = regexp.MustCompile(`^[_A-Za-z0-9+\-]+(\.[_A-Za-z0-9\-]+)*@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*(\.[A-Za-z]{2,})$`)

// Validar contrasta los datos y los registros de una declaración con el modelo del ejercicio 2026.
func Validar(d Declaracion) []Incidencia {
	var out []Incidencia
	add := func(codigo, campo, mensaje string) { out = append(out, Incidencia{codigo, campo, mensaje}) }
	if d.Ejercicio != 2026 {
		add("ejercicio_no_soportado", "ejercicio", "El ejercicio no está contrastado con YB20349D 1.1.5")
	}
	ini, fin, ok := rangoPeriodo(d.Periodo)
	if !ok || d.Periodo == "0A" {
		add("periodo", "periodo", "El período no pertenece al catálogo MBT aplicable")
	}
	bimestral := d.Periodo == "2B" || d.Periodo == "5B" || d.Periodo == "8B" || d.Periodo == "11B"
	if bimestral && d.CambioPeriodo != "X" || !bimestral && d.CambioPeriodo != "" {
		add("cambio_periodo", "cambioPeriodo", "La marca X corresponde únicamente al período bimestral")
	}
	if d.Declarante.NIF == "" {
		add("obligatorio", "declarante.nif", "Falta el NIF del declarante")
	} else if !nifDeclaranteValido(d.Declarante.NIF) {
		add("nif_declarante", "declarante.nif", "El NIF del declarante es inválido")
	}
	if d.Declarante.Nombre == "" && d.Declarante.NombreCompleto == "" {
		add("obligatorio", "declarante.nombre", "Falta el nombre del declarante")
	}
	nombreDeclaranteValidado := d.Declarante.NombreCompleto
	if nombreDeclaranteValidado == "" {
		nombreDeclaranteValidado = strings.TrimSpace(d.Declarante.Apellido1 + " " + d.Declarante.Apellido2 + " " + d.Declarante.Nombre)
	}
	if nifDeclaranteValido(d.Declarante.NIF) && nombreDeclaranteValidado != "" {
		minPalabras := 0
		if strings.ContainsAny(strings.ToUpper(d.Declarante.NIF[:1]), "XYZMT") {
			minPalabras = 2
		} else if strings.ContainsAny(strings.ToUpper(d.Declarante.NIF[:1]), "0123456789KL") {
			minPalabras = 3
		}
		if len(strings.Fields(nombreDeclaranteValidado)) < minPalabras {
			add("nombre_segun_nif", "declarante.nombre", "El nombre no contiene los apellidos exigidos para este NIF")
		}
	}
	if len([]rune(d.Declarante.NombreCompleto)) > 40 || len([]rune(d.Declarante.Nombre)) > 40 {
		add("nombre_declarante_largo", "declarante.nombre", "El nombre o razón social supera 40 caracteres")
	}
	if d.Declarante.Nombre != "" && d.Declarante.Apellido1 != "" && len([]rune(d.Declarante.Nombre+d.Declarante.Apellido1+d.Declarante.Apellido2)) > 38 && d.Declarante.Apellido2 != "" {
		add("nombre_declarante_largo", "declarante.nombre", "Nombre y apellidos superan 38 caracteres")
	}
	validarTelefono(&out, "declarante.telefono", d.Declarante.Telefono)
	if d.Declarante.Correo != "" && !correoValido.MatchString(d.Declarante.Correo) {
		add("correo", "declarante.correo", "El correo no tiene formato válido")
	}
	if d.Declarante.Contacto != nil {
		validarPersona(&out, "declarante.contacto", *d.Declarante.Contacto, 30)
	}
	if d.Declarante.Representante != nil {
		validarPersona(&out, "declarante.representante", *d.Declarante.Representante, 50)
		if d.Declarante.Representante.NIF != "" && strings.EqualFold(d.Declarante.Representante.NIF, d.Declarante.NIF) {
			add("representante_mismo_nif", "declarante.representante.nif", "El representante debe tener otro NIF")
		}
	}
	if d.Presentador != nil {
		out = append(out, validarPresentador(*d.Presentador)...)
	}
	if len(d.Operaciones)+len(d.Rectificaciones) == 0 {
		add("sin_registros", "operaciones", "Falta al menos una operación o rectificación")
	}
	calculados, err := CalcularTotales(d)
	if err != nil {
		add("totales_desbordados", "totales", err.Error())
	} else if d.TotalesPresentes && d.Totales != calculados {
		add("totales", "totales", "Los totales de cabecera difieren del detalle")
	}
	operaciones := make(map[string]bool)
	for i, o := range d.Operaciones {
		p := fmt.Sprintf("operaciones[%d]", i)
		out = append(out, validarOperacion(o, d.Ejercicio, ini, fin, p)...)
		k := strings.ToUpper(o.Operador.Pais + "|" + o.Operador.NIF + "|" + o.Clave)
		if operaciones[k] {
			add("duplicada", p, "Ya existe un registro para país, NIF y clave")
		}
		operaciones[k] = true
	}
	rectificaciones := make(map[string]bool)
	for i, r := range d.Rectificaciones {
		p := fmt.Sprintf("rectificaciones[%d]", i)
		if !r.PorImporte && !r.PorOtrosDatos {
			add("tipo_rectificacion", p, "Se debe indicar importe u otros datos")
		}
		rini, rfin, rok := rangoPeriodo(r.Periodo)
		if !rok || r.Ejercicio >= 2020 && r.Periodo == "0A" {
			add("periodo_rectificacion_invalido", p+".periodo", "El período rectificado no existe o no es aplicable")
		}
		if rok && ok && (r.Ejercicio > d.Ejercicio || r.Ejercicio == d.Ejercicio && rfin >= ini) {
			add("periodo_rectificacion", p+".periodo", "La rectificación debe referirse a un período anterior")
		}
		if r.Ejercicio < d.Ejercicio-4 || r.Ejercicio == d.Ejercicio-4 && rok && ok && rfin < ini {
			add("periodo_prescrito", p+".ejercicio", "La rectificación excede cuatro ejercicios")
		}
		out = append(out, validarOperacion(r.Original, r.Ejercicio, rini, rfin, p+".original")...)
		out = append(out, validarOperacion(r.Rectificada, r.Ejercicio, rini, rfin, p+".rectificada")...)
		baseNueva := r.Rectificada.Base
		if r.BaseRectificada.Presente {
			baseNueva = r.BaseRectificada.Centimos
			if baseNueva < 0 || baseNueva > 999_999_999_999_999 {
				add("base_fuera_de_rango", p+".baseRectificada", "La base rectificada queda fuera del rango admitido")
			}
			if r.Rectificada.Base != 0 && r.Rectificada.Base != baseNueva {
				add("base_rectificada_incoherente", p+".baseRectificada", "La base rectificada difiere de la operación rectificada")
			}
		}
		if r.PorOtrosDatos && baseNueva == 0 {
			add("base_rectificada_cero", p+".baseRectificada", "La rectificación de otros datos requiere una base rectificada distinta de cero")
		}
		mismosDatos := mismoOperador(r.Original.Operador, r.Rectificada.Operador) && strings.EqualFold(r.Original.Clave, r.Rectificada.Clave) && mismoSustituto(r.Original.Sustituto, r.Rectificada.Sustituto)
		if mismosDatos && r.Original.Base == baseNueva {
			add("sin_cambios", p, "La rectificación no cambia datos ni importe")
		}
		mismoOperadorYClave := mismoOperador(r.Original.Operador, r.Rectificada.Operador) && strings.EqualFold(r.Original.Clave, r.Rectificada.Clave)
		if r.PorOtrosDatos && mismoOperadorYClave && r.Original.Base != baseNueva {
			add("solo_cambia_importe", p+".porOtrosDatos", "Solo cambia el importe")
		}
		key := strings.ToUpper(fmt.Sprintf("%d|%s|%s|%s|%s", r.Ejercicio, r.Periodo, r.Original.Operador.Pais, r.Original.Operador.NIF, r.Original.Clave))
		if rectificaciones[key] {
			add("duplicada", p, "Ya existe una rectificación para ese registro y período")
		}
		rectificaciones[key] = true
	}
	_ = fin
	return out
}

func validarPresentador(p Presentador) []Incidencia {
	var out []Incidencia
	validarPersona(&out, "presentador", p.Persona, 40)
	for i := range out {
		if out[i].Campo == "presentador.nif" {
			out[i].Codigo = "nif_presentador"
		}
	}
	if p.NIF == "" {
		out = append(out, Incidencia{"obligatorio", "presentador.nif", "Falta el NIF del presentador"})
	}
	if p.NombreCompleto == "" {
		out = append(out, Incidencia{"obligatorio", "presentador.nombreCompleto", "Falta el nombre del presentador"})
	}
	if p.Via == "" {
		out = append(out, Incidencia{"obligatorio", "presentador.via", "Falta la vía del presentador"})
	}
	if p.Contacto != nil {
		validarPersona(&out, "presentador.contacto", *p.Contacto, 30)
	}
	if p.Representante != nil {
		validarPersona(&out, "presentador.representante", *p.Representante, 50)
	}
	return out
}

func validarTelefono(out *[]Incidencia, campo, valor string) {
	if valor != "" && (len(valor) != 9 || !digitos(valor)) {
		*out = append(*out, Incidencia{"telefono", campo, "El teléfono debe tener nueve cifras"})
	}
}

func validarPersona(out *[]Incidencia, campo string, p Persona, maxNombre int) {
	add := func(codigo, sub, mensaje string) { *out = append(*out, Incidencia{codigo, campo + "." + sub, mensaje}) }
	if p.NIF != "" && !nifDeclaranteValido(p.NIF) {
		add("nif_representante", "nif", "El NIF es inválido")
	}
	if len([]rune(p.NombreCompleto)) > maxNombre {
		add("nombre_largo", "nombreCompleto", "El nombre supera la longitud admitida")
	}
	if len([]rune(p.Cargo)) > 25 {
		add("cargo_largo", "cargo", "El cargo supera 25 caracteres")
	}
	validarTelefono(out, campo+".telefono", p.Telefono)
	if p.Correo != "" && !correoValido.MatchString(p.Correo) {
		add("correo", "correo", "El correo no tiene formato válido")
	}
	if p.CodigoPostal != "" && (len(p.CodigoPostal) != 5 || !digitos(p.CodigoPostal)) {
		add("codigo_postal", "codigoPostal", "El código postal debe tener cinco cifras")
	}
	if p.CodigoProvincia != "" && (len(p.CodigoProvincia) != 2 || !digitos(p.CodigoProvincia)) {
		add("codigo_provincia", "codigoProvincia", "El código de provincia debe tener dos cifras")
	}
}

func validarOperacion(o Operacion, ejercicio, ini, fin int, campo string) []Incidencia {
	o.Clave = strings.ToUpper(o.Clave)
	o.Operador.Pais = strings.ToUpper(o.Operador.Pais)
	if o.Sustituto != nil {
		s := *o.Sustituto
		s.Pais = strings.ToUpper(s.Pais)
		o.Sustituto = &s
	}
	var out []Incidencia
	add := func(codigo, sub, mensaje string) { out = append(out, Incidencia{codigo, campo + "." + sub, mensaje}) }
	if !claves[o.Clave] {
		add("clave", "clave", "La clave de operación no existe")
	}
	if o.Base < 0 {
		add("base_negativa", "base", "La base imponible no admite importes negativos")
	} else if o.Base > 999_999_999_999_999 {
		add("base_fuera_de_rango", "base", "La base supera 9999999999999,99")
	} else if o.Base == 0 && !strings.Contains(campo, "rectificaciones") {
		add("base_cero", "base", "La operación requiere una base positiva")
	}
	if o.Operador.Pais == "" {
		add("obligatorio", "operador.pais", "Falta el país")
	} else if !paisValido(o.Operador.Pais, ejercicio, fin) {
		add("pais", "operador.pais", "El país no es comunitario en el período")
	}
	if o.Operador.NIF == "" {
		add("obligatorio", "operador.nif", "Falta el NIF comunitario")
	} else if !NIFComunitarioValido(o.Operador.Pais, o.Operador.NIF) {
		add("nif_comunitario", "operador.nif", "El NIF comunitario no cumple la regla del país")
	}
	if o.Operador.Nombre == "" {
		add("obligatorio", "operador.nombre", "Falta el nombre del operador")
	} else if len([]rune(o.Operador.Nombre)) > 40 {
		add("nombre_largo", "operador.nombre", "El nombre supera 40 caracteres")
	}
	if (o.Operador.Pais == "GB" || o.Operador.Pais == "XI") && (o.Clave == "I" || o.Clave == "S") && ejercicio >= 2021 {
		add("clave_pais", "clave", "La clave de servicios no se admite con GB o XI")
	}
	if strings.Contains(campo, "rectificaciones") && (ejercicio < 2010 && (o.Clave == "I" || o.Clave == "S") || ejercicio < 2020 && (o.Clave == "R" || o.Clave == "D" || o.Clave == "C")) || ejercicio < 2011 && (o.Clave == "H" || o.Clave == "M") || ejercicio == 2011 && fin < 7 && (o.Clave == "H" || o.Clave == "M") {
		add("clave_ejercicio", "clave", "La clave todavía no era aplicable")
	}
	if o.Clave == "C" {
		if o.Sustituto == nil || o.Sustituto.NIF == "" || o.Sustituto.Nombre == "" || o.Sustituto.Pais == "" {
			add("sustituto_obligatorio", "sustituto", "La clave C requiere sustituto completo")
		} else {
			if o.Sustituto.Pais != o.Operador.Pais {
				add("pais_sustituto", "sustituto.pais", "El país del sustituto debe coincidir")
			}
			if strings.EqualFold(o.Sustituto.NIF, o.Operador.NIF) {
				add("nif_sustituto", "sustituto.nif", "El sustituto debe ser otro operador")
			}
			if !NIFComunitarioValido(o.Sustituto.Pais, o.Sustituto.NIF) {
				add("nif_comunitario", "sustituto.nif", "El NIF del sustituto es inválido")
			}
		}
	} else if o.Sustituto != nil {
		add("sustituto_no_permitido", "sustituto", "Solo la clave C admite sustituto")
	}
	_ = ini
	return out
}

func mismoOperador(a, b Operador) bool {
	return strings.EqualFold(a.Pais, b.Pais) && strings.EqualFold(a.NIF, b.NIF) && strings.EqualFold(a.Nombre, b.Nombre)
}
func mismoSustituto(a, b *Operador) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return mismoOperador(*a, *b)
}

func rangoPeriodo(p string) (int, int, bool) {
	if len(p) == 2 && p[1] == 'M' && p[0] >= '1' && p[0] <= '9' {
		n := int(p[0] - '0')
		return n, n, true
	}
	if len(p) == 3 && p[2] == 'M' && p[:2] >= "10" && p[:2] <= "12" {
		n := 10 + int(p[1]-'0')
		return n, n, true
	}
	if len(p) == 2 && p[1] == 'T' && p[0] >= '1' && p[0] <= '4' {
		n := int(p[0] - '0')
		return 3*n - 2, 3 * n, true
	}
	if p == "2B" || p == "5B" || p == "8B" || p == "11B" {
		n := int(p[0] - '0')
		if len(p) == 3 {
			n = 11
		}
		return n - 1, n, true
	}
	if p == "0A" {
		return 1, 12, true
	}
	return 0, 0, false
}
