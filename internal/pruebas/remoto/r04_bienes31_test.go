package remoto

import (
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestContratoRemotoR04Bien31ModificacionYAnulacion(t *testing.T) {
	s := nuevoEscenario(t)
	referencia := "B" + s.sufijo
	clave := lroe.BienesAlta.Codigo + "|" + referencia
	s.identificar(t, map[string]any{"ejercicio": s.ejercicio, "bien": clave, "servicio": "solo pruebas"})
	base := time.Now().Add(-10 * time.Minute)
	sincronizarBienesR04(t, s, base)
	if _, encontrado := anotacionBienR04(t, s, clave); encontrado {
		t.Fatal("la referencia sintética ya figura en el sandbox")
	}
	alta := lroeapi.ActuacionBien{Ejercicio: s.ejercicio, Subcapitulo: lroe.BienesAlta.Codigo, Operacion: lroe.Alta,
		Nota: "Alta de bien sintético para contrato R04", Campos: map[string]string{
			"ReferenciaBien": referencia, "MarcaBienInversionEfectosIVA": "N", "FechaOperacion": s.fecha,
			"FechaInicioUtilizacion": s.fecha, "Titulo": "P", "TipoBien": "I",
			"DatosBien/Otro/DescripcionAdicional": "Equipo de oficina de prueba", "Epigrafe": "164500",
			"PorcentajeAfectacion": "100.00", "ValorAmortizableInicial": "3000.00", "SistemaAmortizacion": "1",
		}}
	semillas, expedienteAlta, err := lroeapi.PrepararActuacionBien(s.raiz, base.Add(time.Minute), "r04-alta-"+s.sufijo, s.obligado, alta)
	if err != nil || len(semillas) != 0 {
		t.Fatalf("preparar alta 3.1: %v; semillas %d", err, len(semillas))
	}
	s.enviarYVerificar(t, expedienteAlta, clave)
	if err := lroeapi.Retirar(s.raiz, expedienteAlta, time.Now(), "Ensayo realizado; anotación sintética verificada en pruebas"); err != nil {
		t.Fatal(err)
	}
	sincronizarBienesR04(t, s, base.Add(2*time.Minute))
	antes, ok := anotacionBienR04(t, s, clave)
	if !ok || antes.Estado != "Correcto" || antes.Campos["PorcentajeAfectacion"] != "100.00" ||
		antes.Campos["DatosBien/Otro/DescripcionAdicional"] != "Equipo de oficina de prueba" {
		t.Fatalf("alta 3.1 sin estado u opcionales esperados: encontrado=%t, estado=%q", ok, antes.Estado)
	}
	modificacion := lroeapi.ActuacionBien{Ejercicio: s.ejercicio, Subcapitulo: lroe.BienesAlta.Codigo,
		Operacion: lroe.Modificacion, Clave: clave, Huella: antes.Huella,
		Nota: "Afectación revisada en contrato R04", Campos: map[string]string{"PorcentajeAfectacion": "90.00"}}
	semillas, expedienteModificacion, err := lroeapi.PrepararActuacionBien(s.raiz, base.Add(3*time.Minute), "r04-mod-"+s.sufijo, s.obligado, modificacion)
	if err != nil || len(semillas) != 1 || !semillas[0].SoloPruebas {
		t.Fatalf("preparar modificación 3.1: %v; semillas %d", err, len(semillas))
	}
	s.enviarYVerificar(t, expedienteModificacion, clave)
	if err := lroeapi.Retirar(s.raiz, expedienteModificacion, time.Now(), "Ensayo realizado; modificación sintética verificada en pruebas"); err != nil {
		t.Fatal(err)
	}
	sincronizarBienesR04(t, s, base.Add(4*time.Minute))
	modificado, ok := anotacionBienR04(t, s, clave)
	if !ok || modificado.Estado != "Correcto" || modificado.Campos["PorcentajeAfectacion"] != "90.00" ||
		modificado.Campos["DatosBien/Otro/DescripcionAdicional"] != antes.Campos["DatosBien/Otro/DescripcionAdicional"] ||
		modificado.Campos["ValorAmortizableInicial"] != antes.Campos["ValorAmortizableInicial"] {
		t.Fatalf("modificación 3.1 no conserva identidad y opcionales: encontrado=%t, estado=%q", ok, modificado.Estado)
	}
	anulacion := lroeapi.ActuacionBien{Ejercicio: s.ejercicio, Subcapitulo: lroe.BienesAlta.Codigo,
		Operacion: lroe.Anulacion, Clave: clave, Huella: modificado.Huella, Nota: "Cierre del bien sintético del contrato R04"}
	semillas, expedienteAnulacion, err := lroeapi.PrepararActuacionBien(s.raiz, base.Add(5*time.Minute), "r04-anula-"+s.sufijo, s.obligado, anulacion)
	if err != nil || len(semillas) != 1 {
		t.Fatalf("preparar anulación 3.1: %v; semillas %d", err, len(semillas))
	}
	s.enviarYVerificar(t, expedienteAnulacion, clave)
	sincronizarBienesR04(t, s, base.Add(6*time.Minute))
	anulado, ok := anotacionBienR04(t, s, clave)
	if !ok || anulado.Estado != "Anulado" || anulado.Campos["ValorAmortizableInicial"] != antes.Campos["ValorAmortizableInicial"] {
		t.Fatalf("anulación 3.1 sin consulta íntegra: encontrado=%t, estado=%q", ok, anulado.Estado)
	}
}

func sincronizarBienesR04(t *testing.T, s escenario, momento time.Time) {
	t.Helper()
	if _, _, err := lroeapi.Sincronizar(s.raiz, momento, lroeapi.Titular{Obligado: s.obligado}, []string{s.ejercicio}, s.consultar); err != nil {
		t.Fatalf("sincronizar capítulo 3 en pruebas: %v", err)
	}
}

func anotacionBienR04(t *testing.T, s escenario, clave string) (lroeapi.AnotacionBien, bool) {
	t.Helper()
	revision, err := lroeapi.RevisarBienes(s.raiz, s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	var encontrada lroeapi.AnotacionBien
	cuenta := 0
	for _, b := range revision.Anotaciones {
		if b.Clave == clave {
			encontrada = b
			cuenta++
		}
	}
	if cuenta > 1 {
		t.Fatalf("la consulta duplica %s", clave)
	}
	return encontrada, cuenta == 1
}
