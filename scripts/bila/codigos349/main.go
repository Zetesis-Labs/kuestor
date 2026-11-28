package main

import (
	"bytes"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
	"math/rand/v2"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 {
		panic("uso: codigos349 directorio")
	}
	ruta := os.Args[1]
	if err := os.MkdirAll(ruta, 0700); err != nil {
		panic(err)
	}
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
	codigos, err := modelo349.GenerarCodigosPDF417(host, "00000000T")
	if err != nil {
		panic(err)
	}
	if err = os.WriteFile(filepath.Join(ruta, "host.txt"), host, 0600); err != nil {
		panic(err)
	}
	for i, b := range codigos {
		if err = os.WriteFile(filepath.Join(ruta, fmt.Sprintf("go-%d.png", i)), b, 0600); err != nil {
			panic(err)
		}
	}
	fmt.Printf("PDF417: %d segmentos\n", len(codigos))
}
