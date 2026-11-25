package lroeapi

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// PrepararAnulacionGastoSinFactura forma una semilla A00 de pruebas y AN0 desde una anotación vigente consultada.
func PrepararAnulacionGastoSinFactura(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, clave, nota, huella string) (semilla, anulacion *Expediente, err error) {
	nota = strings.TrimSpace(nota)
	if !safeName.MatchString(nombre) {
		return nil, nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	if nota == "" {
		return nil, nil, fmt.Errorf("indica el motivo de la anulación")
	}
	if huella == "" {
		return nil, nil, fmt.Errorf("falta la huella del gasto revisado")
	}
	revision, err := RevisarGastosSinFactura(root, ejercicio)
	if err != nil {
		return nil, nil, err
	}
	if revision.nif != obligado.NIF {
		return nil, nil, fmt.Errorf("la consulta del 2.2 no corresponde al obligado %s", obligado.NIF)
	}
	folder := filepath.Join(root, filepath.FromSlash(revision.Consulta))
	paginas, err := paginasEn(folder, ejercicio, lroe.GastosSinFactura.Codigo)
	if err != nil {
		return nil, nil, err
	}
	anotados, err := lroe.LeerGastosSinFacturaConsultados(paginas...)
	if err != nil {
		return nil, nil, err
	}
	var elegido *lroe.GastoConsultadoSinFactura
	for i := range anotados {
		if anotados[i].Clave == clave {
			elegido = &anotados[i]
			break
		}
	}
	if elegido == nil {
		return nil, nil, fmt.Errorf("%s no está entre los gastos sin factura del libro", clave)
	}
	if !lroe.Reescribible(elegido.Estado) {
		return nil, nil, fmt.Errorf("%s no está en vigor en el LROE: %s", clave, elegido.Estado)
	}
	if elegido.Huella != huella {
		return nil, nil, ErrOrigenDesfasado
	}
	if _, err := lroe.EscribirGastosSinFacturaConsultados(obligado, ejercicio, lroe.Anulacion, []lroe.GastoConsultadoSinFactura{*elegido}, nil); err != nil {
		return nil, nil, err
	}
	if err := recuperarParcialesSinFactura(root, momento, nombre, obligado, ejercicio, *elegido, "", revision.Consulta, nota, huella, lroe.Anulacion); err != nil {
		return nil, nil, err
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return nil, nil, err
	}
	var anterior, semillaAnterior *Expediente
	for _, e := range expedientes {
		if e.Subcapitulo != lroe.GastosSinFactura.Codigo || e.Ejercicio != ejercicio || e.Obligado.NIF != obligado.NIF || len(e.Registros) != 1 || e.Registros[0].Clave != clave || e.Estado == "retirado" {
			continue
		}
		if e.Operacion == lroe.Anulacion && e.Base != "" {
			anterior = e
		}
		if e.Operacion == lroe.Alta && e.SoloPruebas && e.Nombre == nombre+"-semilla" {
			semillaAnterior = e
		}
	}
	if anterior != nil {
		if anterior.Nombre != nombre || anterior.Motivo != nota || anterior.HuellaOrigen != huella || anterior.Base != revision.Consulta {
			return nil, nil, fmt.Errorf("ya existe una anulación de %s en %s", clave, anterior.Carpeta())
		}
		instante, err := time.Parse(time.RFC3339, anterior.Momento)
		if err != nil {
			return nil, nil, err
		}
		origen := CarpetaEnvios + "/" + instante.Add(-time.Second).Format(sello) + "-" + nombre + "-semilla"
		semilla, err := LeerExpediente(root, origen)
		if err != nil {
			return nil, nil, err
		}
		return semilla, anterior, nil
	}
	if semillaAnterior != nil {
		if semillaAnterior.Base != revision.Consulta || semillaAnterior.HuellaOrigen != huella {
			return nil, nil, fmt.Errorf("la semilla existente de %s pertenece a otra revisión", clave)
		}
		momento, err = time.Parse(time.RFC3339, semillaAnterior.Momento)
		if err != nil {
			return nil, nil, err
		}
	}
	semilla, err = prepararCopiaSinFactura(root, momento, nombre+"-semilla", obligado, ejercicio, *elegido, "", revision.Consulta, "", huella, lroe.Alta, true)
	if err != nil {
		return nil, nil, err
	}
	anulacion, err = prepararCopiaSinFactura(root, momento.Add(time.Second), nombre, obligado, ejercicio, *elegido, "", revision.Consulta, nota, huella, lroe.Anulacion, false)
	if err != nil {
		return nil, nil, err
	}
	return semilla, anulacion, nil
}
