package modelos

import (
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

func TestCompararSinImporteExtraidoNoInventaDiferencia(t *testing.T) {
	simulation := Simulacion{Modelo: "303", Casillas: []Casilla{{Casilla: "74", Concepto: "Gastos", Importe: "372.50"}}}
	missing := Comparar(simulation, fields())
	if len(missing.Diferencias) != 1 || missing.Diferencias[0].Declarado != nil || missing.Diferencias[0].Diferencia != nil || missing.Diferencias[0].Clase != "sin_dato" {
		t.Fatalf("casilla ausente: %+v", missing.Diferencias)
	}
	if len(missing.Avisos) != 1 {
		t.Fatalf("una casilla sin importe declarado da un solo aviso: %+v", missing.Avisos)
	}
	if got := missing.Avisos[0]; got.Codigo != "comparacion_pendiente" || got.Gravedad != "baja" || got.Impacto != "sin_determinar" || got.Casilla != nil ||
		!strings.Contains(got.Texto, "Comparación pendiente") || !strings.Contains(got.Texto, "74") || len(got.Fondo) != 1 || got.Fondo[0] != "74" {
		t.Errorf("aviso de comparación pendiente: %+v", got)
	}
	if json := string(jsonorden.Marshal(missing.Diferencias[0])); !strings.Contains(json, `"diferencia": null`) {
		t.Errorf("JSON sin diferencia numérica: %s", json)
	}
	explicitZero := Comparar(simulation, fields("74", "0.00"))
	if len(explicitZero.Diferencias) != 1 || explicitZero.Diferencias[0].Diferencia == nil || *explicitZero.Diferencias[0].Diferencia != "-372.50" || explicitZero.Diferencias[0].Clase == "sin_dato" {
		t.Errorf("cero declarado explícito: %+v", explicitZero.Diferencias)
	}
}

func TestCompararImpactoDeDesglosePorModelo(t *testing.T) {
	for _, tc := range []struct{ modelo, casilla, impacto, gravedad string }{
		{"303", "74", "desglose", "media"}, {"303", "80", "desglose", "media"},
		{"390", "166", "desglose", "media"}, {"390", "172", "desglose", "media"},
		{"390", "190", "desglose", "media"},
		{"303", "36", "liquidacion", "alta"}, {"390", "110", "liquidacion", "alta"},
		{"390", "98", "liquidacion", "alta"},
	} {
		got := Comparar(Simulacion{Modelo: tc.modelo, Casillas: []Casilla{{Casilla: tc.casilla, Concepto: "casilla", Importe: "10.00"}}}, fields(tc.casilla, "20.00"))
		wantCode := "casilla_difiere"
		if tc.impacto == "desglose" {
			wantCode = "diferencia_desglose"
		}
		if len(got.Avisos) != 1 || got.Avisos[0].Codigo != wantCode || got.Avisos[0].Impacto != tc.impacto || got.Avisos[0].Gravedad != tc.gravedad {
			t.Errorf("%s/%s: %+v", tc.modelo, tc.casilla, got.Avisos)
		}
	}
}

func TestResultadoSinImporteExtraidoSiguePendienteSinDiferenciaNumerica(t *testing.T) {
	model := Simulacion{Modelo: "303", Casillas: []Casilla{{Casilla: "36", Concepto: "Resultado de la liquidación", Importe: "54.60"}}}
	compared := Comparar(model, fields())
	if len(compared.Diferencias) != 1 || compared.Diferencias[0].Clase != "sin_dato" || compared.Diferencias[0].Diferencia != nil ||
		len(compared.Avisos) != 1 || compared.Avisos[0].Codigo != "comparacion_pendiente" || compared.Avisos[0].Gravedad != "baja" {
		t.Errorf("resultado pendiente: %+v", compared)
	}
	zero := Comparar(Simulacion{Modelo: "303", Casillas: []Casilla{{Casilla: "36", Concepto: "Resultado", Importe: "0.00"}}}, fields())
	if len(zero.Diferencias) != 0 || len(zero.Avisos) != 0 {
		t.Errorf("cero calculado sin actividad no genera ruido por PDF vacío: %+v", zero)
	}
}

func TestCompararAgrupaSoloFamiliasAcreditadasDeDesglose(t *testing.T) {
	for _, tc := range []struct{ modelo, casilla, familia string }{
		{"303", "74", "gastos"}, {"303", "75", "gastos"}, {"303", "80", "gastos"},
		{"303", "56", "compras"}, {"303", "65", "compras"}, {"303", "89", "inversion"},
		{"390", "166", "gastos"}, {"390", "167", "gastos"}, {"390", "172", "gastos"},
		{"390", "148", "compras"}, {"390", "157", "compras"}, {"390", "181", "inversion"},
		{"303", "36", ""}, {"303", "98", ""}, {"390", "98", ""}, {"390", "190", ""},
	} {
		got := Comparar(Simulacion{Modelo: tc.modelo, Casillas: []Casilla{{Casilla: tc.casilla, Concepto: "casilla", Importe: "10.00"}}}, fields(tc.casilla, "20.00"))
		if len(got.Avisos) != 1 || got.Avisos[0].GrupoComparacion != tc.familia {
			t.Errorf("%s/%s: %+v", tc.modelo, tc.casilla, got.Avisos)
		}
	}
}

func TestVariasCasillasSinImporteDeclaradoDanUnSoloAvisoQueNoEsUnaDiferencia(t *testing.T) {
	simulation := Simulacion{Modelo: "303", Casillas: []Casilla{
		{Casilla: "24", Concepto: "IVA deducible", Importe: "33.40", Registros: []string{"r1"}},
		{Casilla: "56", Concepto: "Compras", Importe: "80.00", Registros: []string{"r2"}},
		{Casilla: "57", Concepto: "Compras", Importe: "16.80", Registros: []string{"r2"}},
		{Casilla: "36", Concepto: "Resultado", Importe: "-33.40"},
	}}
	got := Comparar(simulation, fields("36", "0.00"))
	var codes []string
	for _, aviso := range got.Avisos {
		codes = append(codes, aviso.Codigo)
	}
	if strings.Join(codes, ",") != "casilla_difiere,comparacion_pendiente" {
		t.Fatalf("solo la 36 difiere; las demás son una comparación pendiente: %v", codes)
	}
	pending := got.Avisos[1]
	if strings.Join(pending.Fondo, ",") != "24,56,57" || strings.Join(pending.Registros, ",") != "r1,r2" || !strings.Contains(pending.Texto, "24, 56 y 57") {
		t.Errorf("%+v", pending)
	}
	sinDato := 0
	for _, item := range got.Diferencias {
		if item.Clase == "sin_dato" {
			sinDato++
		}
	}
	if sinDato != 3 {
		t.Errorf("cada casilla conserva su fila sin dato en la comparación: %+v", got.Diferencias)
	}
}

func TestLasCasillasInformativasDistintasSonUnaSolaDiferenciaDeDesglose(t *testing.T) {
	simulation := Simulacion{Modelo: "303", Casillas: []Casilla{
		{Casilla: "36", Concepto: "Resultado", Importe: "10.00"},
		{Casilla: "74", Concepto: "Gastos al 21 %: base imponible", Importe: "530.00", Registros: []string{"r1"}},
		{Casilla: "75", Concepto: "Gastos al 21 %: cuota soportada", Importe: "111.30", Registros: []string{"r1", "r2"}},
	}}
	got := Comparar(simulation, fields("36", "20.00", "74", "635.00", "75", "133.35"))
	var codes []string
	for _, aviso := range got.Avisos {
		codes = append(codes, aviso.Codigo)
	}
	if strings.Join(codes, ",") != "casilla_difiere,diferencia_desglose" {
		t.Fatalf("solo la 36 es casilla distinta; 74 y 75 son desglose: %v", codes)
	}
	desglose := got.Avisos[1]
	if desglose.Gravedad != "media" || desglose.Impacto != "desglose" || desglose.Casilla != nil || desglose.GrupoComparacion != "gastos" ||
		strings.Join(desglose.Registros, ",") != "r1,r2" || !strings.Contains(desglose.Texto, "74 y 75") || !strings.Contains(desglose.Texto, "no cambian el resultado") {
		t.Errorf("%+v", desglose)
	}
	clases := map[string]string{}
	for _, item := range got.Diferencias {
		clases[item.Casilla] = item.Clase
	}
	if clases["36"] != "difiere" || clases["74"] != "desglose" || clases["75"] != "desglose" {
		t.Errorf("cada casilla conserva su fila con su clase: %v", clases)
	}
}

func TestUnaDiferenciaDeDesgloseDeVariasFamiliasNoSeAgrupa(t *testing.T) {
	simulation := Simulacion{Modelo: "303", Casillas: []Casilla{
		{Casilla: "56", Concepto: "Compras", Importe: "10.00"}, {Casilla: "74", Concepto: "Gastos", Importe: "10.00"},
	}}
	got := Comparar(simulation, fields("56", "20.00", "74", "20.00"))
	if len(got.Avisos) != 1 || got.Avisos[0].Codigo != "diferencia_desglose" || got.Avisos[0].GrupoComparacion != "" {
		t.Errorf("%+v", got.Avisos)
	}
}

func TestLosPorcentajesDeTributacionLlevanSuUnidadYNoSeEscribenEnEuros(t *testing.T) {
	quarter := Simular303(nil, 0, "")
	annual := Simular390([]Simulacion{quarter}, nil)
	unidades := map[string]string{}
	for _, item := range quarter.Casillas {
		unidades["303/"+item.Casilla] = item.Unidad
	}
	for _, item := range annual.Casillas {
		unidades["390/"+item.Casilla] = item.Unidad
	}
	if unidades["303/32"] != "porcentaje" || unidades["390/88"] != "porcentaje" || unidades["303/36"] != "" || unidades["390/110"] != "" {
		t.Errorf("%v", unidades)
	}
	compared := Comparar(Simulacion{Modelo: "390", Casillas: []Casilla{{Casilla: "88", Concepto: "Porcentaje de tributación en Bizkaia", Importe: "100.00", Unidad: "porcentaje"}}}, fields("88", "50.00"))
	var texto string
	for _, aviso := range compared.Avisos {
		if aviso.Codigo == "casilla_difiere" {
			texto = aviso.Texto
		}
	}
	if !strings.Contains(texto, "declarado 50,00 %, según el libro 100,00 %") || strings.Contains(texto, "€") {
		t.Errorf("%+v", compared.Avisos)
	}
}
