package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func consultaComo(peticion []byte) []byte {
	body := string(peticion)
	gastos := body[strings.Index(body, "<Gastos>") : strings.Index(body, "</Gastos>")+len("</Gastos>")]
	gastos = strings.ReplaceAll(gastos, "<Gasto>", "<Gasto><DatosGasto>")
	gastos = strings.ReplaceAll(gastos, "</Gasto>", "</DatosGasto><DatosPresentacion><FechaPresentacionAlta>22-10-2026 18:00:00</FechaPresentacionAlta>"+
		"<NIFPresentadorUltModificacion>12345678Z</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-10-2026 18:00:00</FechaPresentacionUltModificacion>"+
		"<ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>")
	return []byte(`<r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x"><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta>` +
		`<ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros>` +
		`<NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta>` + gastos + `</r:LROEPF140GastosConFacturaConsultaRespuesta>`)
}

const respuestaTienda = `<r:LROEPF140GastosConFacturaAltaModifRespuesta xmlns:r="x"><DatosPresentacion><FechaPresentacion>22-10-2026 18:00:00</FechaPresentacion>` +
	`<NIFPresentador>12345678Z</NIFPresentador></DatosPresentacion><Registros><Registro><IDGasto><SerieFactura>2024</SerieFactura><NumFactura>4729</NumFactura>` +
	`<FechaExpedicionFactura>20-10-2024</FechaExpedicionFactura><EmisorFacturaRecibida><NIF>B00000002</NIF></EmisorFacturaRecibida></IDGasto>` +
	`<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140GastosConFacturaAltaModifRespuesta>`

func TestElPanelEnsayaEnPruebasYSoloEnviaAlRealSiNadieTocoLasFacturas(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	base, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-22T142654")
	os.MkdirAll(folder, 0o755)
	os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), base, 0o644)
	os.WriteFile(filepath.Join(dir, "titular.json"), []byte(`{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"},"sujeto":"x","emisor":"x","caduca":"2027-01-01","sha256":"x","guardado":"x"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "certificado.p12"), []byte("p12"), 0o600)
	now := time.Date(2026, 10, 22, 18, 0, 0, 0, time.UTC)
	ana := lroe.Obligado{NIF: "12345678Z", Nombre: "ANA", Apellido1: "PRUEBA", Apellido2: "GOMEZ"}
	ajustes := lroeapi.Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{{Clave: "2.1|B00000002|2024|4729|2024-10-20",
		Lineas: []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"CuotaIVADeducible": "10.13"}}}}}}
	semilla, err := lroeapi.PrepararGastos(root, now, "gastos-2024-semilla", ana, ajustes, lroe.Alta)
	if err != nil {
		t.Skip(err)
	}
	modificacion, err := lroeapi.PrepararGastos(root, now.Add(time.Second), "gastos-2024", ana, ajustes, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	peticion, _ := os.ReadFile(filepath.Join(root, modificacion.Carpeta(), "peticion.xml"))

	anotado := base
	var urls []string
	config := lroeConfig{
		dir: func() (string, error) { return dir, nil },
		connectTo: func(_ string, password, url string) (lroeapi.Envio, error) {
			return func(cabecera string, request []byte) (lroeapi.Respuesta, error) {
				urls = append(urls, url)
				switch {
				case url == lroeapi.ConsultaPruebas:
					return lroeapi.Respuesta{Tipo: "Correcto", XML: consultaComo(peticion)}, nil
				case url == lroeapi.Consulta && strings.Contains(string(request), "GastosConFacturaConsulta") && strings.Contains(cabecera, `"ejer":"2024"`):
					return lroeapi.Respuesta{Tipo: "Correcto", XML: anotado}, nil
				case url == lroeapi.Consulta:
					name := strings.Replace(strings.SplitN(strings.SplitN(string(request), ":", 3)[1], " ", 2)[0], "Peticion", "Respuesta", 1)
					return lroeapi.Respuesta{Tipo: "Correcto", XML: []byte(strings.ReplaceAll(emptyAnswer, "LROEPF140GastosConFacturaConsultaRespuesta", name))}, nil
				}
				anotado = consultaComo(peticion)
				return lroeapi.Respuesta{Tipo: "Correcto", XML: []byte(respuestaTienda)}, nil
			}, nil
		},
		regenerar: func(string) error { return nil },
		run:       func(string) (string, error) { return "Importación registrada.", nil },
	}
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)
	send := func(carpeta string, pruebas bool) (int, sendResult, string) {
		body := `{"carpeta":"` + carpeta + `","pruebas":` + map[bool]string{true: "true", false: "false"}[pruebas] + `,"contrasena":"secreta"}`
		response := postPanelJSON(handler, "/archivo/lroe/enviar", body)
		var result sendResult
		json.Unmarshal(response.Body.Bytes(), &result)
		return response.Code, result, response.Body.String()
	}

	if code, _, body := send(semilla.Carpeta(), false); code != http.StatusConflict || !strings.Contains(body, "semilla") {
		t.Errorf("la semilla no va al real: %d %s", code, body)
	}
	if code, result, body := send(modificacion.Carpeta(), true); code != http.StatusOK || !strings.HasPrefix(result.Verificacion, "verificado") {
		t.Errorf("ensayo en pruebas: %d %s", code, body)
	}
	saved, _ := lroeapi.LeerExpediente(root, modificacion.Carpeta())
	if saved.Pruebas == nil || saved.Pruebas.Verificacion == nil || len(saved.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Errorf("verificación de pruebas guardada: %+v", saved.Pruebas)
	}

	anotado = consultaComo(peticion)
	if code, _, body := send(modificacion.Carpeta(), false); code != http.StatusConflict || !strings.Contains(body, "cambiaron en el LROE") {
		t.Errorf("si alguien tocó la factura no se envía: %d %s", code, body)
	}
	anotado = base
	code, result, body := send(modificacion.Carpeta(), false)
	if code != http.StatusOK || result.Estado != "enviado" || !strings.HasPrefix(result.Verificacion, "verificado") {
		t.Fatalf("envío real: %d %s", code, body)
	}
	if strings.Count(strings.Join(urls, " "), lroeapi.Presentacion+" ") != 1 {
		t.Errorf("un solo envío real: %v", urls)
	}
	saved, _ = lroeapi.LeerExpediente(root, modificacion.Carpeta())
	if saved.Real == nil || saved.Real.Verificacion == nil || len(saved.Real.Verificacion.Discrepancias) != 0 {
		t.Errorf("verificación del real guardada: %+v", saved.Real)
	}
	ficha := get(handler, "/archivo/lroe/envio/"+filepath.Base(modificacion.Carpeta()))
	var leida lroeapi.Expediente
	if err := json.Unmarshal(ficha.Body.Bytes(), &leida); ficha.Code != http.StatusOK || err != nil || leida.Estado != "enviado" ||
		leida.Real == nil || leida.Real.Verificacion == nil || leida.Pruebas == nil || leida.Pruebas.Verificacion == nil {
		t.Errorf("expediente con sus hechos: %d %s", ficha.Code, ficha.Body)
	}
	if ficha := get(handler, "/archivo/lroe/envio/no-existe"); ficha.Code != http.StatusNotFound || strings.Contains(ficha.Body.String(), root) {
		t.Errorf("expediente que no existe: %d %s", ficha.Code, ficha.Body)
	}
}
