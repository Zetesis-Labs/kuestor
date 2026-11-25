package web

import (
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func validarSubidaRecibida(fichero, destino string) error {
	if path.Clean(destino) != destino || strings.Contains(destino, "\\") || !strings.HasPrefix(destino, lroeapi.CarpetaRecibidas+"/") || !strings.EqualFold(path.Ext(destino), ".pdf") {
		return fmt.Errorf("La entrada de facturas recibidas admite únicamente documentos PDF en su carpeta")
	}
	f, err := os.Open(fichero)
	if err != nil {
		return err
	}
	defer f.Close()
	var cabecera [5]byte
	if _, err := io.ReadFull(f, cabecera[:]); err != nil || string(cabecera[:]) != "%PDF-" {
		return fmt.Errorf("El fichero de la factura recibida no tiene una cabecera PDF válida")
	}
	return nil
}

func validarSubidaJustificante(fichero, destino string) error {
	if path.Clean(destino) != destino || strings.Contains(destino, "\\") {
		return fmt.Errorf("Ruta de justificante no válida")
	}
	f, err := os.Open(fichero)
	if err != nil {
		return err
	}
	defer f.Close()
	cabecera := make([]byte, 16)
	n, _ := io.ReadFull(f, cabecera)
	if err := lroeapi.ValidarJustificante(destino, cabecera[:n]); err != nil {
		return fmt.Errorf("Un justificante de gasto sin factura es un PDF, PNG o JPEG con su extensión: %v", err)
	}
	return nil
}
