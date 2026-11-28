package modelo303

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/intercambioiva"
	"io"
)

type sobreIntercambio struct {
	Version int          `json:"version"`
	Modelo  string       `json:"modelo"`
	Datos   *Declaracion `json:"datos"`
}

// GenerarIntercambio conserva todos los datos de una declaración en el formato
// propio versionado del paquete. No es un fichero telemático de presentación.
func GenerarIntercambio(d Declaracion) ([]byte, error) {
	if err := intercambioiva.ValidarTexto(d); err != nil {
		return nil, err
	}
	s := sobreIntercambio{Version: 1, Modelo: "303", Datos: &d}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// LeerIntercambio recupera una declaración guardada por GenerarIntercambio.
func LeerIntercambio(datos []byte) (Declaracion, error) {
	if err := intercambioiva.ValidarJSON(datos); err != nil {
		return Declaracion{}, err
	}
	var s sobreIntercambio
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Declaracion{}, err
	}
	if s.Version != 1 || s.Modelo != "303" || s.Datos == nil {
		return Declaracion{}, fmt.Errorf("versión o modelo de intercambio no admitido")
	}
	var resto any
	if err := dec.Decode(&resto); err != io.EOF {
		return Declaracion{}, fmt.Errorf("datos tras el intercambio: %v", err)
	}
	return *s.Datos, nil
}
