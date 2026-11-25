// Package borradoriva prepara el contrato público del borrador de IVA de Bizkaia y compara sus importes con Kuestor.
package borradoriva

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
)

type Periodo struct {
	Modelo    string `json:"modelo"`
	Ejercicio string `json:"ejercicio"`
	Periodo   string `json:"periodo"`
}

type Persona struct {
	NIF               string `json:"nif"`
	NombreRazonSocial string `json:"nombre_razon_social"`
	Apellido1         string `json:"apellido1,opcional"`
	Apellido2         string `json:"apellido2,opcional"`
}

type PeticionHTTP struct {
	Metodo    string
	URL       string
	Cabeceras map[string]string
	Cuerpo    []byte
}

type Solicitud struct {
	ID              string `json:"id_solicitud"`
	DisponibleDesde string `json:"disponible_desde"`
	Esquema         string `json:"esquema"`
}

type ErrorOficial struct {
	Codigo     string `json:"codigo"`
	Castellano string `json:"castellano"`
	Euskera    string `json:"euskera"`
}

type CasillaOficial struct {
	Casilla string `json:"casilla"`
	Campo   string `json:"campo"`
	Importe string `json:"importe"`
}

type Borrador struct {
	Modelo          string           `json:"modelo"`
	Ejercicio       string           `json:"ejercicio"`
	Periodo         string           `json:"periodo"`
	NIF             string           `json:"nif"`
	IDSolicitud     string           `json:"id_solicitud"`
	CorteLROE       string           `json:"corte_lroe"`
	FechaSolicitud  string           `json:"fecha_solicitud"`
	FechaGeneracion string           `json:"fecha_generacion"`
	Casillas        []CasillaOficial `json:"casillas"`
}

type Comparacion struct {
	Casilla    string  `json:"casilla"`
	Campo      string  `json:"campo,opcional"`
	Unidad     string  `json:"unidad"`
	Oficial    *string `json:"oficial"`
	Simulado   *string `json:"simulado"`
	Diferencia *string `json:"diferencia"`
	Estado     string  `json:"estado"`
}

var nifValido = regexp.MustCompile(`^[A-Za-z0-9]{9}$`)
var ejercicioValido = regexp.MustCompile(`^[0-9]{4}$`)
var idValido = regexp.MustCompile(`^[0-9]{1,10}$`)

func segmento(p Periodo) (string, string, error) {
	if !ejercicioValido.MatchString(p.Ejercicio) {
		return "", "", fmt.Errorf("ejercicio inválido: %q", p.Ejercicio)
	}
	switch p.Modelo {
	case "303":
		if len(p.Periodo) == 2 && p.Periodo[1] == 'T' && strings.Contains("123", p.Periodo[:1]) ||
			len(p.Periodo) == 2 && p.Periodo >= "01" && p.Periodo <= "12" {
			return "individual", "5038", nil
		}
	case "390":
		if p.Periodo == "AN" {
			return "resumenAnual", "5039", nil
		}
	}
	return "", "", fmt.Errorf("modelo o período de borrador no admitido: %s/%s", p.Modelo, p.Periodo)
}

func cabeceras(p Periodo, persona Persona, formulario string) (map[string]string, error) {
	if !nifValido.MatchString(persona.NIF) || strings.TrimSpace(persona.NombreRazonSocial) == "" || len(persona.NombreRazonSocial) > 120 || len(persona.Apellido1) > 40 || len(persona.Apellido2) > 40 {
		return nil, fmt.Errorf("identidad del obligado incompleta o inválida")
	}
	fisica := persona.NIF[0] >= '0' && persona.NIF[0] <= '9' || strings.Contains("KLMXYZklmxyz", persona.NIF[:1])
	if fisica && strings.TrimSpace(persona.Apellido1) == "" || !fisica && (persona.Apellido1 != "" || persona.Apellido2 != "") {
		return nil, fmt.Errorf("apellidos incompatibles con el NIF del obligado")
	}
	interesada := map[string]string{"nif": persona.NIF, "nombreRazonSocial": persona.NombreRazonSocial}
	if persona.Apellido1 != "" {
		interesada["apellido1"] = persona.Apellido1
	}
	if persona.Apellido2 != "" {
		interesada["apellido2"] = persona.Apellido2
	}
	datos, err := json.Marshal(struct {
		PersonaInteresada map[string]string `json:"personaInteresada"`
		DatosRelevantes   struct {
			Ejercicio string `json:"ejercicio"`
			Periodo   string `json:"periodo"`
		} `json:"datosRelevantes"`
		Tramitacion struct {
			Procedimiento string `json:"procedimiento"`
			Formulario    string `json:"formulario"`
		} `json:"tramitacion"`
	}{PersonaInteresada: interesada, DatosRelevantes: struct {
		Ejercicio string `json:"ejercicio"`
		Periodo   string `json:"periodo"`
	}{p.Ejercicio, p.Periodo}, Tramitacion: struct {
		Procedimiento string `json:"procedimiento"`
		Formulario    string `json:"formulario"`
	}{"1681", formulario}})
	if err != nil {
		return nil, err
	}
	return map[string]string{"Content-Type": "application/json", "eus-bizkaia-m2m-data": string(datos)}, nil
}

func ruta(baseURL string, p Periodo) (string, string, error) {
	segmento, formulario, err := segmento(p)
	if err != nil {
		return "", "", err
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return "", "", fmt.Errorf("URL base de IVA inválida")
	}
	return strings.TrimRight(u.String(), "/") + "/IVA/v1/" + segmento + "/borradores", formulario, nil
}

// PrepararSolicitud construye el POST ordinario; el transporte y el certificado pertenecen al llamador.
func PrepararSolicitud(baseURL string, periodo Periodo, persona Persona) (PeticionHTTP, error) {
	ruta, formulario, err := ruta(baseURL, periodo)
	if err != nil {
		return PeticionHTTP{}, err
	}
	h, err := cabeceras(periodo, persona, formulario)
	if err != nil {
		return PeticionHTTP{}, err
	}
	h["Accept-Language"] = "ES"
	return PeticionHTTP{Metodo: "POST", URL: ruta, Cabeceras: h, Cuerpo: []byte("{}")}, nil
}

// PrepararRecogida construye el GET para un identificador previamente obtenido y conservado.
func PrepararRecogida(baseURL string, periodo Periodo, persona Persona, id string) (PeticionHTTP, error) {
	if !idValido.MatchString(id) {
		return PeticionHTTP{}, fmt.Errorf("identificador de solicitud inválido")
	}
	ruta, formulario, err := ruta(baseURL, periodo)
	if err != nil {
		return PeticionHTTP{}, err
	}
	h, err := cabeceras(periodo, persona, formulario)
	if err != nil {
		return PeticionHTTP{}, err
	}
	return PeticionHTTP{Metodo: "GET", URL: ruta + "/" + id, Cabeceras: h}, nil
}

// LeerSolicitud valida la respuesta 200 del POST sin atribuir zona horaria a la estimación.
func LeerSolicitud(data []byte) (Solicitud, error) {
	var r struct {
		Esquema         string      `json:"schema"`
		ID              json.Number `json:"idSolicitudBorrador"`
		DisponibleDesde string      `json:"fechaHoraDisponibilidad"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return Solicitud{}, err
	}
	if r.Esquema == "" || !idValido.MatchString(string(r.ID)) || !fechaValida(r.DisponibleDesde) {
		return Solicitud{}, fmt.Errorf("respuesta de solicitud de borrador incompleta")
	}
	return Solicitud{ID: string(r.ID), DisponibleDesde: r.DisponibleDesde, Esquema: r.Esquema}, nil
}

// LeerError conserva el código y los dos mensajes oficiales de una respuesta HTTP 400.
func LeerError(data []byte) (ErrorOficial, error) {
	var r struct {
		Codigo     string `json:"errorCode"`
		Castellano string `json:"descripcionCastellano"`
		Euskera    string `json:"descripcionEuskera"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return ErrorOficial{}, err
	}
	if r.Codigo == "" || strings.TrimSpace(r.Castellano) == "" {
		return ErrorOficial{}, fmt.Errorf("respuesta de error oficial incompleta")
	}
	return ErrorOficial{Codigo: r.Codigo, Castellano: r.Castellano, Euskera: r.Euskera}, nil
}

func fechaValida(s string) bool {
	_, err := time.Parse("2006-01-02T15:04:05", s)
	return err == nil
}

// LeerBorrador lee JSON descomprimido y vincula su identidad al obligado y período esperados.
func LeerBorrador(data []byte, esperado Periodo, nif string) (Borrador, error) {
	if _, _, err := segmento(esperado); err != nil {
		return Borrador{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var raiz map[string]any
	if err := decoder.Decode(&raiz); err != nil {
		return Borrador{}, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return Borrador{}, fmt.Errorf("contenido adicional tras el borrador JSON")
	}
	if err := validarRespuestaOficial(esperado.Modelo, raiz); err != nil {
		return Borrador{}, fmt.Errorf("respuesta fuera del esquema oficial: %w", err)
	}
	identificacion, ok := raiz["identificacion"].(map[string]any)
	if !ok {
		return Borrador{}, fmt.Errorf("borrador sin identificación")
	}
	modelo, _ := identificacion["modelo"].(string)
	periodo, _ := identificacion["periodo"].(string)
	nifRecibido, _ := identificacion["nif"].(string)
	ejercicio := fmt.Sprint(identificacion["ejercicio"])
	if modelo != esperado.Modelo || periodo != esperado.Periodo || ejercicio != esperado.Ejercicio || !strings.EqualFold(nifRecibido, nif) {
		return Borrador{}, fmt.Errorf("identidad del borrador distinta de la solicitada")
	}
	datos, ok := raiz["datosEspecificosBorrador"].(map[string]any)
	if !ok {
		return Borrador{}, fmt.Errorf("borrador sin procedencia")
	}
	id, ok := datos["idSolicitudBorrador"].(json.Number)
	if !ok || !idValido.MatchString(string(id)) {
		return Borrador{}, fmt.Errorf("borrador sin identificador de solicitud")
	}
	corte, _ := datos["fechaLROE"].(string)
	creacion, _ := datos["fechaCreacion"].(string)
	solicitud, _ := datos["fechaSolicitud"].(string)
	if !fechaValida(corte) || !fechaValida(creacion) || !fechaValida(solicitud) {
		return Borrador{}, fmt.Errorf("borrador sin fechas de procedencia")
	}
	b := Borrador{Modelo: modelo, Ejercicio: ejercicio, Periodo: periodo, NIF: nifRecibido, IDSolicitud: string(id), CorteLROE: corte, FechaGeneracion: creacion, FechaSolicitud: solicitud, Casillas: []CasillaOficial{}}
	for campo, casilla := range mapaCasillas(modelo) {
		valor, ok := campoJSON(raiz, campo)
		if !ok {
			continue
		}
		numero, ok := valor.(json.Number)
		if !ok {
			return Borrador{}, fmt.Errorf("%s no es un número decimal", campo)
		}
		importe, err := importes.Money(numero)
		if err != nil || importe == nil {
			return Borrador{}, fmt.Errorf("importe oficial inválido en %s: %v", campo, err)
		}
		b.Casillas = append(b.Casillas, CasillaOficial{Casilla: casilla, Campo: campo, Importe: *importe})
	}
	sort.Slice(b.Casillas, func(i, j int) bool {
		a, _ := strconv.Atoi(b.Casillas[i].Casilla)
		z, _ := strconv.Atoi(b.Casillas[j].Casilla)
		return a < z
	})
	return b, nil
}

func campoJSON(raiz map[string]any, campo string) (any, bool) {
	var actual any = raiz
	for _, parte := range strings.Split(campo, ".") {
		objeto, ok := actual.(map[string]any)
		if !ok {
			return nil, false
		}
		actual, ok = objeto[parte]
		if !ok || actual == nil {
			return nil, false
		}
	}
	return actual, true
}

// Comparar contrasta cada casilla calculada y oficial sin convertir ausencias en ceros.
func Comparar(b Borrador, simulacion modelos.Simulacion) []Comparacion {
	if simulacion.Modelo != b.Modelo {
		return nil
	}
	oficiales := make(map[string]CasillaOficial, len(b.Casillas))
	for _, c := range b.Casillas {
		oficiales[c.Casilla] = c
	}
	calculadas := make(map[string]modelos.Casilla, len(simulacion.Casillas))
	comparables := make(map[string]string)
	for campo, codigo := range mapaCasillas(b.Modelo) {
		comparables[codigo] = campo
	}
	for _, c := range simulacion.Casillas {
		if comparables[c.Casilla] != "" {
			calculadas[c.Casilla] = c
		}
	}
	claves := make(map[string]bool, len(oficiales)+len(calculadas))
	for k := range oficiales {
		claves[k] = true
	}
	for k := range calculadas {
		claves[k] = true
	}
	orden := make([]string, 0, len(claves))
	for k := range claves {
		orden = append(orden, k)
	}
	sort.Slice(orden, func(i, j int) bool {
		a, _ := strconv.Atoi(orden[i])
		z, _ := strconv.Atoi(orden[j])
		return a < z
	})
	comparaciones := make([]Comparacion, 0, len(orden))
	for _, k := range orden {
		oficial, hayOficial := oficiales[k]
		simulado, haySimulado := calculadas[k]
		campo := comparables[k]
		unidad := "euros"
		if strings.Contains(strings.ToLower(campo), "porcentaje") {
			unidad = "porcentaje"
		}
		c := Comparacion{Casilla: k, Campo: campo, Unidad: unidad}
		if hayOficial {
			c.Oficial = &oficial.Importe
		}
		if haySimulado && simulado.Importe != "" {
			c.Simulado = &simulado.Importe
		}
		switch {
		case !hayOficial:
			c.Estado = "sin_dato_oficial"
		case c.Simulado == nil:
			c.Estado = "sin_calculo"
		case slices.Contains(simulacion.CasillasPropuestas, k):
			c.Estado = "comparacion_pendiente"
		case c.Oficial != nil && c.Simulado != nil:
			valorOficial, errO := importes.Money(*c.Oficial)
			valorSimulado, errS := importes.Money(*c.Simulado)
			if errO != nil || errS != nil || valorOficial == nil || valorSimulado == nil {
				c.Estado = "importe_invalido"
			} else {
				d := (importes.Parse(*valorOficial) - importes.Parse(*valorSimulado)).String()
				c.Diferencia = &d
				if d == "0.00" {
					c.Estado = "coincide"
				} else {
					c.Estado = "difiere"
				}
			}
		}
		comparaciones = append(comparaciones, c)
	}
	return comparaciones
}
