//go:build kuestor_escritorio

// Package lectorpdf ejecuta las herramientas Poppler embebidas como módulos WASI.
package lectorpdf

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

const limiteError = 8 << 10

//go:embed pdftotext.wasm
var pdftotextWasm []byte

//go:embed pdfinfo.wasm
var pdfinfoWasm []byte

var contextoProceso = context.Background()
var runtime = wazero.NewRuntimeWithConfig(contextoProceso, wazero.NewRuntimeConfig().WithCloseOnContextDone(true))
var iniciarWASI sync.Once
var compilarMu sync.Mutex
var compilados = map[string]wazero.CompiledModule{}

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

func modulo(ctx context.Context, nombre string) (wazero.CompiledModule, error) {
	iniciarWASI.Do(func() { wasi_snapshot_preview1.MustInstantiate(contextoProceso, runtime) })
	compilarMu.Lock()
	defer compilarMu.Unlock()
	if m, ok := compilados[nombre]; ok {
		return m, nil
	}
	var origen []byte
	switch nombre {
	case "pdftotext":
		origen = pdftotextWasm
	case "pdfinfo":
		origen = pdfinfoWasm
	default:
		return nil, fmt.Errorf("herramienta Poppler no admitida: %s", nombre)
	}
	m, err := runtime.CompileModule(ctx, origen)
	if err != nil {
		return nil, fmt.Errorf("compilar %s WASM: %w", nombre, err)
	}
	compilados[nombre] = m
	return m, nil
}

// Ejecutar corre pdftotext o pdfinfo con acceso de solo lectura al directorio de sus PDF.
func Ejecutar(ctx context.Context, nombre string, maximo int, stderr io.Writer, args ...string) ([]byte, error) {
	m, err := modulo(ctx, nombre)
	if err != nil {
		return nil, err
	}
	fs := wazero.NewFSConfig()
	montados := map[string]string{}
	argumentos := []string{nombre}
	for _, arg := range args {
		if strings.EqualFold(filepath.Ext(arg), ".pdf") {
			ruta, err := filepath.Abs(arg)
			if err == nil {
				if _, err := os.Stat(ruta); err == nil {
					dir := filepath.Dir(ruta)
					puntoMontaje, ok := montados[dir]
					if !ok {
						puntoMontaje = fmt.Sprintf("/m%d", len(montados))
						montados[dir] = puntoMontaje
						fs = fs.WithReadOnlyDirMount(dir, puntoMontaje)
					}
					arg = puntoMontaje + "/" + filepath.Base(ruta)
				}
			}
		}
		argumentos = append(argumentos, arg)
	}
	out, e := &salidaLimitada{maximo: maximo}, &salidaLimitada{maximo: limiteError}
	cfg := wazero.NewModuleConfig().WithStdout(out).WithStderr(e).WithArgs(argumentos...).WithFSConfig(fs).WithName("")
	_, err = runtime.InstantiateModule(ctx, m, cfg)
	stderrText := e.buffer.String()
	if stderr != nil {
		_, _ = io.WriteString(stderr, stderrText)
	}
	if out.excedida {
		return nil, errors.New("la salida de Poppler supera el límite")
	}
	if e.excedida {
		return nil, errors.New("los errores de Poppler superan el límite")
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", nombre, err, strings.TrimSpace(stderrText))
	}
	return out.buffer.Bytes(), nil
}
