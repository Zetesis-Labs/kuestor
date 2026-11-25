package demo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
)

const formatoBizkaia = "2006-01-02T15:04:05"

const horasDeEspera = 4

var casillasOficiales303 = []struct{ casilla, ruta string }{
	{"07", "liquidacion.ivaDevengado.regimenGeneral.base2100"},
	{"08", "liquidacion.ivaDevengado.regimenGeneral.cuota2100"},
	{"23", "liquidacion.ivaDevengado.totalCuotaDevengada"},
	{"24", "liquidacion.ivaDeducible.operacionesInteriores"},
	{"30", "liquidacion.ivaDeducible.totalDeducir"},
	{"31", "liquidacion.diferencia"},
	{"32", "liquidacion.porcentajeBizkaia"},
	{"33", "liquidacion.cuotaBizkaia"},
	{"34", "liquidacion.cuotaCompensar"},
	{"36", "resultado.resultado"},
	{"40", "resultado.ingresar"},
}

type solicitudBizkaia struct {
	periodo    borradoriva.Periodo
	disponible time.Time
	solicitada time.Time
}

type bizkaia struct {
	mu          sync.Mutex
	ahora       func() time.Time
	contrasena  string
	siguiente   int
	oficiales   map[string]map[string]string
	solicitudes map[string]solicitudBizkaia
}

func nuevoBizkaia(ahora func() time.Time, contrasena string) *bizkaia {
	return &bizkaia{ahora: ahora, contrasena: contrasena, siguiente: 48201, oficiales: map[string]map[string]string{}, solicitudes: map[string]solicitudBizkaia{}}
}

func claveBorrador(p borradoriva.Periodo) string {
	return p.Modelo + "|" + p.Ejercicio + "|" + p.Periodo
}

func (b *bizkaia) preparar(p borradoriva.Periodo, casillas map[string]string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.oficiales[claveBorrador(p)] = casillas
}

func (b *bizkaia) cliente(_, contrasena string) (*http.Client, error) {
	if contrasena != b.contrasena {
		return nil, fmt.Errorf("contraseña del certificado incorrecta")
	}
	return &http.Client{Transport: b}, nil
}

func (b *bizkaia) respuesta(estado int, cuerpo any) (*http.Response, error) {
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return nil, err
	}
	cabeceras := http.Header{"Content-Type": []string{"application/json"}, "Date": []string{b.ahora().UTC().Format(http.TimeFormat)}}
	return &http.Response{StatusCode: estado, Status: strconv.Itoa(estado), Header: cabeceras, Body: io.NopCloser(bytes.NewReader(datos))}, nil
}

func (b *bizkaia) fallo(codigo, castellano, euskera string) (*http.Response, error) {
	return b.respuesta(http.StatusBadRequest, map[string]string{"errorCode": codigo, "descripcionCastellano": castellano, "descripcionEuskera": euskera})
}

type datosM2M struct {
	Persona struct {
		NIF       string `json:"nif"`
		Nombre    string `json:"nombreRazonSocial"`
		Apellido1 string `json:"apellido1"`
		Apellido2 string `json:"apellido2"`
	} `json:"personaInteresada"`
	Datos struct {
		Ejercicio string `json:"ejercicio"`
		Periodo   string `json:"periodo"`
	} `json:"datosRelevantes"`
}

func (b *bizkaia) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != "https" || r.URL.Host != "api.bizkaia.eus" {
		return nil, fmt.Errorf("la demostración solo habla con el servicio simulado de borradores de Bizkaia: %s", r.URL.Host)
	}
	var m2m datosM2M
	if err := json.Unmarshal([]byte(r.Header.Get("eus-bizkaia-m2m-data")), &m2m); err != nil {
		return b.fallo("B3_00001", "Cabecera de la persona interesada inválida", "Baliogabeko goiburua")
	}
	modelo := "303"
	if strings.Contains(r.URL.Path, "/resumenAnual/") {
		modelo = "390"
	}
	periodo := borradoriva.Periodo{Modelo: modelo, Ejercicio: m2m.Datos.Ejercicio, Periodo: m2m.Datos.Periodo}
	b.mu.Lock()
	defer b.mu.Unlock()
	ahora := b.ahora()
	if r.Method == http.MethodPost {
		id := strconv.Itoa(b.siguiente)
		b.siguiente++
		b.solicitudes[id] = solicitudBizkaia{periodo: periodo, solicitada: ahora, disponible: ahora.Add(horasDeEspera * time.Hour)}
		return b.respuesta(http.StatusOK, map[string]any{"schema": "https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud",
			"idSolicitudBorrador": json.Number(id), "fechaHoraDisponibilidad": ahora.Add(horasDeEspera * time.Hour).Format(formatoBizkaia)})
	}
	id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	s, ok := b.solicitudes[id]
	if !ok || s.periodo != periodo {
		return b.fallo("B3_00015", "No existe una solicitud de borrador con ese identificador", "Ez dago eskaerarik")
	}
	if ahora.Before(s.disponible) {
		return b.fallo("B3_00016", "El borrador todavía no está disponible", "Zirriborroa ez dago eskuragarri oraindik")
	}
	return b.respuesta(http.StatusOK, b.borrador(id, s, m2m))
}

func (b *bizkaia) borrador(id string, s solicitudBizkaia, m2m datosM2M) map[string]any {
	ejercicio, _ := strconv.Atoi(s.periodo.Ejercicio)
	raiz := map[string]any{
		"schema": "https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaRecogida",
		"datosEspecificosBorrador": map[string]any{"idSolicitudBorrador": json.Number(id), "anotacionesFacturasEmitidasLROE": 0, "anotacionesFacturasRecibidasLROE": 0,
			"anotacionesBienesLROE": 0, "anotacionesCobrosLROE": 0, "anotacionesPagosLROE": 0, "fechaSolicitud": s.solicitada.Format(formatoBizkaia),
			"fechaCreacion": s.disponible.Format(formatoBizkaia), "fechaLROE": s.solicitada.Add(-time.Hour).Format(formatoBizkaia)},
		"identificacion": map[string]any{"modelo": s.periodo.Modelo, "ejercicio": ejercicio, "periodo": s.periodo.Periodo, "nif": m2m.Persona.NIF, "nombreRazonSocial": m2m.Persona.Nombre},
		"situacionTributaria": map[string]any{"fraccionamiento": false, "complementaria": false, "fechaInicioSujecion": "2026-01-01", "fechaFinSujecion": "2026-12-31",
			"preconcursal": false, "posconcursal": false, "sujetoCC": false, "destinatarioCC": false, "opcionProrrata": false, "revocacionProrrata": false,
			"actividad": "SERVICIOS PROFESIONALES", "epigrafe": actividad, "rdm": false},
		"liquidacion": map[string]any{"porcentajeBizkaia": 100},
		"resultado":   map[string]any{"resultado": 0, "sinActividad": false},
	}
	for _, c := range casillasOficiales303 {
		valor, ok := b.oficiales[claveBorrador(s.periodo)][c.casilla]
		if !ok {
			continue
		}
		poner(raiz, c.ruta, json.Number(valor))
	}
	return raiz
}

func poner(raiz map[string]any, ruta string, valor any) {
	partes := strings.Split(ruta, ".")
	actual := raiz
	for _, p := range partes[:len(partes)-1] {
		siguiente, ok := actual[p].(map[string]any)
		if !ok {
			siguiente = map[string]any{}
			actual[p] = siguiente
		}
		actual = siguiente
	}
	actual[partes[len(partes)-1]] = valor
}
