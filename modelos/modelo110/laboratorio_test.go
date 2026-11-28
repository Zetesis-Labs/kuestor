package modelo110

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type casoLaboratorio struct {
	Nombre  string            `json:"nombre"`
	Marcas  []string          `json:"marcas"`
	Entrada map[string]string `json:"entrada"`
}

func (c casoLaboratorio) marca(m string) bool {
	for _, x := range c.Marcas {
		if x == m {
			return true
		}
	}
	return false
}

func centimos(t *testing.T, s string) Centimos {
	t.Helper()
	partes := strings.SplitN(s, ".", 2)
	entero, err := strconv.ParseInt(partes[0], 10, 64)
	if err != nil {
		t.Fatalf("importe %q: %v", s, err)
	}
	dec := int64(0)
	if len(partes) == 2 {
		frac := partes[1] + "00"
		dec, err = strconv.ParseInt(frac[:2], 10, 64)
		if err != nil {
			t.Fatalf("importe %q: %v", s, err)
		}
	}
	return Centimos(entero*100 + dec)
}

func declaracionDelCaso(t *testing.T, c casoLaboratorio) Declaracion {
	t.Helper()
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true}, Filas: map[Concepto]Fila{}}
	for k, v := range c.Entrada {
		switch {
		case k == "cabecera.idPeriodo":
			d.Periodo = v
		case k == "cabecera.complementaria":
			d.Complementaria = v == "S"
		case k == "yt.noGranEmpresa":
		case k == "yt.granEmpresa":
			d.Declarante.GranEmpresa = v == "true"
		case strings.HasPrefix(k, "presentacion.") || strings.HasPrefix(k, "declarante."):
		case strings.HasPrefix(k, "declaracion."):
			prop := strings.TrimPrefix(k, "declaracion.")
			for _, def := range conceptos {
				if !strings.HasPrefix(prop, def.propiedad) {
					continue
				}
				f := d.Filas[def.concepto]
				switch strings.TrimPrefix(prop, def.propiedad) {
				case "Contribuyentes":
					n, err := strconv.Atoi(v)
					if err != nil {
						t.Fatal(err)
					}
					f.Contribuyentes = n
				case "CantAbonadas":
					f.Abonadas = centimos(t, v)
				case "Retenciones":
					f.Retenciones = centimos(t, v)
				default:
					t.Fatalf("propiedad desconocida %q", prop)
				}
				d.Filas[def.concepto] = f
			}
		default:
			t.Fatalf("entrada desconocida %q", k)
		}
	}
	if pais, ok := c.Entrada["presentacion.ibanPais"]; ok {
		d.CuentaIBAN = pais + c.Entrada["presentacion.ibanDC"] + c.Entrada["presentacion.entidad"] + c.Entrada["presentacion.sucursal"] + c.Entrada["presentacion.dc"] + c.Entrada["presentacion.numCuenta"]
		d.NombreEntidad = c.Entrada["presentacion.nomEntidad"]
	}
	return d
}

func casosLaboratorio(t *testing.T) []casoLaboratorio {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "laboratorio", "casos.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoLaboratorio
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	return casos
}

func golden(t *testing.T, caso, fichero string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "laboratorio", caso, fichero))
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lineasPantalla(incidencias []Incidencia) string {
	var b strings.Builder
	for _, i := range incidencias {
		fmt.Fprintf(&b, "%s\t[%s]\t%s\n", i.Codigo, strings.Join(i.Campos, ", "), i.Mensaje)
	}
	return b.String()
}

func lineasImpresion(incidencias []Incidencia) string {
	var b strings.Builder
	for _, i := range incidencias {
		if i.Grave {
			b.WriteString(i.Mensaje + "\n")
		}
	}
	return b.String()
}

func lineasAccion(incidencias []Incidencia) string {
	var b strings.Builder
	for _, i := range incidencias {
		tipo := "AVISO"
		if i.Grave {
			tipo = "BLOQUEANTE"
		}
		fmt.Fprintf(&b, "%s\t%s\n", tipo, i.Mensaje)
	}
	return b.String()
}

func TestLosCasosDelLaboratorioReproducenCalculoYValidacionesDelModulo(t *testing.T) {
	for _, c := range casosLaboratorio(t) {
		t.Run(c.Nombre, func(t *testing.T) {
			d := Preparar(declaracionDelCaso(t, c))
			if inc := Validar(d); len(inc) != 0 {
				t.Fatalf("estructura: %v", inc)
			}
			esperadoTotales := Totales{Contribuyentes: 3, Abonadas: 300000, Retenciones: 45000, Deuda: 45000}
			switch c.Nombre {
			case "ret-igual-cant":
				esperadoTotales = Totales{Contribuyentes: 3, Abonadas: 300000, Retenciones: 130000, Deuda: 130000}
			case "ret-sin-contribuyentes":
				esperadoTotales = Totales{Contribuyentes: 1, Abonadas: 200000, Retenciones: 45000, Deuda: 45000}
			}
			if d.Totales != esperadoTotales {
				t.Fatalf("totales %+v, esperados %+v", d.Totales, esperadoTotales)
			}
			if d.TipoResultado() != "3" {
				t.Fatalf("tipo de resultado %s", d.TipoResultado())
			}
			if got, want := lineasPantalla(ValidarPantalla(d, "C")), golden(t, c.Nombre, "errores-pantalla.txt"); got != want {
				t.Errorf("errores de pantalla:\n%s\nesperados:\n%s", got, want)
			}
			if got, want := lineasAccion(ValidarAccion(d, "C")), golden(t, c.Nombre, "aviso-accion.txt"); got != want {
				t.Errorf("avisos de acción:\n%s\nesperados:\n%s", got, want)
			}
			p := Presentacion{Telematica: c.marca("telematico"), Localidad: "BILBAO", Dia: "15", Mes: "Abril", Anyo: "2026"}
			if got, want := lineasImpresion(ValidarImpresion(d, p)), golden(t, c.Nombre, "incidencias.txt"); got != want {
				t.Errorf("incidencias del módulo de impresión:\n%s\nesperadas:\n%s", got, want)
			}
		})
	}
}

func TestLasReglasDePantallaSiguenElOrdenYLosTextosDelModulo(t *testing.T) {
	base := func() Declaracion {
		return Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true}, Filas: map[Concepto]Fila{}}
	}
	t.Run("pantalla vacía", func(t *testing.T) {
		inc := ValidarPantalla(Preparar(base()), "C")
		if len(inc) != 1 || inc[0].Codigo != "ERROR_CUMPLIMENTAR_FILA" || inc[0].Mensaje != "Debe introducir información en al menos un concepto" {
			t.Fatalf("%+v", inc)
		}
	})
	t.Run("contribuyentes sin cantidades y cantidades sin contribuyentes", func(t *testing.T) {
		d := base()
		d.Filas[Trabajo] = Fila{Contribuyentes: 2}
		d.Filas[Premios] = Fila{Abonadas: 1000}
		inc := ValidarPantalla(Preparar(d), "C")
		if len(inc) != 2 {
			t.Fatalf("%+v", inc)
		}
		if inc[0].Codigo != "ERROR_INFORMAR_CANT_ABONADA" || inc[0].Campos[0] != "impTrabajoCantAbonadas" || !strings.HasSuffix(inc[0].Mensaje, ": Rendimientos del Trabajo") {
			t.Fatalf("%+v", inc[0])
		}
		if inc[1].Codigo != "ERROR_INFORMAR_NUM_CONTRIB" || inc[1].Campos[0] != "impPremiosContribuyentes" || !strings.HasSuffix(inc[1].Mensaje, ": Premios") {
			t.Fatalf("%+v", inc[1])
		}
	})
	t.Run("máximo de importe antes que las filas", func(t *testing.T) {
		d := base()
		d.Filas[Trabajo] = Fila{Contribuyentes: 1, Abonadas: ImporteMaximo + 1, Retenciones: ImporteMaximo + 1}
		inc := ValidarPantalla(Preparar(d), "C")
		if len(inc) != 2 || inc[0].Codigo != "ERROR_IMPORTE_MAXIMO" {
			t.Fatalf("%+v", inc)
		}
	})
	t.Run("euskera", func(t *testing.T) {
		d := base()
		d.Filas[Profesionales] = Fila{Contribuyentes: 1, Abonadas: 100, Retenciones: 100}
		inc := ValidarPantalla(Preparar(d), "E")
		if len(inc) != 1 || inc[0].Mensaje != "Sartutako atxikipenak ordaindutako zenbatekoak baino txikiagoa izan behar du: Jarduera profesionalen etekinak" {
			t.Fatalf("%+v", inc)
		}
	})
}

func TestElModuloDeImpresionNoBloqueaRetencionIgualPeroSiTotalesDescuadrados(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true, GranEmpresa: true}, Filas: map[Concepto]Fila{Profesionales: {Contribuyentes: 1, Abonadas: 1000, Retenciones: 1000}}}
	d = Preparar(d)
	if inc := Errores(ValidarImpresion(d, Presentacion{Telematica: true, Localidad: "BILBAO", Dia: "15", Mes: "Abril", Anyo: "2026"})); len(inc) != 0 {
		t.Fatalf("%+v", inc)
	}
	d.Totales.Deuda = 1
	inc := ValidarImpresion(d, Presentacion{Telematica: true})
	codigos := make([]string, len(inc))
	for i, x := range inc {
		codigos[i] = x.Codigo
	}
	if strings.Join(codigos, " ") != "156.GRV 026.AVI 125.GRV" {
		t.Fatalf("%v", codigos)
	}
	d.Totales.Deuda = 1000
	d.Aplazamiento = true
	if inc := ValidarImpresion(d, Presentacion{Telematica: false, Localidad: "BILBAO", Dia: "31", Mes: "Febrero", Anyo: "2026"}); len(inc) != 3 || inc[0].Codigo != "028.AVI" || inc[1].Codigo != "014.GRV" || inc[2].Codigo != "125.GRV" {
		t.Fatalf("%+v", inc)
	}
	if d.Modelo() != "111" {
		t.Fatal(d.Modelo())
	}
	if c, _ := CodigoPeriodo("2M"); c != "F" {
		t.Fatal(c)
	}
}

func TestLaDeudaTelematicaSinCuentaTieneSuPropioTope(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "3T", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true}, Filas: map[Concepto]Fila{Trabajo: {Contribuyentes: 1, Abonadas: ImporteMaximo, Retenciones: DeudaMaximaCartaPago + 1}}}
	d = Preparar(d)
	p := Presentacion{Telematica: true, Localidad: "BILBAO", Dia: "15", Mes: "Octubre", Anyo: "2026"}
	if inc := Errores(ValidarImpresion(d, p)); len(inc) != 2 || inc[0].Codigo != "211.GRV" {
		t.Fatalf("%+v", inc)
	}
	d.CuentaIBAN = "ES9121000418450200051332"
	if inc := Errores(ValidarImpresion(d, p)); len(inc) != 0 {
		t.Fatalf("%+v", inc)
	}
	if inc := ValidarAccion(Declaracion{Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", DatosEspecificos: true, GranEmpresa: true}}, "C"); len(inc) != 1 || inc[0].Codigo != "aviso.declaracionTrimestralGranEmpresa" {
		t.Fatalf("%+v", inc)
	}
	if inc := ValidarAccion(Declaracion{Periodo: "1T", Declarante: Declarante{NIF: "12345678Z"}}, "C"); len(inc) != 1 || inc[0].Codigo != "aviso.informarDatosModeloDeclarantes" {
		t.Fatalf("%+v", inc)
	}
	valores := d.Valores()
	if len(valores) != 7 || valores[0].Numero != 1 || !valores[0].Contador || valores[1].Numero != 12 || valores[6].Numero != 39 {
		t.Fatalf("%+v", valores)
	}
}
