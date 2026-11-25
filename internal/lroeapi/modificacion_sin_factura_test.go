package lroeapi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

var obligado22 = lroe.Obligado{NIF: "12345678Z", Nombre: "ANA", Apellido1: "GOMEZ", Apellido2: "PRUEBA"}

const clave22 = "2.2|2026-01-28|276300|631|1"

func consulta22Guardada(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-25T100100")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2026-2.2-p1.xml"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRevisarYPrepararModificacionDeGastoSinFactura(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	if len(revision.Gastos) != 1 || revision.Gastos[0].Clave != clave22 || revision.Gastos[0].Estado != "Correcto" || revision.Gastos[0].Gasto.Importe != "371.51" || revision.Gastos[0].Huella == "" {
		t.Fatalf("revisión: %+v", revision)
	}
	semilla, modificacion, err := PrepararModificacionSinFactura(root, now, "cambia-reta", obligado22, "2026", clave22, "399.20", "Importe revisado", revision.Gastos[0].Huella)
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || modificacion.SoloPruebas || modificacion.Operacion != lroe.Modificacion || modificacion.Base != revision.Consulta || modificacion.Motivo != "Importe revisado" || modificacion.HuellaOrigen != revision.Gastos[0].Huella {
		t.Fatalf("expedientes: %+v %+v", semilla, modificacion)
	}
	for _, caso := range []struct {
		e       *Expediente
		importe string
	}{{semilla, "371.51"}, {modificacion, "399.20"}} {
		data, err := os.ReadFile(filepath.Join(root, caso.e.Carpeta(), "peticion.xml"))
		if err != nil || !strings.Contains(string(data), "<ImporteGastoIRPF>"+caso.importe+"</ImporteGastoIRPF>") {
			t.Fatalf("petición: %s %v", data, err)
		}
	}
	segundaSemilla, segundaMod, err := PrepararModificacionSinFactura(root, now.Add(time.Minute), "cambia-reta", obligado22, "2026", clave22, "399.20", "Importe revisado", revision.Gastos[0].Huella)
	if err != nil || segundaSemilla.Carpeta() != semilla.Carpeta() || segundaMod.Carpeta() != modificacion.Carpeta() {
		t.Fatalf("idempotencia: %+v %+v %v", segundaSemilla, segundaMod, err)
	}
}

func TestPrepararModificacionRechazaOrigenDesfasadoNoOpEImporteInvalido(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	preparar := func(importe, huella string) error {
		_, _, err := PrepararModificacionSinFactura(root, now, "cambia-reta", obligado22, "2026", clave22, importe, "Importe revisado", huella)
		return err
	}
	if err := preparar("399.20", "otra"); !errors.Is(err, ErrOrigenDesfasado) {
		t.Errorf("huella: %v", err)
	}
	if err := preparar("371.51", revision.Gastos[0].Huella); err == nil {
		t.Error("no-op")
	}
	if err := preparar("0371.51", revision.Gastos[0].Huella); err == nil {
		t.Error("no-op equivalente")
	}
	if err := preparar("399,20", revision.Gastos[0].Huella); err == nil {
		t.Error("importe inválido")
	}
}

func TestModificar22ExigePreflightYEnsayoVerificado(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	_, e, err := PrepararModificacionSinFactura(root, now, "cambia-reta", obligado22, "2026", clave22, "399.20", "Importe revisado", revision.Gastos[0].Huella)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(root, revision.Consulta, "140-2026-2.2-p1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ComprobarVigentes(root, e, consultaQueDevuelve(original)); err != nil {
		t.Fatalf("preflight igual: %v", err)
	}
	cambiada := []byte(strings.Replace(string(original), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>", "<ImporteGastoIRPF>371.52</ImporteGastoIRPF>", 1))
	if err := ComprobarVigentes(root, e, consultaQueDevuelve(cambiada)); err == nil {
		t.Error("preflight permitió libro cambiado")
	}
	acuse, err := os.ReadFile("../nucleo/lroe/testdata/respuesta-alta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	enviar := func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto", XML: acuse}, nil }
	if err := Enviar(root, e, now.Add(2*time.Second), enviar, true); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, e, now.Add(time.Minute), enviar, false); err == nil {
		t.Error("M00 sin ensayo verificado fue al real")
	}
	post := []byte(strings.Replace(string(original), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>", "<ImporteGastoIRPF>399.20</ImporteGastoIRPF>", 1))
	sinCabecera := strings.Replace(string(post), string(post[strings.Index(string(post), "<Cabecera>"):strings.Index(string(post), "</Cabecera>")+len("</Cabecera>")]), "", 1)
	if err := VerificarEnPruebas(root, e, now.Add(3*time.Second), consultaQueDevuelve([]byte(sinCabecera))); err == nil {
		t.Error("ensayo sin cabecera permitió verificar")
	}
	if err := VerificarEnPruebas(root, e, now.Add(4*time.Second), consultaQueDevuelve(post)); err != nil {
		t.Fatal(err)
	}
	if e.Pruebas.Verificacion == nil || len(e.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("verificación: %+v", e.Pruebas.Verificacion)
	}
}

func TestModificacion22PermiteSegundaCorreccionTrasPrimeraVerificada(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	_, primera, err := PrepararModificacionSinFactura(root, now, "primera-revision", obligado22, "2026", clave22, "399.20", "Primera revisión", revision.Gastos[0].Huella)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(root, revision.Consulta, "140-2026-2.2-p1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	post := []byte(strings.Replace(string(original), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>", "<ImporteGastoIRPF>399.20</ImporteGastoIRPF>", 1))
	acuse, err := os.ReadFile("../nucleo/lroe/testdata/respuesta-alta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	enviar := func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto", XML: acuse}, nil }
	if err := Enviar(root, primera, now.Add(2*time.Second), enviar, true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, primera, now.Add(3*time.Second), consultaQueDevuelve(post)); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, primera, now.Add(time.Minute), enviar, false); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-25T110000")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2026-2.2-p1.xml"), post, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnReal(root, primera, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	nueva, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	if nueva.Gastos[0].Huella == revision.Gastos[0].Huella {
		t.Fatal("huella del origen no cambió")
	}
	_, segunda, err := PrepararModificacionSinFactura(root, now.Add(3*time.Minute), "segunda-revision", obligado22, "2026", clave22, "450.00", "Segunda revisión", nueva.Gastos[0].Huella)
	if err != nil || segunda.Operacion != lroe.Modificacion {
		t.Fatalf("segunda modificación: %+v %v", segunda, err)
	}
}

func TestRevision22RechazaConsultaQueNiegaSusRegistros(t *testing.T) {
	for _, caso := range []struct{ nombre, antes, despues string }{
		{"existen-n", "<ExistenRegistros>S</ExistenRegistros>", "<ExistenRegistros>N</ExistenRegistros>"},
		{"total-cero", "<NumRegistrosTotales>1</NumRegistrosTotales>", "<NumRegistrosTotales>0</NumRegistrosTotales>"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			root := consulta22Guardada(t)
			path := filepath.Join(root, "originales/lroe/servicio/2026-10-25T100100/140-2026-2.2-p1.xml")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(strings.Replace(string(data), caso.antes, caso.despues, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := RevisarGastosSinFactura(root, "2026"); err == nil {
				t.Fatal("consulta contradictoria aceptada")
			}
		})
	}
}

func TestReintentarModificacion22RecuperaCarpetaParcialSinReescribirSemilla(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	preexistente, err := Preparar(root, now.Add(time.Second), "cambia-reta", obligado22, "2026", lroe.Alta, []lroe.GastoSinFactura{revision.Gastos[0].Gasto}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := PrepararModificacionSinFactura(root, now, "cambia-reta", obligado22, "2026", clave22, "399.20", "Importe revisado", revision.Gastos[0].Huella); err == nil {
		t.Fatal("colisión esperada")
	}
	semillaPath := filepath.Join(root, CarpetaEnvios, now.Format(sello)+"-cambia-reta-semilla", expedienteFile)
	antes, err := os.ReadFile(semillaPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, preexistente.Carpeta(), expedienteFile)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, preexistente.Carpeta(), peticionFile)); err != nil {
		t.Fatal(err)
	}
	semilla, modificacion, err := PrepararModificacionSinFactura(root, now.Add(time.Minute), "cambia-reta", obligado22, "2026", clave22, "399.20", "Importe revisado", revision.Gastos[0].Huella)
	if err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(semillaPath)
	if err != nil || string(antes) != string(despues) || semilla.Momento != now.Format(time.RFC3339) || modificacion.Momento != now.Add(time.Second).Format(time.RFC3339) || modificacion.Operacion != lroe.Modificacion {
		t.Fatalf("recuperación: %+v %+v %v", semilla, modificacion, err)
	}
}
