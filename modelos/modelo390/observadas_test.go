package modelo390

import "testing"

func TestComprobarCasillasObservadas390ConservaIntermedio(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "0A", Casillas: map[string]Importe{
		"21":  {Centimos: 2100, Presente: true},
		"60":  {Centimos: 1000, Presente: true},
		"48":  {Centimos: 2100, Presente: true},
		"66":  {Centimos: 1000, Presente: true},
		"95":  {Centimos: 1000, Presente: true},
		"96":  {Centimos: 1100, Presente: true},
		"98":  {Centimos: 1100, Presente: true},
		"110": {Centimos: 1100, Presente: true},
	}, Porcentajes: map[string]Milesimas{"88": 100000}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ComprobacionObservada{}
	for _, c := range r {
		got[c.Casilla] = c
	}
	if got["95"].Calculado.Centimos != 1100 || got["95"].Cumple {
		t.Fatalf("95 debe detectar la diferencia: %+v", got["95"])
	}
	if got["96"].Calculado.Centimos != 1000 || got["96"].Cumple {
		t.Fatalf("96 debe partir del 95 observado: %+v", got["96"])
	}
	if !got["48"].Cumple || !got["66"].Cumple || !got["98"].Cumple || !got["110"].Cumple {
		t.Fatalf("las demás casillas deben cuadrar: %+v", got)
	}
}

func TestComprobarCasillasObservadas390PorcentajeAusenteOIncierto(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"95": {Centimos: 10000, Presente: true}, "96": {Centimos: 10000, Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil || len(r) != 1 || r[0].Casilla != "95" {
		t.Fatalf("porcentaje ausente: %+v, %v", r, err)
	}
	d.Porcentajes = map[string]Milesimas{"88": 100000}
	r, err = ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true, Inciertas: map[string]bool{"95": true}})
	if err != nil || len(r) != 0 {
		t.Fatalf("fuente incierta: %+v, %v", r, err)
	}
}

func TestComprobarCasillasObservadas390ConservaCuotaIntragrupoObservada(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"27": {Centimos: 2100, Presente: true}, "48": {Centimos: 2100, Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil || len(r) != 1 || !r[0].Cumple || r[0].Calculado.Centimos != 2100 {
		t.Fatalf("la cuota observada debe sobrevivir a la limpieza de régimen: %+v, %v", r, err)
	}
}

func TestComprobarCasillasObservadas390RespetaPorcentajeCeroExplicito(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"95": {Centimos: 10000, Presente: true}, "96": {Centimos: 0, Presente: true}}, Porcentajes: map[string]Milesimas{"88": 0}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "96" {
			if !c.Cumple || c.Calculado.Centimos != 0 {
				t.Fatalf("porcentaje cero explícito: %+v", c)
			}
			return
		}
	}
	t.Fatal("no se comprobó la 96")
}

func TestComprobarCasillasObservadas390NoAplicaModalidadDeGrupoALaRegla(t *testing.T) {
	d := Declaracion{RegimenGrupo: true, Casillas: map[string]Importe{"98": {Centimos: 10000, Presente: true}, "99": {Centimos: 2000, Presente: true}, "100": {Presente: true}, "110": {Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "110" {
			if c.Cumple || c.Calculado.Centimos != 8000 {
				t.Fatalf("aplicó modalidad en vez de relación observada: %+v", c)
			}
			return
		}
	}
	t.Fatal("no comprobó110")
}

func TestComprobarCasillasObservadas390UsaPorcentajeObservadoPeseAlPerfil(t *testing.T) {
	d := Declaracion{TributacionCeroBizkaia: true, Casillas: map[string]Importe{"95": {Centimos: 10000, Presente: true}, "96": {Presente: true}}, Porcentajes: map[string]Milesimas{"88": 100000}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "96" {
			if c.Cumple || c.Calculado.Centimos != 10000 {
				t.Fatalf("el perfil sustituyó el porcentaje observado: %+v", c)
			}
			return
		}
	}
	t.Fatal("no comprobó96")
}

func TestComprobarCasillasObservadas390ConservaRestaDocumentalAnterior(t *testing.T) {
	d := Declaracion{Casillas: map[string]Importe{"98": {Centimos: 298560, Presente: true}, "99": {Centimos: 194010, Presente: true}, "110": {Centimos: 104550, Presente: true}}}
	r, err := ComprobarCasillasObservadas(d, OpcionesComprobacionObservada{OmitidasComoCero: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r {
		if c.Casilla == "110" {
			if !c.Cumple || c.Calculado.Centimos != 104550 {
				t.Fatalf("resta documental anterior: %+v", c)
			}
			return
		}
	}
	t.Fatal("no comprobó110")
}
