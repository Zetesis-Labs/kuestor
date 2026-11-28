package ivaborrador

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
)

type transporte func(*http.Request) (*http.Response, error)

func (f transporte) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func respuesta(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

var periodo = borradoriva.Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "3T"}
var persona = borradoriva.Persona{NIF: "12345678Z", NombreRazonSocial: "ANA", Apellido1: "PRUEBA"}
var momento = time.Date(2026, 10, 15, 10, 0, 0, 0, time.UTC)

func TestSolicitudPerdidaNoSeRepiteNiTrasReinicio(t *testing.T) {
	root := t.TempDir()
	calls := 0
	s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(r *http.Request) (*http.Response, error) {
		calls++
		paths, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "solicitud.json"))
		if len(paths) != 1 {
			t.Fatal("no existe intención antes de la red")
		}
		return nil, errors.New("timeout")
	})}}
	state, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{})
	if err != nil || state.Estado != "sin_respuesta" {
		t.Fatalf("%+v %v", state, err)
	}
	s.Ahora = func() time.Time { return momento.Add(24 * time.Hour) }
	if _, err = s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err == nil {
		t.Fatal("repite solicitud incierta")
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
func TestSolicitudPendienteConservaRespuestaOriginalYRechazaOtroId(t *testing.T) {
	root := t.TempDir()
	calls := 0
	raw := `{"schema":"https://www.bizkaia.eus/solicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`
	s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method == "POST" {
			return respuesta(200, raw), nil
		}
		return respuesta(400, `{"errorCode":"B3_00016","descripcionCastellano":"No generado","descripcionEuskera":""}`), nil
	})}}
	state, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{})
	if err != nil || state.Estado != "pendiente" || state.IDSolicitud != "312" {
		t.Fatalf("%+v %v", state, err)
	}
	paths, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "respuesta.bin"))
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	data, _ := os.ReadFile(paths[0])
	if string(data) != raw {
		t.Fatal("respuesta alterada")
	}
	if _, err = s.Recoger(context.Background(), root, periodo, persona, "313"); err == nil {
		t.Fatal("acepta id ajeno")
	}
	state, err = s.Recoger(context.Background(), root, periodo, persona, "312")
	if err != nil || state.Estado != "pendiente" || state.ErrorCodigo != "B3_00016" {
		t.Fatalf("%+v %v", state, err)
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestRecogidaGzipConservaOriginalYComparaSnapshot(t *testing.T) {
	raw, err := os.ReadFile("../nucleo/borradoriva/testdata/borrador-303-valido.json")
	if err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	z := gzip.NewWriter(&compressed)
	z.Write(raw)
	z.Close()
	root := t.TempDir()
	s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.bizkaia.eus" || r.Header.Get("eus-bizkaia-m2m-data") == "" || r.Header.Get("Accept-Encoding") != "gzip" {
			t.Fatal("contrato HTTP incorrecto")
		}
		if r.Method == "POST" {
			return respuesta(200, `{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`), nil
		}
		response := respuesta(200, compressed.String())
		response.Header.Set("Content-Encoding", "gzip")
		return response, nil
	})}}
	sim := modelos.Simulacion{Modelo: "303", Incompleta: true, Casillas: []modelos.Casilla{{Casilla: "07", Importe: "100.20"}, {Casilla: "08", Importe: "21.02"}}}
	if _, err := s.Solicitar(context.Background(), root, periodo, persona, sim); err != nil {
		t.Fatal(err)
	}
	state, err := s.Recoger(context.Background(), root, periodo, persona, "312")
	if err != nil || state.Estado != "recogido" || !state.CalculoIncompleto {
		t.Fatalf("%+v %v", state, err)
	}
	comparisons := map[string]borradoriva.Comparacion{}
	for _, c := range state.Comparaciones {
		comparisons[c.Casilla] = c
	}
	if comparisons["07"].Estado != "difiere" || comparisons["08"].Estado != "coincide" {
		t.Fatal(comparisons)
	}
	data, err := Original(root, state.CarpetaLocal)
	if err != nil || !bytes.Equal(data, raw) {
		t.Fatal("JSON original alterado", err)
	}
	files, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "recogidas", "*", "respuesta.bin"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	saved, _ := os.ReadFile(files[0])
	if !bytes.Equal(saved, compressed.Bytes()) {
		t.Fatal("bytes GZIP alterados")
	}
	loaded, err := Leer(root, periodo)
	if err != nil || loaded.Estado != "recogido" || loaded.Fuente != state.Fuente {
		t.Fatal(loaded, err)
	}
}

func TestRecogidaRechazaOtroObligadoPeriodoIdYTransporteIncompleto(t *testing.T) {
	valid, err := os.ReadFile("../nucleo/borradoriva/testdata/borrador-303-valido.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, encoding, kind string }{
		{"otro obligado", "12345678Z", "00000000T", "", ""},
		{"otro periodo", `"3T"`, `"2T"`, "", ""},
		{"otro id", `312`, `313`, "", ""},
		{"gzip roto", "", "", "gzip", ""},
		{"html", "", "", "", "text/html"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			body := string(valid)
			if c.from != "" {
				body = strings.ReplaceAll(body, c.from, c.to)
			}
			s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(r *http.Request) (*http.Response, error) {
				if r.Method == "POST" {
					return respuesta(200, `{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`), nil
				}
				response := respuesta(200, body)
				if c.encoding != "" {
					response.Header.Set("Content-Encoding", c.encoding)
				}
				if c.kind != "" {
					response.Header.Set("Content-Type", c.kind)
				}
				return response, nil
			})}}
			if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err != nil {
				t.Fatal(err)
			}
			state, err := s.Recoger(context.Background(), root, periodo, persona, "312")
			if err != nil {
				t.Fatal(err)
			}
			if state.Estado == "recogido" || state.Fuente != "" || len(state.Comparaciones) > 0 {
				t.Fatalf("se aceptó respuesta inválida: %+v", state)
			}
			if _, err := Original(root, state.CarpetaLocal); err == nil {
				t.Fatal("se sirvió como borrador válido")
			}
			files, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "recogidas", "*", "respuesta.bin"))
			if len(files) != 1 {
				t.Fatal("se perdió la evidencia")
			}
		})
	}
}

func TestResolverSolicitudPerdidaExigeEvidenciaYNoLlamaAlServicio(t *testing.T) {
	for _, id := range []string{"312", ""} {
		t.Run("id="+id, func(t *testing.T) {
			root := t.TempDir()
			calls := 0
			s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(*http.Request) (*http.Response, error) { calls++; return nil, errors.New("sin respuesta") })}}
			if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err != nil {
				t.Fatal(err)
			}
			if _, err := Resolver(root, periodo, Resolucion{Nota: "mirado"}, momento); err == nil {
				t.Fatal("resolución sin evidencia")
			}
			resolution := Resolucion{IDSolicitud: id, Nota: "Comprobado manualmente en la Sede de Bizkaia", ComprobadoSinSolicitud: id == ""}
			state, err := Resolver(root, periodo, resolution, momento)
			if err != nil {
				t.Fatal(err)
			}
			if !state.Resuelto || state.IDSolicitud != id || calls != 1 {
				t.Fatal(state, calls)
			}
			if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err == nil {
				t.Fatal("duplicado en el mismo día")
			}
			s.Ahora = func() time.Time { return momento.Add(24 * time.Hour) }
			_, err = s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{})
			if id != "" && err == nil {
				t.Fatal("nueva solicitud aunque la recuperada está pendiente")
			}
			if id == "" && err != nil {
				t.Fatal("resolución sin solicitud no desbloquea día siguiente", err)
			}
		})
	}
}

func TestFalloAlConservarIntencionImpideLlamarABizkaia(t *testing.T) {
	root := t.TempDir()
	calls := 0
	persistencias := 0
	s := Servicio{Ahora: func() time.Time { return momento }, ConfirmarIntencion: func(context.Context) error {
		persistencias++
		files, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "solicitud.json"))
		if len(files) != 1 {
			t.Fatal("no existe intención que conservar")
		}
		return errors.New("S3 no disponible")
	}, Cliente: &http.Client{Transport: transporte(func(*http.Request) (*http.Response, error) { calls++; return nil, errors.New("no debe ejecutarse") })}}
	if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err == nil {
		t.Fatal("ocultó fallo de persistencia")
	}
	if calls != 0 || persistencias != 1 {
		t.Fatal("llamó a red sin intención duradera", calls, persistencias)
	}
}

func TestErrorDeGeneracionOSolicitudSustituidaPermiteNuevaSolicitudOtroDia(t *testing.T) {
	for _, code := range []string{"B3_00014", "B3_00015"} {
		t.Run(code, func(t *testing.T) {
			root := t.TempDir()
			calls := 0
			s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method == "POST" {
					return respuesta(200, `{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`), nil
				}
				return respuesta(400, `{"errorCode":"`+code+`","descripcionCastellano":"Generación no disponible","descripcionEuskera":""}`), nil
			})}}
			if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err != nil {
				t.Fatal(err)
			}
			state, err := s.Recoger(context.Background(), root, periodo, persona, "312")
			if err != nil || state.Estado != "error" || state.ErrorCodigo != code {
				t.Fatal(state, err)
			}
			if _, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{}); err == nil {
				t.Fatal("duplicó el mismo día")
			}
			s.Ahora = func() time.Time { return momento.Add(24 * time.Hour) }
			state, err = s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{})
			if err != nil || state.Estado != "pendiente" || calls != 3 {
				t.Fatal(state, err, calls)
			}
			attempts, _ := filepath.Glob(filepath.Join(root, Carpeta, "*", "solicitud.json"))
			if len(attempts) != 2 {
				t.Fatal("sustituyó intento original")
			}
		})
	}
}

func TestSolicitudExistenteSinIdSeRecuperaAntesDePedirOtra(t *testing.T) {
	root := t.TempDir()
	s := Servicio{Ahora: func() time.Time { return momento }, Cliente: &http.Client{Transport: transporte(func(*http.Request) (*http.Response, error) {
		return respuesta(400, `{"errorCode":"B3_00010","descripcionCastellano":"Existe una solicitud pendiente"}`), nil
	})}}
	state, err := s.Solicitar(context.Background(), root, periodo, persona, modelos.Simulacion{})
	if err != nil || state.Estado != "sin_respuesta" || state.IDSolicitud != "" {
		t.Fatal(state, err)
	}
	state, err = Resolver(root, periodo, Resolucion{IDSolicitud: "312", Nota: "Identificador recuperado de la solicitud pendiente en Bizkaia"}, momento)
	if err != nil || state.Estado != "pendiente" || state.IDSolicitud != "312" {
		t.Fatal(state, err)
	}
}
