package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

type documentoGeneradoIVA struct {
	Nombre string
	Datos  []byte
}

func plantillaPDFIVA(modelo string) ([]byte, error) {
	nombre, huella, variable := "YBIVA25B.PDF", "5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f", "KUESTOR_PLANTILLA_IVA_303"
	if modelo == "390" {
		nombre, huella, variable = "YBIVA25.PDF", "2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa", "KUESTOR_PLANTILLA_IVA_390"
	}
	ruta := os.Getenv(variable)
	if ruta == "" {
		ruta = filepath.Join("/opt/kuestor/plantillas/iva", nombre)
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, fmt.Errorf("plantilla oficial IVA no disponible: %w", err)
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != huella {
		return nil, fmt.Errorf("plantilla oficial IVA distinta de la versión fijada")
	}
	return b, nil
}

func documentosInstantaneaIVA(v vistaPreparacionIVA, momento time.Time) ([]documentoGeneradoIVA, error) {
	if !v.Exportable || len(v.Declaracion) == 0 {
		return nil, fmt.Errorf("la preparación IVA no es exportable")
	}
	plantilla, err := plantillaPDFIVA(v.Modelo)
	if err != nil {
		return nil, err
	}
	fecha, hora := momento.Format("02/01/2006"), momento.Format("15:04:05")
	if v.Modelo == "303" {
		var d modelo303.Declaracion
		if err := json.Unmarshal(v.Declaracion, &d); err != nil {
			return nil, err
		}
		contexto := modelo303.ContextoDocumento{FechaGeneracion: fecha, HoraGeneracion: hora, SelloElectronico: "KUESTORBORRADOR"}
		p, err := modelo303.GenerarPresentacion(d, fmt.Sprintf("modelo-303-%d-%s.303", v.Ejercicio, v.Periodo), "C", contexto)
		if err != nil {
			return nil, err
		}
		intercambio, err := modelo303.GenerarIntercambio(d)
		if err != nil {
			return nil, err
		}
		pdf, err := modelo303.GenerarDocumentoPDF(d, modelo303.DocumentoPDF{Tipo: modelo303.DocumentoPapelInteresado, Idioma: "C", Borrador: true, Plantilla: plantilla, Contexto: contexto})
		if err != nil {
			return nil, err
		}
		documentos := []documentoGeneradoIVA{{"modelo-303.303", p.Fichero}, {"modelo-303.json", intercambio}, {"modelo-303.pdf", pdf}}
		for _, generado := range documentos {
			if err := archivo.ValidarDocumentoPreparado(v.Modelo, generado.Nombre, generado.Datos); err != nil {
				return nil, err
			}
		}
		return documentos, nil
	}
	var d modelo390.Declaracion
	if err := json.Unmarshal(v.Declaracion, &d); err != nil {
		return nil, err
	}
	contexto := modelo390.ContextoDocumento{FechaGeneracion: fecha, HoraGeneracion: hora, SelloElectronico: "KUESTORBORRADOR"}
	p, err := modelo390.GenerarPresentacion(d, fmt.Sprintf("modelo-390-%d.390", v.Ejercicio), "C", contexto)
	if err != nil {
		return nil, err
	}
	intercambio, err := modelo390.GenerarIntercambio(d)
	if err != nil {
		return nil, err
	}
	pdf, err := modelo390.GenerarDocumentoPDF(d, modelo390.DocumentoPDF{Tipo: modelo390.DocumentoPapelInteresado, Idioma: "C", Borrador: true, Plantilla: plantilla, Contexto: contexto})
	if err != nil {
		return nil, err
	}
	documentos := []documentoGeneradoIVA{{"modelo-390.390", p.Fichero}, {"modelo-390.json", intercambio}, {"modelo-390.pdf", pdf}}
	for _, generado := range documentos {
		if err := archivo.ValidarDocumentoPreparado(v.Modelo, generado.Nombre, generado.Datos); err != nil {
			return nil, err
		}
	}
	return documentos, nil
}
