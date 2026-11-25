package modelo303

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func importeDecimal303(valor Centimos) string {
	if valor < 0 {
		return "-" + fmt.Sprintf("%d.%02d", -valor/100, -valor%100)
	}
	return fmt.Sprintf("%d.%02d", valor/100, valor%100)
}

func TestEstadoResumen303ContraJava(t *testing.T) {
	archivo, err := os.Open(filepath.Join("..", "..", "scripts", "bila", "testdata", "calculos303-estado-java.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer archivo.Close()
	filas, err := csv.NewReader(archivo).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(filas) != 23 {
		t.Fatalf("oráculo incompleto: %d filas", len(filas))
	}
	for _, fila := range filas[1:] {
		caso, campo, esperado := fila[0], fila[1], fila[2]
		d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
		ctx := ContextoEstado303{Idioma: "C"}
		switch caso {
		case "importes":
			d.Casillas = map[string]Importe{"62": {Centimos: 12345, Presente: true}, "64": {Centimos: 678, Presente: true}}
		case "signo":
			d.Casillas = map[string]Importe{"62": {Centimos: -123, Presente: true}, "64": {Centimos: -45, Presente: true}}
		}
		if strings.HasPrefix(caso, "complementaria_") {
			d.Complementaria = strings.HasPrefix(caso, "complementaria_true_")
			valor := strings.HasSuffix(caso, "_true")
			ctx.ComplementariaCabecera = &valor
		}
		estado, err := PrepararEstado303(d, ctx)
		if err != nil {
			t.Fatalf("%s: %v", caso, err)
		}
		var obtenido string
		switch campo {
		case "base":
			obtenido = importeDecimal303(estado.BaseInformacionAdicional)
		case "cuota":
			obtenido = importeDecimal303(estado.CuotaInformacionAdicional)
		case "autComp":
			obtenido = strconv.FormatBool(estado.Declaracion.Complementaria)
		case "tipo":
			obtenido = estado.TipoDeclaracion
		case "marca":
			obtenido = estado.MarcaComplementaria
		case "id":
			obtenido = strconv.Itoa(estado.IDTipoDeclaracion)
		default:
			t.Fatalf("campo Java desconocido %s", campo)
		}
		if obtenido != esperado {
			t.Errorf("%s/%s Go=%q Java=%q", caso, campo, obtenido, esperado)
		}
	}
}

func TestEstadoResumen303IdiomaE(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Complementaria: true}
	estado, err := PrepararEstado303(d, ContextoEstado303{Idioma: "E"})
	if err != nil {
		t.Fatal(err)
	}
	if estado.TipoDeclaracion != "Osagarria" || estado.MarcaComplementaria != "S" || estado.IDTipoDeclaracion != 2 {
		t.Fatalf("cabecera euskera: %+v", estado)
	}
}
