package demo

import (
	"context"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

func (e *Entorno) comprobarVIES(_ context.Context, pais, numero string) (vies.Resultado, error) {
	ahora := e.reloj.Ahora().UTC()
	r := vies.Resultado{Pais: pais, NIFIVA: pais + numero, Estado: vies.NoValido, ConsultadoEl: ahora.Format(time.RFC3339), FechaRespuesta: ahora.Format(time.DateOnly)}
	if r.NIFIVA == beispiel.id || r.NIFIVA == "ES"+Obligada.NIF {
		r.Estado = vies.Valido
	}
	return r, nil
}
