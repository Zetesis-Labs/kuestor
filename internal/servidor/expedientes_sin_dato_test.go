package servidor

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/revision"
)

func TestPeriodoNoCuentaCasillaSinDatoComoDiferenciaConfirmada(t *testing.T) {
	box := "36"
	declaracion := "pdf-303"
	simulation := modelos.Simulacion{Modelo: "303", Diferencias: []modelos.Diferencia{{Casilla: box, Simulado: "21.00", Clase: "sin_dato"}},
		Avisos: []modelos.Aviso{{Codigo: "comparacion_pendiente", Gravedad: "baja", Impacto: "sin_determinar", Fondo: []string{box}}}}
	got := period("303", 2026, "3T", "difiere", &declaracion, nil, simulation, "36", func(revision.AvisoPeriodo) bool { return false })
	if got.ComparacionesSinDato != 1 || got.DiferenciasPendientes != 0 || got.AvisosPendientes != 0 {
		t.Errorf("%+v", got)
	}
}

func TestPeriodoCuentaAparteLasDiferenciasDeDesglose(t *testing.T) {
	declaracion := "pdf-303"
	simulation := modelos.Simulacion{Modelo: "303", Diferencias: []modelos.Diferencia{{Casilla: "74", Clase: "desglose"}, {Casilla: "75", Clase: "desglose"}},
		Avisos: []modelos.Aviso{{Codigo: "diferencia_desglose", Gravedad: "media", Impacto: "desglose"}}}
	got := period("303", 2024, "2T", "difiere", &declaracion, nil, simulation, "36", func(revision.AvisoPeriodo) bool { return false })
	if got.DiferenciasDesglose != 2 || got.DiferenciasPendientes != 0 || got.AvisosPendientes != 0 {
		t.Errorf("%+v", got)
	}
}

func TestLosAvisosResumenNoSumanAvisosAlExpediente(t *testing.T) {
	declaracion := "pdf-303"
	simulation := modelos.Simulacion{Modelo: "303",
		Diferencias: []modelos.Diferencia{{Casilla: "74", Clase: "desglose"}, {Casilla: "56", Clase: "sin_dato"}},
		Avisos: []modelos.Aviso{{Codigo: "diferencia_desglose", Gravedad: "media", Impacto: "desglose"},
			{Codigo: "comparacion_pendiente", Gravedad: "baja", Impacto: "sin_determinar"}}}
	got := period("303", 2024, "2T", "difiere", &declaracion, nil, simulation, "36", func(revision.AvisoPeriodo) bool { return false })
	if got.AvisosMedios != 0 || got.AvisosAltos != 0 {
		t.Errorf("las diferencias ya se cuentan aparte: %+v", got)
	}
}
