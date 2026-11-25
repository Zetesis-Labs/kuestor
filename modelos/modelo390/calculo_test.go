package modelo390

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
		if fila[1] != "390" {
			continue
		}
		t.Run(fila[0]+"_"+fila[3], func(t *testing.T) {
			d := Declaracion{Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}}
			if fila[3] == "error" {
				d.Ejercicio = 2025
				d.Periodo = "0"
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
				if clave == "grupoEntidades" {
					d.GrupoEntidades = valor == "true"
					continue
				}
				if clave == "regimenGrupo" {
					d.RegimenGrupo = valor == "true"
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
				if clave == "sinExistencias" {
					d.SinExistencias = valor == "true"
					continue
				}
				if clave == "criterioCaja" {
					d.CriterioCaja = valor == "true"
					continue
				}
				if clave == "regimenEspecialSexies" {
					d.RegimenEspecialSexies = valor == "true"
					continue
				}
				if clave == "porcentajeProrrataImpresion" {
					n, err := strconv.Atoi(valor)
					if err != nil {
						t.Fatal(err)
					}
					d.PorcentajeProrrataImpresion = n
					continue
				}
				if clave == "marcaNoExisten" {
					d.Facturas.MarcaNoExisten = valor == "true"
					continue
				}
				if valor == "true" || valor == "false" {
					if d.Marcas == nil {
						d.Marcas = map[string]bool{}
					}
					d.Marcas[clave] = valor == "true"
					continue
				}
				if strings.HasPrefix(clave, "emi") || strings.HasPrefix(clave, "rec") {
					rangos := &d.Facturas.Emitidas
					if strings.HasPrefix(clave, "rec") {
						rangos = &d.Facturas.Recibidas
					}
					if len(*rangos) < 5 {
						*rangos = make([]RangoFacturas, 5)
					}
					indice, err := strconv.Atoi(clave[len(clave)-2:])
					if err != nil {
						t.Fatal(err)
					}
					rango := &(*rangos)[indice-1]
					switch {
					case strings.Contains(clave, "Serie"):
						rango.Serie = valor
					case strings.Contains(clave, "Inicio"):
						v, err := strconv.ParseInt(valor, 10, 32)
						if err != nil {
							t.Fatal(err)
						}
						rango.Inicio = int32(v)
					case strings.Contains(clave, "Fin"):
						v, err := strconv.ParseInt(valor, 10, 32)
						if err != nil {
							t.Fatal(err)
						}
						rango.Fin = int32(v)
					}
					continue
				}
				if clave == "total" {
					if len(d.Prorratas) == 0 {
						d.Prorratas = []Prorrata{{}}
					}
					d.Prorratas[0].Total = Centimos(numeroCSV(t, valor, 2))
					continue
				}
				if clave == "conDerecho" {
					if len(d.Prorratas) == 0 {
						d.Prorratas = []Prorrata{{}}
					}
					d.Prorratas[0].ConDerecho = Centimos(numeroCSV(t, valor, 2))
					continue
				}
				if strings.HasSuffix(valor, "%") {
					d.Porcentajes[clave] = Milesimas(numeroCSV(t, valor, 3))
				} else {
					d.Casillas[clave] = Importe{Centimos: Centimos(numeroCSV(t, valor, 2)), Presente: true}
				}
			}
			if fila[3] == "error" {
				if fila[0] == "390existenciasObligatorias" || fila[0] == "390volumenNegativo" || fila[0] == "390deducibleInfoVacia" {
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
			if fila[3] == "T01" {
				esperado := int(numeroCSV(t, fila[4], 2) / 100)
				if len(obtenida.Prorratas) != 1 || obtenida.Prorratas[0].Porcentaje != esperado {
					t.Fatalf("prorrata Go=%+v; Java=%d", obtenida.Prorratas, esperado)
				}
				return
			}
			if fila[3] == "88" || fila[3] == "92" {
				esperado := Milesimas(numeroCSV(t, fila[4], 2) * 10)
				if got := obtenida.PorcentajesCalculados[fila[3]]; got != esperado {
					t.Fatalf("Go=%d; Java=%d", got, esperado)
				}
				return
			}
			if fila[3] == "195" {
				if obtenida.Marcas["193"] != d.ProrrataGeneral {
					t.Fatalf("marca de prorrata general incoherente: %+v", obtenida.Marcas)
				}
				entero, err := strconv.ParseInt(fila[4], 10, 64)
				if err != nil {
					t.Fatal(err)
				}
				esperado := Milesimas(entero * 1000)
				if got := obtenida.PorcentajesCalculados["195"]; got != esperado {
					t.Fatalf("Go=%d; Java=%d", got, esperado)
				}
				return
			}
			if fila[3] == "3" {
				esperado := fila[4] == "true"
				if obtenida.Marcas["3"] != esperado {
					t.Fatalf("marca Go=%t; Java=%t", obtenida.Marcas["3"], esperado)
				}
				return
			}
			if strings.HasPrefix(fila[0], "390facturas") {
				var valor string
				switch fila[3] {
				case "emiInicio05":
					valor = strconv.FormatInt(int64(obtenida.Facturas.Emitidas[4].Inicio), 10)
				case "recInicio05":
					valor = strconv.FormatInt(int64(obtenida.Facturas.Recibidas[4].Inicio), 10)
				case "exEm":
					valor = strconv.FormatBool(obtenida.Facturas.ExistenEmitidas)
				case "exRec":
					valor = strconv.FormatBool(obtenida.Facturas.ExistenRecibidas)
				case "emiSerie01":
					valor = obtenida.Facturas.Emitidas[0].Serie
				case "emiInicio01":
					valor = strconv.FormatInt(int64(obtenida.Facturas.Emitidas[0].Inicio), 10)
				case "emiFin01":
					valor = strconv.FormatInt(int64(obtenida.Facturas.Emitidas[0].Fin), 10)
				default:
					t.Fatalf("salida de facturas no prevista: %s", fila[3])
				}
				if valor != fila[4] {
					t.Fatalf("Go=%q; Java=%q", valor, fila[4])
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

func TestFacturas390RechazaSextoRango(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, Facturas: Facturas{Emitidas: make([]RangoFacturas, 6)}}
	if incidencias := Validar(d); len(incidencias) != 1 || incidencias[0].Campo != "facturas.emitidas" {
		t.Fatalf("incidencias: %+v", incidencias)
	}
}

func TestFacturas390RechazaRangosQueNoCabenEnF01(t *testing.T) {
	casos := []struct {
		nombre string
		rango  RangoFacturas
		campo  string
	}{
		{"serie larga", RangoFacturas{Serie: "ABCDEFGHI"}, "facturas.emitidas.1.serie"},
		{"inicio negativo", RangoFacturas{Inicio: -1}, "facturas.emitidas.1.inicio"},
		{"fin negativo", RangoFacturas{Fin: -1}, "facturas.emitidas.1.fin"},
		{"inicio diez dígitos", RangoFacturas{Inicio: 1000000000}, "facturas.emitidas.1.inicio"},
		{"fin diez dígitos", RangoFacturas{Fin: 1000000000}, "facturas.emitidas.1.fin"},
		{"fin anterior", RangoFacturas{Inicio: 100, Fin: 99}, "facturas.emitidas.1.fin"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			d := Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, Facturas: Facturas{Emitidas: []RangoFacturas{caso.rango}}}
			encontrada := false
			for _, incidencia := range Validar(d) {
				if incidencia.Campo == caso.campo {
					encontrada = true
				}
			}
			if !encontrada {
				t.Fatalf("falta incidencia %s: %+v", caso.campo, Validar(d))
			}
		})
	}
}

func TestPorcentajeProrrataImpresion390FueraDeRango(t *testing.T) {
	for _, porcentaje := range []int{-1, 101} {
		d := Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, PorcentajeProrrataImpresion: porcentaje}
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

func TestResultadoNegativoSeCompensaComoJava(t *testing.T) {
	d, err := Preparar(Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{
		"60": {Centimos: 2000, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"66": 2000, "95": -2000, "110": -2000, "112": 2000, "113": 0, "114": 0} {
		if got := d.Casillas[codigo].Centimos; got != esperado {
			t.Errorf("casilla %s: obtenido %d, esperado %d", codigo, got, esperado)
		}
	}
	if got := Validar(d); len(got) != 0 {
		t.Fatalf("incidencias inesperadas: %+v", got)
	}
}

func TestSaldoAnteriorEIngresadoDuranteElEjercicio(t *testing.T) {
	d, err := Preparar(Declaracion{Casillas: map[string]Importe{
		"24": {Centimos: 100000, Presente: true}, "60": {Centimos: 3000, Presente: true},
		"97": {Centimos: 500, Presente: true}, "99": {Centimos: 10000, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Casillas["110"].Centimos; got != 7500 {
		t.Fatalf("resultado anual: %d", got)
	}
}

func TestPorcentajeDeTresDecimalesEInformacionAdicionalDeJava(t *testing.T) {
	d, err := Preparar(Declaracion{Porcentajes: map[string]Milesimas{"88": 34567}, Casillas: map[string]Importe{
		"24": {Centimos: 100000, Presente: true}, "60": {Centimos: 3000, Presente: true},
		"142": {Centimos: 10000, Presente: true}, "160": {Centimos: 5000, Presente: true}, "175": {Centimos: 2000, Presente: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for codigo, esperado := range map[string]Centimos{"96": 6222, "157": 10000, "172": 5000, "187": 2000, "190": 17000} {
		if got := d.Casillas[codigo].Centimos; got != esperado {
			t.Errorf("%s: obtenido %d, Java %d", codigo, got, esperado)
		}
	}
}

func TestTiposDePartidaDelCatalogoJava390(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{"195": {Centimos: 10000, Presente: true}}, Porcentajes: map[string]Milesimas{"88": 34567}, Marcas: map[string]bool{"9994": true}, Textos: map[string]string{"9991": "GRUPO"}}
	if got := Validar(d); len(got) != 1 {
		t.Fatalf("tipos: %+v", got)
	}
}

func TestPrepararConservaPorcentajeOriginalAlRepetirse(t *testing.T) {
	inicio := Declaracion{Porcentajes: map[string]Milesimas{"88": 34567}, Casillas: map[string]Importe{
		"24": {Centimos: 100000, Presente: true}, "60": {Centimos: 3000, Presente: true},
	}}
	primera, err := Preparar(inicio)
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := Preparar(primera)
	if err != nil {
		t.Fatal(err)
	}
	if primera.Casillas["96"].Centimos != 6222 || segunda.Casillas["96"].Centimos != 6222 {
		t.Fatalf("cuota cambió: %d → %d", primera.Casillas["96"].Centimos, segunda.Casillas["96"].Centimos)
	}
	if inicio.Porcentajes["88"] != 34567 || segunda.Porcentajes["88"] != 34567 || segunda.PorcentajesCalculados["88"] != 34570 {
		t.Fatalf("se perdió porcentaje de entrada: %+v", segunda)
	}
}

func TestCasillasManualesIntermediasAlimentanResultado(t *testing.T) {
	for _, caso := range []struct {
		codigo string
		valor  Centimos
		espera Centimos
	}{
		{"95", 50000, 50000},
		{"96", 40000, 40000},
		{"98", 30000, 30000},
		{"110", 20000, 20000},
	} {
		d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{
			"24": {Centimos: 100000, Presente: true}, caso.codigo: {Centimos: caso.valor, Presente: true},
		}, Manuales: map[string]Procedencia{caso.codigo: {Referencia: "cálculo documentado", Motivo: "corrección manual"}}}
		r, err := Preparar(d)
		if err != nil {
			t.Fatal(err)
		}
		if r.Casillas["110"].Centimos != caso.espera || r.Casillas["114"].Centimos != caso.espera || r.Casillas["117"].Centimos != caso.espera {
			t.Errorf("manual %s: 110=%d, 114=%d, 117=%d; esperado %d", caso.codigo, r.Casillas["110"].Centimos, r.Casillas["114"].Centimos, r.Casillas["117"].Centimos, caso.espera)
		}
	}
}

func TestCalculos390BordesCoincidenConJava(t *testing.T) {
	f, err := os.Open("../../scripts/bila/testdata/calculos390-bordes-java.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	declaraciones := map[string]Declaracion{}
	for _, fila := range filas[1:] {
		nombre, entradas, codigo, esperado := fila[0], fila[1], fila[2], fila[3]
		d, existe := declaraciones[nombre]
		if !existe {
			d = Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{"88": 100000}}
			if strings.HasPrefix(nombre, "prorrata_") {
				d.ProrrataGeneral = true
				d.Prorratas = []Prorrata{{}}
			}
			for _, par := range strings.Split(entradas, ";") {
				clave, valor, ok := strings.Cut(par, "=")
				if !ok {
					t.Fatalf("entrada Java inválida: %s", par)
				}
				switch clave {
				case "devolucion":
					d.ADevolver = valor == "true"
				case "complementaria":
					d.Complementaria = valor == "true"
				case "grupo":
					d.RegimenGrupo = valor == "true"
				case "devengoManual":
					d.DevengoManual = valor == "true"
				case "manual":
					d.InformacionManual = valor == "true"
				case "tributacionCero":
					d.TributacionCeroBizkaia = valor == "true"
				case "88":
					d.Porcentajes["88"] = Milesimas(numeroCSV(t, valor, 3))
				case "total":
					d.Prorratas[0].Total = Centimos(numeroCSV(t, valor, 2))
				case "derecho":
					d.Prorratas[0].ConDerecho = Centimos(numeroCSV(t, valor, 2))
				default:
					d.Casillas[clave] = Importe{Centimos: Centimos(numeroCSV(t, valor, 2)), Presente: true}
				}
			}
			var err error
			d, err = Preparar(d)
			if err != nil {
				t.Fatalf("%s: Preparar: %v", nombre, err)
			}
			declaraciones[nombre] = d
		}
		switch codigo {
		case "tipo":
			if d.TipoResultado != esperado {
				t.Errorf("%s tipo Go=%s Java=%s", nombre, d.TipoResultado, esperado)
			}
		case "T01":
			valor, err := strconv.Atoi(esperado)
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Prorratas) != 1 || d.Prorratas[0].Porcentaje != valor {
				t.Errorf("%s prorrata Go=%+v Java=%d", nombre, d.Prorratas, valor)
			}
		default:
			valor := Centimos(numeroCSV(t, esperado, 2))
			if codigo == "resumenBase" {
				codigo = "190"
			}
			if codigo == "resumenCuota" {
				codigo = "191"
			}
			if d.Casillas[codigo].Centimos != valor {
				t.Errorf("%s casilla %s Go=%d Java=%d", nombre, codigo, d.Casillas[codigo].Centimos, valor)
			}
		}
	}
}
