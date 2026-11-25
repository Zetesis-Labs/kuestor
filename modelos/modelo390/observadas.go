package modelo390

import "fmt"

type OpcionesComprobacionObservada struct {
	OmitidasComoCero bool
	Inciertas        map[string]bool
}

type ComprobacionObservada struct {
	Casilla   string
	Regla     string
	Declarado Importe
	Calculado Importe
	Cumple    bool
}

type reglaObservada390 struct {
	casilla    string
	regla      string
	fuentes    []string
	porcentaje string
}

var reglasObservadas390 = []reglaObservada390{
	{"48", "48 = 50 + 21 + 52 + 23 + 25 + 54 + 27 + 56 + 29 + 31 + 33 + 35 + 37 + 39 + 41 + 43 + 45 + 47 + 58", []string{"50", "21", "52", "23", "25", "54", "27", "56", "29", "31", "33", "35", "37", "39", "41", "43", "45", "47", "58"}, ""},
	{"66", "66 = 60 + 62 + 63 + 64 + 65", []string{"60", "62", "63", "64", "65"}, ""},
	{"95", "95 = 48 - 66", []string{"48", "66"}, ""},
	{"96", "96 = (95 + 120) x 88%", []string{"95", "120"}, "88"},
	{"98", "98 = 96 - 97", []string{"96", "97"}, ""},
	{"110", "110 = 98 - 99 + 100", []string{"98", "99", "100"}, ""},
}

// CodigosComprobacionObservada devuelve las casillas de importe que intervienen en las relaciones.
func CodigosComprobacionObservada() []string {
	vistos := map[string]bool{}
	var codigos []string
	for _, regla := range reglasObservadas390 {
		for _, codigo := range append([]string{regla.casilla}, regla.fuentes...) {
			if !vistos[codigo] {
				vistos[codigo] = true
				codigos = append(codigos, codigo)
			}
		}
	}
	return append(codigos, "61")
}

// ComprobarCasillasObservadas comprueba las relaciones aritméticas sobre los importes observados.
// Las casillas opcionales omitidas se tratan como cero solo cuando se solicita expresamente.
func ComprobarCasillasObservadas(d Declaracion, opciones OpcionesComprobacionObservada) ([]ComprobacionObservada, error) {
	var comprobaciones []ComprobacionObservada
	for _, original := range reglasObservadas390 {
		regla := original
		if regla.casilla == "66" && d.GrupoEntidades {
			regla.regla = "66 = 60 + 61 + 62 + 63 + 64 + 65"
			regla.fuentes = []string{"60", "61", "62", "63", "64", "65"}
		}
		if regla.casilla == "66" && opciones.Inciertas["61"] {
			continue
		}
		declarado, ok := d.Casillas[regla.casilla]
		if !ok || !declarado.Presente || opciones.Inciertas[regla.casilla] {
			continue
		}
		evaluable := true
		for _, fuente := range regla.fuentes {
			if opciones.Inciertas[fuente] || (!opciones.OmitidasComoCero && !d.Casillas[fuente].Presente) {
				evaluable = false
				break
			}
		}
		if regla.porcentaje != "" {
			_, hay := d.Porcentajes[regla.porcentaje]
			if !hay || opciones.Inciertas[regla.porcentaje] {
				evaluable = false
			}
		}
		if !evaluable {
			continue
		}
		copia := d
		copia.Casillas = make(map[string]Importe, len(d.Casillas)+len(reglasObservadas390))
		for codigo, valor := range d.Casillas {
			copia.Casillas[codigo] = valor
		}
		copia.Manuales = make(map[string]Procedencia, len(reglasObservadas390)-1)
		for _, otra := range reglasObservadas390 {
			if otra.casilla == regla.casilla {
				continue
			}
			if !copia.Casillas[otra.casilla].Presente {
				copia.Casillas[otra.casilla] = Importe{Presente: true}
			}
			copia.Manuales[otra.casilla] = Procedencia{Referencia: "observación", Motivo: "comprobación aritmética documental"}
		}
		for _, fuente := range regla.fuentes {
			if !copia.Casillas[fuente].Presente {
				copia.Casillas[fuente] = Importe{Presente: true}
			}
			copia.Manuales[fuente] = Procedencia{Referencia: "observación", Motivo: "comprobación aritmética documental"}
		}
		copia.RegimenGrupo = false
		copia.TributacionCeroBizkaia = regla.porcentaje != "" && copia.Porcentajes[regla.porcentaje] == 0
		copia.DevengoManual = true
		copia.InformacionManual = true
		calculada, err := Preparar(copia)
		if err != nil {
			return nil, fmt.Errorf("comprobar casilla %s: %w", regla.casilla, err)
		}
		valor := calculada.Casillas[regla.casilla]
		comprobaciones = append(comprobaciones, ComprobacionObservada{regla.casilla, regla.regla, declarado, valor, declarado.Centimos == valor.Centimos})
	}
	return comprobaciones, nil
}
