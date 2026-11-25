package remoto

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestContratoRemotoLROE22(t *testing.T) {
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
	if len(missing) != 0 {
		t.Fatalf("contrato remoto seleccionado: faltan %s", strings.Join(missing, ", "))
	}
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Fatal("contrato remoto seleccionado: falta xmllint")
	}
	p12, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CERTIFICADO"))
	if err != nil {
		t.Fatalf("leer certificado de pruebas: %v", err)
	}
	secret, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CONTRASENA_FICHERO"))
	if err != nil {
		t.Fatalf("leer fichero de contraseña: %v", err)
	}
	password := strings.TrimRight(string(secret), "\r\n")
	if password == "" {
		t.Fatal("fichero de contraseña vacío")
	}
	obligado := lroe.Obligado{NIF: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_NIF")),
		Nombre:    strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_NOMBRE")),
		Apellido1: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_APELLIDO1")),
		Apellido2: strings.TrimSpace(os.Getenv("KUESTOR_TEST_LROE_APELLIDO2"))}
	base := os.Getenv("KUESTOR_TEST_LROE_ARTEFACTOS")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatalf("directorio de artefactos: %v", err)
	}
	root, err := os.MkdirTemp(base, "lroe-22-")
	if err != nil {
		t.Fatalf("crear directorio de artefactos: %v", err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatalf("proteger directorio de artefactos: %v", err)
	}
	t.Logf("artefactos de pruebas: %s", root)
	certDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(certDir, "certificado.p12"), p12, 0o600); err != nil {
		t.Fatal(err)
	}
	presentar, err := lroeapi.ConectarA(certDir, password, lroeapi.PresentacionPruebas)
	if err != nil {
		t.Fatalf("certificado de pruebas: %v", err)
	}
	consultar, err := lroeapi.ConectarA(certDir, password, lroeapi.ConsultaPruebas)
	if err != nil {
		t.Fatalf("certificado de pruebas para consulta: %v", err)
	}
	now := time.Now()
	previous := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Add(-time.Second)
	year := previous.Format("2006")
	line, err := rand.Int(rand.Reader, big.NewInt(99))
	if err != nil {
		t.Fatal(err)
	}
	gasto := lroe.GastoSinFactura{FechaOperacion: previous.Format(time.DateOnly), Epigrafe: "164500", Concepto: "64201",
		Linea: int(line.Int64()) + 1, Importe: "371.51"}
	if err := gasto.Validar(year); err != nil {
		t.Fatalf("caso 2.2 inválido: %v", err)
	}
	if row := buscar(t, root, "antes-alta", consultar, obligado, year, gasto); row != nil {
		t.Fatalf("la clave %s ya existe en el sandbox; no se enviará un alta", gasto.ID())
	}
	accepted, annulled := false, false
	defer func() {
		if accepted && !annulled {
			if err := enviar(root, time.Now(), "limpieza", obligado, year, lroe.Anulacion, gasto, presentar); err != nil {
				t.Errorf("anulación de limpieza fallida para %s: %v; revisar artefactos en %s", gasto.ID(), err, root)
			}
		}
	}()
	if err := enviar(root, time.Now(), "alta", obligado, year, lroe.Alta, gasto, presentar); err != nil {
		t.Fatalf("alta fallida o sin respuesta: %v; pudo quedar aceptada en el sandbox. Reconcilia antes de reejecutar: NIF %s, ejercicio %s, clave %s, artefactos %s", err, obligado.NIF, year, gasto.ID(), root)
	}
	accepted = true
	comprobar(t, buscar(t, root, "tras-alta", consultar, obligado, year, gasto), "Correcto", "371,51 €")

	modificado := gasto
	modificado.Importe = "371.52"
	if err := enviar(root, time.Now(), "modificacion", obligado, year, lroe.Modificacion, modificado, presentar); err != nil {
		t.Fatal(err)
	}
	comprobar(t, buscar(t, root, "tras-modificacion", consultar, obligado, year, gasto), "Correcto", "371,52 €")

	if err := enviar(root, time.Now(), "anulacion", obligado, year, lroe.Anulacion, modificado, presentar); err != nil {
		t.Fatal(err)
	}
	annulled = true
	comprobar(t, buscar(t, root, "tras-anulacion", consultar, obligado, year, gasto), "Anulado", "371,52 €")
}

func enviar(root string, moment time.Time, name string, obligado lroe.Obligado, year, operation string,
	gasto lroe.GastoSinFactura, service lroeapi.Envio) error {
	expediente, err := lroeapi.Preparar(root, moment, name, obligado, year, operation,
		[]lroe.GastoSinFactura{gasto}, map[string]string{gasto.ID(): "Contrato remoto 2.2"})
	if err != nil {
		return err
	}
	if err := lroeapi.Enviar(root, expediente, moment, service, true); err != nil {
		return err
	}
	if expediente.Pruebas == nil {
		return fmt.Errorf("%s: presentación sin intento conservado; revisa %s", operation, expediente.Carpeta())
	}
	if expediente.Pruebas.Tipo != "Correcto" || len(expediente.Pruebas.Registros) != 1 ||
		expediente.Pruebas.Registros[0].Estado != "Correcto" {
		return fmt.Errorf("%s: respuesta de presentación no correcta: %s %s", operation,
			expediente.Pruebas.Tipo, expediente.Pruebas.Resumen(expediente.Registros))
	}
	return nil
}

func buscar(t *testing.T, root, phase string, service lroeapi.Envio, obligado lroe.Obligado, year string, gasto lroe.GastoSinFactura) map[string]string {
	t.Helper()
	for page := 1; page <= 10; page++ {
		response, err := service(lroe.Cabecera(obligado, lroe.GastosSinFactura, year),
			lroe.Peticion(obligado, lroe.GastosSinFactura, year, page))
		if len(response.XML) > 0 {
			if saveErr := guardarConsulta(filepath.Join(root, fmt.Sprintf("%s-p%d.xml", phase, page)), response.XML); saveErr != nil {
				t.Fatalf("conservar consulta 2.2, página %d: %v", page, saveErr)
			}
		}
		if err != nil || response.Tipo != "Correcto" {
			t.Fatalf("consulta 2.2, página %d: %s %s %s, %v", page, response.Tipo, response.Codigo, response.Mensaje, err)
		}
		info, rows, err := lroe.Leer(lroe.GastosSinFactura, response.XML)
		if err != nil {
			t.Fatalf("leer consulta 2.2, página %d: %v", page, err)
		}
		for _, row := range rows {
			fields := map[string]string{}
			for _, key := range row.Keys() {
				value, _ := row.Get(key)
				fields[key], _ = value.(string)
			}
			day, err := time.Parse(time.DateOnly, gasto.FechaOperacion)
			if err != nil {
				t.Fatal(err)
			}
			if fields["Fecha operación"] == day.Format("02/01/2006") && fields["Actividad 1"] == gasto.Epigrafe &&
				strings.HasPrefix(fields["Concepto 1"], gasto.Concepto+" - ") && fields["Línea 1"] == strconv.Itoa(gasto.Linea) {
				return fields
			}
		}
		if !info.Mas {
			return nil
		}
	}
	t.Fatal("consulta 2.2 supera diez páginas; no se puede verificar la anotación")
	return nil
}

func guardarConsulta(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func comprobar(t *testing.T, row map[string]string, state, amount string) {
	t.Helper()
	if row == nil || row["Estado"] != state || row["Importe gasto IRPF 1"] != amount {
		t.Fatalf("anotación 2.2: estado %q, importe %q; esperado %q, %q", row["Estado"], row["Importe gasto IRPF 1"], state, amount)
	}
}
