package remoto

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

type escenario struct {
	raiz      string
	obligado  lroe.Obligado
	ejercicio string
	fecha     string
	sufijo    string
	presentar lroeapi.Envio
	consultar lroeapi.Envio
}

func nuevoEscenario(t *testing.T) escenario {
	t.Helper()
	if os.Getenv("KUESTOR_TEST_LROE_REMOTO") != "1" {
		t.Skip("contrato remoto desactivado; requiere KUESTOR_TEST_LROE_REMOTO=1")
	}
	required := []string{"KUESTOR_TEST_LROE_CERTIFICADO", "KUESTOR_TEST_LROE_CONTRASENA_FICHERO", "KUESTOR_TEST_LROE_NIF",
		"KUESTOR_TEST_LROE_NOMBRE", "KUESTOR_TEST_LROE_APELLIDO1", "KUESTOR_TEST_LROE_APELLIDO2", "KUESTOR_TEST_LROE_ARTEFACTOS"}
	var missing []string
	for _, key := range required {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("contrato remoto seleccionado: faltan %s", strings.Join(missing, ", "))
	}
	cert, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CERTIFICADO"))
	if err != nil {
		t.Fatalf("leer certificado de pruebas: %v", err)
	}
	passwordFile, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CONTRASENA_FICHERO"))
	if err != nil {
		t.Fatalf("leer fichero de contraseña: %v", err)
	}
	password := strings.TrimRight(string(passwordFile), "\r\n")
	if password == "" {
		t.Fatal("fichero de contraseña vacío")
	}
	base := os.Getenv("KUESTOR_TEST_LROE_ARTEFACTOS")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatalf("directorio de artefactos: %v", err)
	}
	root, err := os.MkdirTemp(base, "lroe-ciclo-")
	if err != nil {
		t.Fatalf("crear artefactos: %v", err)
	}
	certDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(certDir, "certificado.p12"), cert, 0o600); err != nil {
		t.Fatal(err)
	}
	presentar, err := lroeapi.ConectarA(certDir, password, lroeapi.PresentacionPruebas)
	if err != nil {
		t.Fatalf("certificado para presentación en pruebas: %v", err)
	}
	consultar, err := lroeapi.ConectarA(certDir, password, lroeapi.ConsultaPruebas)
	if err != nil {
		t.Fatalf("certificado para consulta en pruebas: %v", err)
	}
	var random [4]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	date := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Add(-time.Second)
	s := escenario{raiz: root, obligado: lroe.Obligado{NIF: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_NIF")),
		Nombre: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_NOMBRE")), Apellido1: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_APELLIDO1")),
		Apellido2: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_APELLIDO2"))}, ejercicio: date.Format("2006"),
		fecha: date.Format(time.DateOnly), sufijo: hex.EncodeToString(random[:]), presentar: presentar, consultar: consultar}
	t.Logf("contrato remoto: NIF %s, ejercicio %s, artefactos %s", s.obligado.NIF, s.ejercicio, root)
	return s
}

func (s escenario) identificar(t *testing.T, datos any) {
	t.Helper()
	data, err := json.MarshalIndent(datos, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "identificadores.json"), data); err != nil {
		t.Fatal(err)
	}
}

func (s escenario) paginas(t *testing.T, fase string, sub lroe.Subcapitulo) [][]byte {
	t.Helper()
	var pages [][]byte
	for number := 1; number <= 10; number++ {
		response, err := s.consultar(lroe.Cabecera(s.obligado, sub, s.ejercicio), lroe.Peticion(s.obligado, sub, s.ejercicio, number))
		if len(response.XML) > 0 {
			name := filepath.Join(s.raiz, fmt.Sprintf("%s-%s-p%d.xml", fase, strings.ReplaceAll(sub.Codigo, ".", ""), number))
			if saveErr := guardarConsulta(name, response.XML); saveErr != nil {
				t.Fatalf("conservar consulta %s página %d: %v", sub.Codigo, number, saveErr)
			}
		}
		if err != nil || response.Tipo != "Correcto" {
			t.Fatalf("consulta %s página %d: %s %s %s, %v; artefactos %s", sub.Codigo, number,
				response.Tipo, response.Codigo, response.Mensaje, err, s.raiz)
		}
		info, _, err := lroe.Leer(sub, response.XML)
		if err != nil {
			t.Fatalf("leer consulta %s página %d: %v", sub.Codigo, number, err)
		}
		pages = append(pages, response.XML)
		if !info.Mas {
			return pages
		}
	}
	t.Fatalf("consulta %s supera diez páginas; artefactos %s", sub.Codigo, s.raiz)
	return nil
}

func gastoDePaginas(t *testing.T, pages [][]byte, key string) bool {
	t.Helper()
	gastos, err := lroe.LeerGastosRecibidos(pages...)
	if err != nil {
		t.Fatal(err)
	}
	for _, gasto := range gastos {
		if gasto.Clave == key {
			return true
		}
	}
	return false
}

func bienDePaginas(t *testing.T, pages [][]byte, key string) bool {
	t.Helper()
	bienes, err := lroe.LeerBienesAnotados(pages...)
	if err != nil {
		t.Fatal(err)
	}
	for _, bien := range bienes {
		if bien.Clave == key {
			return true
		}
	}
	return false
}

func fila(t *testing.T, sub lroe.Subcapitulo, pages [][]byte, field, value string) map[string]string {
	t.Helper()
	for _, page := range pages {
		_, rows, err := lroe.Leer(sub, page)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			fields := map[string]string{}
			for _, key := range row.Keys() {
				item, _ := row.Get(key)
				fields[key], _ = item.(string)
			}
			if fields[field] == value {
				return fields
			}
		}
	}
	t.Fatalf("%s %q no figura en consulta %s", field, value, sub.Codigo)
	return nil
}

func exigirCampos(t *testing.T, row map[string]string, expected map[string]string) {
	t.Helper()
	for key, want := range expected {
		if row[key] != want {
			t.Fatalf("%s: %q; esperado %q", key, row[key], want)
		}
	}
}

func (s escenario) enviarYVerificar(t *testing.T, expediente *lroeapi.Expediente, key string) {
	t.Helper()
	moment := time.Now()
	if err := lroeapi.Enviar(s.raiz, expediente, moment, s.presentar, true); err != nil {
		t.Fatalf("presentación incierta: %v; reconcilia NIF %s, ejercicio %s, clave %s, artefactos %s antes de repetir", err,
			s.obligado.NIF, s.ejercicio, key, s.raiz)
	}
	if expediente.Pruebas == nil || expediente.Pruebas.Tipo != "Correcto" || len(expediente.Pruebas.Registros) != 1 ||
		expediente.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("presentación no correcta para %s: %+v; artefactos %s", key, expediente.Pruebas, s.raiz)
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, expediente, moment.Add(time.Second), s.consultar); err != nil {
		t.Fatalf("verificación de %s: %v; artefactos %s", key, err, s.raiz)
	}
	if expediente.Pruebas.Verificacion == nil || len(expediente.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("verificación discrepante de %s: %+v; artefactos %s", key, expediente.Pruebas.Verificacion, s.raiz)
	}
}

func TestContratoRemotoOficina21(t *testing.T) {
	s := nuevoEscenario(t)
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "KUESTOR",
		Numero: "O" + s.sufijo, FechaExpedicion: s.fecha, FechaRecepcion: s.fecha, TipoFactura: "F1",
		Descripcion: "Material de oficina - contrato de pruebas", Clave: "01", ImporteTotal: "1210.00",
		Lineas: []map[string]string{{"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "N", "Concepto": "602",
			"InversionSujetoPasivo": "N", "BaseImponible": "1000.00", "TipoImpositivo": "21.00",
			"CuotaIVASoportada": "210.00", "CuotaIVADeducible": "210.00", "ImporteGastoIRPF": "1000.00"}}}
	key := strings.Join([]string{"2.1", factura.EmisorNIF, factura.Serie, factura.Numero, factura.FechaExpedicion}, "|")
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio, "factura": key, "fuente": "KA-01716", "limpieza": "sin anulación automatizada"})
	if gastoDePaginas(t, s.paginas(t, "antes-oficina", lroe.Gastos), key) {
		t.Fatalf("factura %s ya existe en pruebas; no se enviará", key)
	}
	expediente, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "oficina-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expediente, key)
	row := fila(t, lroe.Gastos, s.paginas(t, "tras-oficina", lroe.Gastos), "Número factura", factura.Numero)
	exigirCampos(t, row, map[string]string{"Estado": "Correcto", "Importe total": "1.210,00 €",
		"Base imponible 1": "1.000,00 €", "Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
}

func TestContratoRemotoBien31Factura21YAjuste(t *testing.T) {
	s := nuevoEscenario(t)
	referencia := "M" + strings.ToUpper(s.sufijo)
	bien := lroe.AltaBien{Referencia: referencia, InversionIVA: "N", FechaOperacion: s.fecha,
		FechaInicioUtilizacion: s.fecha, Titulo: "P", TipoBien: "I", Descripcion: "Mobiliario de oficina",
		Epigrafe: "164500", PorcentajeAfectacion: "100.00", ValorAmortizableInicial: "3000.00", SistemaAmortizacion: "1"}
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "KUESTOR",
		Numero: "M" + s.sufijo, FechaExpedicion: s.fecha, FechaRecepcion: s.fecha, TipoFactura: "F1",
		Descripcion: "Mobiliario de oficina - contrato de pruebas", Clave: "01", ImporteTotal: "3630.00",
		Lineas: []map[string]string{{"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "R", "ReferenciaBien": referencia,
			"InversionSujetoPasivo": "N", "BaseImponible": "3000.00", "TipoImpositivo": "21.00",
			"CuotaIVASoportada": "630.00", "CuotaIVADeducible": "630.00"}}}
	key := strings.Join([]string{"2.1", factura.EmisorNIF, factura.Serie, factura.Numero, factura.FechaExpedicion}, "|")
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio, "bien": bien.ID(), "factura": key,
		"fuente": "KA-01732", "limpieza": "sin anulación automatizada"})
	if bienDePaginas(t, s.paginas(t, "antes-bien", lroe.BienesAlta), bien.ID()) ||
		gastoDePaginas(t, s.paginas(t, "antes-mobiliario", lroe.Gastos), key) {
		t.Fatalf("bien %s o factura %s ya existen en pruebas; no se enviará", bien.ID(), key)
	}
	expedienteBien, err := lroeapi.PrepararBienes(s.raiz, time.Now(), "bien-"+s.sufijo, s.obligado,
		lroeapi.Bienes{Ejercicio: s.ejercicio, Bienes: []lroe.AltaBien{bien}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expedienteBien, bien.ID())
	bienes := s.paginas(t, "tras-bien", lroe.BienesAlta)
	exigirCampos(t, fila(t, lroe.BienesAlta, bienes, "Referencia bien", referencia),
		map[string]string{"Estado": "Correcto", "Referencia bien": referencia})
	expedienteFactura, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "mobiliario-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expedienteFactura, key)
	gastos := s.paginas(t, "tras-mobiliario", lroe.Gastos)
	exigirCampos(t, fila(t, lroe.Gastos, gastos, "Número factura", factura.Numero), map[string]string{
		"Estado": "Correcto", "Referencia del bien/agrupación 1": referencia, "Base imponible 1": "3.000,00 €",
		"Cuota IVA soportada 1": "630,00 €", "Cuota IVA deducible 1": "630,00 €", "Importe total": "3.630,00 €"})
	consultation := filepath.Join(s.raiz, filepath.FromSlash(lroe.Carpeta), time.Now().Format("2006-01-02T150405"))
	if err := os.MkdirAll(consultation, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		pages [][]byte
		sub   lroe.Subcapitulo
	}{{bienes, lroe.BienesAlta}, {gastos, lroe.Gastos}} {
		for i, page := range item.pages {
			name := filepath.Join(consultation, fmt.Sprintf("140-%s-%s-p%d.xml", s.ejercicio, item.sub.Codigo, i+1))
			if err := guardarConsulta(name, page); err != nil {
				t.Fatal(err)
			}
		}
	}
	ajuste := lroe.AjusteGasto{Clave: key, Lineas: []lroe.AjusteLinea{{Linea: 1,
		Campos: map[string]string{"CuotaIVADeducible": "315.00"}}}}
	expedienteAjuste, err := lroeapi.PrepararGastos(s.raiz, time.Now(), "ajuste-"+s.sufijo, s.obligado,
		lroeapi.Ajustes{Ejercicio: s.ejercicio, Ajustes: []lroe.AjusteGasto{ajuste}}, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expedienteAjuste, key)
	row := fila(t, lroe.Gastos, s.paginas(t, "tras-ajuste", lroe.Gastos), "Número factura", factura.Numero)
	exigirCampos(t, row, map[string]string{"Estado": "Correcto", "Referencia del bien/agrupación 1": referencia,
		"Base imponible 1": "3.000,00 €", "Cuota IVA soportada 1": "630,00 €", "Cuota IVA deducible 1": "315,00 €",
		"Importe total": "3.630,00 €"})
}
