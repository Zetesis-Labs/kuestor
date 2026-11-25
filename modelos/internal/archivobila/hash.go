package archivobila

import (
	"crypto/md5"
	"encoding"
	"encoding/binary"
	"fmt"
	"strings"
)

// Huella reproduce la huella del XML, incluido el cierre de bloques del original Java.
func Huella(cuerpo []byte) (string, error) {
	h, err := hashBILA(cuerpo)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%X", h), nil
}

func hashBILA(cuerpo []byte) ([]byte, error) {
	h := md5.New()
	h.Write([]byte("BIZKAIKO FORU ALDUNDIA" + strings.Repeat(" ", 64-len("BIZKAIKO FORU ALDUNDIA"))))
	resto := len(cuerpo) % 64
	if resto < 56 {
		h.Write(cuerpo)
		return h.Sum(nil), nil
	}
	completos := len(cuerpo) - resto
	h.Write(cuerpo[:completos])
	bloque := make([]byte, 64)
	copy(bloque, cuerpo[completos:])
	binary.LittleEndian.PutUint64(bloque[56:], uint64((len(cuerpo)+64)*8))
	h.Write(bloque)
	estado, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		return nil, err
	}
	if len(estado) != 92 || string(estado[:4]) != "md5\x01" {
		return nil, fmt.Errorf("estado MD5 incompatible con el formato BILA")
	}
	salida := make([]byte, 16)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(salida[i*4:], binary.BigEndian.Uint32(estado[4+i*4:]))
	}
	return salida, nil
}
