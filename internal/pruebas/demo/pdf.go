package demo

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const leyenda = "Documento inventado para la demostración de Kuestor"

type lineaPDF struct {
	x, y, tamano int
	texto        string
}

func latin1(texto string) string {
	var b strings.Builder
	for _, r := range texto {
		switch {
		case r == '€':
			b.WriteByte(0x80)
		case r < 256:
			b.WriteByte(byte(r))
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

func escaparPDF(texto string) string {
	return strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(latin1(texto))
}

func pdfDeLineas(lineas []lineaPDF) []byte {
	lineas = append(lineas, lineaPDF{50, 40, 8, leyenda})
	var contenido strings.Builder
	for _, l := range lineas {
		fmt.Fprintf(&contenido, "BT /F1 %d Tf %d %d Td (%s) Tj ET\n", l.tamano, l.x, l.y, escaparPDF(l.texto))
	}
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", contenido.Len(), contenido.String()),
	}
	var salida bytes.Buffer
	salida.WriteString("%PDF-1.4\n")
	desplazamientos := []int{0}
	for i, objeto := range objetos {
		desplazamientos = append(desplazamientos, salida.Len())
		fmt.Fprintf(&salida, "%d 0 obj\n%s\nendobj\n", i+1, objeto)
	}
	inicio := salida.Len()
	fmt.Fprintf(&salida, "xref\n0 %d\n0000000000 65535 f \n", len(desplazamientos))
	for _, d := range desplazamientos[1:] {
		fmt.Fprintf(&salida, "%010d 00000 n \n", d)
	}
	fmt.Fprintf(&salida, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(desplazamientos), inicio)
	return salida.Bytes()
}

func pdfDeTexto(titulo string, lineas ...string) []byte {
	filas := []lineaPDF{{50, 800, 16, titulo}}
	for i, l := range lineas {
		filas = append(filas, lineaPDF{50, 760 - 22*i, 12, l})
	}
	return pdfDeLineas(filas)
}

func eurosES(importe string) string {
	signo := ""
	if strings.HasPrefix(importe, "-") {
		signo, importe = "-", importe[1:]
	}
	entera, decimales, _ := strings.Cut(importe, ".")
	var grupos []string
	for len(entera) > 3 {
		grupos = append([]string{entera[len(entera)-3:]}, grupos...)
		entera = entera[:len(entera)-3]
	}
	grupos = append([]string{entera}, grupos...)
	return signo + strings.Join(grupos, ".") + "," + decimales
}

func diaES(iso string) string {
	if len(iso) != 10 {
		return iso
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
}

func pdfDeFactura(proveedor proveedor, numero, fecha string, base int64) []byte {
	iva := cuotaDe(base, 21)
	return pdfDeTexto("FACTURA",
		"Emisor: "+proveedor.nombre,
		"NIF emisor: "+proveedor.id,
		"Número de factura: "+numero,
		"Fecha: "+diaES(fecha),
		"Cliente: "+Obligada.NombreCompleto()+" - NIF "+Obligada.NIF,
		"Base imponible: "+eurosES(centimosAEuros(base))+" €",
		"IVA 21 %: "+eurosES(centimosAEuros(iva))+" €",
		"Total: "+eurosES(centimosAEuros(base+iva))+" €")
}

func pdfDeDeclaracion(modelo, ejercicio, periodo, nif, registro, presentada string, cifras map[string]string) []byte {
	lineas := []lineaPDF{
		{50, 800, 12, "Modelo " + modelo},
		{50, 780, 12, "Ejercicio " + ejercicio},
		{50, 760, 12, "Periodo " + periodo},
		{50, 740, 12, "NIF declarante: " + nif},
		{50, 720, 12, "Numero de registro: " + registro},
		{50, 700, 12, "Fecha y hora de presentacion: " + presentada},
	}
	casillas := make([]string, 0, len(cifras))
	for c := range cifras {
		casillas = append(casillas, c)
	}
	sort.Slice(casillas, func(i, j int) bool {
		a, _ := strconv.Atoi(casillas[i])
		b, _ := strconv.Atoi(casillas[j])
		return a < b
	})
	for i, c := range casillas {
		y := 660 - 14*i
		lineas = append(lineas, lineaPDF{80, y, 8, c}, lineaPDF{130, y, 12, eurosES(cifras[c])})
	}
	return pdfDeLineas(lineas)
}
