package modelo390

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEstadoResumen390ContraJava(t *testing.T) {
	archivo, err := os.Open(filepath.Join("..", "..", "scripts", "bila", "testdata", "calculos390-estado-java.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer archivo.Close()
	filas, err := csv.NewReader(archivo).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(filas) != 48 {
		t.Fatalf("oráculo incompleto: %d filas", len(filas))
	}
	for _, fila := range filas[1:] {
		caso, campo, esperado := fila[0], fila[1], fila[2]
		if caso == "cuota_orquestador" {
			base := map[string]Centimos{"123.45x21": 12345, "-123.45x21": -12345, "0.03x21": 3, "123.50x21": 12350}[campo]
			obtenido, err := CuotaPartida390(base, 10000, 2100)
			if err != nil || decimalPresentacion(obtenido) != esperado {
				t.Fatalf("cuota %s Go=%s/%v; Java=%s", campo, decimalPresentacion(obtenido), err, esperado)
			}
			continue
		}
		d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
		ctx := ContextoEstado390{Idioma: "C"}
		switch {
		case strings.HasPrefix(caso, "facturas_"):
			emitidas := strings.HasPrefix(caso, "facturas_true_")
			recibidas := strings.HasSuffix(caso, "_true")
			ctx.ExistenEmitidasResumen = &emitidas
			ctx.ExistenRecibidasResumen = &recibidas
		case caso == "subvencion":
			d.Casillas = map[string]Importe{"222": {Centimos: 1, Presente: true}}
		case caso == "otras":
			d.Casillas = map[string]Importe{"221": {Centimos: -1, Presente: true}}
		case caso == "volumen":
			d.Casillas = map[string]Importe{"200": {Centimos: 12345, Presente: true}}
		case caso == "parcial":
			d.Porcentajes = map[string]Milesimas{"88": 34567}
		case caso == "forzar_cero":
			d.TributacionCeroBizkaia = true
		case strings.HasPrefix(caso, "complementaria_"):
			d.Complementaria = strings.HasPrefix(caso, "complementaria_true_")
			valor := strings.HasSuffix(caso, "_true")
			ctx.ComplementariaCabecera = &valor
		case strings.HasPrefix(caso, "aviso_"):
			d.ProrrataGeneral, d.ProrrataEspecial = true, true
			ctx.AvisosProrrataAceptados = []AvisoProrrata390{AvisoProrrata390(strings.TrimPrefix(caso, "aviso_"))}
		case strings.HasPrefix(caso, "prorratas_"):
			d.ProrrataGeneral = caso == "prorratas_true"
			d.Prorratas = []Prorrata{{CNAE: "0000", Actividad: "ENSAYO", Tipo: "G"}}
		case caso == "despacho_declaracion":
			d.Casillas = map[string]Importe{"223": {Centimos: 1, Presente: true}}
		case caso == "despacho_prorrata":
			d.ProrrataGeneral = true
			d.Prorratas = []Prorrata{{Tipo: "G", Total: 10000, ConDerecho: 3333}}
		}
		estado, err := PrepararEstado390(d, ctx)
		if err != nil {
			t.Fatalf("%s: %v", caso, err)
		}
		var obtenido string
		switch campo {
		case "texto":
			obtenido = estado.TextoFacturas
		case "subvenciones":
			obtenido = estado.TextoSubvenciones
		case "volumen":
			obtenido = decimalPresentacion(estado.VolumenOperaciones)
		case "porBiz":
			obtenido = strconv.FormatInt(int64(estado.PorcentajeBizkaia), 10)
			if obtenido == "100000" {
				obtenido = "100"
			}
			if obtenido == "34567" {
				obtenido = "34.567"
			}
			if obtenido == "0" {
				obtenido = "0"
			}
		case "autComp":
			obtenido = strconv.FormatBool(estado.Declaracion.Complementaria)
		case "tipo":
			obtenido = estado.TipoDeclaracion
		case "marca":
			obtenido = estado.MarcaComplementaria
		case "id":
			obtenido = strconv.Itoa(estado.IDTipoDeclaracion)
		case "general":
			obtenido = strconv.FormatBool(estado.Declaracion.ProrrataGeneral)
		case "especial":
			obtenido = strconv.FormatBool(estado.Declaracion.ProrrataEspecial)
		case "filas":
			obtenido = strconv.Itoa(len(estado.Declaracion.Prorratas))
		case "porcentaje":
			obtenido = strconv.Itoa(estado.Declaracion.Prorratas[0].Porcentaje)
		default:
			t.Fatalf("campo Java desconocido: %s", campo)
		}
		if obtenido != esperado {
			t.Errorf("%s/%s Go=%q Java=%q", caso, campo, obtenido, esperado)
		}
	}
}

func TestPreparar390RechazaDatosQueNoSePuedenRepresentar(t *testing.T) {
	casos := []struct {
		nombre string
		datos  Declaracion
	}{
		{"importe ausente con valor", Declaracion{Casillas: map[string]Importe{"24": {Centimos: 100}}}},
		{"importe desconocido", Declaracion{Casillas: map[string]Importe{"999": {Centimos: 100, Presente: true}}}},
		{"porcentaje como importe", Declaracion{Casillas: map[string]Importe{"88": {Centimos: 100, Presente: true}}}},
		{"porcentaje desconocido", Declaracion{Porcentajes: map[string]Milesimas{"999": 1000}}},
		{"marca desconocida", Declaracion{Marcas: map[string]bool{"999": true}}},
		{"texto desconocido", Declaracion{Textos: map[string]string{"999": "X"}}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			caso.datos.Ejercicio = 2025
			caso.datos.Periodo = "0A"
			if _, err := Preparar(caso.datos); err == nil {
				t.Fatal("se aceptó dato que no representa el 390")
			}
		})
	}
}

func TestEstadoResumen390IdiomaE(t *testing.T) {
	emitidas, recibidas := true, false
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Complementaria: true,
		Casillas: map[string]Importe{"222": {Centimos: 1, Presente: true}}}
	estado, err := PrepararEstado390(d, ContextoEstado390{Idioma: "E", ExistenEmitidasResumen: &emitidas, ExistenRecibidasResumen: &recibidas})
	if err != nil {
		t.Fatal(err)
	}
	if estado.TextoFacturas != "Bago emandakorik eta ez dago jasotakorik" || estado.TextoSubvenciones != "Erag. espezif. daude" || estado.TipoDeclaracion != "Osagarria" {
		t.Fatalf("resumen euskera: %+v", estado)
	}
}
