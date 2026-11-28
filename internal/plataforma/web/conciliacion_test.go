package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

func TestConciliacionPersisteTrasFalloDeS3YReinicioSinVolverAPresentar(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	consulta, err := os.ReadFile("../../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	var reloj, consultadas atomic.Int64
	servidor := func() *httptest.Server {
		app := &Servidor{Acceso: s.acceso, Instancia: s.instancia, Trabajo: s.trabajo, Registro: log.New(io.Discard, "", 0), Regenerar: func(string) (int, error) { return 0, nil },
			Ahora: func() time.Time {
				return time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC).Add(time.Duration(reloj.Add(1)) * time.Second)
			},
			ConectarLROE: func(_, clave, destino string) (lroeapi.Envio, error) {
				if clave != "clave-local" {
					return nil, errors.New("clave no válida")
				}
				switch destino {
				case lroeapi.Presentacion:
					return func(string, []byte) (lroeapi.Respuesta, error) {
						s.llamadas.Add(1)
						return lroeapi.Respuesta{}, lroeapi.ErrSinRespuesta
					}, nil
				case lroeapi.Consulta:
					return func(string, []byte) (lroeapi.Respuesta, error) {
						consultadas.Add(1)
						return lroeapi.Respuesta{Tipo: "Correcto", XML: consulta}, nil
					}, nil
				default:
					return nil, errors.New("destino no previsto")
				}
			}}
		ts := httptest.NewServer(app.Handler())
		t.Cleanup(ts.Close)
		return ts
	}
	colaborador, err := s.acceso.CrearUsuario(context.Background(), "colaborador-conciliacion@ejemplo.test", "Colaborador", "clave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.base.Consultas.CrearPertenencia(context.Background(), consultas.CrearPertenenciaParams{UsuarioID: colaborador.ID, ObligadoID: s.obligado, Rol: "colaborador"}); err != nil {
		t.Fatal(err)
	}
	primero := servidor()
	cliente := clienteWeb(t, primero, s.correo)
	if estado, cuerpo := subirEntrada(t, cliente, primero, "inventarios/importaciones.json", `{"version":1,"importaciones":[{"fecha":"2026-10-25","archivos":[]}]}`); estado != http.StatusOK {
		t.Fatalf("inventario: %d %s", estado, cuerpo)
	}
	if estado := peticionWeb(t, cliente, primero, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusGatewayTimeout {
		t.Fatalf("pérdida de acuse: %d", estado)
	}
	ruta := "/archivo/lroe/conciliar"
	for _, correo := range []string{s.lector, "colaborador-conciliacion@ejemplo.test"} {
		if estado := peticionWeb(t, clienteWeb(t, primero, correo), primero, http.MethodPost, ruta, s.envio()); estado != http.StatusForbidden {
			t.Fatalf("permiso %s: %d", correo, estado)
		}
	}
	if consultadas.Load() != 0 {
		t.Fatal("un usuario sin permiso consultó Hacienda")
	}
	s.almacen.fallar.Store(true)
	if estado := peticionWeb(t, cliente, primero, http.MethodPost, ruta, s.envio()); estado != http.StatusInternalServerError {
		t.Fatalf("fallo S3: %d", estado)
	}
	if estado := peticionWeb(t, cliente, primero, http.MethodPost, ruta, s.envio()); estado != http.StatusOK {
		t.Fatalf("reintentar solo consulta: %d", estado)
	}
	primero.Close()
	s.trabajo = t.TempDir()
	segundo := servidor()
	cliente = clienteWeb(t, segundo, s.correo)
	respuesta, err := cliente.Get(segundo.URL + "/archivo/lroe/envio/" + strings.TrimPrefix(s.carpeta, lroeapi.CarpetaEnvios+"/"))
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	var expediente lroeapi.Expediente
	if err := json.NewDecoder(respuesta.Body).Decode(&expediente); err != nil {
		t.Fatal(err)
	}
	if respuesta.StatusCode != http.StatusOK || expediente.Estado != "confirmado_por_consulta" || len(expediente.Conciliaciones) != 2 || expediente.Real.Tipo != "SinRespuesta" || expediente.Real.Presentacion.Fecha != "" {
		t.Fatalf("no se recuperó la evidencia: %+v", expediente)
	}
	for _, hecho := range expediente.Conciliaciones {
		for _, pagina := range hecho.Consultas {
			r, err := cliente.Get(segundo.URL + "/archivo/" + s.carpeta + "/" + pagina)
			if err != nil {
				t.Fatal(err)
			}
			contenido, err := io.ReadAll(r.Body)
			r.Body.Close()
			if err != nil || r.StatusCode != http.StatusOK || !strings.Contains(string(contenido), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>") {
				t.Fatalf("evidencia no recuperada: %d %v", r.StatusCode, err)
			}
		}
	}
	if estado := peticionWeb(t, cliente, segundo, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusConflict {
		t.Fatal(fmt.Sprintf("reenviar tras reinicio: %d", estado))
	}
	if s.llamadas.Load() != 1 || consultadas.Load() != 2 {
		t.Fatalf("presentaciones=%d consultas=%d", s.llamadas.Load(), consultadas.Load())
	}
}
