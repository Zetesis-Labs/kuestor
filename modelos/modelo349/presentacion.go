package modelo349

import (
	"fmt"
	"strings"
	"time"
)

// Presentacion contiene los datos preparados y el fichero generado, sin enviarlo.
type Presentacion struct {
	Declaracion Declaracion
	XML         []byte
	Fichero     []byte
}

// GenerarPresentacion prepara, valida y genera el fichero telemático completo.
// El contexto aporta fecha, hora y sello local de impresión; no son un justificante de Sede.
func GenerarPresentacion(d Declaracion, nombre, idioma string, contexto ContextoDocumento) (Presentacion, error) {
	opciones, err := opcionesPresentacion(d.Periodo, idioma, contexto)
	if err != nil {
		return Presentacion{}, err
	}
	if d.TotalesPresentes {
		if errores := Validar(d); len(errores) != 0 {
			return Presentacion{}, fmt.Errorf("declaración inválida: %v", errores)
		}
	}
	d, err = Preparar(d)
	if err != nil {
		return Presentacion{}, err
	}
	original := d
	if errores := Validar(d); len(errores) != 0 {
		return Presentacion{}, fmt.Errorf("declaración inválida: %v", errores)
	}
	soporte, err := GenerarSoporte(d)
	if err != nil {
		return Presentacion{}, err
	}
	registros, err := descomponerSoporte(soporte)
	if err != nil {
		return Presentacion{}, err
	}
	for _, r := range registros {
		if r[0] == '8' {
			opciones.AdicionalDeclarante = opciones.AdicionalDeclarante[:4] + "2" + opciones.AdicionalDeclarante[5:]
			break
		}
	}
	d, err = LeerSoporte(soporte)
	if err != nil {
		return Presentacion{}, err
	}
	opciones.Impresos, err = GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: idioma, Contexto: contexto})
	if err != nil {
		return Presentacion{}, err
	}
	xml, err := GenerarXMLImpresion(d, opciones)
	if err != nil {
		return Presentacion{}, err
	}
	fichero, err := GenerarFicheroTelematico(d, opciones, nombre)
	if err != nil {
		return Presentacion{}, err
	}
	return Presentacion{Declaracion: original, XML: xml, Fichero: fichero}, nil
}

func opcionesPresentacion(periodo, idioma string, contexto ContextoDocumento) (OpcionesXMLImpresion, error) {
	if idioma != "C" && idioma != "E" {
		return OpcionesXMLImpresion{}, fmt.Errorf("idioma de presentación no admitido: %q", idioma)
	}
	fecha, err := time.Parse("02/01/2006", contexto.FechaGeneracion)
	if err != nil {
		return OpcionesXMLImpresion{}, fmt.Errorf("fecha de generación inválida: %w", err)
	}
	hora, err := time.Parse("15:04:05", contexto.HoraGeneracion)
	if err != nil {
		return OpcionesXMLImpresion{}, fmt.Errorf("hora de generación inválida: %w", err)
	}
	fechaFichero, horaFichero := fecha, hora
	if (contexto.FechaCreacionFichero == "") != (contexto.HoraCreacionFichero == "") {
		return OpcionesXMLImpresion{}, fmt.Errorf("fecha y hora de creación del fichero deben indicarse juntas")
	}
	if contexto.FechaCreacionFichero != "" {
		fechaFichero, err = time.Parse("02/01/2006", contexto.FechaCreacionFichero)
		if err != nil {
			return OpcionesXMLImpresion{}, fmt.Errorf("fecha de creación del fichero inválida: %w", err)
		}
		horaFichero, err = time.Parse("15:04:05", contexto.HoraCreacionFichero)
		if err != nil {
			return OpcionesXMLImpresion{}, fmt.Errorf("hora de creación del fichero inválida: %w", err)
		}
	}
	fechaZIP, horaZIP := fechaFichero, horaFichero
	if (contexto.FechaCreacionZIP == "") != (contexto.HoraCreacionZIP == "") {
		return OpcionesXMLImpresion{}, fmt.Errorf("fecha y hora del ZIP deben indicarse juntas")
	}
	if contexto.FechaCreacionZIP != "" {
		fechaZIP, err = time.Parse("02/01/2006", contexto.FechaCreacionZIP)
		if err != nil {
			return OpcionesXMLImpresion{}, fmt.Errorf("fecha del ZIP inválida: %w", err)
		}
		horaZIP, err = time.Parse("15:04:05", contexto.HoraCreacionZIP)
		if err != nil {
			return OpcionesXMLImpresion{}, fmt.Errorf("hora del ZIP inválida: %w", err)
		}
	}
	if contexto.SelloElectronico == "" {
		return OpcionesXMLImpresion{}, fmt.Errorf("falta el sello local de impresión")
	}
	if len(contexto.SelloElectronico) > 15 || strings.ContainsAny(contexto.SelloElectronico, "\r\n'\x00") {
		return OpcionesXMLImpresion{}, fmt.Errorf("sello local de impresión inválido")
	}
	if len(contexto.ReferenciaImpresion) > 10 || strings.ContainsAny(contexto.ReferenciaImpresion, "\r\n'\x00") {
		return OpcionesXMLImpresion{}, fmt.Errorf("referencia de impresión inválida")
	}
	_, mes, ok := rangoPeriodo(periodo)
	if !ok || periodo == "0A" {
		return OpcionesXMLImpresion{}, fmt.Errorf("período de presentación inválido")
	}
	codigo := string("EFMBYJUGSOND"[mes-1])
	if strings.HasSuffix(periodo, "T") {
		codigo = periodo[:1]
	}
	adicional := idioma + "KO2 S10100" + strings.Repeat(" ", 12) + fecha.Format("20060102") + "INTERNET" + strings.Repeat(" ", 9) + "2020" + strings.Repeat(" ", 13)
	return OpcionesXMLImpresion{
		FechaCreacion: fechaFichero.Format("20060102"), HoraCreacion: horaFichero.Format("150405"),
		FechaZIP: fechaZIP.Format("20060102"), HoraZIP: horaZIP.Format("150405"), Origen: "YBM34920", Version: "510105",
		VersionPreimpreso: "V1.1.5 2-2020", PeriodoBizkaibai: codigo, Entorno: "P", OrigenDeclaracion: "EE", SistemaOperativo: "L", VersionPlataforma: "010162",
		AdicionalDeclarante: adicional, Campos: map[string]string{"SELLOHOJA": contexto.SelloElectronico, "IDIOMA": idioma},
	}, nil
}
