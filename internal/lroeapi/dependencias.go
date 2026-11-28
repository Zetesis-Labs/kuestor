package lroeapi

import (
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// BloqueoReal indica la actuación previa que impide enviar una etapa de un traslado.
func BloqueoReal(root string, e *Expediente) string {
	if e.TrasladoDestino != "" {
		destino, err := LeerExpediente(root, e.TrasladoDestino)
		if err != nil {
			return "Falta el alta de destino del traslado: vuelve a completar la preparación antes de anular el origen"
		}
		if destino.TrasladoOrigen != e.Carpeta() || destino.Operacion != lroe.Alta || destino.Obligado.NIF != e.Obligado.NIF || destino.Estado == "retirado" || destino.Ejercicio == e.Ejercicio || len(destino.Registros) != 1 || len(e.Registros) != 1 || destino.Registros[0].Clave != e.Registros[0].Clave {
			return "El alta destino no corresponde a este traslado o está retirada"
		}
		if destino.Real != nil {
			return "El alta destino ya tiene un intento real: revisa ambos ejercicios antes de anular el origen"
		}
		if !ensayado(destino) {
			return "Ensaya y verifica también el alta destino antes de anular el origen real"
		}
	}
	if e.TrasladoOrigen == "" {
		return ""
	}
	origen, err := LeerExpediente(root, e.TrasladoOrigen)
	if err != nil {
		return "No se pudo leer la anulación de origen del traslado"
	}
	if origen.Operacion != lroe.Anulacion || origen.Subcapitulo != "2.1" || origen.Obligado.NIF != e.Obligado.NIF || origen.Ejercicio == e.Ejercicio || origen.SoloPruebas || len(origen.Registros) != 1 || len(e.Registros) != 1 || origen.Registros[0].Clave != e.Registros[0].Clave {
		return "La anulación de origen no corresponde a este traslado"
	}
	peticion, err := os.ReadFile(filepath.Join(root, origen.Carpeta(), origen.Peticion))
	if err != nil || origen.PeticionSHA256 == "" || archivos.DigestBytes(peticion) != origen.PeticionSHA256 {
		return "No se puede acreditar la petición de anulación de origen"
	}
	if origen.Estado == "confirmado_por_consulta" && origen.Conciliacion != nil && origen.Conciliacion.PeticionSHA256 == origen.PeticionSHA256 && len(origen.Conciliacion.Discrepancias) == 0 {
		return ""
	}
	if origen.Estado == "enviado" && origen.Real != nil && origen.Real.PeticionSHA256 == origen.PeticionSHA256 && origen.Real.Verificacion != nil && len(origen.Real.Verificacion.Discrepancias) == 0 {
		return ""
	}
	return "Antes del alta en destino, envía la anulación de origen y verifica que consta Anulado en el LROE"
}
