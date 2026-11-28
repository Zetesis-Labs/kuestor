package lroeapi

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// Bienes son las altas de bienes afectos o de inversión de un ejercicio que decide el titular. Viven en asistencia/ y
// de ellas sale el expediente de alta del 3.1.
type Bienes struct {
	Ejercicio string          `json:"ejercicio"`
	Criterio  string          `json:"criterio"`
	Bienes    []lroe.AltaBien `json:"bienes"`
}

// PrepararBienes forma el expediente de alta del 3.1 de un ejercicio, validado contra el XSD, sin enviarlo.
func PrepararBienes(root string, momento time.Time, nombre string, obligado lroe.Obligado, bienes Bienes) (*Expediente, error) {
	if !safeName.MatchString(nombre) || !anyo.MatchString(bienes.Ejercicio) {
		return nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	if folder, ok := latest(root); ok {
		vigentes, err := bienesDeAltaEnEjercicio(folder, bienes.Ejercicio)
		if err != nil {
			return nil, err
		}
		for _, b := range bienes.Bienes {
			if vigentes[b.Referencia] {
				return nil, fmt.Errorf("B4_2000195: el bien %s ya está dado de alta en el 3.1; un alta nueva lleva otra referencia", b.Referencia)
			}
		}
	}
	request, err := lroe.EscribirAltaBienes(obligado, bienes.Ejercicio, bienes.Bienes)
	if err != nil {
		return nil, err
	}
	if err := ValidarXSD(request, lroe.EsquemaAltaBienes); err != nil {
		return nil, err
	}
	expediente := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado,
		Subcapitulo: lroe.BienesAlta.Codigo, Operacion: lroe.Alta, Ejercicio: bienes.Ejercicio, Esquema: lroe.EsquemaAltaBienes,
		Peticion: peticionFile, Estado: "preparado", Criterio: CriterioEnvios,
		carpeta: CarpetaEnvios + "/" + momento.Format("2006-01-02T150405") + "-" + nombre}
	for _, b := range bienes.Bienes {
		titulo := []string{b.Referencia, b.Descripcion, b.FechaOperacion}
		if b.ValorAmortizableInicial != "" {
			titulo = append(titulo, b.ValorAmortizableInicial+" €")
		}
		expediente.Registros = append(expediente.Registros, Registro{Clave: b.ID(), Titulo: strings.Join(titulo, " · ")})
	}
	target := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	if _, err := os.Stat(target); err == nil {
		return nil, fmt.Errorf("ya existe %s", expediente.carpeta)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	if err := crear(root, expediente, request); err != nil {
		return nil, err
	}
	return expediente, nil
}

// ReferenciasSinAlta son las referencias de bien que los ajustes del 2.1 usan y no están entre las altas.
func ReferenciasSinAlta(ajustes Ajustes, bienes Bienes) []string {
	altas := map[string]bool{}
	for _, b := range bienes.Bienes {
		altas[b.Referencia] = true
	}
	var faltan []string
	for _, a := range ajustes.Ajustes {
		for _, l := range a.Lineas {
			if ref := l.Campos["ReferenciaBien"]; ref != "" && !altas[ref] {
				faltan = append(faltan, ref)
			}
		}
	}
	return faltan
}

func bienesDeAltaEnEjercicio(folder, ejercicio string) (map[string]bool, error) {
	paginas, err := paginasEn(folder, ejercicio, lroe.BienesAlta.Codigo)
	if err != nil {
		return nil, err
	}
	vigentes := map[string]bool{}
	for _, pagina := range paginas {
		bienes, err := lroe.LeerBienesAnotados(pagina)
		if err != nil {
			return nil, err
		}
		for _, b := range bienes {
			if b.Estado != "Anulado" {
				vigentes[strings.TrimPrefix(b.Clave, "3.1|")] = true
			}
		}
	}
	return vigentes, nil
}
