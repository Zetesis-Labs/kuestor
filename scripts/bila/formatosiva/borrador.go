package main

import (
	"encoding/json"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
	"os"
	"path/filepath"
	"strings"
)

func generarBorrador(carpeta, modelo string, entradas []entradaIVA) error {
	if len(entradas) != 1 {
		return fmt.Errorf("borrador esperado de una declaración")
	}
	if _, err := os.Stat(filepath.Join(carpeta, "sin-borrador")); err == nil {
		return fmt.Errorf("el original rechaza papel sin borrador en este ejercicio")
	}
	rutas, err := filepath.Glob(filepath.Join(carpeta, "valores-*.json"))
	if err != nil {
		return err
	}
	idioma := "C"
	if _, err := os.Stat(filepath.Join(carpeta, "euskera")); err == nil {
		idioma = "E"
	}
	nombre := "YBIVA25.PDF"
	if modelo == "303" && entradas[0].periodo != "1M" {
		nombre = "YBIVA25B.PDF"
	}
	plantilla, err := os.ReadFile(filepath.Join(carpeta, nombre))
	if err != nil {
		return err
	}
	var pedidos []modelo303.DocumentoPDF
	for _, ruta := range rutas {
		partes := strings.SplitN(strings.TrimSuffix(filepath.Base(ruta), ".json"), "-", 3)
		if len(partes) != 3 {
			return fmt.Errorf("captura no reconocida: %s", ruta)
		}
		tipo := partes[2]
		if tipo == "HOJA_PDF" && modelo == "303" {
			continue
		}
		if tipo != "HOJA_PDF" && tipo != "PAPEL_IMPRESO_ADM" && tipo != "PAPEL_IMPRESO_INT" {
			return fmt.Errorf("documento inesperado de borrador: %s", tipo)
		}
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		var valores map[string]string
		if err := json.Unmarshal(contenido, &valores); err != nil {
			return err
		}
		h := valores["Xmlimp.HCREAC"]
		if len(h) != 6 {
			return fmt.Errorf("hora del original ausente")
		}
		c := modelo303.ContextoDocumento{FechaGeneracion: valores["Xmlimp.FECHA_INT"], HoraGeneracion: h[:2] + ":" + h[2:4] + ":" + h[4:], SelloElectronico: valores["Otros.SELLODIGITAL"], FechaFichero: valores["Xmlimp.FECHA_INT"], FechaFirma: valores["Declaracion.FIRMA_FEC"]}
		pedidos = append(pedidos, modelo303.DocumentoPDF{Tipo: modelo303.TipoDocumentoPDF(tipo), Idioma: idioma, Contexto: c, Plantilla: plantilla, Borrador: true})
	}
	if len(pedidos) == 0 {
		return fmt.Errorf("sin capturas de documentos originales")
	}
	var pdf []byte
	if modelo == "303" {
		d, err := declaracion303(carpeta, entradas[0])
		if err != nil {
			return err
		}
		pdf, err = modelo303.GenerarDocumentosPDF(d, pedidos)
		if err != nil {
			return err
		}
	} else {
		d, err := declaracion390(carpeta, entradas[0])
		if err != nil {
			return err
		}
		var ps []modelo390.DocumentoPDF
		for _, p := range pedidos {
			ps = append(ps, modelo390.DocumentoPDF{Tipo: modelo390.TipoDocumentoPDF(p.Tipo), Idioma: p.Idioma, Contexto: modelo390.ContextoDocumento(p.Contexto), Plantilla: p.Plantilla, Borrador: p.Borrador})
		}
		pdf, err = modelo390.GenerarDocumentosPDF(d, ps)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(carpeta, "go-iva.pdf"), pdf, 0600)
}
