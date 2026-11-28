package servidor

import (
	"encoding/json"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPanelPreparaAltaBienSinEnviarYExigeMotivo(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-25T010000")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct{ codigo, raiz string }{{"3.1", "Alta"}, {"3.2", "Mejora"}, {"3.3", "Baja"}, {"3.4", "Regularizacion"}} {
		contenido := fmt.Sprintf(`<r:LROEPF140Bienes%sConsultaRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>%s</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>12345678Z</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:LROEPF140Bienes%sConsultaRespuesta>`, s.raiz, s.codigo, s.raiz)
		if err := os.WriteFile(filepath.Join(folder, "140-2024-"+s.codigo+"-p1.xml"), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for n, c := range map[string]string{"titular.json": `{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"}}`, "certificado.p12": "certificado de prueba"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0600); err != nil {
			t.Fatal(err)
		}
	}
	llamadas := 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { return nil }, connectTo: func(_, _, _ string) (lroeapi.Envio, error) { llamadas++; return nil, nil }}
	h := handlerWith(root, func() time.Time { return time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC) }, defaultImport, config)
	r := get(h, "/archivo/lroe/bienes/2024")
	if r.Code != http.StatusOK {
		t.Fatalf("revisión: %d %s", r.Code, r.Body)
	}
	var rev struct {
		Campos      map[string][]lroeapi.CampoBien
		Anotaciones []lroeapi.AnotacionBien
	}
	if err := json.Unmarshal(r.Body.Bytes(), &rev); err != nil || len(rev.Campos) != 4 || len(rev.Anotaciones) != 0 {
		t.Fatalf("catálogo: %s %v", r.Body, err)
	}
	pedido := `{"tipo":"bien","nombre":"equipo","ejercicio":"2024","subcapitulo":"3.1","operacion":"A00","nota":"Factura y afectación revisadas","campos":{"ReferenciaBien":"EQUIPO","FechaOperacion":"2024-11-01","Titulo":"P","TipoBien":"I","DatosBien/Otro/DescripcionAdicional":"Equipo informático","Epigrafe":"276300"}}`
	if sinMotivo := postPanelJSON(h, "/archivo/lroe/preparar", strings.Replace(pedido, "Factura y afectación revisadas", "", 1)); sinMotivo.Code != http.StatusBadRequest {
		t.Fatalf("sin motivo: %d", sinMotivo.Code)
	}
	r = postPanelJSON(h, "/archivo/lroe/preparar", pedido)
	if r.Code != http.StatusOK {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	var salida struct {
		Semillas   []prepareResult
		Expediente prepareResult
	}
	if err := json.Unmarshal(r.Body.Bytes(), &salida); err != nil {
		t.Fatal(err)
	}
	if salida.Expediente.Subcapitulo != "3.1" || len(salida.Semillas) != 0 || llamadas != 0 {
		t.Fatalf("preparación: %+v llamadas%d", salida, llamadas)
	}
}
