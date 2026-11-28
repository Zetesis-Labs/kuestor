// Package configuracionfiscal conserva configuraciones completas e historial sin sustituir las decisiones anteriores.
package configuracionfiscal

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
)

const Ruta = "asistencia/configuracion-fiscal.json"
const Originales = "originales/configuracion-fiscal"

var ErrConflicto = errors.New("la configuración cambió; recarga antes de guardar")
var idValido = regexp.MustCompile(`^[a-f0-9]{64}$`)

type Datos struct {
	Perfil      json.RawMessage                  `json:"perfil"`
	Agenda      json.RawMessage                  `json:"agenda"`
	Calendarios []calendario.CalendarioEjercicio `json:"calendarios"`
}
type Agenda struct {
	Territorio   string                  `json:"territorio"`
	Obligaciones []calendario.Obligacion `json:"obligaciones"`
}
type Cambio struct {
	ID       string `json:"id"`
	Anterior string `json:"anterior"`
	Momento  string `json:"momento"`
	Actor    string `json:"actor"`
	Motivo   string `json:"motivo"`
	Datos    Datos  `json:"datos"`
	Antes    *Datos `json:"antes,omitempty"`
}
type Referencia struct {
	ID      string `json:"id"`
	Momento string `json:"momento"`
	Actor   string `json:"actor"`
	Motivo  string `json:"motivo"`
}
type Estado struct {
	Datos     Datos
	Huella    string
	ID        string
	Ruta      string
	Historial []Referencia
}

func huella(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func leerOpcional(raiz, ruta string, defecto []byte) (json.RawMessage, error) {
	b, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(ruta)))
	if errors.Is(err, os.ErrNotExist) {
		return append(json.RawMessage(nil), defecto...), nil
	}
	if err != nil {
		return nil, err
	}
	if !json.Valid(b) {
		return nil, fmt.Errorf("%s no contiene JSON válido", ruta)
	}
	return b, nil
}

// Leer carga la configuración vigente o los archivos heredados sin modificarlos.
func Leer(raiz string) (Estado, error) {
	e := Estado{Historial: []Referencia{}}
	b, err := os.ReadFile(filepath.Join(raiz, Ruta))
	if errors.Is(err, os.ErrNotExist) {
		e.Datos.Perfil, err = leerOpcional(raiz, "asistencia/perfil-fiscal.json", []byte(`{}`))
		if err != nil {
			return e, err
		}
		e.Datos.Agenda, err = leerOpcional(raiz, "asistencia/obligaciones.json", []byte(`{"territorio":"bizkaia","obligaciones":[]}`))
		if err != nil {
			return e, err
		}
		e.Datos.Calendarios = []calendario.CalendarioEjercicio{}
		if _, err := os.Stat(filepath.Join(raiz, "asistencia/obligaciones.json")); err == nil {
			e.Ruta = "asistencia/obligaciones.json"
		}
	} else {
		if err != nil {
			return e, err
		}
		var pointer struct {
			Version string `json:"version"`
		}
		if err = json.Unmarshal(b, &pointer); err != nil {
			return e, err
		}
		if !idValido.MatchString(pointer.Version) {
			return e, fmt.Errorf("referencia de configuración inválida")
		}
		e.ID = pointer.Version
		e.Ruta = Originales + "/" + e.ID + ".json"
		vistos := map[string]bool{}
		for id := e.ID; id != ""; {
			if !idValido.MatchString(id) || vistos[id] || len(vistos) > 10000 {
				return e, fmt.Errorf("historial de configuración inválido")
			}
			vistos[id] = true
			raw, err := os.ReadFile(filepath.Join(raiz, Originales, id+".json"))
			if err != nil {
				return e, err
			}
			var cambio Cambio
			if err := json.Unmarshal(raw, &cambio); err != nil {
				return e, err
			}
			guardada := cambio.ID
			cambio.ID = ""
			sha, err := huella(cambio)
			if err != nil || guardada != id || sha != id {
				return e, fmt.Errorf("configuración original alterada")
			}
			if id == e.ID {
				e.Datos = cambio.Datos
			}
			e.Historial = append(e.Historial, Referencia{ID: id, Momento: cambio.Momento, Actor: cambio.Actor, Motivo: cambio.Motivo})
			id = cambio.Anterior
		}
	}
	e.Huella, err = huella(struct {
		Datos Datos
		ID    string
	}{e.Datos, e.ID})
	return e, err
}

// Obligaciones decodifica la agenda sin descartar los campos heredados que se conservan en Datos.
func (d Datos) Obligaciones() (Agenda, error) {
	var a Agenda
	err := json.Unmarshal(d.Agenda, &a)
	if a.Territorio == "" {
		a.Territorio = "bizkaia"
	}
	if a.Obligaciones == nil {
		a.Obligaciones = []calendario.Obligacion{}
	}
	return a, err
}

// ConObligaciones sustituye solo la lista editable y conserva la procedencia y metadatos heredados.
func (d Datos) ConObligaciones(obligaciones []calendario.Obligacion) (Datos, error) {
	var a map[string]json.RawMessage
	if err := json.Unmarshal(d.Agenda, &a); err != nil {
		return d, err
	}
	if a == nil {
		a = map[string]json.RawMessage{}
	}
	b, err := json.Marshal(obligaciones)
	if err != nil {
		return d, err
	}
	a["obligaciones"] = b
	if len(a["territorio"]) == 0 {
		a["territorio"] = json.RawMessage(`"bizkaia"`)
	}
	d.Agenda, err = json.Marshal(a)
	return d, err
}

// Guardar registra una versión con autor y motivo y cambia la referencia vigente de forma atómica.
func Guardar(raiz, esperada string, datos Datos, momento, actor, motivo string) (Estado, error) {
	actual, err := Leer(raiz)
	if err != nil {
		return actual, err
	}
	if esperada == "" || actual.Huella != esperada {
		return actual, ErrConflicto
	}
	if strings.TrimSpace(actor) == "" || strings.TrimSpace(motivo) == "" || len(motivo) > 2000 {
		return actual, fmt.Errorf("se requiere autor y motivo de hasta 2000 caracteres")
	}
	if _, err := time.Parse(time.RFC3339Nano, momento); err != nil {
		return actual, fmt.Errorf("momento inválido")
	}
	antes, err := json.Marshal(actual.Datos)
	if err != nil {
		return actual, err
	}
	despues, err := json.Marshal(datos)
	if err != nil {
		return actual, err
	}
	if bytes.Equal(antes, despues) {
		return actual, fmt.Errorf("no hay cambios que guardar")
	}
	c := Cambio{Anterior: actual.ID, Momento: momento, Actor: actor, Motivo: strings.TrimSpace(motivo), Datos: datos}
	if actual.ID == "" {
		c.Antes = &actual.Datos
	}
	c.ID, err = huella(c)
	if err != nil {
		return actual, err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return actual, err
	}
	if err := escribir(filepath.Join(raiz, Originales, c.ID+".json"), b, true); err != nil {
		return actual, err
	}
	pointer, err := json.Marshal(struct {
		Version string `json:"version"`
	}{c.ID})
	if err != nil {
		return actual, err
	}
	if err := escribir(filepath.Join(raiz, Ruta), pointer, false); err != nil {
		return actual, err
	}
	return Leer(raiz)
}
func escribir(ruta string, b []byte, original bool) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), ".configuracion-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, w := f.Write(b)
	s := f.Sync()
	c := f.Close()
	if err := errors.Join(w, s, c); err != nil {
		return err
	}
	if original {
		return os.Link(f.Name(), ruta)
	}
	return os.Rename(f.Name(), ruta)
}
