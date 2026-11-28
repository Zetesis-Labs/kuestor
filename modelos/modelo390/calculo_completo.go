package modelo390

import (
	"fmt"
	"math/big"
)

type AvisoProrrata390 string

const (
	MarcarProrrataGeneral     AvisoProrrata390 = "marcarGnal"
	DesmarcarProrrataGeneral  AvisoProrrata390 = "desmarcarGnal"
	MarcarProrrataEspecial    AvisoProrrata390 = "marcarEsp"
	DesmarcarProrrataEspecial AvisoProrrata390 = "desmarcarEsp"
)

type ContextoEstado390 struct {
	Idioma                  string
	ComplementariaCabecera  *bool
	AvisosProrrataAceptados []AvisoProrrata390
	ExistenEmitidasResumen  *bool
	ExistenRecibidasResumen *bool
}

type EstadoResumen390 struct {
	Declaracion         Declaracion
	TextoFacturas       string
	TextoSubvenciones   string
	VolumenOperaciones  Centimos
	PorcentajeBizkaia   Milesimas
	TipoDeclaracion     string
	MarcaComplementaria string
	IDTipoDeclaracion   int
}

// PrepararEstado390 aplica decisiones de cabecera y avisos aceptados y devuelve el resumen sin modificar la entrada.
func PrepararEstado390(d Declaracion, contexto ContextoEstado390) (EstadoResumen390, error) {
	idioma := contexto.Idioma
	if idioma == "" {
		idioma = "C"
	}
	if idioma != "C" && idioma != "E" {
		return EstadoResumen390{}, fmt.Errorf("idioma 390 no admitido: %q", idioma)
	}
	marcas := make(map[string]bool, len(d.Marcas)+2)
	for codigo, valor := range d.Marcas {
		marcas[codigo] = valor
	}
	for _, aviso := range contexto.AvisosProrrataAceptados {
		switch aviso {
		case MarcarProrrataGeneral:
			d.ProrrataGeneral, marcas["193"] = true, true
		case DesmarcarProrrataGeneral:
			d.ProrrataGeneral = false
			delete(marcas, "193")
		case MarcarProrrataEspecial:
			d.ProrrataEspecial, marcas["194"] = true, true
		case DesmarcarProrrataEspecial:
			d.ProrrataEspecial = false
			delete(marcas, "194")
		default:
			return EstadoResumen390{}, fmt.Errorf("aviso de prorrata 390 desconocido: %q", aviso)
		}
	}
	d.Marcas = marcas
	if contexto.ComplementariaCabecera != nil {
		d.Complementaria = *contexto.ComplementariaCabecera
	}
	preparada, err := Preparar(d)
	if err != nil {
		return EstadoResumen390{}, err
	}
	resultado := EstadoResumen390{Declaracion: preparada, VolumenOperaciones: leer(preparada.Casillas, "218")}
	existenEmitidas := preparada.Facturas.ExistenEmitidas
	if contexto.ExistenEmitidasResumen != nil {
		existenEmitidas = *contexto.ExistenEmitidasResumen
	}
	existenRecibidas := preparada.Facturas.ExistenRecibidas
	if contexto.ExistenRecibidasResumen != nil {
		existenRecibidas = *contexto.ExistenRecibidasResumen
	}
	if preparada.TributacionCeroBizkaia {
		resultado.PorcentajeBizkaia = 0
	} else if preparada.Porcentajes["88"] == 0 {
		resultado.PorcentajeBizkaia = 100000
	} else {
		resultado.PorcentajeBizkaia = preparada.Porcentajes["88"]
	}
	if idioma == "C" {
		resultado.TextoFacturas = "No existen emitidas"
		if existenEmitidas {
			resultado.TextoFacturas = "Existen emitidas"
		}
		if existenRecibidas {
			resultado.TextoFacturas += " y existen recibidas"
		} else {
			resultado.TextoFacturas += " y no existen recibidas"
		}
	} else {
		resultado.TextoFacturas = "Ez dago emandakorik"
		if existenEmitidas {
			resultado.TextoFacturas = "Bago emandakorik"
		}
		if existenRecibidas {
			resultado.TextoFacturas += " eta badago jasotakorik"
		} else {
			resultado.TextoFacturas += " eta ez dago jasotakorik"
		}
	}
	for _, codigo := range []string{"220", "221", "222", "223"} {
		if leer(preparada.Casillas, codigo) != 0 {
			if idioma == "C" {
				resultado.TextoSubvenciones = "Hay operac. especif."
			} else {
				resultado.TextoSubvenciones = "Erag. espezif. daude"
			}
			break
		}
	}
	resultado.TipoDeclaracion = "Normal"
	resultado.MarcaComplementaria = "N"
	resultado.IDTipoDeclaracion = 1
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

// CuotaPartida390 reproduce el helper Java que redondea la división antes de multiplicar; no calcula la cuota fiscal ordinaria.
func CuotaPartida390(base, division, tipo Centimos) (Centimos, error) {
	if division == 0 {
		return 0, fmt.Errorf("división por cero")
	}
	cociente := redondearCociente(new(big.Int).Mul(big.NewInt(int64(base)), big.NewInt(100)), big.NewInt(int64(division)))
	resultado := redondearCociente(new(big.Int).Mul(cociente, big.NewInt(int64(tipo))), big.NewInt(100))
	if !resultado.IsInt64() {
		return 0, fmt.Errorf("desbordamiento de cuota")
	}
	return Centimos(resultado.Int64()), nil
}

func redondearCociente(numerador, denominador *big.Int) *big.Int {
	cociente, resto := new(big.Int).QuoRem(numerador, denominador, new(big.Int))
	doble := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if doble.Cmp(new(big.Int).Abs(denominador)) >= 0 {
		if numerador.Sign()*denominador.Sign() < 0 {
			cociente.Sub(cociente, big.NewInt(1))
		} else {
			cociente.Add(cociente, big.NewInt(1))
		}
	}
	return cociente
}
