package impresioniva

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed esquema.json
var archivoEsquema embed.FS

type campo struct {
	truncar    bool
	Objeto     string `json:"objeto"`
	Propiedad  string `json:"propiedad"`
	Num        int    `json:"num"`
	PX         int    `json:"px"`
	PY         int    `json:"py"`
	Tipo       string `json:"tipo"`
	Alineacion string `json:"alineacion"`
	Contador   int    `json:"contador"`
	Partida    *int   `json:"partida"`
	TipoDato   string `json:"tipo_dato"`
}

type pagina struct {
	ID             string  `json:"id"`
	Orden          int     `json:"orden"`
	DescripcionCas string  `json:"descripcion_cas"`
	DescripcionEus string  `json:"descripcion_eus"`
	WMFCas         string  `json:"wmf_cas"`
	WMFEus         string  `json:"wmf_eus"`
	PlantillaCas   string  `json:"plantilla_cas"`
	PlantillaEus   string  `json:"plantilla_eus"`
	Especial       string  `json:"especial"`
	Campos         []campo `json:"campos"`
}

type esquema struct {
	Modelos map[string][]pagina `json:"modelos"`
}

var unaVez sync.Once
var esquemaFijo esquema
var errorEsquema error

func paginas(modelo string) ([]pagina, error) {
	unaVez.Do(func() {
		var b []byte
		b, errorEsquema = archivoEsquema.ReadFile("esquema.json")
		if errorEsquema == nil {
			errorEsquema = json.Unmarshal(b, &esquemaFijo)
		}
	})
	if errorEsquema != nil {
		return nil, errorEsquema
	}
	p, ok := esquemaFijo.Modelos[modelo]
	if !ok {
		return nil, fmt.Errorf("modelo IVA sin layout RIM: %s", modelo)
	}
	return p, nil
}

// CamposOtros devuelve las claves Objeto.Propiedad sin partida que las páginas RIM de un modelo
// toman del mapa Otros, para que el paquete del modelo aporte exactamente esas.
func CamposOtros(modelo string) ([]string, error) {
	ps, err := paginas(modelo)
	if err != nil {
		return nil, err
	}
	vistos := map[string]bool{}
	var res []string
	for _, p := range ps {
		for _, f := range p.Campos {
			clave := f.Objeto + "." + f.Propiedad
			if f.Partida != nil || vistos[clave] {
				continue
			}
			vistos[clave] = true
			res = append(res, clave)
		}
	}
	return res, nil
}
