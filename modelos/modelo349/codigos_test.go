package modelo349_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func TestCodigosConservanElArtefactoDecodificadoFrenteABILA(t *testing.T) {
	var host []byte
	rng := rand.New(rand.NewPCG(349, 2026))
	for i := 0; i < 14; i++ {
		r := bytes.Repeat([]byte{' '}, 500)
		copy(r, "2349202600000000T")
		if i == 0 {
			r[0] = '1'
		}
		for j := 76; j < 135; j++ {
			r[j] = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"[rng.IntN(36)]
		}
		host = append(host, r...)
		host = append(host, '\r', '\n')
	}
	got, err := modelo349.GenerarCodigosPDF417(host, "00000000T")
	if err != nil {
		t.Fatal(err)
	}
	huella := []string{"ec1998aead2766922dbbc258ffff2e2badf49bdf2b5ea7baf9efa13c93733ffd", "d0f75b9ca352fb5dffe528ba9f95c20e2007fe2cad18db1a5472b2b11ea7d2bc"}
	if len(got) != len(huella) {
		t.Fatalf("segmentos: %d; esperados %d", len(got), len(huella))
	}
	for i, b := range got {
		if fmt.Sprintf("%x", sha256.Sum256(b)) != huella[i] {
			t.Errorf("el segmento %d ya no coincide con el decodificado por EnsayoCodigos349", i)
		}
	}
}

func TestCodigosRechazanHostIncompletoOAjenos(t *testing.T) {
	for _, datos := range [][]byte{nil, []byte("1"), bytes.Repeat([]byte{'8'}, 500)} {
		if _, err := modelo349.GenerarCodigosPDF417(datos, "00000000T"); err == nil {
			t.Fatalf("aceptado HOST incompleto o de otro tipo: %d bytes", len(datos))
		}
	}
}
