package estructurar

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

// IVADelEjercicio recalcula el IVA de un ejercicio con el mismo criterio con que Build escribe
// datos/ejercicios/<año>/iva.json, pero a partir de lo ya derivado en datos/ y con anotaciones añadidas que no están en
// el libro (ADR 0024). Sin añadidas da lo que hay en ese fichero.
func IVADelEjercicio(root string, year int, anadidas []*registros.Lroe) (declaraciones.Year, error) {
	var indice struct {
		Corte      string `json:"corte_exportaciones"`
		Ejercicios []struct {
			Ejercicio int `json:"ejercicio"`
		} `json:"ejercicios"`
	}
	if err := archivos.ReadJSON(filepath.Join(root, "datos", "indice.json"), &indice); err != nil {
		return declaraciones.Year{}, fmt.Errorf("índice de los datos: %w", err)
	}
	var libro []*registros.Lroe
	for _, ejercicio := range indice.Ejercicios {
		var anotaciones struct {
			Registros []*registros.Lroe `json:"registros"`
		}
		if err := leerSiExiste(root, ejercicio.Ejercicio, "lroe.json", &anotaciones); err != nil {
			return declaraciones.Year{}, err
		}
		libro = append(libro, anotaciones.Registros...)
	}
	libro = append(libro, anadidas...)
	var documentos, anteriores struct {
		Registros []*registros.Document `json:"registros"`
	}
	if err := leerSiExiste(root, year, "documentos.json", &documentos); err != nil {
		return declaraciones.Year{}, err
	}
	if err := leerSiExiste(root, year-1, "documentos.json", &anteriores); err != nil {
		return declaraciones.Year{}, err
	}
	estado, err := configuracionfiscal.Leer(root)
	if err != nil {
		return declaraciones.Year{}, fmt.Errorf("configuración fiscal: %w", err)
	}
	agenda, err := estado.Datos.Obligaciones()
	if err != nil {
		return declaraciones.Year{}, fmt.Errorf("obligaciones: %w", err)
	}
	primero := ""
	for _, obligacion := range agenda.Obligaciones {
		if obligacion.Modelo == "303" && (primero == "" || obligacion.Desde < primero) {
			primero = obligacion.Desde
		}
	}
	confirmado := false
	var decisiones expedientes.Archivo
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(expedientes.Ruta)), &decisiones); err != nil && !errors.Is(err, os.ErrNotExist) {
		return declaraciones.Year{}, fmt.Errorf("decisiones sobre los expedientes: %w", err)
	}
	for _, decision := range decisiones.Decisiones {
		if decision.Estado == "cerrado" && decision.Modelo == "390" && decision.Ejercicio == year-1 && decision.Periodo == "ANUAL" {
			confirmado = true
		}
	}
	return declaraciones.VatYearConContexto(year, indice.Corte, documentos.Registros, libro, primero, contextoIVA(anteriores.Registros, confirmado)), nil
}

func leerSiExiste(root string, year int, nombre string, destino any) error {
	err := archivos.ReadJSON(filepath.Join(root, "datos", "ejercicios", fmt.Sprint(year), nombre), destino)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s de %d: %w", nombre, year, err)
	}
	return nil
}
