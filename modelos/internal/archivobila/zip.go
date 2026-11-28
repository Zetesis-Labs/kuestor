// Package archivobila implementa el contenedor telemático común de la plataforma BILA.
package archivobila

import (
	"archive/zip"
	"bytes"
	"fmt"
	"hash/crc32"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/deflatebila"
)

// Comprimir genera el ZIP de BILA con fecha YYYYMMDD y hora HHMMSS explícitas.
func Comprimir(xml []byte, nombre, fecha, hora string) ([]byte, error) {
	punto := strings.LastIndexByte(nombre, '.')
	if punto < 1 || punto == len(nombre)-1 || strings.ContainsAny(nombre, "/\\") {
		return nil, fmt.Errorf("nombre de fichero telemático inválido")
	}
	momento, err := time.Parse("20060102150405", fecha+hora)
	if err != nil || len(fecha) != 8 || len(hora) != 6 || momento.Year() < 1980 || momento.Year() > 2107 {
		return nil, fmt.Errorf("fecha y hora de creación del fichero telemático inválidas")
	}
	comprimido, err := deflatebila.Comprimir(xml)
	if err != nil {
		return nil, fmt.Errorf("comprimir fichero telemático: %w", err)
	}
	entrada := nombre[:punto] + "_" + nombre[punto+1:] + ".tmp"
	var salida bytes.Buffer
	z := zip.NewWriter(&salida)
	f, err := z.CreateRaw(&zip.FileHeader{
		Name: entrada, CreatorVersion: 20, ReaderVersion: 20,
		Flags: 0x0808, Method: zip.Deflate, CRC32: crc32.ChecksumIEEE(xml),
		CompressedSize64: uint64(len(comprimido)), UncompressedSize64: uint64(len(xml)),
		ModifiedDate: uint16(momento.Year()-1980)<<9 | uint16(momento.Month())<<5 | uint16(momento.Day()),
		ModifiedTime: uint16(momento.Hour())<<11 | uint16(momento.Minute())<<5 | uint16(momento.Second()/2),
	})
	if err != nil {
		return nil, err
	}
	if _, err := f.Write(comprimido); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return salida.Bytes(), nil
}
