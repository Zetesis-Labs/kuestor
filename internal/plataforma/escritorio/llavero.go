package escritorio

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/zalando/go-keyring"
)

const (
	servicioLlavero  = "Kuestor · base local"
	servicioSecretos = "Kuestor · secretos locales"
)

func claveDeBase(ruta, base string, cifrar bool) ([]byte, error) {
	referencia := filepath.Join(ruta, "llavero.id")
	if _, err := os.Stat(referencia); errors.Is(err, os.ErrNotExist) && !cifrar {
		return nil, nil
	}
	return claveEnLlavero(referencia, base, servicioLlavero)
}

func claveEnLlavero(referencia, base, servicio string) ([]byte, error) {
	datos, err := os.ReadFile(referencia)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(base); err == nil {
			return nil, errors.New("falta la referencia del llavero de la base existente; recupera su configuración original")
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		id, err := uuid.NewRandom()
		if err != nil {
			return nil, err
		}
		clave := make([]byte, 32)
		if _, err = rand.Read(clave); err != nil {
			return nil, err
		}
		if err = keyring.Set(servicio, id.String(), base64.StdEncoding.EncodeToString(clave)); err != nil {
			return nil, fmt.Errorf("guardar la clave en el llavero: %w", err)
		}
		guardada, err := leerLlavero(servicio, id)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(clave, guardada) {
			return nil, errors.New("el llavero no devolvió la clave que se acaba de guardar")
		}
		if err = guardarPrivado(referencia, []byte(id.String())); err != nil {
			return nil, fmt.Errorf("guardar la referencia del llavero: %w", err)
		}
		return guardada, nil
	}
	id, err := uuid.Parse(string(datos))
	if err != nil {
		return nil, errors.New("la referencia del llavero de la base está dañada")
	}
	return leerLlavero(servicio, id)
}

func leerLlavero(servicio string, id uuid.UUID) ([]byte, error) {
	texto, err := keyring.Get(servicio, id.String())
	if err != nil {
		return nil, fmt.Errorf("abrir la clave de la base en el llavero del sistema: %w", err)
	}
	clave, err := base64.StdEncoding.DecodeString(texto)
	if err != nil || len(clave) != 32 {
		return nil, errors.New("la clave de la base en el llavero está dañada")
	}
	return clave, nil
}
