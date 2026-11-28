package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"os"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func plantillaPDF349() ([]byte, error) {
	ruta := os.Getenv("KUESTOR_PLANTILLA_349")
	if ruta == "" {
		ruta = "/opt/kuestor/plantillas/349/YB34920.pdf"
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, fmt.Errorf("La plantilla oficial del borrador 349 no está disponible: %w", err)
	}
	h := sha256.Sum256(datos)
	if hex.EncodeToString(h[:]) != "ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e" {
		return nil, fmt.Errorf("La plantilla del borrador 349 no coincide con la versión oficial fijada")
	}
	return datos, nil
}

func exportarVista349(v vista349, formato string, momento time.Time) ([]byte, string, string, error) {
	if v.Borrador.Bloqueado {
		return nil, "", "", fmt.Errorf("Revisa los datos pendientes del 349 antes de generar el fichero")
	}
	var datos []byte
	var err error
	tipo, ext := "text/plain; charset=iso-8859-1", "txt"
	contexto := modelo349.ContextoDocumento{FechaGeneracion: momento.Format("02/01/2006"), HoraGeneracion: momento.Format("15:04:05"), SelloElectronico: "KUESTORBORRADOR"}
	switch formato {
	case "", "txt":
		datos, err = modelo349.GenerarSoporte(v.Declaracion)
	case "json":
		tipo, ext = "application/json", "json"
		datos, err = modelo349.GenerarIntercambio(v.Declaracion)
	case "349":
		tipo, ext = "application/octet-stream", "349"
		var p modelo349.Presentacion
		p, err = modelo349.GenerarPresentacion(v.Declaracion, fmt.Sprintf("modelo-349-%d-%s.349", v.Declaracion.Ejercicio, v.Declaracion.Periodo), "C", contexto)
		datos = p.Fichero
	case "pdf":
		tipo, ext = "application/pdf", "pdf"
		var plantilla []byte
		plantilla, err = plantillaPDF349()
		if err == nil {
			datos, err = modelo349.GenerarImpresoPDF(v.Declaracion, modelo349.DocumentoPDF{Tipo: modelo349.DocumentoNetImpreso, Idioma: "C", Plantilla: plantilla, Borrador: true, Contexto: contexto})
		}
	default:
		err = fmt.Errorf("Formato 349 desconocido")
	}
	return datos, tipo, ext, err
}

func documentosInstantanea349(s expedientes.Instantanea, momento time.Time) ([]archivo.DocumentoPreparado, error) {
	var vista vista349
	if err := json.Unmarshal(s.CalculoOriginal, &vista); err != nil {
		return nil, err
	}
	formatos := []string{"txt", "json", "349"}
	if _, err := plantillaPDF349(); err == nil {
		formatos = append(formatos, "pdf")
	}
	documentos := make([]archivo.DocumentoPreparado, 0, len(formatos))
	for _, formato := range formatos {
		datos, _, extension, err := exportarVista349(vista, formato, momento)
		if err != nil {
			return nil, err
		}
		documentos = append(documentos, archivo.DocumentoPreparado{Nombre: "modelo-349." + extension, Datos: datos})
	}
	return documentos, nil
}
