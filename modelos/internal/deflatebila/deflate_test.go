package deflatebila_test

import (
	"bytes"
	"compress/flate"
	"encoding/hex"
	"io"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/deflatebila"
)

func TestComprimirCoincideConJava8(t *testing.T) {
	entrada := []byte("349/2026|A:150,00|I:20,02|RECT:A:18,00|349/2026")
	esperado, err := hex.DecodeString("3336b1d437323032ab71b4323435d03130a8f1b43202d2463541aece215640510b90a031541900")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := deflatebila.Comprimir(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, esperado) {
		t.Fatalf("DEFLATE difiere del Java 8: %x frente a %x", actual, esperado)
	}
}

func TestComprimirVacio(t *testing.T) {
	actual, err := deflatebila.Comprimir(nil)
	if err != nil {
		t.Fatal(err)
	}
	lector := flate.NewReader(bytes.NewReader(actual))
	defer lector.Close()
	datos, err := io.ReadAll(lector)
	if err != nil || len(datos) != 0 {
		t.Fatalf("DEFLATE vacío inválido: %x, %v", datos, err)
	}
}
