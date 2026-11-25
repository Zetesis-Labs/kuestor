package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func respuestaDeUnBien(t *testing.T, situacion string) []byte {
	t.Helper()
	texto, err := os.ReadFile("../nucleo/lroe/testdata/respuesta-alta-3.1.xml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(texto)
	inicio := strings.Index(s, "<Registro>")
	fin := strings.LastIndex(s, "</Registro>") + len("</Registro>")
	registro := "<Registro><IDBien><ReferenciaBien>PORTATIL-1</ReferenciaBien></IDBien><SituacionRegistro>" + situacion + "</SituacionRegistro></Registro>"
	return []byte(s[:inicio] + registro + s[fin:])
}

func expedienteDeBienEnsayado(t *testing.T) (string, *Expediente, []byte) {
	t.Helper()
	root := arbolConConsulta(t)
	if err := os.WriteFile(filepath.Join(root, consultaGuardada, "140-2024-3.1-p1.xml"), empty(lroe.Peticion(ane, lroe.BienesAlta, "2024", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	expediente, err := PrepararBienes(root, now, "bienes-2024", ane, bienesDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	correcta := respuestaDeUnBien(t, "<EstadoRegistro>Correcto</EstadoRegistro>")
	if err := Enviar(root, expediente, now, func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto", XML: correcta}, nil }, true); err != nil {
		t.Fatal(err)
	}
	peticion, _ := os.ReadFile(filepath.Join(root, expediente.Carpeta(), "peticion.xml"))
	if err := VerificarEnPruebas(root, expediente, now, consultaQueDevuelve(consultaDeBienesComo(peticion))); err != nil {
		t.Fatal(err)
	}
	if !ensayado(expediente) || expediente.EnsayoValido != expediente.Pruebas.Momento {
		t.Fatalf("el primer ensayo correcto y verificado no vale: %q", expediente.EnsayoValido)
	}
	return root, expediente, peticion
}

func ensayarCon(t *testing.T, root string, expediente *Expediente, momento time.Time, situacion string, peticion []byte) {
	t.Helper()
	respuesta := respuestaDeUnBien(t, situacion)
	if err := Enviar(root, expediente, momento, func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Incorrecto", XML: respuesta}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, expediente, momento, consultaQueDevuelve(consultaDeBienesComo(peticion))); err != nil {
		t.Fatal(err)
	}
}

const duplicado = "<EstadoRegistro>Incorrecto</EstadoRegistro><CodigoErrorRegistro>B4_2000003</CodigoErrorRegistro><DescripcionErrorRegistroES>Registro duplicado</DescripcionErrorRegistroES>"

func TestRepetirUnEnsayoCorrectoQueDaDuplicadoNoImpideElEnvioReal(t *testing.T) {
	root, expediente, peticion := expedienteDeBienEnsayado(t)
	primero := expediente.Pruebas.Momento
	ensayarCon(t, root, expediente, now.Add(time.Minute), duplicado, peticion)
	ensayarCon(t, root, expediente, now.Add(2*time.Minute), duplicado, peticion)
	if expediente.Pruebas.Tipo != "Incorrecto" || expediente.EnsayoValido != primero {
		t.Fatalf("en memoria: último %q, válido %q", expediente.Pruebas.Tipo, expediente.EnsayoValido)
	}
	leido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if leido.Pruebas.Tipo != "Incorrecto" || leido.EnsayoValido != primero {
		t.Fatalf("releído: último %q, válido %q", leido.Pruebas.Tipo, leido.EnsayoValido)
	}
	if err := Enviar(root, leido, now.Add(3*time.Minute), func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: respuestaDeUnBien(t, "<EstadoRegistro>Correcto</EstadoRegistro>")}, nil
	}, false); err != nil || leido.Estado != "enviado" {
		t.Fatalf("el ensayo válido anterior autoriza el real: %v %s", err, leido.Estado)
	}
}

func TestUnRechazoPosteriorPorOtroMotivoSiQuitaValidezAlEnsayo(t *testing.T) {
	root, expediente, peticion := expedienteDeBienEnsayado(t)
	ensayarCon(t, root, expediente, now.Add(time.Minute), duplicado, peticion)
	ensayarCon(t, root, expediente, now.Add(2*time.Minute), "<EstadoRegistro>Incorrecto</EstadoRegistro><CodigoErrorRegistro>B4_2000195</CodigoErrorRegistro>"+
		"<DescripcionErrorRegistroES>La Referencia del Bien ya existe</DescripcionErrorRegistroES>", peticion)
	leido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if leido.EnsayoValido != "" {
		t.Fatalf("un rechazo distinto de duplicado deja válido el ensayo del %s", leido.EnsayoValido)
	}
	if err := Enviar(root, leido, now.Add(3*time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto"}, nil }, false); err == nil || !strings.Contains(err.Error(), "sin un ensayo") {
		t.Fatalf("envío real tras un rechazo: %v", err)
	}
}

func TestUnEnsayoDuplicadoSinUnoCorrectoAntesNoAutoriza(t *testing.T) {
	root := arbolConConsulta(t)
	if err := os.WriteFile(filepath.Join(root, consultaGuardada, "140-2024-3.1-p1.xml"), empty(lroe.Peticion(ane, lroe.BienesAlta, "2024", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	expediente, err := PrepararBienes(root, now, "bienes-2024", ane, bienesDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	peticion, _ := os.ReadFile(filepath.Join(root, expediente.Carpeta(), "peticion.xml"))
	ensayarCon(t, root, expediente, now, duplicado, peticion)
	if expediente.EnsayoValido != "" || ensayado(expediente) {
		t.Fatalf("un duplicado sin ensayo correcto previo autoriza el real")
	}
}

func TestUnDuplicadoPosteriorConDiferenciasEnPruebasQuitaValidezAlEnsayo(t *testing.T) {
	root, expediente, peticion := expedienteDeBienEnsayado(t)
	respuesta := respuestaDeUnBien(t, duplicado)
	if err := Enviar(root, expediente, now.Add(time.Minute), func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Incorrecto", XML: respuesta}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	cambiada := strings.Replace(string(peticion), "2961.20", "2000.00", 1)
	if err := VerificarEnPruebas(root, expediente, now.Add(time.Minute), consultaQueDevuelve(consultaDeBienesComo([]byte(cambiada)))); err != nil {
		t.Fatal(err)
	}
	if v := expediente.Pruebas.Verificacion; v == nil || len(v.Discrepancias) == 0 {
		t.Fatalf("la consulta cambiada no da diferencias: %+v", v)
	}
	leido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if expediente.EnsayoValido != "" || leido.EnsayoValido != "" {
		t.Fatalf("un duplicado con diferencias en pruebas deja válido el ensayo anterior: %q %q", expediente.EnsayoValido, leido.EnsayoValido)
	}
}
