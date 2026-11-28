package declaraciones

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func TestAntecedentesAnualesSeparanResultadoDePagoYDevolucion(t *testing.T) {
	documentos := []*registros.Document{
		document("ingreso-declarado", "303", "1T", "justificante", boxes("36", "100.00", "40", "100.00")),
		document("devolucion-solicitada", "303", "2T", "justificante", boxes("36", "-50.00", "39", "50.00")),
		document("sin-presentar", "303", "3T", "borrador", boxes("36", "75.00")),
	}
	anual := VatYear(2025, "2026-01-31", documentos, nil, "2025-1T").Anual
	if len(anual.Antecedentes303) != 2 {
		t.Fatalf("se esperan dos declaraciones, sin el borrador: %+v", anual.Antecedentes303)
	}
	for i, antecedente := range anual.Antecedentes303 {
		if antecedente.Ingresado.Presente || antecedente.Devuelto.Presente || antecedente.SaldoACompensar.Presente {
			t.Fatalf("se inventó pago, devolución o saldo a partir del resultado: %+v", antecedente)
		}
		if !antecedente.Resultado.Presente || antecedente.Procedencia.Referencia != documentos[i].ID || antecedente.Ejercicio != 2025 {
			t.Fatalf("resultado sin procedencia: %+v", antecedente)
		}
	}
	if anual.Antecedentes303[0].Resultado.Centimos != 10000 || anual.Antecedentes303[1].Resultado.Centimos != -5000 {
		t.Fatalf("resultados alterados: %+v", anual.Antecedentes303)
	}
}

func TestAntecedenteConservaSaldoCeroExplicitoYNoEligeUnConflicto(t *testing.T) {
	casillas := boxes("36", "100.00", "38", "0.00")
	casillas.Set("36", []registros.BoxConflict{{Valor: "100.00"}, {Valor: "200.00"}})
	d := document("contradictoria", "303", "1T", "justificante", casillas)
	anual := VatYear(2025, "2026-01-31", []*registros.Document{d}, nil, "2025-1T").Anual
	if len(anual.Antecedentes303) != 1 {
		t.Fatal(anual.Antecedentes303)
	}
	a := anual.Antecedentes303[0]
	if a.Resultado.Presente || !a.SaldoACompensar.Presente || a.SaldoACompensar.Centimos != 0 {
		t.Fatalf("conflicto o cero explícito perdido: %+v", a)
	}
}

func TestAntecedentesNoRecuperanImportesDeVersionesIncompatibles(t *testing.T) {
	documentos := []*registros.Document{
		document("version-a", "303", "1T", "justificante", boxes("36", "-100.00", "38", "100.00")),
		document("version-b", "303", "1T", "justificante", boxes("36", "-200.00", "38", "200.00")),
	}
	anual := VatYear(2025, "2026-01-31", documentos, nil, "2025-1T").Anual
	if len(anual.Antecedentes303) != 1 || anual.Antecedentes303[0].Resultado.Presente || anual.Antecedentes303[0].SaldoACompensar.Presente {
		t.Fatalf("se eligió una versión ambigua: %+v", anual.Antecedentes303)
	}
}
