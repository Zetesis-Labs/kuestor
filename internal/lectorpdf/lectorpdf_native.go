//go:build !kuestor_escritorio

package lectorpdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

const limiteError = 8 << 10

type salidaLimitada struct {
	buffer   bytes.Buffer
	maximo   int
	excedida bool
}

func (s *salidaLimitada) Write(p []byte) (int, error) {
	if len(p) > s.maximo-s.buffer.Len() {
		s.excedida = true
		return 0, errors.New("la salida de Poppler supera el límite")
	}
	return s.buffer.Write(p)
}

// Ejecutar corre los binarios nativos que ya se requieren en el servidor Docker.
func Ejecutar(ctx context.Context, nombre string, maximo int, stderr io.Writer, args ...string) ([]byte, error) {
	var command *exec.Cmd
	switch nombre {
	case "pdftotext":
		command = exec.CommandContext(ctx, "pdftotext", args...)
	case "pdfinfo":
		command = exec.CommandContext(ctx, "pdfinfo", args...)
	default:
		return nil, fmt.Errorf("herramienta Poppler no admitida: %s", nombre)
	}
	out, errOut := &salidaLimitada{maximo: maximo}, &salidaLimitada{maximo: limiteError}
	command.Stdout, command.Stderr = out, errOut
	err := command.Run()
	stderrText := errOut.buffer.String()
	if stderr != nil {
		_, _ = io.WriteString(stderr, stderrText)
	}
	if out.excedida {
		return nil, errors.New("la salida de Poppler supera el límite")
	}
	if errOut.excedida {
		return nil, errors.New("los errores de Poppler superan el límite")
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", nombre, err, strings.TrimSpace(stderrText))
	}
	return out.buffer.Bytes(), nil
}
