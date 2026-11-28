package archivobila_test

import (
	"bytes"
	"encoding/csv"
	"os"
	"strconv"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
)

func TestHuellaCoincideConJavaEnLosLimitesDelBloque(t *testing.T) {
	f, err := os.Open("testdata/hash-java.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, fila := range filas[1:] {
		t.Run(fila[0], func(t *testing.T) {
			n, err := strconv.Atoi(fila[0])
			if err != nil {
				t.Fatal(err)
			}
			actual, err := archivobila.Huella(bytes.Repeat([]byte{'a'}, n))
			if err != nil {
				t.Fatal(err)
			}
			if actual != fila[2] {
				t.Fatalf("Go %s, Java %s", actual, fila[2])
			}
		})
	}
}
