package lroeapi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

// Reglas lee las reglas recurrentes del archivo; sin archivo no hay reglas.
func Reglas(root string) ([]recurrentes.Regla, error) {
	var file recurrentes.Archivo
	err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(recurrentes.Ruta)), &file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", recurrentes.Ruta, err)
	}
	return file.Reglas, nil
}

// GastosSinFacturaDelLibro son las anotaciones del 2.2 de datos/, de todos los ejercicios, con su estado.
func GastosSinFacturaDelLibro(root string) ([]recurrentes.Existente, error) {
	var index struct {
		Ejercicios []struct {
			Archivos struct {
				Lroe string `json:"lroe"`
			} `json:"archivos"`
		} `json:"ejercicios"`
	}
	if err := archivos.ReadJSON(filepath.Join(root, "datos/indice.json"), &index); err != nil {
		return nil, err
	}
	var result []recurrentes.Existente
	for _, year := range index.Ejercicios {
		if year.Archivos.Lroe == "" {
			continue
		}
		var file struct {
			Registros []*registros.Lroe `json:"registros"`
		}
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(year.Archivos.Lroe)), &file); err != nil {
			return nil, err
		}
		for _, record := range file.Registros {
			if record.CamposOrigen == nil {
				continue
			}
			subchapter, _ := record.CamposOrigen.Get("Subcapítulo")
			if text, _ := subchapter.(string); !strings.HasPrefix(text, lroe.GastosSinFactura.Codigo) {
				continue
			}
			gasto, err := lroe.GastoSinFacturaDeFila(record.CamposOrigen)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", record.ID, err)
			}
			state := ""
			if record.EstadoLroe != nil {
				state = *record.EstadoLroe
			}
			result = append(result, recurrentes.Existente{Gasto: gasto, Estado: state})
		}
	}
	return result, nil
}

// Comparadas contrasta las reglas con el libro a fecha de hoy.
func Comparadas(root, hoy string) ([]recurrentes.Comparada, error) {
	rules, err := Reglas(root)
	if err != nil {
		return nil, err
	}
	expected, err := recurrentes.Esperadas(rules, hoy)
	if err != nil {
		return nil, err
	}
	existing, err := GastosSinFacturaDelLibro(root)
	if err != nil {
		return nil, err
	}
	return recurrentes.Comparar(expected, existing), nil
}

// MaximoEjerciciosAnteriores es cuántos ejercicios antes del actual admite una sincronización.
const MaximoEjerciciosAnteriores = 10

// ConEjerciciosDesde añade a los ejercicios dados los que van de desde al actual, en orden; con desde a cero los deja
// como están.
func ConEjerciciosDesde(ejercicios []string, desde, actual int) ([]string, error) {
	if desde == 0 {
		return ejercicios, nil
	}
	if desde > actual || desde < actual-MaximoEjerciciosAnteriores {
		return nil, fmt.Errorf("el primer ejercicio que consultar tiene que estar entre %d y %d", actual-MaximoEjerciciosAnteriores, actual)
	}
	todos := slices.Clone(ejercicios)
	for año := desde; año <= actual; año++ {
		if texto := strconv.Itoa(año); !slices.Contains(todos, texto) {
			todos = append(todos, texto)
		}
	}
	slices.Sort(todos)
	return todos, nil
}

// Ejercicios son los del LROE de la última importación y el del año en curso.
func Ejercicios(root string, now time.Time) ([]string, error) {
	years := []string{strconv.Itoa(now.Year())}
	inventory, _, err := inventario.Leer(root)
	if err != nil {
		return nil, err
	}
	if n := len(inventory.Importaciones); n > 0 {
		for _, entry := range inventory.Importaciones[n-1].Archivos {
			if !strings.HasPrefix(entry.Tipo, "lroe_") {
				continue
			}
			for _, year := range entry.Ejercicios {
				if !slices.Contains(years, year) {
					years = append(years, year)
				}
			}
		}
	}
	slices.Sort(years)
	return years, nil
}

// ConectarA abre el certificado guardado con su contraseña y devuelve el envío a una URL del LROE: la consulta o la
// presentación, real o de pruebas.
func ConectarA(dir, password, url string) (Envio, error) {
	p12, err := os.ReadFile(filepath.Join(dir, certFile))
	if err != nil {
		return nil, fmt.Errorf("no hay certificado guardado: %w", err)
	}
	certificate, _, err := decode(p12, password)
	if err != nil {
		return nil, err
	}
	client, err := clientWith(certificate)
	if err != nil {
		return nil, err
	}
	return func(cabecera string, peticion []byte) (Respuesta, error) {
		return send(client, url, cabecera, peticion)
	}, nil
}
