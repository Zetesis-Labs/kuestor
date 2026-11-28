package expedientes

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"path"
	"slices"
	"sort"
	"strings"
	"time"
)

type ContrasteDeclaracion struct {
	Verificado bool     `json:"verificado"`
	Pendientes []string `json:"pendientes"`
}

type PagoDeclaracion struct {
	Estado     string `json:"estado"`
	Importe    string `json:"importe,omitempty"`
	Fecha      string `json:"fecha,omitempty"`
	Referencia string `json:"referencia,omitempty"`
}

type ResolucionDeclaracion struct {
	Resultado string               `json:"resultado"`
	Documento DocumentoDeclaracion `json:"documento"`
}

type HechoDeclaracion struct {
	ID           string                 `json:"id"`
	Tipo         string                 `json:"tipo"`
	VersionID    string                 `json:"version_id"`
	Momento      string                 `json:"momento"`
	Actor        string                 `json:"actor"`
	Documento    *DocumentoDeclaracion  `json:"documento,omitempty"`
	Declaracion  *DocumentoDeclaracion  `json:"declaracion,omitempty"`
	Justificante *DocumentoDeclaracion  `json:"justificante,omitempty"`
	Pago         *PagoDeclaracion       `json:"pago,omitempty"`
	Resolucion   *ResolucionDeclaracion `json:"resolucion,omitempty"`
	Contraste    *ContrasteDeclaracion  `json:"contraste,omitempty"`
}

// RegistrarHecho valida y sella un hecho, conservando presentaciones pendientes de contraste.
func RegistrarHecho(v VersionPreparacion, h HechoDeclaracion) (HechoDeclaracion, error) {
	if h.VersionID != v.ID || v.ID == "" {
		return h, fmt.Errorf("el hecho no corresponde a la versión")
	}
	if err := validarAutor(h.Momento, h.Actor); err != nil {
		return h, err
	}
	h.ID = ""
	h.Contraste = nil
	switch h.Tipo {
	case "documento_preparado":
		if err := validarDocumento(h.Documento, false); err != nil {
			return h, err
		}
		ext := strings.ToLower(path.Ext(h.Documento.Ruta))
		admitidas := []string{".pdf"}
		switch v.Clave.Modelo {
		case "349":
			admitidas = []string{".txt", ".349", ".json", ".pdf"}
		case "303":
			admitidas = []string{".303", ".json", ".pdf"}
		case "390":
			admitidas = []string{".390", ".json", ".pdf"}
		}
		if !slices.Contains(admitidas, ext) {
			return h, fmt.Errorf("formato del documento preparado incorrecto")
		}
	case "presentacion":
		if err := validarDocumento(h.Declaracion, true); err != nil {
			return h, err
		}
		if err := validarDocumento(h.Justificante, true); err != nil {
			return h, err
		}
		c := contrastar(v, *h.Declaracion, *h.Justificante)
		h.Contraste = &c
	case "pago":
		if h.Documento != nil {
			if err := validarDocumento(h.Documento, true); err != nil {
				return h, err
			}
		}
		if h.Pago == nil || (h.Pago.Estado != "pendiente" && h.Pago.Estado != "pagado" && h.Pago.Estado != "no_procede") {
			return h, fmt.Errorf("estado de pago inválido")
		}
		if h.Pago.Estado == "no_procede" && h.Pago.Importe != "" {
			return h, fmt.Errorf("un pago que no procede no puede tener importe")
		}
		if h.Pago.Estado == "pagado" {
			importe, valido := new(big.Rat).SetString(h.Pago.Importe)
			if !valido || importe.Sign() <= 0 {
				return h, fmt.Errorf("un pago requiere un importe positivo")
			}
			if _, err := time.Parse(time.DateOnly, h.Pago.Fecha); err != nil {
				return h, fmt.Errorf("un pago requiere una fecha válida")
			}
		}
		if h.Pago.Importe != "" {
			if !decimalDeclaracion.MatchString(h.Pago.Importe) {
				return h, fmt.Errorf("importe de pago inválido")
			}
		}
	case "resolucion":
		if v.CorrigeVersionID == "" || h.Resolucion == nil || (h.Resolucion.Resultado != "aceptada" && h.Resolucion.Resultado != "rechazada") {
			return h, fmt.Errorf("resolución de corrección inválida")
		}
		if err := validarDocumento(&h.Resolucion.Documento, true); err != nil {
			return h, err
		}
	default:
		return h, fmt.Errorf("tipo de hecho desconocido")
	}
	b, err := json.Marshal(h)
	if err != nil {
		return h, err
	}
	h = HechoDeclaracion{}
	if err = json.Unmarshal(b, &h); err != nil {
		return h, err
	}
	h.ID = huella(b)
	return h, nil
}

func validarDocumento(d *DocumentoDeclaracion, pdf bool) error {
	if d == nil || d.Ruta == "" || len(d.SHA256) != 64 {
		return fmt.Errorf("falta documento con ruta y SHA-256")
	}
	if _, err := hex.DecodeString(d.SHA256); err != nil {
		return fmt.Errorf("SHA-256 inválido")
	}
	if pdf && strings.ToLower(path.Ext(d.Ruta)) != ".pdf" {
		return fmt.Errorf("declaración y justificante deben ser PDF")
	}
	return nil
}

func contrastar(v VersionPreparacion, d, j DocumentoDeclaracion) ContrasteDeclaracion {
	c := ContrasteDeclaracion{Pendientes: []string{}}
	if v.Instantanea.Incompleta {
		c.Pendientes = append(c.Pendientes, "La versión aceptada conserva limitaciones pendientes")
	}
	for _, entrada := range []struct {
		nombre string
		doc    DocumentoDeclaracion
	}{{"declaración", d}, {"justificante", j}} {
		o := entrada.doc.Observado
		if o == nil {
			c.Pendientes = append(c.Pendientes, "Falta lectura de "+entrada.nombre)
			continue
		}
		for _, b := range o.Bloqueos {
			c.Pendientes = append(c.Pendientes, entrada.nombre+": "+b)
		}
		claveDifiere := o.NIF != v.Clave.NIF || o.Modelo != v.Clave.Modelo || o.Ejercicio != v.Clave.Ejercicio || o.Periodo != v.Clave.Periodo
		if entrada.nombre == "justificante" {
			claveDifiere = o.NIF != v.Clave.NIF || (o.Modelo != "" && o.Modelo != v.Clave.Modelo) || (o.Ejercicio != 0 && o.Ejercicio != v.Clave.Ejercicio) || (o.Periodo != "" && o.Periodo != v.Clave.Periodo)
		}
		if claveDifiere {
			c.Pendientes = append(c.Pendientes, "Identidad o período no concordantes en "+entrada.nombre)
		}
		if o.Registro == "" {
			c.Pendientes = append(c.Pendientes, "Falta registro en "+entrada.nombre)
		}
		keys := make([]string, 0, len(v.Instantanea.Cifras))
		for k := range v.Instantanea.Cifras {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			valor, existe := o.Cifras[k]
			if entrada.nombre == "justificante" && !existe {
				continue
			}
			if !existe || !mismoImporte(valor, v.Instantanea.Cifras[k]) {
				c.Pendientes = append(c.Pendientes, "Cifra "+k+" ausente o distinta en "+entrada.nombre)
			}
		}
		extras := make([]string, 0)
		for k, valor := range o.Cifras {
			if _, existe := v.Instantanea.Cifras[k]; !existe && !mismoImporte(valor, "0") {
				extras = append(extras, k)
			}
		}
		sort.Strings(extras)
		for _, k := range extras {
			c.Pendientes = append(c.Pendientes, "Cifra "+k+" observada sin correspondencia en la versión aceptada en "+entrada.nombre)
		}
	}
	if d.Observado != nil && j.Observado != nil {
		if d.Observado.Registro != j.Observado.Registro {
			c.Pendientes = append(c.Pendientes, "Los registros de declaración y justificante difieren")
		}
		if j.Observado.FechaPresentacion == "" {
			c.Pendientes = append(c.Pendientes, "Falta fecha de presentación en justificante")
		}
	}
	c.Verificado = len(c.Pendientes) == 0
	return c
}

func mismoImporte(a, b string) bool {
	if !decimalDeclaracion.MatchString(a) || !decimalDeclaracion.MatchString(b) {
		return false
	}
	x, ok := new(big.Rat).SetString(a)
	if !ok {
		return false
	}
	y, ok := new(big.Rat).SetString(b)
	return ok && x.Cmp(y) == 0
}
