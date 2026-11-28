package demo

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

type vigilante struct{ llamadas atomic.Int32 }

func (v *vigilante) RoundTrip(*http.Request) (*http.Response, error) {
	v.llamadas.Add(1)
	return nil, http.ErrNotSupported
}

func nuevoEntorno(t *testing.T) *Entorno {
	t.Helper()
	if !Configurado() {
		t.Skip("requiere PostgreSQL y S3 de pruebas")
	}
	e, err := Nuevo("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := e.Cerrar(); err != nil {
			t.Error(err)
		}
	})
	return e
}

func leerJSON(t *testing.T, c *Cliente, ruta string, destino any) {
	t.Helper()
	r, err := c.Get(ruta)
	if err != nil || r.Estado != http.StatusOK {
		t.Fatalf("GET %s: %v %s", ruta, err, r)
	}
	if destino != nil {
		if err := json.Unmarshal(r.Cuerpo, destino); err != nil {
			t.Fatalf("GET %s: %v", ruta, err)
		}
	}
}

func TestLaInstanciaDeDemostracionEstaViva(t *testing.T) {
	e := nuevoEntorno(t)
	titular, err := e.Titular()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("salud", func(t *testing.T) {
		sin, err := Entrar(e.Handler(), CorreoTitular, Contrasena)
		if err != nil {
			t.Fatal(err)
		}
		sin.cookie = nil
		leerJSON(t, sin, "/salud", nil)
	})

	t.Run("certificado del titular inventado", func(t *testing.T) {
		var estado struct {
			Certificado struct {
				Obligado struct{ NIF, Nombre, Apellido1, Apellido2 string }
			}
		}
		leerJSON(t, titular, "/archivo/lroe/certificado", &estado)
		o := estado.Certificado.Obligado
		if o.NIF != "00000000T" || o.Nombre != "Ane" || o.Apellido1 != "Etxebarria" || o.Apellido2 != "Ejemplo" {
			t.Fatalf("titular %+v", o)
		}
		var guardada struct{ Guardada bool }
		leerJSON(t, titular, "/archivo/lroe/contrasena", &guardada)
		if !guardada.Guardada {
			t.Fatal("la contraseña del certificado no está guardada")
		}
	})

	t.Run("libro sembrado", func(t *testing.T) {
		cuenta := func(ejercicio string) map[string]int {
			var libro struct {
				Registros []struct{ Tipo string }
			}
			leerJSON(t, titular, "/archivo/datos/ejercicios/"+ejercicio+"/lroe.json", &libro)
			tipos := map[string]int{}
			for _, r := range libro.Registros {
				tipos[r.Tipo]++
			}
			return tipos
		}
		esperado := map[string]map[string]int{
			"2025": {"ingreso": 24, "gasto": 54, "bien": 2},
			"2026": {"ingreso": 19, "gasto": 47, "bien": 3},
		}
		for ejercicio, cuentas := range esperado {
			tipos := cuenta(ejercicio)
			for tipo, n := range cuentas {
				if tipos[tipo] != n {
					t.Errorf("libro de %s: %d anotaciones de %s y se esperaban %d", ejercicio, tipos[tipo], tipo, n)
				}
			}
		}
		var libro struct {
			Registros []struct {
				Tipo, Serie, Numero string
			}
		}
		leerJSON(t, titular, "/archivo/datos/ejercicios/2026/lroe.json", &libro)
		visto := map[string]bool{}
		for _, r := range libro.Registros {
			visto[r.Serie+"/"+r.Numero] = true
		}
		for _, clave := range []string{"F2026/001", "F2026/015"} {
			if !visto[clave] {
				t.Errorf("falta la factura emitida %s del libro de 2026", clave)
			}
		}
	})

	t.Run("envios en cada estado", func(t *testing.T) {
		var lista struct {
			Envios []struct {
				Nombre, Subcapitulo, Operacion, Estado string
				SoloPruebas                            bool `json:"solo_pruebas"`
				Pruebas, Real                          *string
				EnsayoValido                           string `json:"ensayo_valido"`
				Registros                              int
			}
		}
		leerJSON(t, titular, "/archivo/datos/lroe-envios.json", &lista)
		var enviado, ensayado, soloPreparado, rechazado, retirado, sinFactura, modificacion, anulacion, bien, lote bool
		for _, x := range lista.Envios {
			if x.SoloPruebas {
				continue
			}
			real := x.Real != nil && *x.Real == "Correcto"
			switch {
			case x.Estado == "retirado":
				retirado = true
			case real && x.Estado == "enviado":
				enviado = true
			case x.Estado == "preparado" && x.Pruebas != nil && *x.Pruebas == "Incorrecto":
				rechazado = true
			case x.Estado == "preparado" && x.EnsayoValido != "":
				ensayado = true
			case x.Estado == "preparado" && x.Pruebas == nil:
				soloPreparado = true
			}
			sinFactura = sinFactura || (x.Subcapitulo == "2.2" && real)
			modificacion = modificacion || (x.Subcapitulo == "2.1" && x.Operacion == "M00" && real)
			anulacion = anulacion || (x.Subcapitulo == "2.1" && x.Operacion == "AN0" && real)
			bien = bien || (x.Subcapitulo == "3.1" && real)
			lote = lote || (strings.HasPrefix(x.Nombre, "lote-") && x.Registros > 1 && real)
		}
		for nombre, hay := range map[string]bool{"enviado": enviado, "ensayado": ensayado, "solo preparado": soloPreparado, "rechazado en pruebas": rechazado, "retirado": retirado,
			"gasto sin factura": sinFactura, "modificación": modificacion, "anulación": anulacion, "bien": bien, "lote": lote} {
			if !hay {
				t.Errorf("falta un envío %s", nombre)
			}
		}
	})

	t.Run("ajustes, gastos sin factura y bienes", func(t *testing.T) {
		var ajustes struct {
			Facturas []struct{ Estado string }
		}
		leerJSON(t, titular, "/archivo/lroe/ajustes/2026", &ajustes)
		estados := map[string]int{}
		for _, f := range ajustes.Facturas {
			estados[f.Estado]++
		}
		if estados["pendiente"] != 1 || estados["aplicado"] != 4 {
			t.Errorf("ajustes por estado: %v", estados)
		}
		leerJSON(t, titular, "/archivo/lroe/gastos-sin-factura/2026", nil)
		leerJSON(t, titular, "/archivo/lroe/bienes/2026", nil)
	})

	t.Run("operación del 349 de octubre con VIES y ROI", func(t *testing.T) {
		var v struct {
			Declaracion struct {
				Operaciones []struct {
					Operador struct{ Pais, NIF, Nombre string }
					Clave    string
					Base     int64
				}
				Totales struct{ NumeroOperaciones, BaseOperaciones int64 }
			}
			Incidencias []struct{ Codigo string }          `json:"incidencias_modelo"`
			VIES        map[string]struct{ Estado string } `json:"verificaciones_vies"`
			ROI         struct {
				Estado       string
				ComprobadoEl string `json:"comprobado_el"`
				Fuente       string
			} `json:"revision_roi"`
			Paquete bool `json:"paquete_disponible"`
			PDF     bool `json:"pdf_disponible"`
		}
		leerJSON(t, titular, "/archivo/modelos/349?ejercicio=2026&periodo=10", &v)
		ops := v.Declaracion.Operaciones
		if len(ops) != 1 || ops[0].Operador.Pais != "DE" || ops[0].Operador.NIF != "111111117" || ops[0].Clave != "S" || ops[0].Base != 180000 || v.Declaracion.Totales.BaseOperaciones != 180000 {
			t.Errorf("operaciones del 349: %+v", v.Declaracion)
		}
		if len(v.Incidencias) != 0 || !v.Paquete || !v.PDF {
			t.Errorf("el 349 no está listo: %+v", v)
		}
		if v.VIES[beispiel.id].Estado != "valido" || v.VIES["ES"+Obligada.NIF].Estado != "valido" {
			t.Errorf("VIES: %+v", v.VIES)
		}
		if v.ROI.Estado != "inscrito" || v.ROI.ComprobadoEl == "" || v.ROI.Fuente == "" {
			t.Errorf("ROI: %+v", v.ROI)
		}
		var vista struct {
			HuellaLibro    string          `json:"huella_libro"`
			HuellaRevision string          `json:"huella_revision"`
			DatosModelo    json.RawMessage `json:"datos_modelo"`
		}
		leerJSON(t, titular, "/archivo/modelos/349?ejercicio=2026&periodo=10", &vista)
		r, err := titular.PostJSON("/archivo/modelos/349/exportar", map[string]any{"periodo": map[string]any{"ejercicio": 2026, "codigo": "10", "declaracion_no_presentada": true},
			"huella_libro": vista.HuellaLibro, "huella_revision": vista.HuellaRevision, "declarante": map[string]string{"telefono": "944000000", "contacto": "ANE ETXEBARRIA"}, "datos_modelo": vista.DatosModelo})
		if err != nil || r.Estado != http.StatusOK || len(r.Cuerpo) == 0 {
			t.Errorf("descarga del 349: %v %.200s", err, r)
		}
	})

	t.Run("borradores oficiales del 303", func(t *testing.T) {
		var tercero, segundo struct {
			Estado        string
			IDSolicitud   string `json:"id_solicitud"`
			Comparaciones []struct{ Casilla, Estado string }
		}
		leerJSON(t, titular, "/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=3T", &tercero)
		leerJSON(t, titular, "/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=2T", &segundo)
		if tercero.Estado != "recogido" {
			t.Fatalf("3T: %+v", tercero)
		}
		cuenta := map[string]int{}
		for _, c := range tercero.Comparaciones {
			cuenta[c.Estado]++
		}
		if cuenta["difiere"] != 1 || cuenta["coincide"] < 5 {
			t.Errorf("comparaciones del 3T: %v", cuenta)
		}
		if segundo.Estado != "pendiente" || segundo.IDSolicitud == "" || len(segundo.Comparaciones) != 0 {
			t.Errorf("2T: %+v", segundo)
		}
	})

	t.Run("declaraciones preparadas y presentadas", func(t *testing.T) {
		type version struct {
			Estado struct {
				Estado string
				Pago   struct{ Estado string }
			}
			Documentos []struct{ Nombre string }
		}
		detalle := func(periodo string) []version {
			var d struct{ Versiones []version }
			leerJSON(t, titular, "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo="+periodo, &d)
			return d.Versiones
		}
		if v := detalle("3T"); len(v) < 1 || len(v[0].Documentos) < 3 || v[0].Estado.Estado != "preparado" {
			t.Errorf("303 3T: %+v", v)
		}
		if v := detalle("1T"); len(v) != 1 || v[0].Estado.Estado != "verificado" || v[0].Estado.Pago.Estado != "pagado" {
			t.Errorf("303 1T: %+v", v)
		}
		if v := detalle("2T"); len(v) != 1 || v[0].Estado.Estado != "presentado_pendiente" {
			t.Errorf("303 2T: %+v", v)
		}
		var anual struct {
			Datos struct{ Fuente string }
		}
		leerJSON(t, titular, "/archivo/modelos/iva?modelo=390&ejercicio=2026&periodo=ANUAL", &anual)
		if anual.Datos.Fuente != fuenteCensal {
			t.Errorf("datos del 390: %+v", anual)
		}
	})

	t.Run("recibidas del guion con su PDF", func(t *testing.T) {
		var libro struct {
			Registros []struct {
				Numero     string
				Documentos []struct{ Fuente string } `json:"documentos_originales"`
			}
		}
		leerJSON(t, titular, "/archivo/datos/ejercicios/2026/lroe.json", &libro)
		for _, r := range libro.Registros {
			if r.Numero == "P-26-0231" && len(r.Documentos) == 0 {
				t.Error("la recibida enviada no muestra su PDF")
			}
		}
		var lista struct {
			Facturas []struct{ Ruta string }
		}
		leerJSON(t, titular, "/archivo/lroe/recibidas", &lista)
		if len(lista.Facturas) < 5 {
			t.Fatalf("recibidas del guion: %d", len(lista.Facturas))
		}
		_, sinLector := exec.LookPath("pdftotext")
		for _, f := range lista.Facturas {
			r, err := titular.Get("/archivo/" + f.Ruta)
			if err != nil || r.Estado != http.StatusOK || !bytes.HasPrefix(r.Cuerpo, []byte("%PDF-")) {
				t.Errorf("PDF %s: %v %d", f.Ruta, err, r.Estado)
				continue
			}
			if sinLector != nil {
				continue
			}
			fichero := t.TempDir() + "/factura.pdf"
			if err := os.WriteFile(fichero, r.Cuerpo, 0o600); err != nil {
				t.Fatal(err)
			}
			texto, err := exec.Command("pdftotext", "-layout", fichero, "-").Output()
			if err != nil || !strings.Contains(string(texto), "FACTURA") || !strings.Contains(string(texto), leyenda) || !strings.Contains(string(texto), "Total:") {
				t.Errorf("pdftotext de %s: %v %q", f.Ruta, err, texto)
			}
		}
	})

	t.Run("el usuario de lectura no escribe", func(t *testing.T) {
		lectura, err := e.Lectura()
		if err != nil {
			t.Fatal(err)
		}
		leerJSON(t, lectura, "/archivo/datos/lroe-envios.json", nil)
		r, err := lectura.PostJSON("/archivo/lroe/retirar", map[string]string{"carpeta": "x", "motivo": "y"})
		if err != nil || r.Estado != http.StatusForbidden {
			t.Fatalf("escritura de lectura: %v %s", err, r)
		}
	})

	t.Run("expedientes cerrados", func(t *testing.T) {
		var lista struct {
			Expedientes []struct{ Estado, Decision string }
		}
		leerJSON(t, titular, "/archivo/expedientes", &lista)
		for _, x := range lista.Expedientes {
			if x.Estado == "vencido" {
				t.Errorf("queda un expediente vencido sin cerrar")
			}
		}
	})
}

func TestLaDemostracionNoSaleALaRed(t *testing.T) {
	if !Configurado() {
		t.Skip("requiere PostgreSQL y S3 de pruebas")
	}
	v := &vigilante{}
	anterior, anteriorCliente := http.DefaultTransport, http.DefaultClient.Transport
	http.DefaultTransport, http.DefaultClient.Transport = v, v
	defer func() { http.DefaultTransport, http.DefaultClient.Transport = anterior, anteriorCliente }()
	e, err := Nuevo("")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := e.Cerrar(); err != nil {
			t.Error(err)
		}
	}()
	titular, err := e.Titular()
	if err != nil {
		t.Fatal(err)
	}
	leerJSON(t, titular, "/archivo/lroe/pendientes", nil)
	var vista struct {
		HuellaLibro    string `json:"huella_libro"`
		HuellaRevision string `json:"huella_revision"`
	}
	leerJSON(t, titular, "/archivo/modelos/349?ejercicio=2026&periodo=10", &vista)
	r, err := titular.PostJSON("/archivo/modelos/349/vies", map[string]any{"periodo": map[string]any{"ejercicio": 2026, "codigo": "10", "declaracion_no_presentada": true},
		"destino": "operador", "pais": "DE", "nif_iva": beispiel.id, "huella_libro": vista.HuellaLibro, "huella_revision": vista.HuellaRevision})
	if _, err = comprobar("VIES", r, err); err != nil {
		t.Fatal(err)
	}
	r, err = titular.PostJSON("/archivo/iva/borrador/recoger", map[string]string{"modelo": "303", "ejercicio": "2026", "periodo": "2T", "id_solicitud": "48201", "contrasena": contrasenaCert})
	if _, err = comprobar("recogida del borrador del 2T", r, err); err != nil {
		t.Fatal(err)
	}
	if n := v.llamadas.Load(); n != 0 {
		t.Fatalf("la demostración abrió %d conexiones por el transporte por defecto", n)
	}
}

func TestLaSiembraNoSustituyeTextoDeLasPeticiones(t *testing.T) {
	fuente, err := os.ReadFile("libro.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{"bytes.", "ReplaceAll", "SembrarPeticion", "referenciasLargas"} {
		if strings.Contains(string(fuente), prohibido) {
			t.Errorf("libro.go sustituye texto o siembra peticiones a mano: %s", prohibido)
		}
	}
}

func TestTodasLasAnotacionesSembradasSonValidasParaElProducto(t *testing.T) {
	for _, ejercicio := range ejerciciosDelLibro {
		anyo := strconv.Itoa(ejercicio)
		for _, hasta := range []int{12, 10} {
			for _, f := range recibidas(ejercicio, hasta) {
				if _, _, err := lroe.EscribirAltaGastos(Obligada, anyo, []lroe.FacturaRecibida{f}); err != nil {
					t.Errorf("recibida %s: %v", f.Numero, err)
				}
			}
			for _, b := range bienes(ejercicio, hasta) {
				if _, err := lroe.EscribirAltaBienes(Obligada, anyo, []lroe.AltaBien{b}); err != nil {
					t.Errorf("bien %s: %v", b.Referencia, err)
				}
				if len(b.Referencia) > 10 {
					t.Errorf("referencia de bien demasiado larga: %s", b.Referencia)
				}
			}
			for _, g := range cuotasAutonomos(ejercicio, hasta) {
				if _, err := lroe.EscribirGastosSinFactura(Obligada, anyo, lroe.Alta, []lroe.GastoSinFactura{g}); err != nil {
					t.Errorf("cuota %s: %v", g.FechaOperacion, err)
				}
			}
		}
	}
}

func TestLosAlquileresSembradosSeAjustanYSeAnulanComoCualquierOtraFactura(t *testing.T) {
	e := nuevoEntorno(t)
	titular, err := e.Titular()
	if err != nil {
		t.Fatal(err)
	}
	g := &guion{e: e, c: titular}
	facturas, err := g.facturasDelDosUno()
	if err != nil {
		t.Fatal(err)
	}
	alquiler, anulable := facturas["C-2602"], facturas["C-2603"]
	if alquiler.Clave == "" || anulable.Clave == "" {
		t.Fatalf("faltan los alquileres del libro: %q %q", alquiler.Clave, anulable.Clave)
	}
	r, err := titular.PostJSON("/archivo/lroe/ajustes/2026", map[string]any{"clave": alquiler.Clave, "nota": "Parte del puesto no se usa.",
		"lineas": []map[string]any{{"linea": 1, "campos": map[string]string{"ImporteGastoIRPF": "100.00"}}}})
	if _, err = comprobar("ajuste de un alquiler", r, err); err != nil {
		t.Fatal(err)
	}
	p, err := g.preparar("modificación de un alquiler", map[string]any{"tipo": "ajustes", "nombre": "ajuste-alquiler", "ejercicio": "2026"})
	if err != nil {
		t.Fatal(err)
	}
	if err = g.ensayar("modificación de un alquiler", p); err != nil {
		t.Fatal(err)
	}
	p, err = g.preparar("anulación de un alquiler", map[string]any{"tipo": "anulacion_2_1", "nombre": "anulacion-alquiler", "ejercicio": "2026", "clave": anulable.Clave, "huella": anulable.Huella, "nota": "Factura duplicada."})
	if err != nil {
		t.Fatal(err)
	}
	if err = g.ensayar("anulación de un alquiler", p); err != nil {
		t.Fatal(err)
	}
}

var nonceDeRecogida = regexp.MustCompile(`-[0-9a-f]{16}/`)

func TestDosArranquesConElMismoDiaDanLasMismasRespuestas(t *testing.T) {
	rutas := []string{"/archivo/expedientes", "/archivo/calendario", "/archivo/cola", "/archivo/datos/lroe-envios.json", "/archivo/datos/ejercicios/2026/iva.json",
		"/archivo/datos/ejercicios/2026/lroe.json", "/archivo/datos/ejercicios/2025/lroe.json", "/archivo/modelos/349?ejercicio=2026&periodo=10",
		"/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=3T", "/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=2T", "/archivo/lroe/recibidas",
		"/archivo/lroe/ajustes/2026", "/acceso/sesion"}
	leer := func() map[string]string {
		e := nuevoEntorno(t)
		titular, err := e.Titular()
		if err != nil {
			t.Fatal(err)
		}
		salida := map[string]string{}
		for _, ruta := range rutas {
			r, err := titular.Get(ruta)
			if err != nil || r.Estado != http.StatusOK {
				t.Fatalf("GET %s: %v %.200s", ruta, err, r)
			}
			salida[ruta] = nonceDeRecogida.ReplaceAllString(string(r.Cuerpo), "-NONCE/")
		}
		return salida
	}
	primero, segundo := leer(), leer()
	for _, ruta := range rutas {
		if primero[ruta] != segundo[ruta] {
			i := 0
			for i < len(primero[ruta]) && i < len(segundo[ruta]) && primero[ruta][i] == segundo[ruta][i] {
				i++
			}
			fin := func(s string) string { return s[max(0, i-60):min(len(s), i+60)] }
			t.Errorf("%s cambia entre arranques en %d: %q frente a %q", ruta, i, fin(primero[ruta]), fin(segundo[ruta]))
		}
	}
}
