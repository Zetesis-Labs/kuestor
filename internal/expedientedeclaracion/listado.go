package expedientedeclaracion

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

// ListarClaves descubre expedientes conservados y valida su identidad e integridad.
func ListarClaves(raiz string) ([]expedientes.ClaveDeclaracion, error) {
	claves := []expedientes.ClaveDeclaracion{}
	entradas, err := os.ReadDir(filepath.Join(raiz, Carpeta))
	if errors.Is(err, os.ErrNotExist) {
		return claves, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entrada := range entradas {
		if !entrada.IsDir() {
			continue
		}
		versiones, err := os.ReadDir(filepath.Join(raiz, Carpeta, entrada.Name(), "versiones"))
		if err != nil {
			return nil, err
		}
		var clave *expedientes.ClaveDeclaracion
		for _, version := range versiones {
			if !version.IsDir() {
				continue
			}
			var v expedientes.VersionPreparacion
			if err := leerJSON(filepath.Join(raiz, Carpeta, entrada.Name(), "versiones", version.Name(), "version.json"), &v); err != nil {
				return nil, err
			}
			carpeta, err := carpetaClave(v.Clave)
			if err != nil || filepath.Base(carpeta) != entrada.Name() {
				return nil, fmt.Errorf("clave de declaración fuera de su carpeta")
			}
			if clave != nil && *clave != v.Clave {
				return nil, fmt.Errorf("identidades distintas en el mismo expediente")
			}
			c := v.Clave
			clave = &c
		}
		if clave != nil {
			if _, err := Leer(raiz, *clave, nil); err != nil {
				return nil, err
			}
			claves = append(claves, *clave)
		}
	}
	return claves, nil
}
