package intracomunitarias

import (
	"fmt"
	"regexp"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

type Declarante struct {
	NIF      string `json:"nif"`
	Nombre   string `json:"nombre"`
	Telefono string `json:"telefono"`
	Contacto string `json:"contacto"`
}

var telefono = regexp.MustCompile(`^\d{9}$`)

// Exportar genera con el paquete fiscal el soporte individual de las operaciones del libro.
func Exportar(borrador Borrador, declarante Declarante) ([]byte, error) {
	declaracion, avisos := PrepararModelo(borrador, declarante, DatosModelo{})
	for _, aviso := range avisos {
		if aviso.Bloquea {
			return nil, fmt.Errorf("el borrador 349 no se puede exportar: %s", aviso.Mensaje)
		}
	}
	return modelo349.GenerarSoporte(declaracion)
}
