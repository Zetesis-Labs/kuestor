package modelo303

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

type reglaObservada303 struct {
	casilla    string
	regla      string
	fuentes    []string
	porcentaje string
}

var reglasObservadas303 = []reglaObservada303{
	{"23", "23 = 49 + 04 + 111 + 06 + 08 + 10 + 12 + 14 + 16 + 18 + 20 + 22 + 47", []string{"49", "04", "111", "06", "08", "10", "12", "14", "16", "18", "20", "22", "47"}, ""},
	{"30", "30 = 24 + 25 + 26 + 27 + 28 + 29", []string{"24", "25", "26", "27", "28", "29"}, ""},
	{"31", "31 = 23 - 30", []string{"23", "30"}, ""},
	{"33", "33 = (31 + 45) x 32%", []string{"31", "45"}, "32"},
	{"36", "36 = 33 - 34 + 35 - 44", []string{"33", "34", "35", "44"}, ""},
}

// CodigosComprobacionObservada devuelve las casillas de importe que intervienen en las relaciones.
func CodigosComprobacionObservada() []string {
	vistos := map[string]bool{}
	var codigos []string
	for _, regla := range reglasObservadas303 {
		for _, codigo := range append([]string{regla.casilla}, regla.fuentes...) {
			if !vistos[codigo] {
				vistos[codigo] = true
				codigos = append(codigos, codigo)
			}
		}
	}
	return codigos
}

// ComprobarCasillasObservadas comprueba las relaciones aritméticas sobre los importes observados.
// Las casillas opcionales omitidas se tratan como cero solo cuando se solicita expresamente.
func ComprobarCasillasObservadas(d Declaracion, opciones OpcionesComprobacionObservada) ([]ComprobacionObservada, error) {
	var comprobaciones []ComprobacionObservada
	for _, regla := range reglasObservadas303 {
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
		copia.Casillas = make(map[string]Importe, len(d.Casillas)+len(reglasObservadas303))
		for codigo, valor := range d.Casillas {
			copia.Casillas[codigo] = valor
		}
		copia.Manuales = make(map[string]Procedencia, len(reglasObservadas303)-1)
		for _, otra := range reglasObservadas303 {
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
		copia.DevengoManual = true
		copia.InformacionManual = true
		copia.TributacionCeroBizkaia = regla.porcentaje != "" && copia.Porcentajes[regla.porcentaje] == 0
		calculada, err := Preparar(copia)
		if err != nil {
			return nil, fmt.Errorf("comprobar casilla %s: %w", regla.casilla, err)
		}
		valor := calculada.Casillas[regla.casilla]
		comprobaciones = append(comprobaciones, ComprobacionObservada{regla.casilla, regla.regla, declarado, valor, declarado.Centimos == valor.Centimos})
	}
	return comprobaciones, nil
}
