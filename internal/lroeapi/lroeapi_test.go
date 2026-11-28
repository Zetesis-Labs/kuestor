package lroeapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

var now = time.Date(2026, 10, 21, 1, 30, 0, 0, time.Local)

func certificate(t *testing.T, password string, usage x509.ExtKeyUsage, notAfter time.Time) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	subject := pkix.Name{CommonName: "ARRIOLA LEJARDI ANE - 79732487C", SerialNumber: "IDCES-79732487C",
		ExtraNames: []pkix.AttributeTypeAndValue{{Type: asn1.ObjectIdentifier{2, 5, 4, 42}, Value: "ANE"},
			{Type: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: "ARRIOLA LEJARDI"}}}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: subject, Issuer: pkix.Name{CommonName: "AC Pruebas"},
		NotBefore: now.AddDate(-1, 0, 0), NotAfter: notAfter, ExtKeyUsage: []x509.ExtKeyUsage{usage},
		KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	data, err := pkcs12.Modern.Encode(key, leaf, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestGuardaElCertificadoSinLaContrasenaYConPermisosPrivados(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "lroe")
	if holder, err := Leer(dir); err != nil || holder != nil {
		t.Fatalf("sin certificado: %+v %v", holder, err)
	}
	p12 := certificate(t, "secreta", x509.ExtKeyUsageClientAuth, now.AddDate(1, 0, 0))
	if _, err := Guardar(dir, p12, "otra", now); err == nil || !strings.Contains(err.Error(), "contraseña") {
		t.Errorf("contraseña incorrecta: %v", err)
	}
	holder, err := Guardar(dir, p12, "secreta", now)
	if err != nil {
		t.Fatal(err)
	}
	if holder.Obligado != (lroe.Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}) ||
		holder.Caduca != now.AddDate(1, 0, 0).Format(time.DateOnly) || holder.Sujeto != "ARRIOLA LEJARDI ANE - 79732487C" {
		t.Errorf("titular %+v", holder)
	}
	for _, name := range []string{certFile, holderFile} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", name, info.Mode(), err)
		}
	}
	saved, _ := os.ReadFile(filepath.Join(dir, holderFile))
	if strings.Contains(string(saved), "secreta") {
		t.Error("la contraseña no se guarda")
	}
	if read, err := Leer(dir); err != nil || read == nil || *read != holder {
		t.Errorf("leído %+v %v", read, err)
	}
	if _, err := Conectar(dir, "otra"); err == nil {
		t.Error("conectar con otra contraseña")
	}
	if _, err := Guardar(dir, certificate(t, "x", x509.ExtKeyUsageClientAuth, now.AddDate(0, 0, -1)), "x", now); err == nil {
		t.Error("certificado caducado")
	}
	if _, err := Guardar(dir, certificate(t, "x", x509.ExtKeyUsageCodeSigning, now.AddDate(1, 0, 0)), "x", now); err == nil {
		t.Error("certificado sin autenticación de cliente")
	}
}

func response(numero int, mas bool, numeros ...string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x">`)
	flag := "N"
	if mas {
		flag = "S"
	}
	b.WriteString("<ResultadoConsulta><FechaConsulta>" + now.Format("02-01-2006 15:04:05") + "</FechaConsulta>")
	b.WriteString("<NumPaginaConsulta>" + string(rune('0'+numero)) + "</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>")
	b.WriteString("<Paginacion><NumPaginasTotales>2</NumPaginasTotales><ExistenMasRegistros>" + flag +
		"</ExistenMasRegistros><NumRegistrosTotales>3</NumRegistrosTotales></Paginacion></ResultadoConsulta><Gastos>")
	for _, n := range numeros {
		b.WriteString("<Gasto><DatosGasto><EmisorFacturaRecibida><NIF>B00000034</NIF><ApellidosNombreRazonSocial>Uno</ApellidosNombreRazonSocial>" +
			"</EmisorFacturaRecibida><CabeceraFactura><NumFactura>" + n + "</NumFactura><FechaExpedicionFactura>01-02-2026</FechaExpedicionFactura>" +
			"<FechaRecepcion>01-02-2026</FechaRecepcion><TipoFactura>F1</TipoFactura></CabeceraFactura><DatosFactura>" +
			"<ImporteTotalFactura>1.00</ImporteTotalFactura></DatosFactura></DatosGasto>" +
			"<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>")
	}
	b.WriteString("</Gastos></r:LROEPF140GastosConFacturaConsultaRespuesta>")
	return []byte(b.String())
}

// empty responde sin registros con la raíz que corresponde a la petición.
func empty(peticion []byte) []byte {
	texto := string(peticion)
	root := strings.TrimSuffix(strings.SplitN(strings.SplitN(texto, ":", 3)[1], " ", 2)[0], "Peticion")
	cabecera := texto[strings.Index(texto, "<Cabecera>") : strings.Index(texto, "</Cabecera>")+len("</Cabecera>")]
	return []byte(`<?xml version="1.0" encoding="UTF-8"?><r:` + root + `Respuesta xmlns:r="x">` + cabecera + `<ResultadoConsulta>` +
		`<NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:` + root + `Respuesta>`)
}

func TestSincronizaPaginandoYSoloEscribeSiCambianLasAnotaciones(t *testing.T) {
	root := t.TempDir()
	holder := Titular{Obligado: lroe.Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}}
	var asked []string
	service := func(numeros [][]string) Envio {
		return func(cabecera string, peticion []byte) (Respuesta, error) {
			page := 1
			if strings.Contains(string(peticion), "<NumPaginaConsulta>2<") {
				page = 2
			}
			if !strings.Contains(cabecera, `"apa":"2.1"`) {
				return Respuesta{Tipo: "Correcto", XML: empty(peticion)}, nil
			}
			asked = append(asked, cabecera)
			return Respuesta{Tipo: "Correcto", Identificativo: "id", XML: response(page, page < len(numeros), numeros[page-1]...)}, nil
		}
	}
	message, written, err := Sincronizar(root, now, holder, []string{"2026"}, service([][]string{{"A", "B"}, {"C"}}))
	if err != nil || !written {
		t.Fatalf("%s %v %v", message, written, err)
	}
	if len(asked) != 2 || !strings.Contains(asked[0], `"apa":"2.1"`) || !strings.Contains(asked[0], `"ejer":"2026"`) {
		t.Errorf("peticiones %v", asked)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-21T013000")
	for _, name := range []string{"140-2026-2.1-p1.xml", "140-2026-2.1-p2.xml", "140-2026-2.2-p1.xml", "140-2026-1.1-p1.xml", "140-2026-1.2-p1.xml", "140-2026-3.1-p1.xml", "140-2026-3.2-p1.xml", "140-2026-3.3-p1.xml", "140-2026-3.4-p1.xml", "consulta.json"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !strings.Contains(message, "gastos con factura del 2026, 3 registros") {
		t.Errorf("resumen %q", message)
	}
	later := now.Add(time.Hour)
	message, written, err = Sincronizar(root, later, holder, []string{"2026"}, service([][]string{{"A", "B"}, {"C"}}))
	if err != nil || written || !strings.Contains(message, "sin cambios") {
		t.Errorf("misma consulta: %s %v %v", message, written, err)
	}
	failing := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Incorrecto", Codigo: "B4_1000002", Mensaje: "NIF no censado"}, nil
	}
	if _, _, err := Sincronizar(root, later, holder, []string{"2026"}, failing); err == nil || !strings.Contains(err.Error(), "B4_1000002") {
		t.Errorf("rechazo: %v", err)
	}
	message, written, err = Sincronizar(root, later, holder, []string{"2026"}, service([][]string{{"A", "B"}, {"D"}}))
	if err != nil || !written {
		t.Errorf("anotación cambiada: %s %v %v", message, written, err)
	}
	if folders, _ := filepath.Glob(filepath.Join(root, "originales/lroe/servicio/*")); len(folders) != 2 {
		t.Errorf("carpetas %v", folders)
	}
}

func TestSincronizarConservaUnCambioFiscalNoVisibleEnElResumenDelBien(t *testing.T) {
	root := t.TempDir()
	titular := Titular{Obligado: ane}
	consulta := []byte(consultaBienes)
	responder := func(xmlBien []byte) Envio {
		return func(cabecera string, peticion []byte) (Respuesta, error) {
			if strings.Contains(cabecera, `"apa":"3.1"`) {
				return Respuesta{Tipo: "Correcto", XML: xmlBien}, nil
			}
			return Respuesta{Tipo: "Correcto", XML: empty(peticion)}, nil
		}
	}
	if _, escrito, err := Sincronizar(root, now, titular, []string{"2024"}, responder(consulta)); err != nil || !escrito {
		t.Fatalf("primera consulta: escrito=%t, %v", escrito, err)
	}
	cambiada := []byte(strings.Replace(string(consulta), "</DatosBienAlta>", "<PorcentajeAfectacion>90.00</PorcentajeAfectacion></DatosBienAlta>", 1))
	if _, escrito, err := Sincronizar(root, now.Add(time.Minute), titular, []string{"2024"}, responder(cambiada)); err != nil || !escrito {
		t.Fatalf("un porcentaje distinto debe conservar una nueva consulta: escrito=%t, %v", escrito, err)
	}
}

func TestSincronizarGuardaElDestinoDeLaConsulta(t *testing.T) {
	holder := Titular{Obligado: lroe.Obligado{NIF: "79732487C"}}
	service := func(_ string, peticion []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: empty(peticion)}, nil
	}
	for _, caso := range []struct {
		nombre  string
		destino string
		usarEn  bool
	}{
		{"sandbox", ConsultaPruebas, true},
		{"produccion por defecto", Consulta, false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			root := t.TempDir()
			var err error
			if caso.usarEn {
				_, _, err = SincronizarEn(root, now, holder, []string{"2026"}, service, caso.destino)
			} else {
				_, _, err = Sincronizar(root, now, holder, []string{"2026"}, service)
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, "originales/lroe/servicio/2026-10-21T013000/consulta.json"))
			if err != nil {
				t.Fatal(err)
			}
			var stored struct {
				Servicio string `json:"servicio"`
			}
			if err := json.Unmarshal(data, &stored); err != nil || stored.Servicio != caso.destino {
				t.Fatalf("servicio guardado %q, esperado %q: %v", stored.Servicio, caso.destino, err)
			}
		})
	}
}

func TestSincronizarNoReutilizaUnaConsultaDeOtroDestino(t *testing.T) {
	root := t.TempDir()
	holder := Titular{Obligado: lroe.Obligado{NIF: "79732487C"}}
	service := func(_ string, peticion []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: empty(peticion)}, nil
	}
	if _, written, err := Sincronizar(root, now, holder, []string{"2026"}, service); err != nil || !written {
		t.Fatalf("primera consulta: escrita %v, %v", written, err)
	}
	if _, written, err := SincronizarEn(root, now.Add(time.Hour), holder, []string{"2026"}, service, ConsultaPruebas); err != nil || !written {
		t.Fatalf("consulta de pruebas con idénticos registros: escrita %v, %v", written, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "originales/lroe/servicio/2026-10-21T023000/consulta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		Servicio string `json:"servicio"`
	}
	if err := json.Unmarshal(data, &stored); err != nil || stored.Servicio != ConsultaPruebas {
		t.Fatalf("procedencia posterior: %q, %v", stored.Servicio, err)
	}
}

func TestSincronizarConservaConsultaIdenticaTrasIntentoReal(t *testing.T) {
	root := t.TempDir()
	holder := Titular{Obligado: lroe.Obligado{NIF: "79732487C"}}
	service := func(_ string, peticion []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: empty(peticion)}, nil
	}
	if _, written, err := SincronizarEn(root, now, holder, []string{"2026"}, service, Consulta); err != nil || !written {
		t.Fatalf("primera consulta: %v %v", written, err)
	}
	if _, written, err := SincronizarEn(root, now.Add(time.Hour), holder, []string{"2026"}, service, Consulta); err != nil || written {
		t.Fatalf("sin intento, deduplica: %v %v", written, err)
	}
	e := &Expediente{Version: 1, Nombre: "m00", Momento: now.Add(80 * time.Minute).Format(time.RFC3339), Obligado: holder.Obligado, Ejercicio: "2026", Subcapitulo: lroe.Gastos.Codigo, Operacion: lroe.Modificacion, Real: &Intento{Momento: now.Add(90 * time.Minute).Format(time.RFC3339), Tipo: tipoSinRespuesta}}
	folder := filepath.Join(root, CarpetaEnvios, "2026-10-21T025000-m00")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := archivos.WriteJSON(filepath.Join(folder, expedienteFile), e, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, written, err := SincronizarEn(root, now.Add(90*time.Minute), holder, []string{"2026"}, service, Consulta); err == nil || written {
		t.Fatalf("consulta no posterior al intento: %v %v", written, err)
	}
	if _, written, err := SincronizarEn(root, now.Add(2*time.Hour), holder, []string{"2026"}, service, Consulta); err != nil || !written {
		t.Fatalf("intento intermedio exige nueva consulta: %v %v", written, err)
	}
	if _, written, err := SincronizarEn(root, now.Add(3*time.Hour), holder, []string{"2026"}, service, Consulta); err != nil || written {
		t.Fatalf("sin otro intento, deduplica de nuevo: %v %v", written, err)
	}
	if err := os.WriteFile(filepath.Join(folder, expedienteFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SincronizarEn(root, now.Add(4*time.Hour), holder, []string{"2026"}, service, Consulta); err == nil {
		t.Fatal("ocultó ficha de intento ilegible")
	}
}

func TestSincronizarRechazaUnDestinoNoOficialAntesDeConsultar(t *testing.T) {
	called := false
	service := func(string, []byte) (Respuesta, error) {
		called = true
		return Respuesta{}, nil
	}
	_, written, err := SincronizarEn(t.TempDir(), now, Titular{}, []string{"2026"}, service, "https://ejemplo.test/consulta")
	if err == nil || written || called {
		t.Fatalf("destino no oficial: escrita %v, conector llamado %v, error %v", written, called, err)
	}
}

type timeoutDeRed struct{}

func (timeoutDeRed) Error() string   { return "deadline" }
func (timeoutDeRed) Timeout() bool   { return true }
func (timeoutDeRed) Temporary() bool { return true }

func TestUnEnvioSinRespuestaATiempoDaUnErrorPropio(t *testing.T) {
	if err := sinRespuesta(fmt.Errorf("Post: %w", timeoutDeRed{})); !errors.Is(err, ErrSinRespuesta) {
		t.Errorf("%v", err)
	}
	if err := sinRespuesta(errors.New("connection refused")); errors.Is(err, ErrSinRespuesta) || !strings.Contains(err.Error(), "sin respuesta del LROE") {
		t.Errorf("%v", err)
	}
}
