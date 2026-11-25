package modelo303

import (
	"encoding/csv"
	"os"
	"strconv"
	"strings"
	"testing"
)

func numeroCSV(t *testing.T, texto string, decimales int) int64 {
	t.Helper()
	texto = strings.TrimSuffix(texto, "%")
	partes := strings.Split(texto, ".")
	if len(partes) != 2 || len(partes[1]) != decimales {
		t.Fatalf("importe Java inválido: %s", texto)
	}
	signo := ""
	if strings.HasPrefix(partes[0], "-") {
		signo = "-"
		partes[0] = strings.TrimPrefix(partes[0], "-")
	}
	v, err := strconv.ParseInt(signo+partes[0]+partes[1], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestCorpusDeCalculosJava(t *testing.T) {
	f, err := os.Open("../../scripts/bila/testdata/iva-calculos-java.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas[1:] {
		if fila[1] != "303" {
			continue
		}
		t.Run(fila[0]+"_"+fila[3], func(t *testing.T) {
			d := Declaracion{Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}}
			if fila[3] == "error" {
				d.Ejercicio = 2026
				d.Periodo = "12M"
				d.Declarante.NIF = "00000000T"
			}
			for _, par := range strings.Split(fila[2], ";") {
				clave, valor, ok := strings.Cut(par, "=")
				if !ok {
					t.Fatalf("entrada inválida: %s", par)
				}
				if clave == "complementaria" {
					d.Complementaria = valor == "true"
					continue
				}
				if clave == "aDevolver" {
					d.ADevolver = valor == "true"
					continue
				}
				if clave == "sinActividad" {
					d.SinActividad = valor == "true"
					continue
				}
				if clave == "prorrataGeneral" {
					d.ProrrataGeneral = valor == "true"
					continue
				}
				if clave == "prorrataEspecial" {
					d.ProrrataEspecial = valor == "true"
					continue
				}
				if clave == "criterioCaja" {
					d.CriterioCaja = valor == "true"
					continue
				}
				if clave == "hidrocarburos" {
					d.Hidrocarburos = valor == "true"
					continue
				}
				if clave == "rdm" {
					if d.Marcas == nil {
						d.Marcas = map[string]bool{}
					}
					d.Marcas["2"] = valor == "true"
					continue
				}
				if valor == "true" || valor == "false" {
					if d.Marcas == nil {
						d.Marcas = map[string]bool{}
					}
					d.Marcas[clave] = valor == "true"
					continue
				}
				if strings.HasSuffix(valor, "%") {
					d.Porcentajes[clave] = Milesimas(numeroCSV(t, valor, 3))
				} else {
					d.Casillas[clave] = Importe{Centimos: Centimos(numeroCSV(t, valor, 2)), Presente: true}
				}
			}
			if fila[3] == "error" {
				if fila[0] == "303deducibleInfoVacia" {
					var err error
					d, err = Preparar(d)
					if err != nil {
						t.Fatal(err)
					}
				}
				var encontrada bool
				for _, incidencia := range ValidarFiscal(d) {
					if incidencia.Codigo == fila[4] {
						encontrada = true
					}
				}
				if !encontrada {
					t.Fatalf("error Java %q no aparece en Go: %+v", fila[4], ValidarFiscal(d))
				}
				return
			}
			obtenida, err := Preparar(d)
			if err != nil {
				t.Fatal(err)
			}
			if fila[3] == "tipo" {
				if obtenida.TipoResultado != fila[4] {
					t.Fatalf("Go=%s; Java=%s", obtenida.TipoResultado, fila[4])
				}
				return
			}
			if fila[3] == "103" {
				if obtenida.Marcas["101"] != d.ProrrataGeneral {
					t.Fatalf("marca de prorrata general incoherente: %+v", obtenida.Marcas)
				}
				entero, err := strconv.ParseInt(fila[4], 10, 64)
				if err != nil {
					t.Fatal(err)
				}
				if obtenida.PorcentajeProrrataImpresion != int(entero) {
					t.Fatalf("impresión Go=%d; Java=%d", obtenida.PorcentajeProrrataImpresion, entero)
				}
				if fila[0] != "303prorrataFraccion" {
					esperado := Milesimas(entero * 1000)
					if got := obtenida.Porcentajes["103"]; got != esperado {
						t.Fatalf("casilla Go=%d; Java=%d", got, esperado)
					}
				}
				return
			}
			if fila[3] == "186" {
				esperado := fila[4] == "true"
				if obtenida.Marcas["186"] != esperado {
					t.Fatalf("marca Go=%t; Java=%t", obtenida.Marcas["186"], esperado)
				}
				return
			}
			esperado := Centimos(numeroCSV(t, fila[4], 2))
			if got := obtenida.Casillas[fila[3]].Centimos; got != esperado {
				t.Fatalf("Go=%d; Java=%d", got, esperado)
			}
		})
	}
}

func TestPorcentajeProrrataImpresion303FueraDeRango(t *testing.T) {
	for _, porcentaje := range []int{-1, 101} {
		d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, PorcentajeProrrataImpresion: porcentaje}
		encontrada := false
		for _, incidencia := range Validar(d) {
			if incidencia.Campo == "porcentajeProrrataImpresion" {
				encontrada = true
			}
		}
		if !encontrada {
			t.Fatalf("porcentaje %d aceptado", porcentaje)
		}
	}
}

func TestPeriodoCuartoTrimestreNoCatalogado303(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "4T", Declarante: Declarante{NIF: "00000000T"}}
	if incidencias := Validar(d); len(incidencias) != 1 || incidencias[0].Codigo != "periodo" {
		t.Fatalf("incidencias: %+v", incidencias)
	}
}

func TestCuotaYResultadoContrastadosConJava(t *testing.T) {
	d, err := Preparar(Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{
		"07": {Centimos: 100000, Presente: true}, "44": {Centimos: 500, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"08": 21000, "23": 21000, "33": 21000, "36": 20500, "40": 20500} {
		if obtenido := d.Casillas[codigo].Centimos; obtenido != esperado {
			t.Errorf("casilla %s: obtenido %d, esperado %d", codigo, obtenido, esperado)
		}
	}
	if got := Validar(d); len(got) != 0 {
		t.Fatalf("incidencias inesperadas: %+v", got)
	}
}

func TestCuotaConCentimosContrastadaConJava(t *testing.T) {
	d, err := Preparar(Declaracion{Casillas: map[string]Importe{"07": {Centimos: 12345, Presente: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Casillas["08"].Centimos; got != 2592 {
		t.Fatalf("cuota Java 25,92: %d", got)
	}
}

func TestAusenciaNoSeConvierteEnCeroDeEntrada(t *testing.T) {
	d, err := Preparar(Declaracion{Casillas: map[string]Importe{"07": {Centimos: 0, Presente: false}}})
	if err != nil {
		t.Fatal(err)
	}
	if d.Casillas["07"].Presente || d.Casillas["08"].Presente {
		t.Fatal("la base y su cuota deben seguir ausentes")
	}
}

func TestCuotaManualNoSeRecalcula(t *testing.T) {
	d, err := Preparar(Declaracion{DevengoManual: true, Casillas: map[string]Importe{
		"07": {Centimos: 10000, Presente: true}, "08": {Centimos: 2000, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Casillas["08"].Centimos; got != 2000 {
		t.Fatalf("cuota manual modificada: %d", got)
	}
}

func TestCasoInteriorConDeduccionSaldoYCasilla44DeJava(t *testing.T) {
	d, err := Preparar(Declaracion{Casillas: map[string]Importe{
		"07": {Centimos: 100000, Presente: true}, "24": {Centimos: 3000, Presente: true},
		"34": {Centimos: 500, Presente: true}, "44": {Centimos: 200, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"08": 21000, "23": 21000, "30": 3000, "31": 18000, "33": 18000, "36": 17300, "40": 17300} {
		if got := d.Casillas[codigo].Centimos; got != esperado {
			t.Errorf("%s: obtenido %d, Java %d", codigo, got, esperado)
		}
	}
}

func TestDesbordamientoAntesDelPorcentaje(t *testing.T) {
	_, err := Preparar(Declaracion{Casillas: map[string]Importe{
		"24": {Centimos: -9223372036854775807, Presente: true},
		"45": {Centimos: 100, Presente: true},
	}})
	if err == nil {
		t.Fatal("se esperaba desbordamiento")
	}
}

func TestPorcentajeDeTresDecimalesEInformacionAdicionalDeJava(t *testing.T) {
	d, err := Preparar(Declaracion{Porcentajes: map[string]Milesimas{"32": 34567}, Casillas: map[string]Importe{
		"07": {Centimos: 100000, Presente: true}, "24": {Centimos: 3000, Presente: true},
		"50": {Centimos: 10000, Presente: true}, "68": {Centimos: 5000, Presente: true}, "83": {Centimos: 2000, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"33": 6222, "65": 10000, "80": 5000, "95": 2000, "98": 17000} {
		if got := d.Casillas[codigo].Centimos; got != esperado {
			t.Errorf("%s: obtenido %d, Java %d", codigo, got, esperado)
		}
	}
}

func TestTiposDePartidaDelCatalogoJava303(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{"32": {Centimos: 10000, Presente: true}, "9999": {Centimos: 1, Presente: true}}, Porcentajes: map[string]Milesimas{"103": 100001}, Marcas: map[string]bool{"1": true}, Textos: map[string]string{"185": "PRUEBA"}}
	if got := Validar(d); len(got) != 3 {
		t.Fatalf("tipos y rango: %+v", got)
	}
}

func TestProcedenciaManualConservaPorcentajeYTotalesDependientes(t *testing.T) {
	d := Declaracion{
		Casillas: map[string]Importe{
			"07": {Centimos: 100000, Presente: true},
			"23": {Centimos: 20000, Presente: true},
		},
		Porcentajes: map[string]Milesimas{"32": 50000},
		Manuales: map[string]Procedencia{
			"23": {Referencia: "registro-1", Motivo: "Rectificación acreditada"},
			"32": {Referencia: "acuerdo-1", Motivo: "Porcentaje acordado"},
		},
	}
	preparada, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if preparada.Casillas["23"].Centimos != 20000 || preparada.Casillas["31"].Centimos != 20000 || preparada.Casillas["33"].Centimos != 10000 {
		t.Fatalf("dependientes de casillas manuales: %+v", preparada.Casillas)
	}
	if d.Casillas["23"].Centimos != 20000 || d.Porcentajes["32"] != 50000 {
		t.Fatal("Preparar mutó la entrada")
	}
	preparada.Manuales["23"] = Procedencia{Referencia: "otra", Motivo: "Cambio posterior"}
	if d.Manuales["23"].Referencia != "registro-1" {
		t.Fatal("Preparar comparte el mapa de procedencias con la entrada")
	}
	repetida, err := Preparar(preparada)
	if err != nil {
		t.Fatal(err)
	}
	if repetida.Casillas["33"] != preparada.Casillas["33"] || repetida.Porcentajes["32"] != preparada.Porcentajes["32"] {
		t.Fatal("Preparar no es idempotente con procedencia manual")
	}
}

func TestFraccionamientoConcursalExigeFechasCoherentes(t *testing.T) {
	casos := []Declaracion{
		{Fraccionamiento: FraccionamientoConcursal{Desde: "31/02/2026"}},
		{Fraccionamiento: FraccionamientoConcursal{Hasta: "2026-03-31"}},
		{Fraccionamiento: FraccionamientoConcursal{Desde: "16/02/2026", Hasta: "15/02/2026"}},
	}
	for _, d := range casos {
		if len(validarFraccionamiento(d)) == 0 {
			t.Fatalf("fraccionamiento inválido aceptado: %+v", d.Fraccionamiento)
		}
	}
}

func TestBordesCalculo303ContraJava(t *testing.T) {
	f, err := os.Open("testdata/calculos303-bordes-java.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]Declaracion{}
	for _, fila := range filas[1:] {
		d, existe := casos[fila[0]]
		if !existe {
			d = Declaracion{Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}}
			for _, entrada := range strings.Split(fila[1], ";") {
				clave, valor, ok := strings.Cut(entrada, "=")
				if !ok {
					t.Fatal(entrada)
				}
				switch clave {
				case "aDevolver":
					d.ADevolver = valor == "true"
				case "complementaria":
					d.Complementaria = valor == "true"
				case "devengoManual":
					d.DevengoManual = valor == "true"
				case "informacionManual":
					d.InformacionManual = valor == "true"
				case "criterioCaja":
					d.CriterioCaja = valor == "true"
				case "tributacionCero":
					d.TributacionCeroBizkaia = valor == "true"
				case "porBiz":
					d.Porcentajes["32"] = Milesimas(numeroCSV(t, valor, 3))
				default:
					d.Casillas[clave] = Importe{Centimos: Centimos(numeroCSV(t, valor, 2)), Presente: true}
				}
			}
			preparada, err := Preparar(d)
			if err != nil {
				t.Fatal(err)
			}
			d = preparada
			casos[fila[0]] = d
		}
		t.Run(fila[0]+"_"+fila[2], func(t *testing.T) {
			switch fila[2] {
			case "tipo":
				if d.TipoResultado != fila[3] {
					t.Fatalf("tipo Go=%s Java=%s", d.TipoResultado, fila[3])
				}
			case "sinActividad":
				if strconv.FormatBool(d.SinActividad) != fila[3] {
					t.Fatalf("sin actividad Go=%t Java=%s", d.SinActividad, fila[3])
				}
			default:
				valor := fila[3]
				if !strings.Contains(valor, ".") {
					valor += ".00"
				}
				esperado := Centimos(numeroCSV(t, valor, 2))
				if obtenido := d.Casillas[fila[2]].Centimos; obtenido != esperado {
					t.Fatalf("casilla %s Go=%d Java=%d", fila[2], obtenido, esperado)
				}
			}
		})
	}
}

func TestManuales303RecalculanDependientesDesdeValorConservado(t *testing.T) {
	procedencia := Procedencia{Referencia: "rectificacion-2026-1", Motivo: "Importe contrastado con justificante"}
	d := Declaracion{
		Casillas: map[string]Importe{
			"07": {Centimos: 10000, Presente: true},
			"30": {Centimos: 500, Presente: true},
			"33": {Centimos: 1500, Presente: true},
			"36": {Centimos: -1000, Presente: true},
			"50": {Centimos: 10000, Presente: true},
			"51": {Centimos: 350, Presente: true},
		},
		Manuales: map[string]Procedencia{"30": procedencia, "33": procedencia, "36": procedencia, "51": procedencia},
	}
	resultado, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"23": 2100, "30": 500, "31": 1600, "33": 1500, "36": -1000, "38": 1000, "43": 0, "51": 350, "66": 350, "99": 350} {
		if obtenido := resultado.Casillas[codigo].Centimos; obtenido != esperado {
			t.Errorf("casilla %s: %d, esperado %d", codigo, obtenido, esperado)
		}
	}
	if resultado.TipoResultado != "C" {
		t.Fatalf("tipo de resultado: %s", resultado.TipoResultado)
	}
}

func TestPreparar303RechazaDesbordamientoDeDeudaYDevengo(t *testing.T) {
	for nombre, casillas := range map[string]map[string]Importe{
		"devengo": {"07": {Centimos: 9223372036854775807, Presente: true}, "18": {Centimos: 9223372036854775807, Presente: true}},
		"deuda":   {"07": {Centimos: 10000, Presente: true}, "41": {Centimos: -9223372036854775807, Presente: true}, "42": {Centimos: 9223372036854775807, Presente: true}},
	} {
		t.Run(nombre, func(t *testing.T) {
			_, err := Preparar(Declaracion{Casillas: casillas, Complementaria: true})
			if err == nil {
				t.Fatal("se esperaba error de integridad monetaria")
			}
		})
	}
}
