// Package vies consulta la validez actual de un NIF-IVA en el servicio VIES de la Comisión Europea.
package vies

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	endpointOficial = "https://ec.europa.eu/taxation_customs/vies/services/checkVatService"
	namespaceSOAP   = "http://schemas.xmlsoap.org/soap/envelope/"
	namespaceVIES   = "urn:ec.europa.eu:taxud:vies:services:checkVat:types"
	limiteRespuesta = 128 << 10
	tiempoMaximo    = 8 * time.Second
)

type Estado string

const (
	Valido       Estado = "valido"
	NoValido     Estado = "no_valido"
	NoDisponible Estado = "no_disponible"
)

// Resultado distingue una respuesta negativa del servicio de un fallo que impide comprobar el número.
type Resultado struct {
	Pais           string `json:"pais"`
	NIFIVA         string `json:"nif_iva"`
	Estado         Estado `json:"estado"`
	ConsultadoEl   string `json:"consultado_el"`
	FechaRespuesta string `json:"fecha_respuesta,omitempty"`
	Referencia     string `json:"referencia,omitempty"`
	Motivo         string `json:"motivo,omitempty"`
}

// Cliente permite consultar el endpoint oficial o un servidor de contrato en las pruebas.
type Cliente struct {
	http     *http.Client
	endpoint string
}

// Nuevo crea el cliente VIES; un endpoint vacío usa HTTPS oficial y una petición nunca supera ocho segundos.
func Nuevo(cliente *http.Client, endpoint string) *Cliente {
	if cliente == nil {
		cliente = &http.Client{Timeout: tiempoMaximo}
	}
	if endpoint == "" {
		endpoint = endpointOficial
	}
	return &Cliente{http: cliente, endpoint: endpoint}
}

var paises = map[string]bool{
	"AT": true, "BE": true, "BG": true, "CY": true, "CZ": true, "DE": true, "DK": true,
	"EE": true, "EL": true, "ES": true, "FI": true, "FR": true, "HR": true, "HU": true,
	"IE": true, "IT": true, "LT": true, "LU": true, "LV": true, "MT": true, "NL": true,
	"PL": true, "PT": true, "RO": true, "SE": true, "SI": true, "SK": true, "XI": true,
}

// Normalizar separa el país VIES y el número nacional; acepta el prefijo duplicado y GR como alias de EL.
func Normalizar(pais, nif string) (string, string, error) {
	pais = strings.ToUpper(strings.TrimSpace(pais))
	if pais == "GR" {
		pais = "EL"
	}
	if !paises[pais] {
		return "", "", fmt.Errorf("país VIES no admitido")
	}
	nif = strings.ToUpper(strings.Join(strings.Fields(nif), ""))
	if strings.HasPrefix(nif, pais) {
		nif = nif[2:]
	} else if pais == "EL" && strings.HasPrefix(nif, "GR") {
		nif = nif[2:]
	}
	if len(nif) < 2 || len(nif) > 12 {
		return "", "", fmt.Errorf("longitud del NIF-IVA no admitida por VIES")
	}
	for _, caracter := range nif {
		if caracter < '0' || caracter > '9' {
			if caracter < 'A' || caracter > 'Z' {
				return "", "", fmt.Errorf("caracteres del NIF-IVA no admitidos")
			}
		}
	}
	return pais, nif, nil
}

type sobreSOAP struct {
	XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Cuerpo  struct {
		Respuesta *respuestaSOAP `xml:"urn:ec.europa.eu:taxud:vies:services:checkVat:types checkVatResponse"`
		Fallo     *struct{}      `xml:"http://schemas.xmlsoap.org/soap/envelope/ Fault"`
	} `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type respuestaSOAP struct {
	Pais   string `xml:"urn:ec.europa.eu:taxud:vies:services:checkVat:types countryCode"`
	Numero string `xml:"urn:ec.europa.eu:taxud:vies:services:checkVat:types vatNumber"`
	Fecha  string `xml:"urn:ec.europa.eu:taxud:vies:services:checkVat:types requestDate"`
	Valido *bool  `xml:"urn:ec.europa.eu:taxud:vies:services:checkVat:types valid"`
}

// Consultar comprueba un NIF-IVA. Solo un valid=false explícito produce no_valido; las faltas de respuesta producen no_disponible.
func (c *Cliente) Consultar(ctx context.Context, pais, numero string) (Resultado, error) {
	pais, numero, err := Normalizar(pais, numero)
	if err != nil {
		return Resultado{}, err
	}
	resultado := Resultado{Pais: pais, NIFIVA: pais + numero, Estado: NoDisponible,
		ConsultadoEl: time.Now().UTC().Format(time.RFC3339)}
	ctx, cancelar := context.WithTimeout(ctx, tiempoMaximo)
	defer cancelar()
	cuerpo := `<?xml version="1.0" encoding="UTF-8"?><soap:Envelope xmlns:soap="` + namespaceSOAP +
		`"><soap:Body><checkVat xmlns="` + namespaceVIES + `"><countryCode>` + pais +
		`</countryCode><vatNumber>` + numero + `</vatNumber></checkVat></soap:Body></soap:Envelope>`
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, strings.NewReader(cuerpo))
	if err != nil {
		resultado.Motivo = "No se pudo iniciar la consulta VIES"
		return resultado, nil
	}
	peticion.Header.Set("Content-Type", "text/xml; charset=utf-8")
	peticion.Header.Set("SOAPAction", `""`)
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		resultado.Motivo = "Servicio VIES no disponible; inténtalo más tarde"
		return resultado, nil
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		resultado.Motivo = "Servicio VIES no disponible; inténtalo más tarde"
		return resultado, nil
	}
	datos, err := io.ReadAll(io.LimitReader(respuesta.Body, limiteRespuesta+1))
	if err != nil || len(datos) > limiteRespuesta {
		resultado.Motivo = "Respuesta VIES incompleta; inténtalo más tarde"
		return resultado, nil
	}
	var sobre sobreSOAP
	if err := xml.Unmarshal(datos, &sobre); err != nil || sobre.Cuerpo.Fallo != nil || sobre.Cuerpo.Respuesta == nil {
		resultado.Motivo = "Respuesta VIES incompleta; inténtalo más tarde"
		return resultado, nil
	}
	dato := sobre.Cuerpo.Respuesta
	if strings.ToUpper(strings.TrimSpace(dato.Pais)) != pais || strings.ToUpper(strings.TrimSpace(dato.Numero)) != numero ||
		dato.Valido == nil {
		resultado.Motivo = "Respuesta VIES incoherente; inténtalo más tarde"
		return resultado, nil
	}
	_, err = time.Parse(time.DateOnly, dato.Fecha)
	if err != nil {
		_, err = time.Parse("2006-01-02Z07:00", dato.Fecha)
	}
	if err != nil {
		resultado.Motivo = "Respuesta VIES incompleta; inténtalo más tarde"
		return resultado, nil
	}
	resultado.FechaRespuesta = dato.Fecha
	resultado.Motivo = ""
	if *dato.Valido {
		resultado.Estado = Valido
	} else {
		resultado.Estado = NoValido
	}
	return resultado, nil
}
