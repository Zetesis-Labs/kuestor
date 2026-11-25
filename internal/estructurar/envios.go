package estructurar

import (
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

type envioIndex struct {
	BloqueoReal          string             `json:"bloqueo_real,omitempty"`
	TrasladoOrigen       string             `json:"traslado_origen,omitempty"`
	RequiereVerificacion bool               `json:"requiere_verificacion"`
	Conciliacion         *conciliacionIndex `json:"conciliacion,omitempty"`
	Carpeta              string             `json:"carpeta"`
	Nombre               string             `json:"nombre"`
	Momento              string             `json:"momento"`
	Operacion            string             `json:"operacion"`
	Subcapitulo          string             `json:"subcapitulo"`
	Ejercicio            string             `json:"ejercicio"`
	Estado               string             `json:"estado"`
	Registros            int                `json:"registros"`
	Cambios              int                `json:"cambios"`
	SoloPruebas          bool               `json:"solo_pruebas"`
	Pruebas              *string            `json:"pruebas"`
	EnsayoValido         *string            `json:"ensayo_valido"`
	Real                 *string            `json:"real"`
	VerificacionPruebas  *int               `json:"verificacion_pruebas"`
	VerificacionReal     *int               `json:"verificacion_real"`
	Presentacion         *string            `json:"presentacion"`
	Ficha                string             `json:"ficha"`
	Peticion             string             `json:"peticion"`
	Respuesta            *string            `json:"respuesta"`
}

type conciliacionIndex struct {
	Momento       string `json:"momento"`
	Resultado     string `json:"resultado"`
	Discrepancias int    `json:"discrepancias"`
}

type enviosFile struct {
	Version  int          `json:"version"`
	Criterio string       `json:"criterio"`
	Envios   []envioIndex `json:"envios"`
}

// loadEnvios registra como fuentes los expedientes de escritura en el LROE y los resume para el índice.
func (b *builder) loadEnvios() enviosFile {
	expedientes, err := lroeapi.Expedientes(b.root)
	if err != nil {
		fail("%v", err)
	}
	result := enviosFile{Version: 1, Criterio: lroeapi.CriterioEnvios, Envios: []envioIndex{}}
	for _, expediente := range expedientes {
		folder := b.path(filepath.FromSlash(expediente.Carpeta()))
		entry := envioIndex{Carpeta: expediente.Carpeta(), Nombre: expediente.Nombre, Momento: expediente.Momento, Operacion: expediente.Operacion,
			Subcapitulo: expediente.Subcapitulo, Ejercicio: expediente.Ejercicio, Estado: expediente.Estado, Registros: len(expediente.Registros),
			Ficha:    b.sources.add(filepath.Join(folder, "envio.json"), "ficha_envio_lroe"),
			Peticion: b.sources.add(filepath.Join(folder, expediente.Peticion), "peticion_lroe")}
		for _, registro := range expediente.Registros {
			entry.Cambios += len(registro.Cambios)
		}
		entry.SoloPruebas = expediente.SoloPruebas
		entry.BloqueoReal = lroeapi.BloqueoReal(b.root, expediente)
		entry.TrasladoOrigen = expediente.TrasladoOrigen
		entry.RequiereVerificacion = expediente.RequiereVerificacion()
		if c := expediente.Conciliacion; c != nil {
			entry.Conciliacion = &conciliacionIndex{Momento: c.Momento, Resultado: c.Resultado, Discrepancias: len(c.Discrepancias)}
		}
		entry.EnsayoValido = optional(expediente.EnsayoValido)
		if expediente.Pruebas != nil {
			entry.Pruebas = optional(expediente.Pruebas.Tipo)
			entry.VerificacionPruebas = discrepancias(expediente.Pruebas.Verificacion)
			if expediente.Pruebas.Respuesta != "" {
				b.sources.add(filepath.Join(folder, expediente.Pruebas.Respuesta), "respuesta_lroe_pruebas")
			}
		}
		if expediente.Real != nil {
			entry.Real = optional(expediente.Real.Tipo)
			entry.VerificacionReal = discrepancias(expediente.Real.Verificacion)
			entry.Presentacion = optional(expediente.Real.Presentacion.Fecha)
			if expediente.Real.Respuesta != "" {
				id := b.sources.add(filepath.Join(folder, expediente.Real.Respuesta), "respuesta_lroe")
				entry.Respuesta = &id
			}
		}
		entries, _ := os.ReadDir(folder)
		for _, file := range entries {
			if !file.IsDir() {
				b.sources.add(filepath.Join(folder, file.Name()), "archivo_envio_lroe")
			}
		}
		result.Envios = append(result.Envios, entry)
	}
	return result
}

func discrepancias(v *lroeapi.Verificacion) *int {
	if v == nil {
		return nil
	}
	n := len(v.Discrepancias)
	return &n
}
