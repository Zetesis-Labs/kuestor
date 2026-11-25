package irpf

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/decimal"
)

func equal(t *testing.T, name string, got decimal.Decimal, want string) {
	t.Helper()
	if got.Cmp(d(want)) != 0 {
		t.Errorf("%s: %s, se esperaba %s", name, got, want)
	}
}

func TestCuotaGeneral2024PorTramos(t *testing.T) {
	equal(t, "10000", Quota2024(d("10000")), "2300.00")
	equal(t, "17720", Quota2024(d("17720")), "4075.60")
	equal(t, "20000", Quota2024(d("20000")), "4714.00")
	equal(t, "40000", Quota2024(d("40000")), "10633.20")
}

func TestCuotaDelAhorro2025PorTramos(t *testing.T) {
	equal(t, "1000", SavingsTax2025(d("1000")), "200.00")
	equal(t, "3000", SavingsTax2025(d("3000")), "605.00")
	equal(t, "40000", SavingsTax2025(d("40000")), "9125.00")
}
