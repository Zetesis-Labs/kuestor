package servidor

import (
	"net/http"
	"strings"
	"testing"
)

func TestLasRevisionesDelLibroSinConsultaDelLroePidenSincronizar(t *testing.T) {
	handler := Handler(repository(t, false))
	for _, ruta := range []string{"/archivo/lroe/ajustes/2026", "/archivo/lroe/gastos-sin-factura/2026", "/archivo/lroe/bienes/2026"} {
		r := get(handler, ruta)
		if r.Code != http.StatusConflict {
			t.Errorf("%s: %d %s", ruta, r.Code, r.Body)
		}
		if motivo := r.Header().Get(cabeceraMotivo); motivo != motivoSinConsultaLroe {
			t.Errorf("%s: motivo %q", ruta, motivo)
		}
		if cuerpo := r.Body.String(); !strings.Contains(cuerpo, "Todavía no hay ninguna consulta del LROE") || strings.Contains(cuerpo, "HTTP") {
			t.Errorf("%s: %q", ruta, cuerpo)
		}
	}
}

func TestUnEjercicioMalEscritoNoSeConfundeConLaFaltaDeConsulta(t *testing.T) {
	handler := Handler(repository(t, false))
	for _, ruta := range []string{"/archivo/lroe/ajustes/26", "/archivo/lroe/gastos-sin-factura/26", "/archivo/lroe/bienes/26"} {
		r := get(handler, ruta)
		if r.Code != http.StatusBadRequest || r.Header().Get(cabeceraMotivo) != "" {
			t.Errorf("%s: %d %q", ruta, r.Code, r.Header().Get(cabeceraMotivo))
		}
	}
}
