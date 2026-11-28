package lroeapi

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/lestrrat-go/helium"
	"github.com/lestrrat-go/helium/xsd"
)

// ValidarXSD comprueba la petición contra un esquema oficial y sus inclusiones embebidas.
func ValidarXSD(peticion []byte, esquema string) error {
	ctx := context.Background()
	esquemas, err := fs.Sub(lroe.Esquemas, "esquemas")
	if err != nil {
		return err
	}
	fuente, err := fs.ReadFile(esquemas, esquema)
	if err != nil {
		return fmt.Errorf("leer esquema %s: %w", esquema, err)
	}
	parser := helium.NewParser()
	definicion, err := parser.Parse(ctx, fuente)
	if err != nil {
		return fmt.Errorf("leer esquema %s: %w", esquema, err)
	}
	var avisos erroresXSD
	contrato, err := xsd.NewCompiler().FS(esquemas).ErrorHandler(&avisos).Compile(ctx, definicion)
	if err != nil {
		return fmt.Errorf("compilar esquema %s: %w%s", esquema, err, avisos.detalle())
	}
	documento, err := parser.Parse(ctx, peticion)
	if err != nil {
		return fmt.Errorf("la petición no cumple %s: %w", esquema, err)
	}
	avisos = nil
	if err := xsd.NewValidator(contrato).ErrorHandler(&avisos).Label(peticionFile).Validate(ctx, documento); err != nil {
		return fmt.Errorf("la petición no cumple %s: %w%s", esquema, err, avisos.detalle())
	}
	return nil
}

type erroresXSD []string

func (e *erroresXSD) Handle(_ context.Context, err error) {
	*e = append(*e, strings.TrimSpace(err.Error()))
}

func (e erroresXSD) detalle() string {
	if len(e) == 0 {
		return ""
	}
	return "\n" + strings.Join(e, "\n")
}
