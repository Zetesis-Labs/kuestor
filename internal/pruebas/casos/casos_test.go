package casos_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/casos"
)

func canonXML(data []byte) (string, error) {
	var b bytes.Buffer
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch value := token.(type) {
		case xml.StartElement:
			b.WriteByte('<')
			b.WriteString(value.Name.Local)
			b.WriteByte('>')
		case xml.EndElement:
			b.WriteString("</")
			b.WriteString(value.Name.Local)
			b.WriteByte('>')
		case xml.CharData:
			content := strings.TrimSpace(string(value))
			if content != "" {
				b.WriteString(content)
			}
		}
	}
	return b.String(), nil
}

func TestPeticionOficinaCoincideConExpectativaIndependiente(t *testing.T) {
	obligado := lroe.Obligado{NIF: "00000000T", Nombre: "PRUEBA", Apellido1: "PERSONA", Apellido2: "DE"}
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "PRUEBA", Numero: "OFICINA-001",
		FechaExpedicion: "2026-02-28", FechaRecepcion: "2026-02-28", TipoFactura: "F1", Descripcion: "Compra de material de oficina",
		Clave: "01", ImporteTotal: "1210.00", Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N",
			"Concepto": "602", "InversionSujetoPasivo": "N", "BaseImponible": "1000.00", "TipoImpositivo": "21.00",
			"CuotaIVASoportada": "210.00", "CuotaIVADeducible": "210.00", "ImporteGastoIRPF": "1000.00"}}}
	root := t.TempDir()
	moment := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	expediente, err := lroeapi.PrepararAltaGastos(root, moment, "material-oficina", obligado,
		lroeapi.AltasGastos{Ejercicio: "2026", Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	actualXML, err := os.ReadFile(filepath.Join(root, expediente.Carpeta(), "peticion.xml"))
	if err != nil {
		t.Fatal(err)
	}
	expectedXML, err := casos.Archivos.ReadFile("material-oficina-2.1-peticion.xml")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := canonXML(actualXML)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := canonXML(expectedXML)
	if err != nil {
		t.Fatal(err)
	}
	if actual != expected {
		t.Fatalf("petición preparada difiere del caso KA-01716\n%s\n%s", actual, expected)
	}
}
