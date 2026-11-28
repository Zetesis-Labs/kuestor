package lroeapi

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// AltasGastos son las facturas recibidas de un ejercicio que faltan en el LROE y el titular decide dar de alta en el 2.1,
// con sus datos tomados del documento. Viven en asistencia/.
type AltasGastos struct {
	Ejercicio string                 `json:"ejercicio"`
	Criterio  string                 `json:"criterio"`
	Facturas  []lroe.FacturaRecibida `json:"facturas"`
}

// PrepararAltaGastos forma el expediente de alta del 2.1 con facturas nuevas, validado contra el XSD, sin enviarlo.
// Va al real como cualquier 2.1: después de un ensayo en pruebas Correcto y verificado.
func PrepararAltaGastos(root string, momento time.Time, nombre string, obligado lroe.Obligado, altas AltasGastos) (*Expediente, error) {
	return prepararAltaRecibida(root, momento, nombre, obligado, altas, nil)
}

func prepararAltaRecibida(root string, momento time.Time, nombre string, obligado lroe.Obligado, altas AltasGastos, documento *DocumentoRecibido) (*Expediente, error) {
	if !safeName.MatchString(nombre) {
		return nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	request, escritos, err := lroe.EscribirAltaGastos(obligado, altas.Ejercicio, altas.Facturas)
	if err != nil {
		return nil, err
	}
	if err := ValidarXSD(request, lroe.EsquemaAltaGastosConFactura); err != nil {
		return nil, err
	}
	expediente := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado,
		Subcapitulo: lroe.Gastos.Codigo, Operacion: lroe.Alta, Ejercicio: altas.Ejercicio, Esquema: lroe.EsquemaAltaGastosConFactura,
		Peticion: peticionFile, Estado: "preparado", Criterio: CriterioEnvios, Documento: documento,
		carpeta: CarpetaEnvios + "/" + momento.Format("2006-01-02T150405") + "-" + nombre}
	if documento != nil && len(altas.Facturas) == 1 {
		expediente.FacturaRecibida = &altas.Facturas[0]
	}
	for _, e := range escritos {
		expediente.Registros = append(expediente.Registros, Registro{Clave: e.Clave, Titulo: e.Titulo, Cambios: e.Cambios})
	}
	target := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	if _, err := os.Stat(target); err == nil {
		return nil, fmt.Errorf("ya existe %s", expediente.carpeta)
	}
	if documento != nil {
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return nil, err
		}
		temporal, err := os.MkdirTemp(root, ".recibida-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(temporal)
		final := expediente.carpeta
		expediente.carpeta = filepath.Base(temporal)
		if err := crear(root, expediente, request); err != nil {
			return nil, err
		}
		for _, name := range []string{peticionFile, expedienteFile} {
			if err := os.Chmod(filepath.Join(temporal, name), 0o600); err != nil {
				return nil, err
			}
		}
		if err := os.Rename(temporal, target); err != nil {
			return nil, err
		}
		expediente.carpeta = final
		return expediente, nil
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	if err := crear(root, expediente, request); err != nil {
		return nil, err
	}
	return expediente, nil
}
