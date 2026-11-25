package remoto

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func altaBienR04(t *testing.T, s escenario, momento time.Time, nombre string, sub lroe.Subcapitulo, campos map[string]string) lroeapi.AnotacionBien {
	t.Helper()
	ref := campos["ReferenciaBien"]
	clave := sub.Codigo + "|" + ref
	semillas, e, err := lroeapi.PrepararActuacionBien(s.raiz, momento, nombre, s.obligado, lroeapi.ActuacionBien{
		Ejercicio: s.ejercicio, Subcapitulo: sub.Codigo, Operacion: lroe.Alta, Nota: "Alta sintética de contrato R04", Campos: campos})
	if err != nil {
		t.Fatalf("preparar alta %s: %v", sub.Codigo, err)
	}
	for _, semilla := range semillas {
		if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta {
			t.Fatalf("semilla inválida para %s", sub.Codigo)
		}
	}
	s.enviarYVerificar(t, e, clave)
	if err := lroeapi.Retirar(s.raiz, e, time.Now(), "Ensayo realizado y verificado en el sandbox"); err != nil {
		t.Fatal(err)
	}
	sincronizarBienesR04(t, s, momento.Add(time.Minute))
	anotacion, ok := anotacionBienR04(t, s, clave)
	if !ok || anotacion.Estado != "Correcto" {
		t.Fatalf("alta %s no figura vigente en consulta", sub.Codigo)
	}
	return anotacion
}

func modificarBienR04(t *testing.T, s escenario, momento time.Time, nombre string, origen lroeapi.AnotacionBien, cambios map[string]string) lroeapi.AnotacionBien {
	t.Helper()
	semillas, e, err := lroeapi.PrepararActuacionBien(s.raiz, momento, nombre, s.obligado, lroeapi.ActuacionBien{
		Ejercicio: s.ejercicio, Subcapitulo: origen.Subcapitulo, Operacion: lroe.Modificacion,
		Clave: origen.Clave, Huella: origen.Huella, Nota: "Cambio sintético verificado en el sandbox", Campos: cambios})
	if err != nil || len(semillas) == 0 {
		t.Fatalf("preparar modificación %s: %v, semillas %d", origen.Subcapitulo, err, len(semillas))
	}
	s.enviarYVerificar(t, e, origen.Clave)
	if err := lroeapi.Retirar(s.raiz, e, time.Now(), "Ensayo realizado y verificado en el sandbox"); err != nil {
		t.Fatal(err)
	}
	sincronizarBienesR04(t, s, momento.Add(time.Minute))
	anotacion, ok := anotacionBienR04(t, s, origen.Clave)
	if !ok || anotacion.Estado != "Correcto" || anotacion.Huella == origen.Huella {
		t.Fatalf("modificación %s no figura en consulta", origen.Subcapitulo)
	}
	return anotacion
}

func anularBienR04(t *testing.T, s escenario, momento time.Time, nombre string, origen lroeapi.AnotacionBien) {
	t.Helper()
	semillas, e, err := lroeapi.PrepararActuacionBien(s.raiz, momento, nombre, s.obligado, lroeapi.ActuacionBien{
		Ejercicio: s.ejercicio, Subcapitulo: origen.Subcapitulo, Operacion: lroe.Anulacion,
		Clave: origen.Clave, Huella: origen.Huella, Nota: "Cierre de anotación sintética del contrato R04"})
	if err != nil || len(semillas) == 0 {
		t.Fatalf("preparar anulación %s: %v, semillas %d", origen.Subcapitulo, err, len(semillas))
	}
	s.enviarYVerificar(t, e, origen.Clave)
	sincronizarBienesR04(t, s, momento.Add(time.Minute))
	anotacion, ok := anotacionBienR04(t, s, origen.Clave)
	if !ok || anotacion.Estado != "Anulado" {
		t.Fatalf("anulación %s no figura en consulta", origen.Subcapitulo)
	}
	if err := lroeapi.Retirar(s.raiz, e, time.Now(), "Ensayo realizado y verificado en el sandbox"); err != nil {
		t.Fatal(err)
	}
}

func bienPadreR04(ref, fecha, inversion string) map[string]string {
	return map[string]string{"ReferenciaBien": ref, "MarcaBienInversionEfectosIVA": inversion,
		"FechaOperacion": fecha, "FechaInicioUtilizacion": fecha, "Titulo": "P", "TipoBien": "I",
		"DatosBien/Otro/DescripcionAdicional": "Equipo sintético R04", "Epigrafe": "164500",
		"PorcentajeAfectacion": "100.00", "ValorAmortizableInicial": "5000.00", "SistemaAmortizacion": "1"}
}

func bienImportadoR04(t *testing.T, s escenario, referencia, operacion string) *registros.Lroe {
	t.Helper()
	if _, err := importar.RunConOpciones(s.raiz, importar.Opciones{Hoy: time.Now().Format(time.DateOnly)}); err != nil {
		t.Fatalf("importar consulta oficial de bienes: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(s.raiz, "datos", "ejercicios", s.ejercicio, "lroe.json"))
	if err != nil {
		t.Fatal(err)
	}
	var libroImportado struct {
		Registros []*registros.Lroe `json:"registros"`
	}
	if err := json.Unmarshal(data, &libroImportado); err != nil {
		t.Fatal(err)
	}
	var elegido *registros.Lroe
	for _, fila := range libroImportado.Registros {
		if fila.Tipo != "bien" || fila.CamposOrigen == nil {
			continue
		}
		ref, _ := fila.CamposOrigen.Get("Referencia bien")
		tipo, _ := fila.CamposOrigen.Get("Tipo operación")
		if ref == referencia && tipo == operacion {
			if elegido != nil {
				t.Fatal("la importación duplicó el bien sintético")
			}
			elegido = fila
		}
	}
	if elegido == nil {
		t.Fatal("el bien sintético no figura en el libro importado")
	}
	return elegido
}

func casillaBienR04(simulacion modelos.Simulacion, codigo string) string {
	for _, casilla := range simulacion.Casillas {
		if casilla.Casilla == codigo {
			return casilla.Importe
		}
	}
	return ""
}

func exigirIVARegularizacionR04(t *testing.T, fila *registros.Lroe, importe string) {
	t.Helper()
	trimestre := modelos.Simular303([]*registros.Lroe{fila}, 0, "")
	if got := casillaBienR04(trimestre, "28"); got != importe {
		t.Fatalf("casilla 28 del 303: %q; esperado %q", got, importe)
	}
	if got := casillaBienR04(trimestre, "30"); got != importe {
		t.Fatalf("casilla 30 del 303: %q; esperado %q", got, importe)
	}
	anual := modelos.Simular390([]modelos.Simulacion{trimestre}, nil)
	if got := casillaBienR04(anual, "65"); got != importe {
		t.Fatalf("casilla 65 del 390: %q; esperado %q", got, importe)
	}
}

func TestContratoRemotoR04Mejora32(t *testing.T) {
	s := nuevoEscenario(t)
	base := time.Now().Add(-30 * time.Minute)
	padreRef, mejoraRef := "P"+s.sufijo, "J"+s.sufijo
	s.identificar(t, map[string]any{"ejercicio": s.ejercicio, "padre": padreRef, "mejora": mejoraRef, "servicio": "solo pruebas"})
	sincronizarBienesR04(t, s, base)
	fecha, err := time.Parse(time.DateOnly, s.fecha)
	if err != nil {
		t.Fatal(err)
	}
	padre := altaBienR04(t, s, base.Add(time.Minute), "r04-padre32-"+s.sufijo, lroe.BienesAlta, bienPadreR04(padreRef, fecha.AddDate(0, 0, -1).Format(time.DateOnly), "N"))
	mejora := altaBienR04(t, s, base.Add(3*time.Minute), "r04-mejora32-"+s.sufijo, lroe.BienesMejora, map[string]string{
		"ReferenciaBien": mejoraRef, "ReferenciaBienOriginal": padreRef, "FechaOperacion": s.fecha,
		"FechaInicioUtilizacion": s.fecha, "Titulo": "P", "PorcentajeAfectacion": "100.00",
		"ValorAmortizableInicial": "700.00", "SistemaAmortizacion": "1"})
	if mejora.Campos["ReferenciaBienOriginal"] != padreRef || mejora.Campos["ValorAmortizableInicial"] != "700.00" {
		t.Fatal("la mejora no conserva su referencia propia, padre y valor")
	}
	modificada := modificarBienR04(t, s, base.Add(5*time.Minute), "r04-mod32-"+s.sufijo, mejora,
		map[string]string{"PorcentajeAfectacion": "80.00"})
	if modificada.Campos["ReferenciaBienOriginal"] != padreRef || modificada.Campos["ValorAmortizableInicial"] != "700.00" ||
		modificada.Campos["PorcentajeAfectacion"] != "80.00" {
		t.Fatal("la modificación de mejora perdió identidad u opcionales")
	}
	anularBienR04(t, s, base.Add(7*time.Minute), "r04-anula32-"+s.sufijo, modificada)
	anularBienR04(t, s, base.Add(9*time.Minute), "r04-anula-padre32-"+s.sufijo, padre)
}

func TestContratoRemotoR04Baja33(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-30 * time.Minute)
	ref := "D" + s.sufijo
	s.identificar(t, map[string]any{"ejercicio": s.ejercicio, "bien": ref, "servicio": "solo pruebas"})
	sincronizarBienesR04(t, s, base)
	fecha, err := time.Parse(time.DateOnly, s.fecha)
	if err != nil {
		t.Fatal(err)
	}
	padre := altaBienR04(t, s, base.Add(time.Minute), "r04-padre33-"+s.sufijo, lroe.BienesAlta, bienPadreR04(ref, fecha.AddDate(0, 0, -1).Format(time.DateOnly), "S"))
	baja := altaBienR04(t, s, base.Add(3*time.Minute), "r04-baja33-"+s.sufijo, lroe.BienesBaja, map[string]string{
		"ReferenciaBien": ref, "FechaOperacion": s.fecha, "Motivo": "T",
		"IdentiFacturaJustificante":          "J" + strings.ToUpper(s.sufijo),
		"Renta/Ganancia/GananciaTransmision": "50.00",
		"IVA/ProrrataAnoInicio":              "100", "IVA/RegularizacionTransmisionOtros": "-10.00"})
	if baja.Campos["Motivo"] != "T" || baja.Campos["IVA/RegularizacionTransmisionOtros"] != "-10.00" {
		t.Fatal("la baja no conserva transmisión y regularización IVA con signo")
	}
	modificada := modificarBienR04(t, s, base.Add(5*time.Minute), "r04-mod33-"+s.sufijo, baja,
		map[string]string{"Renta/Ganancia/GananciaTransmision": "55.00"})
	if modificada.Campos["IVA/RegularizacionTransmisionOtros"] != "-10.00" ||
		modificada.Campos["Renta/Ganancia/GananciaTransmision"] != "55.00" {
		t.Fatal("M00 baja alteró el importe IVA o no actualizó la ganancia")
	}
	fila := bienImportadoR04(t, s, ref, "Baja")
	if fila.Fecha != s.fecha {
		t.Fatal("la baja importada perdió la fecha de operación")
	}
	exigirIVARegularizacionR04(t, fila, "-10.00")
	anularBienR04(t, s, base.Add(7*time.Minute), "r04-anula33-"+s.sufijo, modificada)
	fila = bienImportadoR04(t, s, ref, "Baja")
	if fila.EstadoLroe == nil || *fila.EstadoLroe != "Anulado" || casillaBienR04(modelos.Simular303([]*registros.Lroe{fila}, 0, ""), "30") != "0.00" {
		t.Fatal("baja anulada sigue contribuyendo al IVA")
	}
	anularBienR04(t, s, base.Add(9*time.Minute), "r04-anula-padre33-"+s.sufijo, padre)
}

func TestContratoRemotoR04Regularizacion34(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	anterior, err := time.Parse("2006", s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	s.ejercicio = anterior.AddDate(-1, 0, 0).Format("2006")
	s.fecha = s.ejercicio + "-12-15"
	base := time.Now().Add(-30 * time.Minute)
	ref := "R" + s.sufijo
	s.identificar(t, map[string]any{"ejercicio": s.ejercicio, "bien": ref, "servicio": "solo pruebas"})
	sincronizarBienesR04(t, s, base)
	padre := altaBienR04(t, s, base.Add(time.Minute), "r04-padre34-"+s.sufijo, lroe.BienesAlta, bienPadreR04(ref, s.ejercicio+"-11-15", "S"))
	regularizacion := altaBienR04(t, s, base.Add(3*time.Minute), "r04-reg34-"+s.sufijo, lroe.BienesRegularizacion, map[string]string{
		"ReferenciaBien": ref, "ProrrataAnoInicio": "100", "ProrrataAnualDefinitiva": "80",
		"RegularizacionAnualDeduccion": "-10.00"})
	if regularizacion.Campos["RegularizacionAnualDeduccion"] != "-10.00" {
		t.Fatal("regularización anual sin importe firmado")
	}
	modificada := modificarBienR04(t, s, base.Add(5*time.Minute), "r04-mod34-"+s.sufijo, regularizacion,
		map[string]string{"RegularizacionAnualDeduccion": "-11.00"})
	if modificada.Campos["ProrrataAnoInicio"] != "100" || modificada.Campos["ProrrataAnualDefinitiva"] != "80" ||
		modificada.Campos["RegularizacionAnualDeduccion"] != "-11.00" {
		t.Fatal("M00 regularización perdió prorratas o signo")
	}
	fila := bienImportadoR04(t, s, ref, "Regularización anual")
	if fila.Fecha != "" || fila.FechaIva != s.ejercicio+"-12-31" {
		t.Fatal("regularización anual importada no se ancla a diciembre sin inventar fecha de operación")
	}
	exigirIVARegularizacionR04(t, fila, "-11.00")
	anularBienR04(t, s, base.Add(7*time.Minute), "r04-anula34-"+s.sufijo, modificada)
	fila = bienImportadoR04(t, s, ref, "Regularización anual")
	if fila.EstadoLroe == nil || *fila.EstadoLroe != "Anulado" || casillaBienR04(modelos.Simular303([]*registros.Lroe{fila}, 0, ""), "30") != "0.00" {
		t.Fatal("regularización anual anulada sigue contribuyendo al IVA")
	}
	anularBienR04(t, s, base.Add(9*time.Minute), "r04-anula-padre34-"+s.sufijo, padre)
}
