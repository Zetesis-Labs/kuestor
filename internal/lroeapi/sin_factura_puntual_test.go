package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const (
	pdfMinimo = "%PDF-1.4\nresguardo del pedido\n"
	pngMinimo = "\x89PNG\r\n\x1a\ncaptura del pago"
)

func justificante(t *testing.T, root, nombre, contenido string) DocumentoRecibido {
	t.Helper()
	ruta := CarpetaJustificantesSinFactura + "/" + nombre
	path := filepath.Join(root, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return DocumentoRecibido{Ruta: ruta, SHA256: archivos.Digest(path)}
}

func cintas(justificantes ...DocumentoRecibido) GastoPuntual {
	return GastoPuntual{Ejercicio: "2026", Descripcion: "Cintas LTO compradas a un particular",
		Gasto:         lroe.GastoSinFactura{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Importe: "45.00"},
		Justificantes: justificantes}
}

func TestUnGastoSinFacturaPuntualSePreparaConSusJustificantesEnLaPrimeraLineaLibre(t *testing.T) {
	root := consulta22Guardada(t)
	pedido := justificante(t, root, "wallapop.pdf", pdfMinimo)
	pago := justificante(t, root, "paypal.png", pngMinimo)
	e, err := PrepararGastoPuntual(root, now, obligado22, cintas(pedido, pago))
	if err != nil {
		t.Fatal(err)
	}
	if e.Subcapitulo != lroe.GastosSinFactura.Codigo || e.Operacion != lroe.Alta || e.SoloPruebas || len(e.Registros) != 1 ||
		e.Registros[0].Clave != "2.2|2026-01-28|276300|631|2" || e.Registros[0].Titulo != "Cintas LTO compradas a un particular" ||
		e.Motivo != "Cintas LTO compradas a un particular" || len(e.Justificantes) != 2 || e.Justificantes[1] != pago {
		t.Fatalf("expediente: %+v", e)
	}
	peticion, err := os.ReadFile(filepath.Join(root, e.Carpeta(), "peticion.xml"))
	if err != nil || !strings.Contains(string(peticion), "<Linea>2</Linea>") || !strings.Contains(string(peticion), "<ImporteGastoIRPF>45.00</ImporteGastoIRPF>") {
		t.Fatalf("petición: %s %v", peticion, err)
	}
	leido, err := LeerExpediente(root, e.Carpeta())
	if err != nil || len(leido.Justificantes) != 2 || leido.Justificantes[0] != pedido {
		t.Fatalf("releído: %+v %v", leido, err)
	}
	if _, err := PrepararGastoPuntual(root, now.Add(time.Minute), obligado22, cintas(pedido)); err == nil || !strings.Contains(err.Error(), "ya acredita") {
		t.Fatalf("un justificante sirve a un solo gasto: %v", err)
	}
	if err := Retirar(root, leido, now.Add(2*time.Minute), "Importe mal tecleado"); err != nil {
		t.Fatal(err)
	}
	otro, err := PrepararGastoPuntual(root, now.Add(3*time.Minute), obligado22, cintas(pedido, pago))
	if err != nil || otro.Registros[0].Clave != "2.2|2026-01-28|276300|631|2" {
		t.Fatalf("tras retirar, el justificante y la línea quedan libres: %+v %v", otro, err)
	}
	segundo := justificante(t, root, "otra-compra.pdf", pdfMinimo+"segunda")
	tercero, err := PrepararGastoPuntual(root, now.Add(4*time.Minute), obligado22, cintas(segundo))
	if err != nil || tercero.Registros[0].Clave != "2.2|2026-01-28|276300|631|3" {
		t.Fatalf("la línea de un expediente vivo no se reutiliza: %+v %v", tercero, err)
	}
}

func TestUnGastoSinFacturaPuntualAceptaUnaLineaLibreYRechazaUnaOcupada(t *testing.T) {
	root := consulta22Guardada(t)
	pedido := justificante(t, root, "wallapop.pdf", pdfMinimo)
	ocupada := cintas(pedido)
	ocupada.Gasto.Linea = 1
	if _, err := PrepararGastoPuntual(root, now, obligado22, ocupada); err == nil || !strings.Contains(err.Error(), "ya está en el LROE") {
		t.Fatalf("línea ocupada en el LROE: %v", err)
	}
	libre := cintas(pedido)
	libre.Gasto.Linea = 7
	e, err := PrepararGastoPuntual(root, now, obligado22, libre)
	if err != nil || e.Registros[0].Clave != "2.2|2026-01-28|276300|631|7" {
		t.Fatalf("línea elegida: %+v %v", e, err)
	}
}

func TestUnGastoSinFacturaPuntualExigeJustificantesValidosYDescripcion(t *testing.T) {
	root := consulta22Guardada(t)
	pedido := justificante(t, root, "wallapop.pdf", pdfMinimo)
	texto := justificante(t, root, "notas.txt", "no es un documento")
	falso := justificante(t, root, "falso.pdf", "<html>no es un PDF</html>")
	fuera := DocumentoRecibido{Ruta: "originales/facturas-recibidas/x.pdf", SHA256: pedido.SHA256}
	cambiado := DocumentoRecibido{Ruta: pedido.Ruta, SHA256: strings.Repeat("0", 64)}
	sinDescripcion := cintas(pedido)
	sinDescripcion.Descripcion = "  "
	conBien := cintas(pedido)
	conBien.Gasto.Concepto = "621"
	fueraDelEjercicio := cintas(pedido)
	fueraDelEjercicio.Gasto.FechaOperacion = "2025-12-31"
	repetido := cintas(pedido, pedido)
	noSubido := cintas(DocumentoRecibido{Ruta: CarpetaJustificantesSinFactura + "/no-existe.pdf", SHA256: pedido.SHA256})
	if _, err := PrepararGastoPuntual(root, now, obligado22, noSubido); err == nil || strings.Contains(err.Error(), root) || !strings.Contains(err.Error(), "no está subido") {
		t.Errorf("un justificante que no existe se explica sin la ruta del servidor: %v", err)
	}
	otroTitular := obligado22
	otroTitular.NIF = "00000000T"
	if _, err := PrepararGastoPuntual(root, now, otroTitular, cintas(pedido)); err == nil || !strings.Contains(err.Error(), "sincroniza") {
		t.Errorf("una consulta de otro NIF no sirve para elegir la línea: %v", err)
	}
	for nombre, caso := range map[string]GastoPuntual{
		"sin justificantes":       cintas(),
		"texto":                   cintas(texto),
		"cabecera falsa":          cintas(falso),
		"fuera de la carpeta":     cintas(fuera),
		"huella distinta":         cintas(cambiado),
		"sin descripción":         sinDescripcion,
		"concepto que pide bien":  conBien,
		"fecha de otro ejercicio": fueraDelEjercicio,
		"justificante repetido":   repetido,
	} {
		if e, err := PrepararGastoPuntual(root, now, obligado22, caso); err == nil {
			t.Errorf("%s: se preparó %s", nombre, e.Carpeta())
		}
	}
	sinConsulta := t.TempDir()
	documento := justificante(t, sinConsulta, "wallapop.pdf", pdfMinimo)
	if _, err := PrepararGastoPuntual(sinConsulta, now, obligado22, cintas(documento)); err == nil || !strings.Contains(err.Error(), "sincroniza") {
		t.Fatalf("sin consulta del LROE no se sabe qué línea está libre: %v", err)
	}
}
