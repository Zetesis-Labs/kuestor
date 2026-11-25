package modelo303

import "testing"

func TestComprobarCasillasObservadas303ConservaIntermediosYAusencias(t *testing.T) {
	d := Declaracion{Ejercicio: 2024, Periodo: "1T", Casillas: map[string]Importe{
		"08": {Centimos: 449064, Presente: true},
		"23": {Centimos: 449064, Presente: true},
		"24": {Centimos: 17185, Presente: true},
		"30": {Centimos: 17185, Presente: true},
		"31": {Centimos: 431870, Presente: true},
		"33": {Centimos: 431879, Presente: true},
		"36": {Centimos: 431879, Presente: true},
	}, Porcentajes: map[string]Milesimas{"32": 100000}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ComprobacionObservada{}
	for _, c := range r {
		got[c.Casilla] = c
	}
	if got["31"].Calculado.Centimos != 431879 || got["31"].Cumple {
		t.Fatalf("31 debe detectar la diferencia: %+v", got["31"])
	}
	if got["33"].Calculado.Centimos != 431870 || got["33"].Cumple {
		t.Fatalf("33 debe partir del 31 observado: %+v", got["33"])
	}
	if !got["23"].Cumple || !got["30"].Cumple || !got["36"].Cumple {
		t.Fatalf("las demás casillas observadas deben cuadrar: %+v", got)
	}
	if d.Casillas["31"].Centimos != 431870 {
		t.Fatal("la comprobación mutó la entrada")
	}
}

func TestComprobarCasillasObservadas303NoInventaPorcentajeNiResuelveConflicto(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"31": {Centimos: 10000, Presente: true}, "33": {Centimos: 10000, Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil || len(r) != 1 || r[0].Casilla != "31" {
		t.Fatalf("porcentaje ausente debe excluir 33: %+v, %v", r, err)
	}
	d.Porcentajes = map[string]Milesimas{"32": 100000}
	r, err = ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true, Inciertas: map[string]bool{"31": true}})
	if err != nil || len(r) != 0 {
		t.Fatalf("fuente con conflicto debe excluir ambas reglas: %+v, %v", r, err)
	}
}

func TestComprobarCasillasObservadas303UsaSignoOficialDe44(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"33": {Centimos: 10000, Presente: true}, "44": {Centimos: 2000, Presente: true}, "36": {Centimos: 8000, Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil || len(r) != 1 || !r[0].Cumple || r[0].Calculado.Centimos != 8000 {
		t.Fatalf("resultado con 44: %+v, %v", r, err)
	}
}

func TestComprobarCasillasObservadas303RespetaPorcentajeCeroExplicito(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"31": {Centimos: 10000, Presente: true}, "33": {Centimos: 0, Presente: true}}, Porcentajes: map[string]Milesimas{"32": 0}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "33" {
			if !c.Cumple || c.Calculado.Centimos != 0 {
				t.Fatalf("porcentaje cero explícito: %+v", c)
			}
			return
		}
	}
	t.Fatal("no se comprobó la 33")
}

func TestComprobarCasillasObservadas303ConservaPorcentajeNegativoAnterior(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"31": {Centimos: -5460, Presente: true}, "33": {Centimos: -5460, Presente: true}}, Porcentajes: map[string]Milesimas{"32": 100000}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "33" {
			if !c.Cumple || c.Calculado.Centimos != -5460 {
				t.Fatalf("porcentaje negativo anterior: %+v", c)
			}
			return
		}
	}
	t.Fatal("no comprobó33")
}

func TestComprobarCasillasObservadas303UsaPorcentajeObservadoPeseAlPerfil(t *testing.T) {
	d := Declaracion{TributacionCeroBizkaia: true, Casillas: map[string]Importe{"31": {Centimos: 10000, Presente: true}, "33": {Presente: true}}, Porcentajes: map[string]Milesimas{"32": 100000}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "33" {
			if c.Cumple || c.Calculado.Centimos != 10000 {
				t.Fatalf("el perfil sustituyó el porcentaje observado: %+v", c)
			}
			return
		}
	}
	t.Fatal("no comprobó33")
}
