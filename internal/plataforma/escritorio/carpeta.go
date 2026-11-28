// Package escritorio prepara los datos privados que utiliza el servidor local.
package escritorio

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/config"
)

// Abrir reserva la carpeta hasta el cierre del fichero y carga la clave de los secretos de esta instalación.
func Abrir(ruta, panel string, cifrar bool) (config.Config, *os.File, error) {
	if !filepath.IsAbs(panel) {
		return config.Config{}, nil, errors.New("el escritorio necesita rutas absolutas para los datos y el panel")
	}
	if _, err := os.Stat(filepath.Join(panel, "index.html")); err != nil {
		return config.Config{}, nil, fmt.Errorf("abrir panel: %w", err)
	}
	cfg, archivo, err := AbrirDatos(ruta, cifrar)
	cfg.Panel = panel
	return cfg, archivo, err
}

// AbrirDatos hace lo mismo que Abrir sin el panel, que es lo que necesitan las copias. Si la carpeta no tiene
// instalación, la crea.
func AbrirDatos(ruta string, cifrar bool) (config.Config, *os.File, error) {
	var cfg config.Config
	if !filepath.IsAbs(ruta) {
		return cfg, nil, errors.New("el escritorio necesita rutas absolutas para los datos y el panel")
	}
	archivo, err := Reservar(ruta)
	if err != nil {
		return cfg, nil, err
	}
	base := filepath.Join(ruta, "kuestor.db")
	if err := baseDeInstalacionUsada(base, filepath.Join(ruta, "objetos")); err != nil {
		archivo.Close()
		return cfg, nil, err
	}
	clave, err := claveEnLlavero(filepath.Join(ruta, "secretos.id"), base, servicioSecretos)
	if err != nil {
		archivo.Close()
		return cfg, nil, err
	}
	claveBD, err := claveDeBase(ruta, base, cifrar)
	if err != nil {
		archivo.Close()
		return cfg, nil, err
	}
	return config.Config{SQLite: base, ClaveSQLite: claveBD, ClaveSecretos: clave, ObjetosCarpeta: filepath.Join(ruta, "objetos"),
		Trabajo: filepath.Join(ruta, "trabajo"), Direccion: "127.0.0.1:0"}, archivo, nil
}

// Reservar crea la carpeta si falta y la reserva para este proceso hasta que se cierre el fichero devuelto; falla si
// otro proceso la tiene abierta.
func Reservar(ruta string) (*os.File, error) {
	if err := os.MkdirAll(ruta, 0o700); err != nil {
		return nil, err
	}
	archivo, err := os.OpenFile(filepath.Join(ruta, "instancia.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := bloquear(archivo); err != nil {
		archivo.Close()
		return nil, fmt.Errorf("reservar la instancia local (comprueba si ya está abierta): %w", err)
	}
	return archivo, nil
}

// Instalada dice si la carpeta tiene ya la base de una instalación.
func Instalada(ruta string) (bool, error) {
	_, err := os.Stat(filepath.Join(ruta, "kuestor.db"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func baseDeInstalacionUsada(base, objetos string) error {
	if _, err := os.Stat(base); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	entradas, err := os.ReadDir(objetos)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(entradas) == 0) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("comprobar los documentos de la instalación: %w", err)
	}
	return errors.New("falta la base de datos de esta instalación (kuestor.db) y quedan sus documentos: recupérala de una copia, o aparta la carpeta de datos para empezar de cero")
}

func guardarPrivado(destino string, contenido []byte) error {
	f, err := os.CreateTemp(filepath.Dir(destino), ".clave-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(contenido)
	if err == nil {
		err = f.Sync()
	}
	if cierre := f.Close(); err == nil {
		err = cierre
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), destino)
}
