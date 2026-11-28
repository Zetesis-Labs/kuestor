package objetos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type almacenCarpeta struct{ ruta string }

// AbrirCarpeta abre un almacén en ruta y crea la carpeta si falta.
func AbrirCarpeta(ruta string) (Almacen, error) {
	if ruta == "" {
		return nil, errors.New("objetos: la carpeta es obligatoria")
	}
	absoluta, err := filepath.Abs(ruta)
	if err != nil {
		return nil, fmt.Errorf("objetos: resolver carpeta: %w", err)
	}
	if err := os.MkdirAll(absoluta, 0o700); err != nil {
		return nil, fmt.Errorf("objetos: crear carpeta: %w", err)
	}
	raiz, err := os.OpenRoot(absoluta)
	if err != nil {
		return nil, fmt.Errorf("objetos: abrir carpeta: %w", err)
	}
	if err := raiz.Close(); err != nil {
		return nil, fmt.Errorf("objetos: cerrar carpeta: %w", err)
	}
	return &almacenCarpeta{ruta: absoluta}, nil
}

func (a *almacenCarpeta) Cubo() string { return a.ruta }

func (a *almacenCarpeta) AsegurarCubo(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(a.ruta, 0o700); err != nil {
		return fmt.Errorf("objetos: crear carpeta: %w", err)
	}
	return a.Comprobar(ctx)
}

func (a *almacenCarpeta) Comprobar(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raiz, err := os.OpenRoot(a.ruta)
	if err != nil {
		return fmt.Errorf("objetos: comprobar carpeta: %w", err)
	}
	return raiz.Close()
}

func (a *almacenCarpeta) Guardar(ctx context.Context, clave string, lector io.Reader, bytes int64, _ string) error {
	if err := ValidarClave(clave); err != nil {
		return err
	}
	if bytes < -1 {
		return errors.New("objetos: longitud inválida")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raiz, err := os.OpenRoot(a.ruta)
	if err != nil {
		return fmt.Errorf("objetos: abrir carpeta: %w", err)
	}
	defer raiz.Close()
	if err := raiz.MkdirAll(path.Dir(clave), 0o700); err != nil {
		return fmt.Errorf("objetos: crear directorio de %q: %w", clave, err)
	}
	var aleatorio [16]byte
	if _, err := rand.Read(aleatorio[:]); err != nil {
		return fmt.Errorf("objetos: preparar temporal: %w", err)
	}
	temporal := path.Join(path.Dir(clave), ".kuestor-"+hex.EncodeToString(aleatorio[:])+".tmp")
	f, err := raiz.OpenFile(temporal, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("objetos: crear temporal: %w", err)
	}
	defer raiz.Remove(temporal)
	n, err := io.Copy(f, lectorConContexto{ctx, lector})
	if err == nil && bytes >= 0 && n != bytes {
		err = fmt.Errorf("longitud %d; esperada %d", n, bytes)
	}
	if err == nil {
		err = f.Sync()
	}
	if cierre := f.Close(); err == nil {
		err = cierre
	}
	if err != nil {
		return fmt.Errorf("objetos: guardar %q: %w", clave, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := raiz.Rename(temporal, clave); err != nil {
		return fmt.Errorf("objetos: publicar %q: %w", clave, err)
	}
	return nil
}

func (a *almacenCarpeta) Abrir(ctx context.Context, clave string) (io.ReadCloser, error) {
	if err := ValidarClave(clave); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raiz, err := os.OpenRoot(a.ruta)
	if err != nil {
		return nil, fmt.Errorf("objetos: abrir carpeta: %w", err)
	}
	f, err := raiz.Open(clave)
	if err != nil {
		raiz.Close()
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("objetos: no existe %q en la carpeta %q", clave, a.ruta)
		}
		return nil, fmt.Errorf("objetos: abrir %q: %w", clave, err)
	}
	info, err := f.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("no es un fichero regular")
	}
	if err != nil {
		f.Close()
		raiz.Close()
		return nil, fmt.Errorf("objetos: abrir %q: %w", clave, err)
	}
	return &ficheroEnRaiz{File: f, raiz: raiz}, nil
}

func (a *almacenCarpeta) Existe(ctx context.Context, clave string) (bool, error) {
	if err := ValidarClave(clave); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	raiz, err := os.OpenRoot(a.ruta)
	if err != nil {
		return false, fmt.Errorf("objetos: abrir carpeta: %w", err)
	}
	defer raiz.Close()
	info, err := raiz.Stat(clave)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("objetos: comprobar %q: %w", clave, err)
	}
	return info.Mode().IsRegular(), nil
}

// ValidarClave rechaza una clave que pueda salir de la carpeta del almacén o no tenga un nombre portable.
func ValidarClave(clave string) error {
	if clave == "" || strings.HasPrefix(clave, "/") || strings.ContainsAny(clave, "\\:\x00") || path.Clean(clave) != clave {
		return fmt.Errorf("objetos: clave inválida %q", clave)
	}
	for _, parte := range strings.Split(clave, "/") {
		if parte == "." || parte == ".." || strings.TrimRight(parte, " .") != parte {
			return fmt.Errorf("objetos: clave inválida %q", clave)
		}
		for _, r := range parte {
			if r < 32 {
				return fmt.Errorf("objetos: clave inválida %q", clave)
			}
		}
	}
	return nil
}

type lectorConContexto struct {
	ctx    context.Context
	lector io.Reader
}

func (l lectorConContexto) Read(p []byte) (int, error) {
	if err := l.ctx.Err(); err != nil {
		return 0, err
	}
	return l.lector.Read(p)
}

type ficheroEnRaiz struct {
	*os.File
	raiz *os.Root
}

func (f *ficheroEnRaiz) Close() error {
	err := f.File.Close()
	if cierre := f.raiz.Close(); err == nil {
		err = cierre
	}
	return err
}
