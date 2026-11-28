package expedientes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var decimalDeclaracion = regexp.MustCompile(`^-?\d+(?:\.\d{1,2})?$`)

type ClaveDeclaracion struct {
	NIF       string `json:"nif"`
	Modelo    string `json:"modelo"`
	Ejercicio int    `json:"ejercicio"`
	Periodo   string `json:"periodo"`
}

type DatosDeclaracion struct {
	FechaPresentacion string            `json:"fecha_presentacion"`
	Bloqueos          []string          `json:"bloqueos"`
	NIF               string            `json:"nif"`
	Modelo            string            `json:"modelo"`
	Ejercicio         int               `json:"ejercicio"`
	Periodo           string            `json:"periodo"`
	Registro          string            `json:"registro"`
	Cifras            map[string]string `json:"cifras"`
}

type DocumentoDeclaracion struct {
	Ruta      string            `json:"ruta"`
	SHA256    string            `json:"sha256"`
	Clase     string            `json:"clase"`
	Observado *DatosDeclaracion `json:"observado,omitempty"`
}

type Instantanea struct {
	Cifras          map[string]string      `json:"cifras"`
	Fuentes         []DocumentoDeclaracion `json:"fuentes"`
	CalculoOriginal json.RawMessage        `json:"calculo_original"`
	HuellaDocumento string                 `json:"huella_documento,omitempty"`
	Advertencias    []string               `json:"advertencias"`
	Incompleta      bool                   `json:"incompleta"`
}

type VersionPreparacion struct {
	ID                 string           `json:"id"`
	SHA256             string           `json:"sha256"`
	Clave              ClaveDeclaracion `json:"clave"`
	Momento            string           `json:"momento"`
	Actor              string           `json:"actor"`
	Instantanea        Instantanea      `json:"instantanea"`
	CorrigeVersionID   string           `json:"corrige_version_id,omitempty"`
	RequiereResolucion bool             `json:"requiere_resolucion"`
}

// PrepararVersion congela las cifras aceptadas con su cálculo y procedencia.
func PrepararVersion(clave ClaveDeclaracion, instantanea Instantanea, momento, actor, corrigeID string, requiereResolucion bool) (VersionPreparacion, error) {
	if clave.NIF == "" || clave.Ejercicio < 2000 || clave.Periodo == "" || (clave.Modelo != "303" && clave.Modelo != "390" && clave.Modelo != "349") {
		return VersionPreparacion{}, fmt.Errorf("clave de declaración incompleta o modelo no admitido")
	}
	if err := validarAutor(momento, actor); err != nil {
		return VersionPreparacion{}, err
	}
	if len(instantanea.Cifras) == 0 || !json.Valid(instantanea.CalculoOriginal) {
		return VersionPreparacion{}, fmt.Errorf("faltan cifras aceptadas o cálculo original")
	}
	for nombre, valor := range instantanea.Cifras {
		if nombre == "" || !decimalDeclaracion.MatchString(valor) {
			return VersionPreparacion{}, fmt.Errorf("cifra %q no es un decimal válido", nombre)
		}
	}
	if requiereResolucion && corrigeID == "" {
		return VersionPreparacion{}, fmt.Errorf("la resolución exige una corrección histórica")
	}
	v := VersionPreparacion{Clave: clave, Momento: momento, Actor: actor, Instantanea: instantanea, CorrigeVersionID: corrigeID, RequiereResolucion: requiereResolucion}
	b, err := json.Marshal(v)
	if err != nil {
		return VersionPreparacion{}, err
	}
	v = VersionPreparacion{}
	if err = json.Unmarshal(b, &v); err != nil {
		return VersionPreparacion{}, err
	}
	v.SHA256 = huella(b)
	v.ID = v.SHA256
	return v, nil
}

func validarAutor(momento, actor string) error {
	if strings.TrimSpace(actor) == "" {
		return fmt.Errorf("falta el actor")
	}
	if _, err := time.Parse(time.RFC3339Nano, momento); err != nil {
		return fmt.Errorf("momento inválido")
	}
	return nil
}

func huella(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
