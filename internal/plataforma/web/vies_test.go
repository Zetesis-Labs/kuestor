package web

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

func TestElServidorPasaSuComprobadorVIESAlArbol(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	semillaConfiguracion(t, s, "datos/ejercicios/2026/lroe.json", `{"registros":[{"id":"compra-oficial-6","tipo":"gasto","fecha":"2026-05-12","numero":"F-1","estado_lroe":"Correcto","campos_origen":{"Tipo ID Emisor":"02-NIF-IVA","ID Emisor":"FR11123456782","Cod. país Emisor":"FR","Apellidos y Nombre o Razón Social Emisor":"PROVEEDOR FRANCES","Clave régimen de IVA 1":"09 - Adquisiciones intracomunitarias","Base imponible 1":"1.000,00 €","Importe total":"1.210,00 €","Cuota IVA soportada 1":"210,00 €","Cuota IVA deducible 1":"210,00 €"}}]}`)
	var consultados []string
	app := &Servidor{Acceso: s.acceso, Instancia: s.instancia, Trabajo: s.trabajo, Registro: log.New(io.Discard, "", 0),
		Regenerar: func(string) (int, error) { return 0, nil },
		Ahora:     func() time.Time { return time.Date(2026, 10, 22, 18, 0, 3, 0, time.UTC) },
		ComprobarVIES: func(_ context.Context, pais, numero string) (vies.Resultado, error) {
			consultados = append(consultados, pais+numero)
			return vies.Resultado{Pais: pais, NIFIVA: pais + numero, Estado: vies.Valido, ConsultadoEl: "2026-10-22T18:00:03Z", FechaRespuesta: "2026-10-22"}, nil
		}}
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	titular := clienteWeb(t, ts, s.correo)
	borrador, huellaLibro, huellaRevision, _ := leerVista349Web(t, titular, ts.URL)
	peticion, err := json.Marshal(map[string]any{"periodo": borrador.Periodo, "destino": "operador", "pais": "FR", "nif_iva": "FR11123456782", "huella_libro": huellaLibro, "huella_revision": huellaRevision})
	if err != nil {
		t.Fatal(err)
	}
	estado, cuerpo := pedirDeclaracion(t, titular, ts.URL, "/archivo/modelos/349/vies", http.MethodPost, peticion, "application/json")
	if estado != http.StatusOK {
		t.Fatalf("consulta VIES: %d %s", estado, cuerpo)
	}
	if len(consultados) != 1 || consultados[0] != "FR11123456782" {
		t.Fatalf("el comprobador inyectado recibió %v", consultados)
	}
}
