package lroeapi

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
)

var ane = lroe.Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}

func reta(date string) lroe.GastoSinFactura {
	return lroe.GastoSinFactura{FechaOperacion: date, Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431.37"}
}

func answer(registros map[string]string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosSinFacturaAltaModifRespuesta xmlns:r="x"><DatosPresentacion>` +
		`<FechaPresentacion>21-10-2026 22:16:52</FechaPresentacion><NIFPresentador>79732487C</NIFPresentador></DatosPresentacion><Registros>`)
	for date, state := range registros {
		b.WriteString("<Registro><IDGasto><FechaOperacion>" + date + "</FechaOperacion><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto>" +
			"<Linea>1</Linea></IDGasto><SituacionRegistro><EstadoRegistro>" + state + "</EstadoRegistro>")
		if state != "Correcto" {
			b.WriteString("<CodigoErrorRegistro>B4_2000003</CodigoErrorRegistro><DescripcionErrorRegistroES>Registro duplicado</DescripcionErrorRegistroES>")
		}
		b.WriteString("</SituacionRegistro></Registro>")
	}
	b.WriteString("</Registros></r:LROEPF140GastosSinFacturaAltaModifRespuesta>")
	return []byte(b.String())
}

func TestPreparaEnviaAPruebasYLuegoAlRealUnaSolaVez(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("sin xmllint")
	}
	root := t.TempDir()
	gastos := []lroe.GastoSinFactura{reta("2026-01-31"), reta("2026-02-28")}
	titles := map[string]string{gastos[0].ID(): "RETA enero 2026", gastos[1].ID(): "RETA febrero 2026"}
	expediente, err := Preparar(root, now, "reta-2026", ane, "2026", lroe.Alta, gastos, titles)
	if err != nil {
		t.Fatal(err)
	}
	if expediente.Carpeta() != "originales/lroe/envios/2026-10-21T013000-reta-2026" || expediente.Estado != "preparado" ||
		len(expediente.Registros) != 2 || expediente.Registros[1].Titulo != "RETA febrero 2026" {
		t.Fatalf("%+v", expediente)
	}
	folder := filepath.Join(root, "originales/lroe/envios/2026-10-21T013000-reta-2026")
	if _, err := os.Stat(filepath.Join(folder, "peticion.xml")); err != nil {
		t.Fatal(err)
	}
	if _, err := Preparar(root, now, "reta-2026", ane, "2026", lroe.Alta, gastos, titles); err == nil {
		t.Error("se sobrescribió un expediente")
	}
	if _, err := Preparar(root, now, "Reta 2026", ane, "2026", lroe.Alta, gastos, titles); err == nil {
		t.Error("nombre con espacios y mayúsculas aceptado")
	}

	var urls []string
	service := func(tipo string, body []byte, fail error) Envio {
		return func(cabecera string, peticion []byte) (Respuesta, error) {
			if !strings.Contains(cabecera, `"apa":"2.2"`) || !strings.Contains(string(peticion), "<Operacion>A00</Operacion>") {
				t.Errorf("cabecera %s con petición %s", cabecera, peticion[:80])
			}
			urls = append(urls, tipo)
			return Respuesta{Tipo: tipo, Identificativo: "id-" + tipo, XML: body}, fail
		}
	}
	reloaded, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	ficha, _ := os.ReadFile(filepath.Join(folder, "envio.json"))
	if err := Enviar(root, reloaded, now.Add(-time.Minute), service("Incorrecto", nil, errors.New("caído")), true); err == nil {
		t.Fatal("el primer ensayo falla")
	}
	if err := Enviar(root, reloaded, now, service("Correcto", answer(map[string]string{"31-01-2026": "Correcto", "28-02-2026": "Incorrecto"}), nil), true); err != nil {
		t.Fatal(err)
	}
	if reloaded.Estado != "preparado" || reloaded.Pruebas == nil || reloaded.Pruebas.Servicio != PresentacionPruebas ||
		reloaded.Pruebas.Respuesta != "2026-10-21T013000-pruebas-respuesta.xml" || reloaded.Real != nil || reloaded.Registros[0].Estado != "" ||
		len(reloaded.Pruebas.Registros) != 2 {
		t.Errorf("tras pruebas: %+v", reloaded)
	}
	if got := reloaded.Pruebas.Resumen(reloaded.Registros); !strings.Contains(got, "RETA febrero 2026: Incorrecto B4_2000003") {
		t.Errorf("resumen de pruebas %q", got)
	}
	if err := Enviar(root, reloaded, now.Add(30*time.Second), service("Correcto", nil, nil), false); err == nil || !strings.Contains(err.Error(), "ensayo") {
		t.Fatalf("el ensayo con una anotación incorrecta no autoriza el real: %v", err)
	}
	if err := Enviar(root, reloaded, now.Add(30*time.Second), service("Correcto", answer(map[string]string{"31-01-2026": "Correcto", "28-02-2026": "Correcto"}), nil), true); err != nil {
		t.Fatal(err)
	}
	partial := answer(map[string]string{"31-01-2026": "Correcto", "28-02-2026": "Incorrecto"})
	if err := Enviar(root, reloaded, now.Add(time.Minute), service("Parcialmente correcto", partial, nil), false); err != nil {
		t.Fatal(err)
	}
	if reloaded.Estado != "parcial" || reloaded.Real == nil || reloaded.Real.Servicio != Presentacion || reloaded.Real.Presentacion.NIF != "79732487C" ||
		reloaded.Registros[0].Estado != "Correcto" || reloaded.Registros[1].Codigo != "B4_2000003" {
		t.Errorf("tras real: %+v %+v", reloaded, reloaded.Registros)
	}
	for _, name := range []string{"2026-10-21T012900-pruebas.json", "2026-10-21T013000-pruebas.json", "2026-10-21T013000-pruebas-respuesta.xml", "2026-10-21T013030-pruebas.json", "2026-10-21T013030-pruebas-respuesta.xml",
		"2026-10-21T013100-real.json", "2026-10-21T013100-real-respuesta.xml"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Error(err)
		}
	}
	if despues, _ := os.ReadFile(filepath.Join(folder, "envio.json")); !bytes.Equal(ficha, despues) {
		t.Error("los envíos no reescriben la ficha")
	}
	if err := Enviar(root, reloaded, now, service("Correcto", nil, nil), false); err == nil || !strings.Contains(err.Error(), "ya se envió") {
		t.Errorf("segundo envío real: %v", err)
	}
	saved, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil || saved.Estado != "parcial" || saved.Pruebas == nil || saved.Real.Identificativo != "id-Parcialmente correcto" {
		t.Errorf("ficha guardada: %+v %v", saved, err)
	}
	if list, err := Expedientes(root); err != nil || len(list) != 1 || list[0].Nombre != "reta-2026" {
		t.Errorf("lista %+v %v", list, err)
	}
	if got := saved.Real.Resumen(saved.Registros); !strings.Contains(got, "RETA febrero 2026: Incorrecto B4_2000003 Registro duplicado") {
		t.Errorf("resumen %q", got)
	}
}

func TestUnEnvioRealRechazadoQuedaRechazadoConSuRespuesta(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("sin xmllint")
	}
	root := t.TempDir()
	expediente, err := Preparar(root, now, "anula", ane, "2026", lroe.Anulacion, []lroe.GastoSinFactura{reta("2026-01-31")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	failing := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Incorrecto", Codigo: "B4_1000001", Mensaje: "Error de validación", XML: []byte("<error/>")},
			errors.New("el LROE respondió HTTP 500 B4_1000001 Error de validación")
	}
	ok := correcto
	if err := Enviar(root, expediente, now.Add(-time.Minute), ok, true); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, expediente, now, failing, false); err == nil {
		t.Fatal("el error del servicio se perdió")
	}
	if expediente.Estado != "rechazado" || expediente.Real.Codigo != "B4_1000001" || expediente.Real.Respuesta != "2026-10-21T013000-real-respuesta.xml" {
		t.Errorf("%+v", expediente.Real)
	}
	if _, err := LeerExpediente(root, "originales/lroe/servicio/x"); err == nil {
		t.Error("una consulta se leyó como expediente")
	}
}

// Una ficha escrita antes de que los hechos fueran ficheros trae dentro sus envíos y su retirada; se leen igual y
// los hechos nuevos se aplican después sin tocarla.
func TestUnaFichaConLosEnviosDentroSeLeeIgualYLosHechosNuevosVanAparte(t *testing.T) {
	root := t.TempDir()
	carpeta := CarpetaEnvios + "/2026-10-21T013000-reta-2026"
	registros := []Registro{{Clave: "2.2|2026-01-31|276300|64201|1", Titulo: "RETA enero 2026", Estado: "Correcto"},
		{Clave: "2.2|2026-02-28|276300|64201|1", Titulo: "RETA febrero 2026", Estado: "Incorrecto", Codigo: "B4_2000003", Descripcion: "Registro duplicado"}}
	pruebas := &Intento{Momento: "2026-10-21T01:20:00+02:00", Servicio: PresentacionPruebas, Tipo: "Correcto", Respuesta: "respuesta-pruebas.xml",
		Registros: []lroe.Resultado{}, Verificacion: &Verificacion{Momento: "2026-10-21T01:20:00+02:00", Consulta: "consulta-pruebas-p1.xml", Discrepancias: []lroe.Discrepancia{}}}
	real := &Intento{Momento: "2026-10-21T01:25:00+02:00", Servicio: Presentacion, Tipo: "Parcialmente correcto", Respuesta: "respuesta.xml",
		Registros: []lroe.Resultado{{ID: registros[0].Clave, Estado: "Correcto"}, {ID: registros[1].Clave, Estado: "Incorrecto", Codigo: "B4_2000003", Descripcion: "Registro duplicado"}}}
	antigua := &Expediente{Version: 1, Nombre: "reta-2026", Momento: "2026-10-21T01:30:00+02:00", Obligado: ane, Subcapitulo: "2.2",
		Operacion: lroe.Alta, Ejercicio: "2026", Esquema: lroe.EsquemaAltaGastosSinFactura, Peticion: peticionFile, Estado: "parcial",
		Criterio: "criterio de entonces", Registros: registros, Pruebas: pruebas, Real: real}
	path := filepath.Join(root, carpeta, "envio.json")
	if err := archivos.WriteJSON(path, antigua, 0o644); err != nil {
		t.Fatal(err)
	}
	ficha, _ := os.ReadFile(path)
	leida, err := LeerExpediente(root, carpeta)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(append(leida.Marshal(), '\n'), ficha) {
		t.Errorf("leída %s\nguardada %s", leida.Marshal(), ficha)
	}
	if err := Enviar(root, leida, now, func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto"}, nil }, false); err == nil ||
		!strings.Contains(err.Error(), "ya se envió") {
		t.Errorf("con el real dentro de la ficha no se reenvía: %v", err)
	}

	antigua.Real, antigua.Estado, antigua.Retirado = nil, "retirado", "conceptos provisionales"
	for i := range antigua.Registros {
		antigua.Registros[i].Estado, antigua.Registros[i].Codigo, antigua.Registros[i].Descripcion = "", "", ""
	}
	carpeta = CarpetaEnvios + "/2026-10-21T013000-reta-2026-b"
	path = filepath.Join(root, carpeta, "envio.json")
	archivos.WriteJSON(path, antigua, 0o644)
	ficha, _ = os.ReadFile(path)
	if leida, err = LeerExpediente(root, carpeta); err != nil || !bytes.Equal(append(leida.Marshal(), '\n'), ficha) {
		t.Errorf("retirada dentro de la ficha: %v %s", err, leida.Marshal())
	}
}

func prepararReta(t *testing.T, root string) *Expediente {
	t.Helper()
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("sin xmllint")
	}
	expediente, err := Preparar(root, now, "reta-2026", ane, "2026", lroe.Alta, []lroe.GastoSinFactura{reta("2026-01-31")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return expediente
}

func correcto(string, []byte) (Respuesta, error) {
	return Respuesta{Tipo: "Correcto", XML: answer(map[string]string{"31-01-2026": "Correcto"})}, nil
}

// El freno no puede estar solo en el panel: el servidor y la orden de la terminal llaman a Enviar.
func TestUnGastoSinFacturaNoVaAlRealSinUnEnsayoCorrecto(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, false); err == nil || !strings.Contains(err.Error(), "ensayo") {
		t.Fatalf("sin ensayo: %v", err)
	}
	rejected := func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Incorrecto"}, nil }
	if err := Enviar(root, expediente, now, rejected, true); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), correcto, false); err == nil || !strings.Contains(err.Error(), "ensayo") {
		t.Fatalf("con el ensayo rechazado: %v", err)
	}
	if err := Enviar(root, expediente, now.Add(2*time.Minute), correcto, true); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, expediente, now.Add(3*time.Minute), correcto, false); err != nil || expediente.Estado != "enviado" {
		t.Errorf("con el ensayo correcto: %v %s", err, expediente.Estado)
	}
}

// ADR 0009: el intento se escribe antes que la respuesta; si el proceso cae durante la llamada, el expediente no
// vuelve a quedar preparado.
func TestElEnvioRealSeApuntaAntesDeLlamarABatuz(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, expediente.Carpeta())
	crash := func(string, []byte) (Respuesta, error) {
		if _, err := os.Stat(filepath.Join(folder, "real-inicio.json")); err != nil {
			t.Errorf("durante la llamada el envío real no está apuntado: %v", err)
		}
		panic("el proceso cae durante la llamada")
	}
	func() {
		defer func() { recover() }()
		Enviar(root, expediente, now.Add(time.Minute), crash, false)
	}()
	reloaded, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Estado != "sin_respuesta" || reloaded.Real == nil || !strings.Contains(reloaded.Real.Mensaje, "consulta el LROE") {
		t.Fatalf("%s %+v", reloaded.Estado, reloaded.Real)
	}
	if err := Enviar(root, reloaded, now.Add(2*time.Minute), correcto, false); err == nil {
		t.Error("un envío real sin respuesta no se repite")
	}
}

func TestElRealEnviaLaMismaPeticionQueSeEnsayo(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if expediente.PeticionSHA256 == "" {
		t.Fatal("la ficha lleva la huella de la petición")
	}
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	if expediente.Pruebas.PeticionSHA256 != expediente.PeticionSHA256 {
		t.Errorf("el intento lleva la huella de lo que envió: %+v", expediente.Pruebas)
	}
	path := filepath.Join(root, expediente.Carpeta(), "peticion.xml")
	os.Chmod(path, 0o644)
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, bytes.Replace(data, []byte("431.37"), []byte("413.37"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), correcto, false); err == nil || !strings.Contains(err.Error(), "cambió") {
		t.Errorf("una petición tocada después del ensayo: %v", err)
	}
}

func TestUnEnvioRealQueNoContestaQuedaSinRespuestaYNoRechazado(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	silent := func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }
	if err := Enviar(root, expediente, now.Add(time.Minute), silent, false); !errors.Is(err, ErrSinRespuesta) {
		t.Fatalf("%v", err)
	}
	if expediente.Estado != "sin_respuesta" {
		t.Errorf("Batuz pudo haberlo anotado: %s %+v", expediente.Estado, expediente.Real)
	}
}

func TestLaAnulacionDeUnGastoSinFacturaLlevaSuSemillaDePruebas(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("sin xmllint")
	}
	root := t.TempDir()
	seguro := lroe.GastoSinFactura{FechaOperacion: "2025-12-31", Epigrafe: "276300", Concepto: "625", Linea: 1, Importe: "99.67"}
	existentes := []recurrentes.Existente{{Gasto: seguro, Estado: "Correcto"}, {Gasto: reta("2025-11-30"), Estado: "Anulado"},
		{Gasto: reta("2025-10-31"), Estado: "Incorrecto"},
		{Gasto: reta("2026-01-31"), Estado: "Correcto"}}
	semilla, anulacion, err := PrepararAnulacionSinFactura(root, now, "anular-seguro-2025", ane, existentes, []string{seguro.ID()})
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || semilla.Nombre != "anular-seguro-2025-semilla" || semilla.Ejercicio != "2025" {
		t.Errorf("semilla %+v", semilla)
	}
	if anulacion.SoloPruebas || anulacion.Operacion != lroe.Anulacion || anulacion.Esquema != lroe.EsquemaAnulacionGastosSinFactura ||
		len(anulacion.Registros) != 1 || anulacion.Registros[0].Clave != seguro.ID() {
		t.Errorf("anulación %+v", anulacion)
	}
	leer := func(e *Expediente) string {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(e.Carpeta()), "peticion.xml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if p := leer(semilla); !strings.Contains(p, "<Operacion>A00</Operacion>") || !strings.Contains(p, "<ImporteGastoIRPF>99.67</ImporteGastoIRPF>") {
		t.Errorf("la semilla da de alta el gasto tal como está anotado: %s", p)
	}
	if p := leer(anulacion); !strings.Contains(p, "<Operacion>AN0</Operacion>") || !strings.Contains(p, "<FechaOperacion>31-12-2025</FechaOperacion>") {
		t.Errorf("la anulación identifica el gasto: %s", p)
	}
	guardada, err := LeerExpediente(root, semilla.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	nada := func(string, []byte) (Respuesta, error) {
		t.Error("la semilla no se manda al real")
		return Respuesta{}, nil
	}
	if err := Enviar(root, guardada, now, nada, false); err == nil {
		t.Error("la semilla solo vale para el entorno de pruebas")
	}

	casos := []struct {
		nombre string
		claves []string
		error  string
	}{
		{"sin claves", nil, "ningún gasto"},
		{"clave que no está en el libro", []string{"2.2|2025-06-30|276300|64201|1"}, "no está"},
		{"gasto ya anulado", []string{reta("2025-11-30").ID()}, "Anulado"},
		{"gasto incorrecto", []string{reta("2025-10-31").ID()}, "en vigor"},
		{"dos ejercicios", []string{seguro.ID(), reta("2026-01-31").ID()}, "ejercicio"},
	}
	for _, caso := range casos {
		if _, _, err := PrepararAnulacionSinFactura(t.TempDir(), now, "anular", ane, existentes, caso.claves); err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%s: se esperaba %q y hubo %v", caso.nombre, caso.error, err)
		}
	}
	if _, _, err := PrepararAnulacionSinFactura(t.TempDir(), now, "aceptado-con-errores", ane,
		[]recurrentes.Existente{{Gasto: seguro, Estado: "AceptadoConErrores"}}, []string{seguro.ID()}); err != nil {
		t.Errorf("un gasto aceptado con errores está en vigor: %v", err)
	}
}
