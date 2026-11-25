package modelo349

import (
	"fmt"
)

// PresentacionColectiva contiene el lote validado y su envío generado.
type PresentacionColectiva struct {
	Lote    LotePresentacion
	XML     []byte
	Fichero []byte
}

// GenerarPresentacionColectiva prepara el fichero telemático de un presentador.
func GenerarPresentacionColectiva(lote LotePresentacion, nombre, idioma string, contexto ContextoDocumento) (PresentacionColectiva, error) {
	contextos := make([]ContextoDocumento, len(lote.Declaraciones)+1)
	for i := range contextos {
		contextos[i] = contexto
	}
	return GenerarPresentacionColectivaConContextos(lote, nombre, idioma, contextos)
}

// GenerarPresentacionColectivaConContextos conserva el contexto de impresión de cada sujeto.
// El primer contexto corresponde al presentador y fija las fechas del fichero y ZIP;
// los restantes siguen el orden de los declarantes del lote y, si indican esas fechas,
// deben coincidir con las del presentador.
func GenerarPresentacionColectivaConContextos(lote LotePresentacion, nombre, idioma string, contextos []ContextoDocumento) (PresentacionColectiva, error) {
	if len(lote.Declaraciones) < 2 || len(lote.Declaraciones) > 70 {
		return PresentacionColectiva{}, fmt.Errorf("la presentación colectiva exige entre 2 y 70 declarantes")
	}
	if len(contextos) != len(lote.Declaraciones)+1 {
		return PresentacionColectiva{}, fmt.Errorf("se requiere un contexto para el presentador y cada declarante")
	}
	opciones, err := opcionesPresentacion(lote.Declaraciones[0].Periodo, idioma, contextos[0])
	if err != nil {
		return PresentacionColectiva{}, fmt.Errorf("contexto 0: %w", err)
	}
	for i, c := range contextos[1:] {
		propias, err := opcionesPresentacion(lote.Declaraciones[0].Periodo, idioma, c)
		if err != nil {
			return PresentacionColectiva{}, fmt.Errorf("contexto %d: %w", i+1, err)
		}
		if !mismoInstanteDeFichero(opciones, propias, c) {
			return PresentacionColectiva{}, fmt.Errorf("contexto %d: la fecha y hora de creación del fichero y del ZIP deben coincidir con las del presentador", i+1)
		}
	}
	if incidencias := validarPresentador(lote.Presentador); len(incidencias) != 0 {
		return PresentacionColectiva{}, fmt.Errorf("presentador inválido: %s (%s)", incidencias[0].Codigo, incidencias[0].Campo)
	}
	preparadas := make([]Declaracion, len(lote.Declaraciones))
	registros := 0
	for i, d := range lote.Declaraciones {
		if d.Ejercicio != lote.Declaraciones[0].Ejercicio || d.Periodo != lote.Declaraciones[0].Periodo {
			return PresentacionColectiva{}, fmt.Errorf("ejercicio o período distintos en el lote")
		}
		if d.TotalesPresentes {
			if errores := Validar(d); len(errores) != 0 {
				return PresentacionColectiva{}, fmt.Errorf("declaración %d inválida: %v", i+1, errores)
			}
		}
		preparadas[i], err = Preparar(d)
		if err != nil {
			return PresentacionColectiva{}, fmt.Errorf("declaración %d: %w", i+1, err)
		}
		if errores := Validar(preparadas[i]); len(errores) != 0 {
			return PresentacionColectiva{}, fmt.Errorf("declaración %d inválida: %v", i+1, errores)
		}
		registros += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
	}
	preparado := LotePresentacion{Presentador: lote.Presentador, Declaraciones: preparadas}
	preparado.Presentador.NumeroDeclarantes = len(preparadas)
	preparado.Presentador.NumeroRegistros = registros
	soporte, err := GenerarSoporteColectivo(preparado.Declaraciones, preparado.Presentador)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	lecturas, presentador, err := LeerSoporteColectivo(soporte)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	serializable := LotePresentacion{Presentador: presentador, Declaraciones: lecturas}
	opciones.AdicionalDeclarante = opciones.AdicionalDeclarante[:4] + "2" + opciones.AdicionalDeclarante[5:]
	impresos, err := generarRegistrosImpresionColectivo(serializable, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: idioma}, contextos)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	xml, err := GenerarXMLImpresionColectivo(serializable, opciones, impresos)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	fichero, err := comprimirXMLImpresion(xml, nombre, opciones)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	return PresentacionColectiva{Lote: preparado, XML: xml, Fichero: fichero}, nil
}

func mismoInstanteDeFichero(presentador, declarante OpcionesXMLImpresion, contexto ContextoDocumento) bool {
	if contexto.FechaCreacionFichero != "" && (declarante.FechaCreacion != presentador.FechaCreacion || declarante.HoraCreacion != presentador.HoraCreacion) {
		return false
	}
	if contexto.FechaCreacionZIP != "" && (declarante.FechaZIP != presentador.FechaZIP || declarante.HoraZIP != presentador.HoraZIP) {
		return false
	}
	return true
}
