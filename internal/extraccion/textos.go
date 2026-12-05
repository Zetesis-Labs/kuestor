package extraccion

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/lectorpdf"
)

// CarpetaTextos guarda el texto literal de cada PDF de los originales con su huella por nombre (ADR 0024); las facturas
// lo tienen ya en CarpetaTextosFacturas y no se repite.
const CarpetaTextos = "extracciones/textos"

const maximoTexto = 8 << 20

// Textos extrae con `pdftotext -layout` el texto de cada PDF de originales/ y de las carpetas facturas-* que aún no lo
// tiene, en extracciones/textos/<sha256>.txt. Un PDF escaneado sin capa de texto deja un texto vacío; uno que Poppler
// no puede leer deja el motivo en <sha256>.fallo y se vuelve a intentar en la siguiente importación.
func Textos(root string) (string, error) {
	var pdfs []string
	entradas, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	for _, entrada := range entradas {
		nombre := entrada.Name()
		if !entrada.IsDir() || (nombre != "originales" && !strings.HasPrefix(nombre, "facturas-")) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(root, nombre), func(ruta string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.EqualFold(filepath.Ext(ruta), ".pdf") {
				pdfs = append(pdfs, ruta)
			}
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	salida := filepath.Join(root, filepath.FromSlash(CarpetaTextos))
	if err := os.MkdirAll(salida, 0o755); err != nil {
		return "", err
	}
	nuevos, sinTexto := 0, 0
	for _, pdf := range pdfs {
		huella := archivos.Digest(pdf)
		hecho, err := TextoDe(root, huella)
		if err != nil {
			return "", err
		}
		if hecho.Estado == TextoExtraido || hecho.Estado == TextoVacio {
			continue
		}
		fallo := filepath.Join(salida, huella+".fallo")
		texto, err := lectorpdf.Ejecutar(context.Background(), "pdftotext", maximoTexto, nil, "-layout", pdf, "-")
		if err != nil {
			sinTexto++
			if err := os.WriteFile(fallo, []byte(err.Error()), 0o644); err != nil {
				return "", err
			}
			continue
		}
		if err := os.WriteFile(filepath.Join(salida, huella+".txt"), texto, 0o644); err != nil {
			return "", err
		}
		if err := os.Remove(fallo); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		nuevos++
	}
	return fmt.Sprintf("Texto de los PDF: %d nuevos, %d sin texto.", nuevos, sinTexto), nil
}

// Estados del texto de un PDF.
const (
	TextoExtraido  = "extraido"
	TextoVacio     = "vacio"
	TextoFallido   = "fallo"
	TextoPendiente = "pendiente"
)

// Texto es lo que se sabe del texto literal de un PDF: extraído, vacío (un escaneado sin capa de texto), fallido
// (Poppler no pudo leerlo; Motivo dice por qué; se reintenta en la siguiente importación) o pendiente (aún no se ha
// intentado).
type Texto struct {
	Estado string
	Texto  string
	Motivo string
}

// TextoDe devuelve el texto literal extraído del PDF con esa huella.
func TextoDe(root, huella string) (Texto, error) {
	if len(huella) != 64 || strings.Trim(huella, "0123456789abcdef") != "" {
		return Texto{}, fmt.Errorf("%q no es una huella SHA-256", huella)
	}
	for _, carpeta := range []string{CarpetaTextos, CarpetaTextosFacturas} {
		texto, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(carpeta), huella+".txt"))
		if err == nil {
			if strings.TrimSpace(string(texto)) == "" {
				return Texto{Estado: TextoVacio}, nil
			}
			return Texto{Estado: TextoExtraido, Texto: string(texto)}, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return Texto{}, err
		}
	}
	motivo, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(CarpetaTextos), huella+".fallo"))
	if err == nil {
		return Texto{Estado: TextoFallido, Motivo: strings.TrimSpace(string(motivo))}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Texto{}, err
	}
	return Texto{Estado: TextoPendiente}, nil
}
