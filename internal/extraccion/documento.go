package extraccion

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lectorpdf"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
)

const (
	limiteTextoPDF = 8 << 20
	limiteBBoxPDF  = 32 << 20
)

// ExtraerDocumento lee texto, posiciones y casillas de un PDF sin guardar derivados ni interpretar la declaración.
func ExtraerDocumento(ctx context.Context, ruta string) (texto string, palabras []casillas.Word, valores []casillas.Value, err error) {
	if ruta == "" {
		return "", nil, nil, errors.New("falta la ruta del PDF")
	}
	ctx, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	contenido, err := ejecutarPDFTexto(ctx, limiteTextoPDF, "-layout", ruta, "-")
	if err != nil {
		return "", nil, nil, err
	}
	bbox, err := ejecutarPDFTexto(ctx, limiteBBoxPDF, "-bbox", ruta, "-")
	if err != nil {
		return "", nil, nil, err
	}
	palabras, err = parseWords(bbox)
	if err != nil {
		return "", nil, nil, fmt.Errorf("coordenadas del PDF: %w", err)
	}
	altura := casillas.DataHeight(palabras)
	return string(contenido), palabras, casillas.PairValues(palabras, altura), nil
}

func ejecutarPDFTexto(ctx context.Context, limite int, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var errores bytes.Buffer
	contenido, err := lectorpdf.Ejecutar(ctx, "pdftotext", limite, &errores, args...)
	if err != nil && strings.Contains(err.Error(), "supera el límite") {
		return nil, errors.New("la salida de pdftotext supera el límite")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("pdftotext: %w", err)
	}
	return contenido, nil
}
