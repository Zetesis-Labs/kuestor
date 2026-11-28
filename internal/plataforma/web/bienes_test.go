package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestBienPreparadoPersisteEnBDYS3SinEnvio(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	ts := s.servidor(t)
	cliente := clienteWeb(t, ts, s.correo)
	for ruta, contenido := range map[string]string{
		"inventarios/importaciones.json":                                 `{"version":1,"importaciones":[{"fecha":"2026-10-25","archivos":[]}]}`,
		"originales/lroe/servicio/2026-10-25T120000/140-2024-3.1-p1.xml": consultaBienVacia("3.1", "Alta"),
		"originales/lroe/servicio/2026-10-25T120000/140-2024-3.2-p1.xml": consultaBienVacia("3.2", "Mejora"),
		"originales/lroe/servicio/2026-10-25T120000/140-2024-3.3-p1.xml": consultaBienVacia("3.3", "Baja"),
		"originales/lroe/servicio/2026-10-25T120000/140-2024-3.4-p1.xml": consultaBienVacia("3.4", "Regularizacion"),
	} {
		if estado, cuerpo := subirEntrada(t, cliente, ts, ruta, contenido); estado != http.StatusOK {
			t.Fatalf("subir %s: %d %s", ruta, estado, cuerpo)
		}
	}
	leer := func(ruta string) []byte {
		t.Helper()
		r, err := cliente.Get(ts.URL + "/archivo/" + ruta)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		cuerpo, err := io.ReadAll(r.Body)
		if err != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("leer %s: %d %v %s", ruta, r.StatusCode, err, cuerpo)
		}
		return cuerpo
	}
	var revision struct {
		Campos      map[string][]lroeapi.CampoBien `json:"campos"`
		Anotaciones []lroeapi.AnotacionBien        `json:"anotaciones"`
	}
	if err := json.Unmarshal(leer("lroe/bienes/2024"), &revision); err != nil || len(revision.Campos) != 4 || len(revision.Anotaciones) != 0 {
		t.Fatalf("revisión de bienes: %+v %v", revision, err)
	}
	pedido := `{"tipo":"bien","nombre":"bien-persistente","ejercicio":"2024","subcapitulo":"3.1","operacion":"A00","nota":"Equipo informático con justificante revisado","campos":{"ReferenciaBien":"EQUIPO","FechaOperacion":"2024-11-01","Titulo":"P","TipoBien":"I","DatosBien/Otro/DescripcionAdicional":"Equipo informático","Epigrafe":"276300"}}`
	if estado := peticionWeb(t, clienteWeb(t, ts, s.lector), ts, http.MethodPost, "/archivo/lroe/preparar", pedido); estado != http.StatusForbidden {
		t.Fatalf("el lector preparó un bien: %d", estado)
	}
	peticion, err := http.NewRequest(http.MethodPost, ts.URL+"/archivo/lroe/preparar", strings.NewReader(pedido))
	if err != nil {
		t.Fatal(err)
	}
	peticion.Header.Set("X-Archivo-Panel", "1")
	peticion.Header.Set("Content-Type", "application/json")
	r, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	cuerpo, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("preparar: %d %v %s", r.StatusCode, err, cuerpo)
	}
	var preparada struct {
		Semillas []struct {
			Carpeta string `json:"carpeta"`
		} `json:"semillas"`
		Expediente struct {
			Carpeta string `json:"carpeta"`
		} `json:"expediente"`
	}
	if err := json.Unmarshal(cuerpo, &preparada); err != nil || preparada.Expediente.Carpeta == "" || len(preparada.Semillas) != 0 {
		t.Fatalf("preparación: %+v %v", preparada, err)
	}
	original := string(leer(preparada.Expediente.Carpeta + "/peticion.xml"))
	if s.llamadas.Load() != 0 {
		t.Fatal("preparar llamó al servicio fiscal")
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	var expediente lroeapi.Expediente
	if err := json.Unmarshal(leer("lroe/envio/"+filepath.Base(preparada.Expediente.Carpeta)), &expediente); err != nil {
		t.Fatal(err)
	}
	if expediente.Estado != "preparado" || expediente.Real != nil || len(expediente.Registros) != 1 || expediente.Registros[0].Clave != "3.1|EQUIPO" || expediente.Motivo != "Equipo informático con justificante revisado" {
		t.Fatalf("expediente recuperado: %+v", expediente)
	}
	if string(leer(preparada.Expediente.Carpeta+"/peticion.xml")) != original {
		t.Fatal("la petición original cambió al reiniciar sin caché")
	}
	if estado := peticionWeb(t, clienteWeb(t, ts, s.ajeno), ts, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(preparada.Expediente.Carpeta), ""); estado != http.StatusNotFound {
		t.Fatalf("otro obligado accede al expediente: %d", estado)
	}
}

func consultaBienVacia(subcapitulo, raiz string) string {
	return fmt.Sprintf(`<r:LROEPF140Bienes%sConsultaRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>%s</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>12345678Z</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:LROEPF140Bienes%sConsultaRespuesta>`, raiz, subcapitulo, raiz)
}
