package extraccion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/holdedapi"
	"github.com/Zetesis-Labs/kuestor/internal/lectorpdf"
)

// CarpetaTextosFacturas guarda el texto de cada factura PDF con su huella por nombre.
const CarpetaTextosFacturas = "extracciones/facturas/textos"

// Facturas extrae con `pdftotext -layout` el texto de cada factura PDF del lote y de las bajadas de Holded que aún no
// lo tiene, en extracciones/facturas/textos/<sha256>.txt; los textos ya extraídos no se reescriben.
func Facturas(root string) (string, error) {
	type factura struct{ ruta, sha string }
	var facturas []factura
	lote := filepath.Join(root, "inventarios/facturas-lote-usuario.csv")
	if _, err := os.Stat(lote); err == nil {
		rows, err := archivos.ReadCSV(lote, ',')
		if err != nil {
			return "", err
		}
		for _, row := range rows {
			facturas = append(facturas, factura{row.Get("ruta"), row.Get("sha256")})
		}
	}
	var adjuntos struct {
		Adjuntos []holdedapi.FilaAdjunto `json:"adjuntos"`
	}
	if err := archivos.ReadJSON(filepath.Join(root, holdedapi.InventarioAdjuntos), &adjuntos); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, fila := range adjuntos.Adjuntos {
		facturas = append(facturas, factura{fila.Ruta, fila.SHA256})
	}
	out := filepath.Join(root, filepath.FromSlash(CarpetaTextosFacturas))
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	nuevos, sinTexto := 0, 0
	for _, f := range facturas {
		destino := filepath.Join(out, f.sha+".txt")
		if _, err := os.Stat(destino); err == nil || !strings.EqualFold(filepath.Ext(f.ruta), ".pdf") {
			continue
		}
		texto, err := lectorpdf.Ejecutar(context.Background(), "pdftotext", 8<<20, nil, "-layout", filepath.Join(root, filepath.FromSlash(f.ruta)), "-")
		if err != nil {
			sinTexto++
			continue
		}
		if err := os.WriteFile(destino, texto, 0o644); err != nil {
			return "", err
		}
		nuevos++
	}
	return fmt.Sprintf("Texto de facturas: %d nuevos, %d sin texto.", nuevos, sinTexto), nil
}
