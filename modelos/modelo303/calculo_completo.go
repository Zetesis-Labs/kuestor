package modelo303

import "fmt"

type ContextoEstado303 struct {
	Idioma                 string
	ComplementariaCabecera *bool
}

type EstadoResumen303 struct {
	Declaracion               Declaracion
	BaseInformacionAdicional  Centimos
	CuotaInformacionAdicional Centimos
	TipoDeclaracion           string
	MarcaComplementaria       string
	IDTipoDeclaracion         int
}

// PrepararEstado303 aplica la modalidad de cabecera y devuelve los importes del resumen sin modificar la entrada.
func PrepararEstado303(d Declaracion, contexto ContextoEstado303) (EstadoResumen303, error) {
	idioma := contexto.Idioma
	if idioma == "" {
		idioma = "C"
	}
	if idioma != "C" && idioma != "E" {
		return EstadoResumen303{}, fmt.Errorf("idioma 303 no admitido: %q", idioma)
	}
	if contexto.ComplementariaCabecera != nil {
		d.Complementaria = *contexto.ComplementariaCabecera
	}
	preparada, err := Preparar(d)
	if err != nil {
		return EstadoResumen303{}, err
	}
	resultado := EstadoResumen303{
		Declaracion:               preparada,
		BaseInformacionAdicional:  leer(preparada.Casillas, "98"),
		CuotaInformacionAdicional: leer(preparada.Casillas, "100"),
		TipoDeclaracion:           "Normal",
		MarcaComplementaria:       "N",
		IDTipoDeclaracion:         1,
	}
	if idioma == "E" {
		resultado.TipoDeclaracion = "Arrunta"
	}
	if preparada.Complementaria {
		resultado.TipoDeclaracion = "Complementaria"
		if idioma == "E" {
			resultado.TipoDeclaracion = "Osagarria"
		}
		resultado.MarcaComplementaria = "S"
		resultado.IDTipoDeclaracion = 2
	}
	return resultado, nil
}
