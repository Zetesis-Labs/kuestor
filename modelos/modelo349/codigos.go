package modelo349

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image/png"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349/internal/pdf417"
)

// GenerarCodigosPDF417 codifica los registros HOST del impreso con control BFA y ZIP.
func GenerarCodigosPDF417(datosHost []byte, nif string) ([][]byte, error) {
	if len(nif) != 9 || strings.ContainsAny(nif, "/\\\x00\r\n") {
		return nil, fmt.Errorf("NIF inválido para identificar el soporte PDF417")
	}
	if len(datosHost) == 0 {
		return nil, fmt.Errorf("registros HOST vacíos")
	}
	datosHost = bytes.TrimSuffix(datosHost, []byte("\r\n"))
	registros := bytes.Split(datosHost, []byte("\r\n"))
	vocales, digitos, espacios := 0, 0, 0
	for i, r := range registros {
		if len(r) != 500 || (i == 0 && r[0] != '1') || (i > 0 && r[0] != '2' && r[0] != '9') {
			return nil, fmt.Errorf("registro HOST %d inválido", i+1)
		}
		for _, b := range r {
			switch {
			case bytes.ContainsRune([]byte("AEIOUaeiou"), rune(b)):
				vocales++
			case b >= '0' && b <= '9':
				digitos++
			case b == ' ':
				espacios++
			}
		}
	}
	control := fmt.Sprintf("BFALANTIKA1%09d%09d%09d%09d%50sBFA", len(datosHost), vocales, digitos, espacios, "")
	var comprimido bytes.Buffer
	z := zip.NewWriter(&comprimido)
	f, err := z.CreateHeader(&zip.FileHeader{Name: "fichSoporte" + nif, Method: zip.Deflate})
	if err != nil {
		return nil, fmt.Errorf("crear soporte PDF417: %w", err)
	}
	if _, err = f.Write(append([]byte(control), datosHost...)); err != nil {
		return nil, fmt.Errorf("comprimir soporte PDF417: %w", err)
	}
	if err = z.Close(); err != nil {
		return nil, fmt.Errorf("cerrar soporte PDF417: %w", err)
	}
	imagenes, err := pdf417.Codificar(comprimido.Bytes())
	if err != nil {
		return nil, err
	}
	salida := make([][]byte, len(imagenes))
	for i, imagen := range imagenes {
		var datos bytes.Buffer
		if err := png.Encode(&datos, imagen); err != nil {
			return nil, fmt.Errorf("codificar imagen PDF417: %w", err)
		}
		salida[i] = datos.Bytes()
	}
	return salida, nil
}
