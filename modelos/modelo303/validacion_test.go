package modelo303

import (
	"encoding/csv"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
)

func importeEnsayo303(t *testing.T, texto string) Centimos {
	t.Helper()
	partes := strings.Split(texto, ".")
	if len(partes) != 2 || len(partes[1]) != 2 {
		t.Fatalf("importe Java inválido: %q", texto)
	}
	n, err := strconv.ParseInt(partes[0]+partes[1], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return Centimos(n)
}

func entradaEnsayo303(t *testing.T, texto string) Declaracion {
	t.Helper()
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{"32": 100000}, Marcas: map[string]bool{}}
	propiedades := map[string]string{
		"idRegulPro": "29", "expor": "104", "entInt": "105", "pagoHidrocarburos": "44",
		"ccBi1": "200", "ccCt1": "201", "ccBi2": "202", "ccCt2": "203",
		"compensar": "38", "devolver": "39", "ingresar": "40", "acIngAnt": "41", "acDevAnt": "42", "total": "43", "resultado": "36",
		"iaBcBi4": "50", "iaBcCs4": "51", "iaBcCd4": "52", "iaTotCd": "100",
		"cab.idOi": "24", "cab.idAi": "26", "cab.idDif": "31", "cab.aiBi": "17", "cab.aiCt": "18", "cab.cuotaComp": "34",
		"cab.rgBi4": "03", "cab.rgCt4": "04", "cab.rgBi5": "110", "cab.rgCt5": "111",
	}
	for _, fila := range [][6]string{
		{"iaBcBi4", "50", "iaBcCs4", "51", "iaBcCd4", "52"},
		{"iaBcBi5", "112", "iaBcCs5", "113", "iaBcCd5", "114"},
		{"iaBcBi10", "53", "iaBcCs10", "54", "iaBcCd10", "55"},
		{"iaBcBi21", "56", "iaBcCs21", "57", "iaBcCd21", "58"},
		{"iaGsBi4", "68", "iaGsCs4", "69", "iaGsCd4", "70"},
		{"iaGsBi5", "115", "iaGsCs5", "116", "iaGsCd5", "117"},
		{"iaGsBi10", "71", "iaGsCs10", "72", "iaGsCd10", "73"},
		{"iaGsBi21", "74", "iaGsCs21", "75", "iaGsCd21", "76"},
		{"iaBiBi4", "83", "iaBiCs4", "84", "iaBiCd4", "85"},
		{"iaBiBi10", "86", "iaBiCs10", "87", "iaBiCd10", "88"},
		{"iaBiBi21", "89", "iaBiCs21", "90", "iaBiCd21", "91"},
		{"iaBcBi45", "59", "iaBcCs45", "60", "iaBcCd45", "61"},
		{"iaBcBi", "62", "iaBcCs", "63", "iaBcCd", "64"},
		{"iaGsBi", "77", "iaGsCs", "78", "iaGsCd", "79"},
		{"iaBiBi", "92", "iaBiCs", "93", "iaBiCd", "94"},
	} {
		for i := 0; i < len(fila); i += 2 {
			propiedades[fila[i]] = fila[i+1]
		}
	}
	for _, fila := range [][4]string{
		{"rgBi4", "03", "rgCt4", "04"}, {"rgBi5", "110", "rgCt5", "111"},
		{"rgBi10", "05", "rgCt10", "06"}, {"rgBi21", "07", "rgCt21", "08"},
		{"reBi05", "09", "reCt05", "10"}, {"reBi14", "11", "reCt14", "12"},
		{"reBi52", "13", "reCt52", "14"}, {"reBi175", "15", "reCt175", "16"},
	} {
		propiedades["cab."+fila[0]] = fila[1]
		propiedades["cab."+fila[2]] = fila[3]
	}
	for propiedad, casilla := range map[string]string{
		"iaBcBi4":     "50",
		"iaBcBi5":     "112",
		"iaBcBi10":    "53",
		"iaBcBi21":    "56",
		"iaBcBi45":    "59",
		"iaBcBi":      "62",
		"iaBcBiTot":   "65",
		"iaGsBi4":     "68",
		"iaGsBi5":     "115",
		"iaGsBi10":    "71",
		"iaGsBi21":    "74",
		"iaGsBi":      "77",
		"iaGsBiTot":   "80",
		"iaBiBi4":     "83",
		"iaBiBi10":    "86",
		"iaBiBi21":    "89",
		"iaBiBi":      "92",
		"iaBiBiTot":   "95",
		"iaBcCs4":     "51",
		"iaBcCs5":     "113",
		"iaBcCs10":    "54",
		"iaBcCs21":    "57",
		"iaBcCs45":    "60",
		"iaBcCs":      "63",
		"iaBcCsTot":   "66",
		"iaGsCs4":     "69",
		"iaGsCs5":     "116",
		"iaGsCs10":    "72",
		"iaGsCs21":    "75",
		"iaGsCs":      "78",
		"iaGsCsTot":   "81",
		"iaBiCs4":     "84",
		"iaBiCs10":    "87",
		"iaBiCs21":    "90",
		"iaBiCs":      "93",
		"iaBiCsTot":   "96",
		"iaBcCd4":     "52",
		"iaBcCd5":     "114",
		"iaBcCd10":    "55",
		"iaBcCd21":    "58",
		"iaBcCd45":    "61",
		"iaBcCd":      "64",
		"iaBcCdTot":   "67",
		"iaGsCd4":     "70",
		"iaGsCd5":     "117",
		"iaGsCd10":    "73",
		"iaGsCd21":    "76",
		"iaGsCd":      "79",
		"iaGsCdTot":   "82",
		"iaBiCd4":     "85",
		"iaBiCd10":    "88",
		"iaBiCd21":    "91",
		"iaBiCd":      "94",
		"iaBiCdTot":   "97",
		"iaTotBi":     "98",
		"iaTotCs":     "99",
		"iaTotCd":     "100",
		"cab.rgBi4":   "03",
		"cab.rgBi5":   "110",
		"cab.rgBi10":  "05",
		"cab.rgBi21":  "07",
		"cab.reBi05":  "09",
		"cab.reBi14":  "11",
		"cab.reBi52":  "13",
		"cab.reBi175": "15",
		"cab.aiBi":    "17",
		"cab.ispBi":   "19",
		"cab.mbcBi":   "21",
		"cab.mbc2Bi":  "46",
		"cab.rgCt4":   "04",
		"cab.rgCt5":   "111",
		"cab.rgCt10":  "06",
		"cab.rgCt21":  "08",
		"cab.reCt05":  "10",
		"cab.reCt14":  "12",
		"cab.reCt52":  "14",
		"cab.reCt175": "16",
		"cab.aiCt":    "18",
		"cab.ispCt":   "20",
		"cab.mbcCt":   "22",
		"cab.mbc2Ct":  "47",
		"cab.totCt":   "23",
		"ccBi1":       "200",
		"ccCt1":       "201",
		"ccBi2":       "202",
		"ccCt2":       "203",
		"expor":       "104",
		"entInt":      "105",
		"otrOper":     "106",
		"operInv":     "107",
		"operPres":    "108",
		"operOss":     "109",
		"rsdoRegul":   "35",
		"resultado":   "36",
		"compensar":   "38",
		"devolver":    "39",
		"ingresar":    "40",
		"acIngAnt":    "41",
		"acDevAnt":    "42",
		"total":       "43",
	} {
		propiedades[propiedad] = casilla
	}
	for _, par := range strings.Split(texto, ";") {
		clave, valor, ok := strings.Cut(par, "=")
		if !ok {
			t.Fatalf("entrada sin valor: %s", par)
		}
		switch clave {
		case "periodo":
			d.Periodo = valor
		case "nif":
			d.Declarante.NIF = valor
		case "granEmpresa":
			continue
		case "general", "simplificada", "vivoEnBizkaia", "grupo", "marcaUsoFamilia", "concurso", "fechaAuto", "actividadPrincipal", "actividadEjercicio", "actividadEpigrafe", "actividadAlta", "actividadBaja", "alternativas":
			continue
		case "fecIni":
			d.Fraccionamiento.Desde = valor
		case "fecFin":
			d.Fraccionamiento.Hasta = valor
		case "caPrev":
			d.Fraccionamiento.Previo = valor == "true"
		case "caPost":
			d.Fraccionamiento.Posterior = valor == "true"
		case "marcaTr0Bizkaia":
			d.TributacionCeroBizkaia = valor == "true"
		case "rdm":
			d.Marcas["2"] = valor == "true"
		case "criterioCaja":
			d.CriterioCaja = valor == "true"
		case "hidrocarburos":
			d.Hidrocarburos = valor == "true"
		case "peOpcion":
			d.Marcas["188"] = valor == "true"
		case "peRevocacion":
			d.Marcas["189"] = valor == "true"
		case "prGnal":
			d.ProrrataGeneral = valor == "true"
		case "prEsp":
			d.ProrrataEspecial = valor == "true"
		case "ccDest":
			d.Marcas["187"] = valor == "true"
		case "autComp":
			d.Complementaria = valor == "true"
		case "aDevolver":
			d.ADevolver = valor == "true"
		case "tipoRes":
			d.TipoResultado = valor
		case "porProrr", "porProrrEnt":
			n, err := strconv.ParseInt(valor, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			if clave == "porProrr" {
				d.Porcentajes["103"] = Milesimas(n * 1000)
			} else {
				d.PorcentajeProrrataImpresion = int(n)
			}
		case "cab.porBiz":
			partes := strings.Split(valor, ".")
			if len(partes) != 2 || len(partes[1]) < 2 || len(partes[1]) > 3 {
				t.Fatalf("porcentaje Java inválido: %s", valor)
			}
			decimal := partes[1]
			if len(decimal) == 2 {
				decimal += "0"
			}
			n, err := strconv.ParseInt(partes[0]+decimal, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			d.Porcentajes["32"] = Milesimas(n)
		case "totDeuda":
			importeEnsayo303(t, valor)
		default:
			codigo, existe := propiedades[clave]
			if !existe {
				t.Fatalf("propiedad de ensayo desconocida: %s", clave)
			}
			d.Casillas[codigo] = Importe{Centimos: importeEnsayo303(t, valor), Presente: true}
		}
	}
	return d
}

func perfilEnsayo303(t *testing.T, entradas string) PerfilFiscalDeclarante {
	t.Helper()
	p := PerfilFiscalDeclarante{MarcaUsoFamiliaIVA: true, General: true, VivoEnBizkaia: true, Actividades: []ActividadFiscal{{Ejercicio: 2026, Principal: true, Epigrafe: "1"}}}
	for _, entrada := range strings.Split(entradas, ";") {
		clave, valor, ok := strings.Cut(entrada, "=")
		if !ok {
			t.Fatal(entrada)
		}
		switch clave {
		case "general":
			p.General = valor == "true"
		case "simplificada":
			p.Simplificada = valor == "true"
		case "vivoEnBizkaia":
			p.VivoEnBizkaia = valor == "true"
		case "grupo":
			p.GrupoEntidades = valor == "true"
		case "marcaUsoFamilia":
			p.MarcaUsoFamiliaIVA = valor == "true"
		case "rdm":
			p.RegistroDevolucionMensual = valor == "true"
		case "granEmpresa":
			p.GranEmpresa = valor == "true"
		case "hidrocarburos":
			p.Hidrocarburos = valor == "true"
		case "concurso":
			p.ConcursoAcreedores = valor == "true"
		case "fechaAuto":
			p.FechaAuto = valor
		case "actividadPrincipal":
			p.Actividades[0].Principal = valor == "true"
		case "actividadEjercicio":
			n, err := strconv.Atoi(valor)
			if err != nil {
				t.Fatal(err)
			}
			p.Actividades[0].Ejercicio = n
		case "actividadEpigrafe":
			p.Actividades[0].Epigrafe = valor
		case "actividadAlta":
			p.Actividades[0].FechaAlta = valor
		case "actividadBaja":
			p.Actividades[0].FechaBaja = valor
		case "alternativas":
			n, err := strconv.Atoi(valor)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < n; i++ {
				p.Actividades = append(p.Actividades, ActividadFiscal{Ejercicio: 2026, Principal: false, Epigrafe: "1", FechaAlta: "01/01/2026"})
			}
		}
	}
	return p
}

func TestValidacionFiscal303ContraJava(t *testing.T) {
	f, err := os.Open("testdata/validaciones303-java.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type caso struct {
		familia, entradas string
		resumen           bool
		errores, avisos   []string
	}
	casos := map[string]*caso{}
	for _, fila := range filas[1:] {
		c, existe := casos[fila[0]]
		if !existe {
			c = &caso{familia: fila[1], entradas: fila[2], resumen: strings.HasSuffix(fila[0], "Resumen")}
			casos[fila[0]] = c
		}
		if fila[3] == "" {
			continue
		}
		if fila[4] == "AVISO_AC_" {
			c.avisos = append(c.avisos, fila[3])
		} else {
			c.errores = append(c.errores, fila[3])
		}
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			d := entradaEnsayo303(t, c.entradas)
			contexto := ContextoValidacionFiscal{Resumen: c.resumen}
			if c.familia == "perfil" {
				perfil := perfilEnsayo303(t, c.entradas)
				contexto.Perfil = &perfil
			}
			if c.familia == "declaracionTelematica" || strings.HasPrefix(c.familia, "declaracionTelematicaComun") {
				contexto.Presentacion = true
				contexto.TipoPresentacion = "1"
				contexto.GranEmpresa = strings.Contains(c.entradas, "granEmpresa=true")
			}
			if strings.Contains(c.entradas, "totDeuda=") {
				for _, entrada := range strings.Split(c.entradas, ";") {
					if valor, ok := strings.CutPrefix(entrada, "totDeuda="); ok {
						contexto.DeudaTributaria = importeEnsayo303(t, valor)
					}
				}
			}
			r := EvaluarFiscal(d, contexto)
			if strings.HasPrefix(c.familia, "declaracionTelematicaComun") {
				obtenidos, esperados := map[string]int{}, map[string]int{}
				for _, incidencia := range r.Errores {
					obtenidos[incidencia.Codigo]++
				}
				for _, codigo := range c.errores {
					esperados[codigo]++
				}
				if !maps.Equal(obtenidos, esperados) {
					t.Fatalf("errores Java=%v Go=%v", esperados, obtenidos)
				}
				obtenidos, esperados = map[string]int{}, map[string]int{}
				for _, incidencia := range r.Avisos {
					obtenidos[incidencia.Codigo]++
				}
				for _, codigo := range c.avisos {
					esperados[codigo]++
				}
				if !maps.Equal(obtenidos, esperados) {
					t.Fatalf("avisos Java=%v Go=%v", esperados, obtenidos)
				}
				return
			}
			if strings.HasPrefix(nombre, "limites_") {
				var limites []Incidencia
				for _, incidencia := range r.Errores {
					if strings.HasPrefix(incidencia.Codigo, "error.importe.limite") {
						limites = append(limites, incidencia)
					}
				}
				if len(limites) != len(c.errores) {
					t.Fatalf("límites Java=%v Go=%+v", c.errores, limites)
				}
				obtenidos := map[string]int{}
				for _, v := range limites {
					obtenidos[v.Codigo]++
				}
				for _, codigo := range c.errores {
					obtenidos[codigo]--
				}
				for codigo, n := range obtenidos {
					if n != 0 {
						t.Errorf("límite %s difiere: Java=%v Go=%+v", codigo, c.errores, limites)
					}
				}
				return
			}
			contar := func(lista []Incidencia, codigo string) int {
				n := 0
				for _, v := range lista {
					if v.Codigo == codigo || c.familia == "perfil" && v.Mensaje == codigo {
						n++
					}
				}
				return n
			}
			for _, codigo := range c.errores {
				if contar(r.Errores, codigo) == 0 {
					t.Errorf("falta error Java %s: %+v", codigo, r)
				}
			}
			for _, codigo := range c.avisos {
				if contar(r.Avisos, codigo) == 0 {
					t.Errorf("falta aviso Java %s: %+v", codigo, r)
				}
			}
			if c.familia == "perfil" {
				perfil := validarPerfilFiscal303(d, *contexto.Perfil, contexto.Resumen)
				if len(perfil.Errores) != len(c.errores) || len(perfil.Avisos) != len(c.avisos) {
					t.Errorf("perfil Java errores=%v avisos=%v; Go=%+v", c.errores, c.avisos, perfil)
				}
				for _, esperado := range c.errores {
					hay := false
					for _, incidencia := range perfil.Errores {
						if incidencia.Mensaje == esperado || incidencia.Codigo == esperado {
							hay = true
						}
					}
					if !hay {
						t.Errorf("perfil sin error %q: %+v", esperado, perfil)
					}
				}
				for _, esperado := range c.avisos {
					hay := false
					for _, incidencia := range perfil.Avisos {
						if incidencia.Mensaje == esperado || incidencia.Codigo == esperado {
							hay = true
						}
					}
					if !hay {
						t.Errorf("perfil sin aviso %q: %+v", esperado, perfil)
					}
				}
			}
			if (c.familia == "declaracionTelematica" || c.familia == "declaracion") && (len(r.Errores) != len(c.errores) || len(r.Avisos) != len(c.avisos)) {
				t.Errorf("presentación telemática Java errores=%v avisos=%v; Go=%+v", c.errores, c.avisos, r)
			}
			if !strings.HasPrefix(c.familia, "comun") && c.familia != "declaracion" && c.familia != "perfil" && !strings.Contains(c.entradas, "devolver=") && !strings.Contains(c.entradas, "porProrr=101") && (len(r.Errores) != len(c.errores) || len(r.Avisos) != len(c.avisos)) {
				t.Errorf("Java errores=%v avisos=%v; Go=%+v", c.errores, c.avisos, r)
			}
		})
	}
}

func TestPerfilNoSeDuplicaAlValidarPresentacionTelematica303(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "B12345678"}, Porcentajes: map[string]Milesimas{"32": 100000}}
	perfil := PerfilFiscalDeclarante{General: true, VivoEnBizkaia: true, Actividades: []ActividadFiscal{{Ejercicio: 2026, Principal: true, Epigrafe: "1"}}}
	r := EvaluarFiscal(d, ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1", Perfil: &perfil})
	perfilErrores, avisosTelematicos := 0, 0
	for _, incidencia := range r.Errores {
		if incidencia.Codigo == "aviso.informarDatosEspecificos" {
			perfilErrores++
		}
	}
	for _, incidencia := range r.Avisos {
		if incidencia.Codigo == "aviso.declarante.telematico" {
			avisosTelematicos++
		}
	}
	if perfilErrores != 1 || avisosTelematicos != 2 {
		t.Fatalf("perfil y método telemático mezclados: %+v", r)
	}
}

func TestErrorEstructuralNoSeDuplicaEnPresentacionTelematica303(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "B12345678"}, Porcentajes: map[string]Milesimas{"32": 100000, "999": 1}}
	r := EvaluarFiscal(d, ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"})
	n := 0
	for _, incidencia := range r.Errores {
		if incidencia.Codigo == "tipo_casilla" && incidencia.Campo == "porcentajes.999" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("tipo_casilla estructural: esperado una vez, obtenido %d; errores=%+v", n, r.Errores)
	}
}
