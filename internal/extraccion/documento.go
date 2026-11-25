package extraccion

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
)

const (
	limiteTextoPDF = 8 << 20
	limiteBBoxPDF  = 32 << 20
)

type salidaLimitada struct {
	bytes.Buffer
	maximo   int
	excedida bool
}

func (s *salidaLimitada) Write(p []byte) (int, error) {
	if len(p) > s.maximo-s.Len() {
		s.excedida = true
		return 0, errors.New("la salida de pdftotext supera el límite")
	}
	return s.Buffer.Write(p)
}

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
	orden := exec.CommandContext(ctx, "pdftotext", args...)
	salida := &salidaLimitada{maximo: limite}
	errores := &salidaLimitada{maximo: 8192}
	orden.Stdout = salida
	orden.Stderr = errores
	err := orden.Run()
	if salida.excedida || errores.excedida {
		return nil, errors.New("la salida de pdftotext supera el límite")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("pdftotext: %w", err)
	}
	return salida.Bytes(), nil
}
