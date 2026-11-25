package lroeapi

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// ComprobarActuacionesPrevias impide que dos expedientes actúen a la vez sobre la misma anotación.
// Un rechazo inequívoco permite repetir solo esa clave; una actuación confirmada permite
// una corrección posterior si esta parte de otra consulta del libro.
func ComprobarActuacionesPrevias(root string, e *Expediente) error {
	anteriores, err := Expedientes(root)
	if err != nil {
		return err
	}
	actual, err := time.Parse(time.RFC3339, e.Momento)
	if err != nil {
		return err
	}
	for _, anterior := range anteriores {
		if anterior.Carpeta() == e.Carpeta() || anterior.SoloPruebas || anterior.Estado == "retirado" || anterior.Obligado.NIF != e.Obligado.NIF || anterior.Ejercicio != e.Ejercicio || anterior.Subcapitulo != e.Subcapitulo {
			continue
		}
		for _, registro := range e.Registros {
			if !slices.ContainsFunc(anterior.Registros, func(r Registro) bool { return r.Clave == registro.Clave }) {
				continue
			}
			anteriorMomento, err := time.Parse(time.RFC3339, anterior.Momento)
			if err != nil {
				return fmt.Errorf("%s: momento inválido: %w", anterior.Carpeta(), err)
			}
			if anteriorMomento.Before(actual) && slices.Contains(anterior.Reintentables(), registro.Clave) {
				continue
			}
			if anteriorMomento.Before(actual) && actuacionResueltaPara(anterior, registro.Clave, e.Base) {
				continue
			}
			if anteriorMomento.Before(actual) {
				resuelta, err := actuacionAcreditadaPorConsulta(root, anterior, registro.Clave, e.Base)
				if err != nil {
					return fmt.Errorf("%s: %w", registro.Clave, err)
				}
				if resuelta {
					continue
				}
			}
			return fmt.Errorf("%s ya tiene una actuación en %s; resuelve su resultado y consulta el libro antes de enviar otra", registro.Clave, anterior.Carpeta())
		}
	}
	return nil
}

func actuacionAcreditadaPorConsulta(root string, e *Expediente, clave, baseNueva string) (bool, error) {
	if e.Real == nil || estado(e.Real.Tipo) == "rechazado" || baseNueva == "" || baseNueva == e.Base {
		return false, nil
	}
	n, aceptado := 0, false
	for _, r := range e.Real.Registros {
		if r.ID == clave {
			n++
			aceptado = r.Estado == "Correcto" || r.Estado == "AceptadoConErrores"
		}
	}
	if n != 1 || !aceptado || e.PeticionSHA256 == "" || e.Real.PeticionSHA256 != e.PeticionSHA256 {
		return false, nil
	}
	baseNueva = filepath.ToSlash(filepath.Clean(baseNueva))
	if !strings.HasPrefix(baseNueva, lroe.Carpeta+"/") || strings.Contains(strings.TrimPrefix(baseNueva, lroe.Carpeta+"/"), "/") {
		return false, fmt.Errorf("la base nueva no es una consulta guardada del LROE")
	}
	folder := filepath.Join(root, filepath.FromSlash(baseNueva))
	var r record
	if err := archivos.ReadJSON(filepath.Join(folder, recordFile), &r); err != nil {
		return false, fmt.Errorf("no se puede acreditar la procedencia de %s: %w", baseNueva, err)
	}
	consultaMomento, errConsulta := time.Parse(time.RFC3339, r.Momento)
	intentoMomento, errIntento := time.Parse(time.RFC3339, e.Real.Momento)
	if errConsulta != nil || errIntento != nil || !consultaMomento.After(intentoMomento) || r.Servicio != Consulta || r.Obligado != e.Obligado.NIF || filepath.Base(folder) != consultaMomento.Format(sello) {
		return false, fmt.Errorf("la consulta %s no es posterior al acuse real del obligado", baseNueva)
	}
	var sub lroe.Subcapitulo
	switch e.Subcapitulo {
	case lroe.Gastos.Codigo:
		sub = lroe.Gastos
	case lroe.GastosSinFactura.Codigo:
		sub = lroe.GastosSinFactura
	case "3.1", "3.2", "3.3", "3.4":
		var err error
		sub, err = subcapitulo(e.Subcapitulo)
		if err != nil {
			return false, err
		}
	default:
		return false, nil
	}
	files, err := filepath.Glob(filepath.Join(folder, "140-"+e.Ejercicio+"-"+e.Subcapitulo+"-p*.xml"))
	if err != nil {
		return false, err
	}
	for _, file := range files {
		if !paginaGastos.MatchString(file) {
			return false, fmt.Errorf("página de consulta con nombre inválido: %s", filepath.Base(file))
		}
	}
	paginas, err := paginasEn(folder, e.Ejercicio, e.Subcapitulo)
	if err != nil {
		return false, err
	}
	total := 0
	for _, data := range paginas {
		_, filas, err := lroe.Leer(sub, data)
		if err != nil {
			return false, err
		}
		total += len(filas)
	}
	for i, data := range paginas {
		if err := e.validarPaginaConciliada(data, i+1, len(paginas), total); err != nil {
			return false, err
		}
	}
	encontrados := 0
	if sub.Codigo == lroe.Gastos.Codigo {
		gastos, err := lroe.LeerGastosRecibidos(paginas...)
		if err != nil {
			return false, err
		}
		for _, g := range gastos {
			if g.Clave == clave && lroe.Reescribible(g.Estado) {
				encontrados++
			}
		}
	} else if strings.HasPrefix(sub.Codigo, "3.") {
		bienes, err := lroe.LeerBienesConsultados(sub, paginas...)
		if err != nil {
			return false, err
		}
		for _, b := range bienes {
			if b.Clave == clave && lroe.Reescribible(b.Estado) {
				encontrados++
			}
		}
	} else {
		gastos, err := lroe.LeerGastosSinFacturaConsultados(paginas...)
		if err != nil {
			return false, err
		}
		for _, g := range gastos {
			if g.Clave == clave && lroe.Reescribible(g.Estado) {
				encontrados++
			}
		}
	}
	if encontrados != 1 {
		return false, fmt.Errorf("la consulta posterior no contiene una única anotación vigente %s", clave)
	}
	return true, nil
}

func actuacionResueltaPara(e *Expediente, clave, baseNueva string) bool {
	if baseNueva == "" || baseNueva == e.Base || e.Real == nil {
		return false
	}
	if e.Real.Tipo == tipoSinRespuesta {
		if e.Conciliacion == nil || e.Conciliacion.PeticionSHA256 != e.PeticionSHA256 || e.Conciliacion.Intento != e.Real.Momento {
			return false
		}
		return slices.ContainsFunc(e.Conciliacion.Registros, func(r RegistroConciliado) bool {
			return r.Clave == clave && r.Estado == "coincide"
		}) && !slices.ContainsFunc(e.Conciliacion.Discrepancias, func(d lroe.Discrepancia) bool { return d.Clave == clave })
	}
	n, aceptado := 0, false
	for _, r := range e.Real.Registros {
		if r.ID == clave {
			n++
			aceptado = r.Estado == "Correcto"
		}
	}
	if n != 1 || !aceptado || e.Real.PeticionSHA256 != e.PeticionSHA256 || e.Real.Verificacion == nil {
		return false
	}
	if e.Real.Verificacion.Intento != "" && e.Real.Verificacion.Intento != e.Real.Momento {
		return false
	}
	return !slices.ContainsFunc(e.Real.Verificacion.Discrepancias, func(d lroe.Discrepancia) bool { return d.Clave == clave })
}
