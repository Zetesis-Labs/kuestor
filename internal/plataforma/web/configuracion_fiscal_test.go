package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/perfilfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/google/uuid"
)

func TestConfiguracionFiscalPersisteConHistoriaYProtegeEscrituras(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	ctx := context.Background()
	perfil := `{"version":1,"identidad":{"valor":{"nif":"12345678Z"}},"actividad":{"valor":{"forma":"autonomo","cnae_documentado_2025":"6201","dato_ajeno":"conservar"},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["alta"]},"iva":{"valor":{"modelo_periodico":"303"},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["303"]},"irpf":{"valor":{"metodo":"estimacion_directa"},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["renta"]},"roi":{"valor":{"inscrito":false,"alta_solicitada":null},"estado":"confirmado_por_titular","verificado_el":"2026-10-18","fuentes":["titular"]}}`
	semillaConfiguracion(t, s, "asistencia/perfil-fiscal.json", perfil)
	semillaConfiguracion(t, s, "asistencia/obligaciones.json", `{"version":1,"territorio":"bizkaia","obligaciones":[]}`)
	colaborador := "colaborador-" + uuid.NewString()[:8] + "@ejemplo.test"
	cuenta, err := s.acceso.CrearUsuario(ctx, colaborador, "Colaborador", "clave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: cuenta.ID, ObligadoID: s.obligado, Rol: "colaborador"}); err != nil {
		t.Fatal(err)
	}
	ts := s.servidor(t)
	titular := clienteWeb(t, ts, s.correo)
	lector := clienteWeb(t, ts, s.lector)
	colabora := clienteWeb(t, ts, colaborador)
	code, contenido := pedirDeclaracion(t, titular, ts.URL, "/archivo/configuracion-fiscal", "GET", nil, "")
	if code != http.StatusOK {
		t.Fatalf("leer perfil heredado: %d %s", code, contenido)
	}
	var vista struct {
		Huella       string                 `json:"huella"`
		Perfil       []perfilfiscal.Seccion `json:"perfil"`
		Obligaciones []map[string]any       `json:"obligaciones"`
		Calendarios  json.RawMessage        `json:"calendarios"`
	}
	if err := json.Unmarshal(contenido, &vista); err != nil {
		t.Fatal(err)
	}
	if vista.Huella == "" || len(vista.Perfil) != 4 {
		t.Fatalf("vista heredada incompleta: %s", contenido)
	}
	if _, existe := vista.Perfil[0].Valores["cnae_documentado_2025"]; existe {
		t.Fatal("CNAE heredado publicado como editable")
	}
	vista.Perfil[1].Valores["administracion"] = "Hacienda Foral de Bizkaia"
	vista.Perfil[1].Desde = "2026-09-01"
	vista.Perfil[1].Fuente = "censo_aportado"
	vista.Perfil[1].ComprobadoEl = "2026-10-22"
	vista.Obligaciones = append(vista.Obligaciones, map[string]any{"modelo": "349", "nombre": "Operaciones intracomunitarias", "periodicidad": "mensual", "primer_periodo": "2026-09", "ultimo_periodo": "2026-09", "fuente": "censo_aportado"})
	peticion, err := json.Marshal(map[string]any{"huella": vista.Huella, "perfil": vista.Perfil, "obligaciones": vista.Obligaciones, "calendarios": vista.Calendarios, "motivo": "Alta censal documentada"})
	if err != nil {
		t.Fatal(err)
	}
	for rol, cliente := range map[string]*http.Client{"lectura": lector, "colaborador": colabora} {
		code, _ := pedirDeclaracion(t, cliente, ts.URL, "/archivo/configuracion-fiscal", "POST", peticion, "application/json")
		if code != http.StatusForbidden {
			t.Errorf("%s pudo escribir: %d", rol, code)
		}
	}
	code, contenido = pedirDeclaracion(t, titular, ts.URL, "/archivo/configuracion-fiscal", "POST", peticion, "application/json")
	if code != http.StatusOK {
		t.Fatalf("guardar configuración: %d %s", code, contenido)
	}
	var guardada struct {
		Historial []struct {
			ID     string `json:"id"`
			Motivo string `json:"motivo"`
		} `json:"historial"`
	}
	if err := json.Unmarshal(contenido, &guardada); err != nil {
		t.Fatal(err)
	}
	if len(guardada.Historial) != 1 || guardada.Historial[0].ID == "" || guardada.Historial[0].Motivo != "Alta censal documentada" {
		t.Fatalf("historia incompleta: %s", contenido)
	}
	legado, err := os.ReadFile(filepath.Join(s.trabajo, s.obligado.String(), "asistencia/perfil-fiscal.json"))
	if err != nil || string(legado) != perfil {
		t.Fatalf("perfil heredado modificado: %v", err)
	}
	code, _ = pedirDeclaracion(t, titular, ts.URL, "/archivo/configuracion-fiscal", "POST", peticion, "application/json")
	if code != http.StatusConflict {
		t.Fatalf("edición desfasada: %d", code)
	}
	code, contenido = pedirDeclaracion(t, titular, ts.URL, "/archivo/calendario", "GET", nil, "")
	var calendario struct {
		Vencimientos []struct {
			Modelo  string `json:"modelo"`
			Periodo string `json:"periodo"`
		} `json:"vencimientos"`
	}
	if err := json.Unmarshal(contenido, &calendario); err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK || len(calendario.Vencimientos) != 1 || calendario.Vencimientos[0].Modelo != "349" || calendario.Vencimientos[0].Periodo != "09" {
		t.Fatalf("calendario sin 349 mensual: %d %s", code, contenido)
	}
	for _, destino := range []string{"asistencia/configuracion-fiscal.json", "originales/configuracion-fiscal/inyeccion.json"} {
		var cuerpo bytes.Buffer
		tipo := multipartWriter(&cuerpo, destino, filepath.Base(destino), `{"version":1}`)
		code, contenido = pedirDeclaracion(t, titular, ts.URL, "/ficheros/subir", "POST", cuerpo.Bytes(), tipo)
		if code != http.StatusForbidden {
			t.Errorf("subida genérica a %s: %d %s", destino, code, contenido)
		}
	}
	for _, ruta := range []string{"asistencia/configuracion-fiscal.json", "originales/configuracion-fiscal"} {
		if _, err := os.Stat(filepath.Join(s.trabajo, s.obligado.String(), ruta)); err != nil {
			t.Errorf("falta %s: %v", ruta, err)
		}
	}
	if _, err := s.instancia.Materializar(ctx, s.obligado, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	resincronizado := s.servidor(t)
	nuevoTitular := clienteWeb(t, resincronizado, s.correo)
	code, contenido = pedirDeclaracion(t, nuevoTitular, resincronizado.URL, "/archivo/asistencia/perfil-fiscal.json", "GET", nil, "")
	if code != http.StatusOK || !bytes.Contains(contenido, []byte("dato_ajeno")) || !bytes.Contains(contenido, []byte("cnae_documentado_2025")) {
		t.Fatalf("rematerialización perdió datos: %d %s", code, contenido)
	}
	if !strings.Contains(string(contenido), "censo_aportado") {
		t.Fatalf("rematerialización perdió decisión: %s", contenido)
	}
}

func semillaConfiguracion(t *testing.T, s *escenarioWeb, destino, contenido string) {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), filepath.Base(destino))
	if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.instancia.Subir(context.Background(), s.obligado, ruta, destino); err != nil {
		t.Fatalf("semilla %s: %v", destino, err)
	}
}

func TestConfiguracionFiscalRegeneraYSincronizaDerivadosAntesDeResponder(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	llamadas := 0
	app := &Servidor{Acceso: s.acceso, Instancia: s.instancia, Trabajo: s.trabajo,
		Ahora: func() time.Time { return time.Date(2026, 10, 22, 18, 0, 0, 0, time.UTC) },
		Regenerar: func(raiz string) (int, error) {
			actual, err := configuracionfiscal.Leer(raiz)
			if err != nil {
				return 0, err
			}
			if actual.ID == "" {
				return 0, nil
			}
			secciones, err := perfilfiscal.Leer(actual.Datos.Perfil)
			if err != nil {
				return 0, err
			}
			if secciones[3].Valores["estado_roi"] != "solicitado" {
				return 0, fmt.Errorf("regeneración no vio el ROI guardado")
			}
			llamadas++
			ruta := filepath.Join(raiz, "datos", "configuracion-derivada.json")
			if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
				return 0, err
			}
			if err := os.WriteFile(ruta, []byte(`{"estado_roi":"solicitado"}`), 0600); err != nil {
				return 0, err
			}
			return 1, nil
		},
	}
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	cliente := clienteWeb(t, ts, s.correo)
	peticion := prepararCambioROIConfiguracion(t, cliente, ts.URL)
	code, respuesta := pedirDeclaracion(t, cliente, ts.URL, "/archivo/configuracion-fiscal", "POST", peticion, "application/json")
	if code != http.StatusOK {
		t.Fatalf("guardar y regenerar: %d %s", code, respuesta)
	}
	if llamadas != 1 {
		t.Fatalf("regeneraciones tras guardar: %d", llamadas)
	}
	materializada := t.TempDir()
	if _, err := s.instancia.Materializar(context.Background(), s.obligado, materializada); err != nil {
		t.Fatal(err)
	}
	derivado, err := os.ReadFile(filepath.Join(materializada, "datos", "configuracion-derivada.json"))
	if err != nil || string(derivado) != `{"estado_roi":"solicitado"}` {
		t.Fatalf("derivado no llegó a BD/S3: %q, %v", derivado, err)
	}
}

func TestConfiguracionFiscalInformaFalloDeRegeneracionSinPerderCambio(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	fallos := 0
	app := &Servidor{Acceso: s.acceso, Instancia: s.instancia, Trabajo: s.trabajo,
		Ahora: func() time.Time { return time.Date(2026, 10, 22, 18, 0, 0, 0, time.UTC) },
		Regenerar: func(raiz string) (int, error) {
			actual, err := configuracionfiscal.Leer(raiz)
			if err != nil {
				return 0, err
			}
			if actual.ID == "" {
				return 0, nil
			}
			fallos++
			return 0, errors.New("recálculo de prueba fallido")
		},
	}
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	cliente := clienteWeb(t, ts, s.correo)
	peticion := prepararCambioROIConfiguracion(t, cliente, ts.URL)
	code, respuesta := pedirDeclaracion(t, cliente, ts.URL, "/archivo/configuracion-fiscal", "POST", peticion, "application/json")
	if code != http.StatusInternalServerError || fallos != 1 || !strings.Contains(strings.ToLower(string(respuesta)), "configuración") || !strings.Contains(strings.ToLower(string(respuesta)), "guardada") || !strings.Contains(strings.ToLower(string(respuesta)), "no se pudieron recalcular") {
		t.Fatalf("fallo de recálculo no explícito: %d %s (llamadas %d)", code, respuesta, fallos)
	}
	materializada := t.TempDir()
	if _, err := s.instancia.Materializar(context.Background(), s.obligado, materializada); err != nil {
		t.Fatal(err)
	}
	actual, err := configuracionfiscal.Leer(materializada)
	if err != nil || actual.ID == "" {
		t.Fatalf("cambio perdido tras fallo de recálculo: %v", err)
	}
	secciones, err := perfilfiscal.Leer(actual.Datos.Perfil)
	if err != nil || secciones[3].Valores["estado_roi"] != "solicitado" {
		t.Fatalf("ROI no persistido tras fallo: %+v, %v", secciones, err)
	}
}

func prepararCambioROIConfiguracion(t *testing.T, cliente *http.Client, base string) []byte {
	t.Helper()
	code, contenido := pedirDeclaracion(t, cliente, base, "/archivo/configuracion-fiscal", "GET", nil, "")
	if code != http.StatusOK {
		t.Fatalf("leer configuración: %d %s", code, contenido)
	}
	var vista struct {
		Huella       string                 `json:"huella"`
		Perfil       []perfilfiscal.Seccion `json:"perfil"`
		Obligaciones json.RawMessage        `json:"obligaciones"`
		Calendarios  json.RawMessage        `json:"calendarios"`
	}
	if err := json.Unmarshal(contenido, &vista); err != nil {
		t.Fatal(err)
	}
	if len(vista.Perfil) != 4 {
		t.Fatalf("perfil incompleto: %s", contenido)
	}
	vista.Perfil[3].Valores["estado_roi"] = "solicitado"
	vista.Perfil[3].Desde = "2026-10-01"
	vista.Perfil[3].Fuente = "censo de prueba"
	vista.Perfil[3].ComprobadoEl = "2026-10-22"
	peticion, err := json.Marshal(map[string]any{"huella": vista.Huella, "perfil": vista.Perfil, "obligaciones": vista.Obligaciones, "calendarios": vista.Calendarios, "motivo": "Solicitud censal comprobada"})
	if err != nil {
		t.Fatal(err)
	}
	return peticion
}
