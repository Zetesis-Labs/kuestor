package lroeapi

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// CarpetaJustificantesSinFactura guarda los documentos que acreditan un gasto sin factura anotado a mano: el resguardo
// de una compra a un particular, el cargo del pago o un recibí.
const CarpetaJustificantesSinFactura = "originales/gastos-sin-factura"

var ErrGastoPuntualInvalido = errors.New("gasto sin factura no válido")

var muPuntuales sync.Mutex

var cabecerasJustificante = map[string][]byte{
	".pdf":  []byte("%PDF-"),
	".png":  []byte("\x89PNG\r\n\x1a\n"),
	".jpg":  {0xFF, 0xD8, 0xFF},
	".jpeg": {0xFF, 0xD8, 0xFF},
}

// GastoPuntual es un gasto sin factura que el titular anota una vez, con su descripción y los justificantes que lo
// acreditan. Sin línea, se usa la primera libre de esa fecha, epígrafe y concepto.
type GastoPuntual struct {
	Ejercicio     string               `json:"ejercicio"`
	Gasto         lroe.GastoSinFactura `json:"gasto"`
	Descripcion   string               `json:"descripcion"`
	Justificantes []DocumentoRecibido  `json:"justificantes"`
}

// ValidarJustificante comprueba que el contenido es un PDF, PNG o JPEG con la extensión que le corresponde.
func ValidarJustificante(ruta string, contenido []byte) error {
	cabecera, ok := cabecerasJustificante[strings.ToLower(filepath.Ext(ruta))]
	if !ok {
		return fmt.Errorf("%w: un justificante es un PDF, PNG o JPEG", ErrGastoPuntualInvalido)
	}
	if !bytes.HasPrefix(contenido, cabecera) {
		return fmt.Errorf("%w: %s no es lo que dice su extensión", ErrGastoPuntualInvalido, filepath.Base(ruta))
	}
	return nil
}

func validarJustificante(root string, documento DocumentoRecibido) error {
	ruta := filepath.ToSlash(documento.Ruta)
	if !strings.HasPrefix(ruta, CarpetaJustificantesSinFactura+"/") || strings.Contains(ruta, "\\") || filepath.Clean(ruta) != ruta ||
		strings.Contains(ruta, "/../") || strings.Contains(ruta, "/./") {
		return fmt.Errorf("%w: el justificante %s no está en %s", ErrGastoPuntualInvalido, documento.Ruta, CarpetaJustificantesSinFactura)
	}
	data, err := leerSinEnlaces(root, ruta)
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, ErrRecibidaInvalida) {
		return fmt.Errorf("%w: el justificante %s no está subido o no es un fichero normal", ErrGastoPuntualInvalido, ruta)
	}
	if err != nil {
		return fmt.Errorf("no se pudo leer el justificante %s", ruta)
	}
	if err := ValidarJustificante(ruta, data); err != nil {
		return err
	}
	if archivos.DigestBytes(data) != documento.SHA256 {
		return fmt.Errorf("%w: la huella de %s no es la indicada", ErrGastoPuntualInvalido, ruta)
	}
	return nil
}

// PrepararGastoPuntual forma el alta del 2.2 de un gasto sin factura con sus justificantes, validada contra el XSD y
// sin enviarla. La línea tiene que estar libre en la última consulta del LROE y en los expedientes vigentes, y cada
// justificante acredita un solo gasto.
func PrepararGastoPuntual(root string, momento time.Time, obligado lroe.Obligado, g GastoPuntual) (*Expediente, error) {
	muPuntuales.Lock()
	defer muPuntuales.Unlock()
	g.Descripcion = strings.TrimSpace(g.Descripcion)
	switch {
	case !anyo.MatchString(g.Ejercicio):
		return nil, fmt.Errorf("%w: ejercicio de cuatro cifras", ErrGastoPuntualInvalido)
	case g.Descripcion == "" || utf8.RuneCountInString(g.Descripcion) > 250:
		return nil, fmt.Errorf("%w: la descripción dice qué se compró y a quién, en 250 caracteres como mucho", ErrGastoPuntualInvalido)
	case len(g.Justificantes) == 0 || len(g.Justificantes) > 10:
		return nil, fmt.Errorf("%w: hace falta de uno a diez justificantes", ErrGastoPuntualInvalido)
	}
	vistos := map[string]bool{}
	for _, documento := range g.Justificantes {
		if vistos[documento.SHA256] {
			return nil, fmt.Errorf("%w: %s está repetido", ErrGastoPuntualInvalido, documento.Ruta)
		}
		vistos[documento.SHA256] = true
		if err := validarJustificante(root, documento); err != nil {
			return nil, err
		}
	}
	revision, err := RevisarGastosSinFactura(root, g.Ejercicio)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGastoPuntualInvalido, err)
	}
	if revision.nif != obligado.NIF {
		return nil, fmt.Errorf("%w: la última consulta del LROE es de %s y el certificado de %s; sincroniza antes", ErrGastoPuntualInvalido, revision.nif, obligado.NIF)
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return nil, err
	}
	usadas := map[string]string{}
	for _, anotado := range revision.Gastos {
		usadas[anotado.Clave] = "ya está en el LROE"
	}
	for _, e := range expedientes {
		if e.Estado == "retirado" || e.Subcapitulo != lroe.GastosSinFactura.Codigo {
			continue
		}
		for _, documento := range e.Justificantes {
			if vistos[documento.SHA256] {
				return nil, fmt.Errorf("%w: %s ya acredita el gasto de %s", ErrGastoPuntualInvalido, documento.Ruta, e.Carpeta())
			}
		}
		for _, r := range e.Registros {
			if _, ok := usadas[r.Clave]; !ok {
				usadas[r.Clave] = "ya está en " + e.Carpeta()
			}
		}
	}
	gasto := g.Gasto
	if gasto.Linea == 0 {
		gasto.Linea = 1
		for usadas[gasto.ID()] != "" && gasto.Linea < 99 {
			gasto.Linea++
		}
	}
	if motivo := usadas[gasto.ID()]; motivo != "" {
		return nil, fmt.Errorf("%w: %s %s", ErrGastoPuntualInvalido, gasto.ID(), motivo)
	}
	if err := gasto.Validar(g.Ejercicio); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGastoPuntualInvalido, err)
	}
	nombre := "sin-factura-" + strings.ReplaceAll(gasto.FechaOperacion, "-", "") + "-" + gasto.Concepto + "-" + strconv.Itoa(gasto.Linea)
	justificantes := slices.Clone(g.Justificantes)
	return prepararCon(root, momento, nombre, obligado, g.Ejercicio, lroe.Alta, []lroe.GastoSinFactura{gasto},
		map[string]string{gasto.ID(): g.Descripcion}, false, func(e *Expediente) {
			e.Motivo = g.Descripcion
			e.Justificantes = justificantes
		})
}
