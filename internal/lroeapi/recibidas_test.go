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

func facturaRecibidaPrueba() lroe.FacturaRecibida {
	return lroe.FacturaRecibida{EmisorNIF: "A00000006", EmisorNombre: "FABRICANTE SA", Numero: "5200259170", FechaExpedicion: "2024-06-08",
		FechaRecepcion: "2024-06-08", TipoFactura: "F1", Descripcion: "Pantalla", Clave: "01", ImporteTotal: "121.00",
		Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N", "Concepto": "602", "InversionSujetoPasivo": "N",
			"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "BaseImponible": "100.00", "TipoImpositivo": "21.00",
			"CuotaIVASoportada": "21.00", "CuotaIVADeducible": "21.00", "ImporteGastoIRPF": "100.00"}}}
}

func documentoRecibidoPrueba(t *testing.T, root, nombre string) (string, string) {
	t.Helper()
	ruta := CarpetaRecibidas + "/" + nombre
	path := filepath.Join(root, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	contenido := []byte("%PDF-1.4\nprueba\n")
	if err := os.WriteFile(path, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta, archivos.DigestBytes(contenido)
}

func TestRecibidaSeGuardaRecargaYPreparaConReferenciaAlPDF(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	entradas, err := ListarRecibidas(root)
	if err != nil || len(entradas) != 1 || entradas[0].SHA256 != sha || entradas[0].Factura != nil {
		t.Fatalf("listar: %+v %v", entradas, err)
	}
	solicitud := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	guardada, err := GuardarRecibida(root, solicitud)
	if err != nil || guardada.Revision == "" {
		t.Fatalf("guardar: %+v %v", guardada, err)
	}
	entradas, err = ListarRecibidas(root)
	if err != nil || len(entradas) != 1 || entradas[0].Factura == nil || entradas[0].Revision != guardada.Revision {
		t.Fatalf("recargar: %+v %v", entradas, err)
	}
	solicitud.Revision = guardada.Revision
	preparada, err := PrepararRecibida(root, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}, solicitud)
	if err != nil || preparada.Expediente == "" || preparada.Estado != "preparado" || preparada.Clave != "2.1|A00000006||5200259170|2024-06-08" {
		t.Fatalf("preparar: %+v %v", preparada, err)
	}
	expediente, err := LeerExpediente(root, preparada.Expediente)
	if err != nil || expediente.Documento == nil || expediente.Documento.Ruta != ruta || expediente.Documento.SHA256 != sha {
		t.Fatalf("referencia: %+v %v", expediente, err)
	}
	for _, path := range []string{preparada.Expediente, preparada.Expediente + "/envio.json", preparada.Expediente + "/peticion.xml"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		esperado := os.FileMode(0o600)
		if info.IsDir() {
			esperado = 0o700
		}
		if info.Mode().Perm() != esperado {
			t.Fatalf("%s: permisos %o", path, info.Mode().Perm())
		}
	}
	segunda, err := PrepararRecibida(root, time.Now(), expediente.Obligado, solicitud)
	if err != nil || segunda.Expediente != preparada.Expediente {
		t.Fatalf("idempotencia: %+v %v", segunda, err)
	}
}

func TestRecibidaRechazaRevisionAntiguaYDocumentoAlterado(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	guardada, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GuardarRecibida(root, s); err == nil {
		t.Fatal("se aceptó la revisión antigua")
	}
	s.Revision = guardada.Revision
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(ruta)), []byte("%PDF-1.4\notro"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := GuardarRecibida(root, s); err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("alteración: %v", err)
	}
	entradas, err := ListarRecibidas(root)
	if err != nil || len(entradas) != 1 || entradas[0].Estado != "documento_alterado" || entradas[0].SHA256 != sha {
		t.Fatalf("GET conserva huella esperada: %+v %v", entradas, err)
	}
	s.SHA256 = archivos.DigestBytes([]byte("%PDF-1.4\notro"))
	if _, err := GuardarRecibida(root, s); err == nil {
		t.Fatal("se aceptó el PDF alterado con huella nueva")
	}
}

func TestRecibidaNoPreparaDuplicadosNiCambiaUnExpediente(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "primera.pdf")
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	guardada, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = guardada.Revision
	momento := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	obligado := lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}
	preparada, err := PrepararRecibida(root, momento, obligado, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Factura.Descripcion = "otra descripción"
	if _, err := GuardarRecibida(root, s); err == nil {
		t.Fatal("se modificó una factura preparada")
	}
	if _, err := PrepararRecibida(root, momento.Add(time.Minute), obligado, s); err == nil {
		t.Fatal("se preparó contenido diferente")
	}
	if err := os.Remove(filepath.Join(root, ficheroRecibidas)); err != nil {
		t.Fatal(err)
	}
	entradas, err := ListarRecibidas(root)
	if err != nil || len(entradas) != 1 || entradas[0].Expediente != preparada.Expediente {
		t.Fatalf("recuperación sin asistencia: %+v %v", entradas, err)
	}

	segundaRuta, _ := documentoRecibidoPrueba(t, root, "segunda.pdf")
	segunda := SolicitudRecibida{Ruta: segundaRuta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	segunda.Factura.Numero = "otra"
	guardada, err = GuardarRecibida(root, segunda)
	if err != nil {
		t.Fatal(err)
	}
	segunda.Revision = guardada.Revision
	if _, err := PrepararRecibida(root, momento.Add(time.Minute), obligado, segunda); err == nil {
		t.Fatal("se preparó el mismo PDF en otra ruta")
	}
}

func TestRecibidaRechazaRutaFueraYEnlaceSimbolico(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "valida.pdf")
	s := SolicitudRecibida{Ruta: "originales/facturas-recibidas/../valida.pdf", SHA256: sha}
	if _, err := GuardarRecibida(root, s); err == nil {
		t.Fatal("se aceptó traversal")
	}
	if err := os.Symlink(filepath.Join(root, filepath.FromSlash(ruta)), filepath.Join(root, CarpetaRecibidas, "enlace.pdf")); err != nil {
		t.Fatal(err)
	}
	s.Ruta = CarpetaRecibidas + "/enlace.pdf"
	if _, err := GuardarRecibida(root, s); err == nil {
		t.Fatal("se aceptó enlace")
	}
}

func TestRecibidaDetectaIdentidadYaPresenteEnOtroEjercicioDelLibro(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	indice := []byte(`{"ejercicios":[{"archivos":{"lroe":"datos/2025/lroe.json"}}]}`)
	libro := []byte(`{"registros":[{"tipo":"gasto","campos_origen":{"Subcapítulo":"2.1","ID Emisor":"A00000006","Serie factura":"","Número factura":"5200259170","Fecha expedición":"08/06/2024"}}]}`)
	if err := os.MkdirAll(filepath.Join(root, "datos/2025"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/indice.json"), indice, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/2025/lroe.json"), libro, 0o600); err != nil {
		t.Fatal(err)
	}
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	guardada, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = guardada.Revision
	_, err = PrepararRecibida(root, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}, s)
	if err == nil || !strings.Contains(err.Error(), "libro") {
		t.Fatalf("duplicado del libro: %v", err)
	}
}

func TestRecibidaDetectaFacturaDeCSVSinSubcapitulo(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	indice := []byte(`{"ejercicios":[{"archivos":{"lroe":"datos/2025/lroe.json"}}]}`)
	libro := []byte(`{"registros":[{"tipo":"gasto","fecha":"2024-06-08","campo_fecha_origen":"Fecha expedición","campos_origen":{"ID Emisor":"A00000006","Número factura":"5200259170","Fecha expedición":"08/06/2024"}}]}`)
	if err := os.MkdirAll(filepath.Join(root, "datos/2025"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/indice.json"), indice, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/2025/lroe.json"), libro, 0o600); err != nil {
		t.Fatal(err)
	}
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	g, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = g.Revision
	_, err = PrepararRecibida(root, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}, s)
	if err == nil || !strings.Contains(err.Error(), "libro") {
		t.Fatalf("CSV sin subcapítulo: %v", err)
	}
}

func TestRecibidaNoConfundeGasto22ConFactura21(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	indice := []byte(`{"ejercicios":[{"archivos":{"lroe":"datos/2025/lroe.json"}}]}`)
	libro := []byte(`{"registros":[{"tipo":"gasto","fecha":"2024-06-08","campo_fecha_origen":"Fecha expedición","campos_origen":{"Subcapítulo":"2.2 - Gastos sin factura","ID Emisor":"A00000006","Número factura":"5200259170","Fecha expedición":"08/06/2024"}}]}`)
	if err := os.MkdirAll(filepath.Join(root, "datos/2025"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/indice.json"), indice, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/2025/lroe.json"), libro, 0o600); err != nil {
		t.Fatal(err)
	}
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	g, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = g.Revision
	if _, err := PrepararRecibida(root, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}, s); err != nil {
		t.Fatalf("un gasto 2.2 no es la factura: %v", err)
	}
}

func TestRecibidaUsaFechaDerivadaDelLibroSiEsLaDeExpedicion(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	indice := []byte(`{"ejercicios":[{"archivos":{"lroe":"datos/2025/lroe.json"}}]}`)
	libro := []byte(`{"registros":[{"tipo":"gasto","fecha":"2024-06-08","campo_fecha_origen":"Fecha expedición","campos_origen":{"ID Emisor":"A00000006","Número factura":"5200259170"}}]}`)
	if err := os.MkdirAll(filepath.Join(root, "datos/2025"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/indice.json"), indice, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "datos/2025/lroe.json"), libro, 0o600); err != nil {
		t.Fatal(err)
	}
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	g, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = g.Revision
	_, err = PrepararRecibida(root, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}, s)
	if err == nil || !strings.Contains(err.Error(), "libro") {
		t.Fatalf("fecha derivada: %v", err)
	}
}

func TestRecibidaPreparaCamposCompletadosYNoBloqueaPorCopiaFisica(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "primera.pdf")
	copiaRuta, _ := documentoRecibidoPrueba(t, root, "copia.pdf")
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: lroe.FacturaRecibida{Numero: "5200259170"}}
	guardada, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision, s.Factura = guardada.Revision, facturaRecibidaPrueba()
	momento := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	obligado := lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}
	copia := SolicitudRecibida{Ruta: copiaRuta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	copia.Factura.Numero = "otra"
	guardadaCopia, err := GuardarRecibida(root, copia)
	if err != nil {
		t.Fatal(err)
	}
	copia.Revision = guardadaCopia.Revision
	if _, err := PrepararRecibida(root, momento, obligado, copia); err == nil {
		t.Fatal("la segunda copia preparada antes de la primera")
	}
	preparada, err := PrepararRecibida(root, momento, obligado, s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, ficheroRecibidas)); err != nil {
		t.Fatal(err)
	}
	entradas, err := ListarRecibidas(root)
	if err != nil || len(entradas) != 2 || entradas[1].Expediente != preparada.Expediente || entradas[1].Factura == nil || entradas[1].Factura.Descripcion != "Pantalla" {
		t.Fatalf("ficha recuperable: %+v %v", entradas, err)
	}
	if _, err := PrepararRecibida(root, momento.Add(time.Second), obligado, s); err != nil {
		t.Fatalf("reintento: %v", err)
	}
}

func TestRecibidaMuestraElExpedienteActivoTrasRetirarElAnterior(t *testing.T) {
	root := t.TempDir()
	ruta, sha := documentoRecibidoPrueba(t, root, "factura.pdf")
	s := SolicitudRecibida{Ruta: ruta, SHA256: sha, Ejercicio: "2024", Factura: facturaRecibidaPrueba()}
	g, err := GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = g.Revision
	momento := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	obligado := lroe.Obligado{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}
	primero, err := PrepararRecibida(root, momento, obligado, s)
	if err != nil {
		t.Fatal(err)
	}
	e, err := LeerExpediente(root, primero.Expediente)
	if err != nil {
		t.Fatal(err)
	}
	if err := Retirar(root, e, momento.Add(time.Minute), "datos del documento revisados"); err != nil {
		t.Fatal(err)
	}
	s.Revision = primero.Revision
	s.Factura.Descripcion = "Pantalla revisada"
	g, err = GuardarRecibida(root, s)
	if err != nil {
		t.Fatal(err)
	}
	s.Revision = g.Revision
	antes, err := ListarRecibidas(root)
	if err != nil || len(antes) != 1 || antes[0].Factura == nil || antes[0].Factura.Descripcion != "Pantalla revisada" || antes[0].Revision != g.Revision || antes[0].Estado != "retirado" {
		t.Fatalf("borrador después de retirada: %+v %v", antes, err)
	}
	segundo, err := PrepararRecibida(root, momento.Add(2*time.Minute), obligado, s)
	if err != nil {
		t.Fatal(err)
	}
	entradas, err := ListarRecibidas(root)
	if err != nil || len(entradas) != 1 || entradas[0].Expediente != segundo.Expediente || entradas[0].Estado != "preparado" {
		t.Fatalf("expediente activo: %+v %v", entradas, err)
	}
}
