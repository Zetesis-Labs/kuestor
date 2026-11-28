package lectorpdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEjecutarExtraeTextoCajasYNumeroDePaginas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prueba.pdf")
	if err := os.WriteFile(path, pdfSintetico("Known evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(path))
	rutaRelativa := filepath.Base(path)

	ctx := context.Background()
	texto, err := Ejecutar(ctx, "pdftotext", 1<<20, nil, "-layout", rutaRelativa, "-")
	if err != nil || !strings.Contains(string(texto), "Known evidence") {
		t.Fatalf("pdftotext -layout = %q, %v", texto, err)
	}
	coordenadas, err := Ejecutar(ctx, "pdftotext", 1<<20, nil, "-bbox", rutaRelativa, "-")
	if err != nil || !strings.Contains(string(coordenadas), "<word ") || !strings.Contains(string(coordenadas), "Known") {
		t.Fatalf("pdftotext -bbox no devolvió palabras: %q, %v", coordenadas, err)
	}
	info, err := Ejecutar(ctx, "pdfinfo", 1<<20, nil, rutaRelativa)
	if err != nil || !strings.Contains(string(info), "Pages:           1") {
		t.Fatalf("pdfinfo = %q, %v", info, err)
	}
}

func TestEjecutarLimitaLaSalida(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prueba.pdf")
	if err := os.WriteFile(path, pdfSintetico("Known evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	if salida, err := Ejecutar(context.Background(), "pdftotext", 1, nil, "-layout", path, "-"); err == nil || !strings.Contains(err.Error(), "límite") {
		t.Fatalf("se aceptó una salida por encima del límite: %q, %v", salida, err)
	}
}

func pdfSintetico(texto string) []byte {
	contenido := fmt.Sprintf("BT /F1 12 Tf 50 760 Td (%s) Tj ET\n", texto)
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(contenido), contenido),
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	pos := []int{0}
	for i, obj := range objetos {
		pos = append(pos, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(pos))
	for _, p := range pos[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", p)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(pos), xref)
	return []byte(b.String())
}
