package modelo303

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/impresioniva"
)

type TipoDocumentoPDF string

const (
	DocumentoNetImpreso          TipoDocumentoPDF = "NET_IMPRESO"
	DocumentoNetInsIndividual    TipoDocumentoPDF = "NET_INS_IND"
	DocumentoNetInsColectivo     TipoDocumentoPDF = "NET_INS_COL"
	DocumentoPapelAdministracion TipoDocumentoPDF = "PAPEL_IMPRESO_ADM"
	DocumentoPapelInteresado     TipoDocumentoPDF = "PAPEL_IMPRESO_INT"
)

type ContextoDocumento struct {
	RutaFichero          string
	TamanoFichero        string
	FechaFichero         string
	FechaFirma           string
	FechaGeneracion      string
	HoraGeneracion       string
	SelloElectronico     string
	ReferenciaImpresion  string
	VersionOrigen        string
	PlantillaPDF         string
	FechaCreacionFichero string
	HoraCreacionFichero  string
	FechaCreacionZIP     string
	HoraCreacionZIP      string
}

type DocumentoPDF struct {
	Plantilla []byte
	Borrador  bool
	Tipo      TipoDocumentoPDF
	Idioma    string
	Contexto  ContextoDocumento
}

// GenerarRegistrosImpresion genera las páginas RIM telemáticas 303 desde la declaración.
func GenerarRegistrosImpresion(d Declaracion, pedido DocumentoPDF) ([]string, error) {
	return generarRegistrosImpresion(d, pedido, 1)
}

// GenerarRegistrosImpresionColectivo devuelve las páginas RIM de cada declarante en orden.
func GenerarRegistrosImpresionColectivo(declaraciones []Declaracion, pedidos []DocumentoPDF) ([][]string, error) {
	if len(declaraciones) < 2 || len(declaraciones) != len(pedidos) {
		return nil, fmt.Errorf("RIM colectivo 303: se requieren declaraciones y pedidos correspondientes")
	}
	resultado := make([][]string, 0, len(declaraciones))
	for i, d := range declaraciones {
		lineas, err := generarRegistrosImpresion(d, pedidos[i], i+1)
		if err != nil {
			return nil, fmt.Errorf("declarante %d: %w", i+1, err)
		}
		resultado = append(resultado, lineas)
	}
	return resultado, nil
}

func generarRegistrosImpresion(d Declaracion, pedido DocumentoPDF, indice int) ([]string, error) {
	if pedido.Tipo != DocumentoNetImpreso {
		return nil, fmt.Errorf("RIM: documento distinto de NET_IMPRESO")
	}
	datos, contexto, err := datosDocumento(d, pedido, indice)
	if err != nil {
		return nil, err
	}
	return impresioniva.GenerarRIM(datos, contexto)
}

func datosDocumento(d Declaracion, pedido DocumentoPDF, indice int) (impresioniva.Datos, impresioniva.Contexto, error) {
	identidad := EvaluarIdentidadImpresion(d, ContextoIdentidadImpresion{Internet: strings.HasPrefix(string(pedido.Tipo), "NET_")})
	if len(identidad.Errores) > 0 {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("identidad de impresión inválida: %v", identidad.Errores)
	}
	if incidencias := Validar(d); len(incidencias) != 0 {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("RIM 303: declaración inválida: %v", incidencias)
	}
	if d.Ejercicio != 2026 {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("RIM 303: tipo o ejercicio no admitido")
	}
	if d.Actividad.Tipo != "" && d.Actividad.Tipo != "1" && d.Actividad.Tipo != "2" && d.Actividad.Tipo != "3" {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("RIM 303: tipo de actividad inválido")
	}
	otros := map[string]string{
		"Declarante.EMAIL":   strings.ToUpper(d.Declarante.Correo),
		"Declarante.TFNO":    d.Declarante.Telefono,
		"Declarante.ACT_DES": d.Actividad.Descripcion,
		"Declarante.AP_EPIG": d.Actividad.Epigrafe,
	}
	pago, err := datosPagoRIM(d)
	if err != nil {
		return impresioniva.Datos{}, impresioniva.Contexto{}, err
	}
	for clave, valor := range pago {
		otros[clave] = valor
	}
	fraccionamiento, err := datosFraccionamientoRIM(d)
	if err != nil {
		return impresioniva.Datos{}, impresioniva.Contexto{}, err
	}
	for clave, valor := range fraccionamiento {
		otros[clave] = valor
	}
	textos := maps.Clone(d.Textos)
	if len(fraccionamiento) > 0 {
		if textos == nil {
			textos = map[string]string{}
		}
		textos["185"] = "X"
	}
	if d.PorcentajeProrrataImpresion != 0 {
		otros["Declaracion.POR_PRORR_IMP"] = strconv.Itoa(d.PorcentajeProrrataImpresion)
	}
	casillas := make(map[string]impresioniva.Valor, len(d.Casillas))
	for k, v := range d.Casillas {
		casillas[k] = impresioniva.Valor{Centimos: int64(v.Centimos), Presente: v.Presente}
	}
	porcentajes := make(map[string]int64, len(d.Porcentajes))
	for k, v := range d.Porcentajes {
		porcentajes[k] = int64(v)
	}
	marcas := make(map[string]bool, len(d.Marcas)+2)
	for k, v := range d.Marcas {
		marcas[k] = v
	}
	if d.Complementaria {
		marcas["1"] = true
	}
	if d.SinActividad {
		marcas["37"] = true
	}
	plantilla := "YBIVA25B.PDF"
	version := "OV1.1.1 2-2026"
	if d.Periodo == "1M" || d.Periodo == "01M" {
		plantilla = "YBIVA25.PDF"
		version = "OV1.1.1 2-2024"
	}
	if pedido.Contexto.PlantillaPDF != "" && pedido.Contexto.PlantillaPDF != plantilla {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("RIM 303: plantilla PDF distinta de la versión fijada: %q", pedido.Contexto.PlantillaPDF)
	}
	if pedido.Contexto.VersionOrigen != "" && pedido.Contexto.VersionOrigen != version {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("RIM 303: versión de origen distinta de la fijada: %q", pedido.Contexto.VersionOrigen)
	}
	return impresioniva.Datos{Modelo: "303", Ejercicio: d.Ejercicio, Periodo: d.Periodo, NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre, Casillas: casillas, Porcentajes: porcentajes, Marcas: marcas, Textos: textos, Otros: otros}, impresioniva.Contexto{Idioma: pedido.Idioma, Fecha: pedido.Contexto.FechaGeneracion, Hora: pedido.Contexto.HoraGeneracion, Sello: pedido.Contexto.SelloElectronico, Referencia: pedido.Contexto.ReferenciaImpresion, VersionOrigen: version, PlantillaPDF: plantilla, Indice: indice}, nil
}
