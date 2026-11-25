package expedientes_test

import (
	"encoding/json"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

func TestVersionConservaCifrasAceptadas(t *testing.T) {
	s := expedientes.Instantanea{Cifras: map[string]string{"resultado": "123.45"}, CalculoOriginal: json.RawMessage(`{"resultado":"123.45"}`)}
	v, err := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, s, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	s.Cifras["resultado"] = "999.00"
	if v.Instantanea.Cifras["resultado"] != "123.45" || v.ID == "" || v.SHA256 == "" {
		t.Fatalf("versión no congelada: %+v", v)
	}
}

func TestPresentacionDiscrepanteSeConservaSinVerificar(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": "123.45"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	d := expedientes.DocumentoDeclaracion{Ruta: "originales/declaracion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Clase: "declaracion", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R1", Cifras: map[string]string{"resultado": "123.45"}}}
	j := d
	j.Observado = &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R2", FechaPresentacion: "2026-04-02"}
	h, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &j})
	if err != nil {
		t.Fatal(err)
	}
	if h.ID == "" || h.Contraste.Verificado || len(h.Contraste.Pendientes) == 0 {
		t.Fatalf("discrepancia ignorada: %+v", h)
	}
	j.Observado.Registro = "R1"
	h, err = expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &j})
	if err != nil || !h.Contraste.Verificado {
		t.Fatalf("concordantes no verifican: %+v %v", h, err)
	}
}

func TestLibroActualNoRevocaPresentacionHistoricaYPagoEsSeparado(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "349", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"total": "100.00", "operadores": "1"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	d := expedientes.DocumentoDeclaracion{Ruta: "originales/presentacion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "349", Ejercicio: 2026, Periodo: "1T", Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: map[string]string{"total": "100.00", "operadores": "1"}}}
	h, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d})
	if err != nil {
		t.Fatal(err)
	}
	actual := v.Instantanea
	actual.Cifras = map[string]string{"total": "200.00", "operadores": "1"}
	estado := expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{h}, &actual)
	if estado.Estado != "verificado" || !estado.ActualDifiere || estado.Pago.Estado != "pendiente" || !estado.Efectiva {
		t.Fatalf("estado incorrecto: %+v", estado)
	}
	v.CorrigeVersionID = "anterior"
	v.RequiereResolucion = true
	estado = expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{h}, nil)
	if estado.Efectiva {
		t.Fatal("corrección sin resolución sustituyó la anterior")
	}
}

func TestCifrasAusentesEInstantaneaIncompletaNoSeVerifican(t *testing.T) {
	for _, incompleta := range []bool{false, true} {
		v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": "0.00"}, CalculoOriginal: json.RawMessage(`{}`), Incompleta: incompleta}, "2026-04-01T12:00:00Z", "titular", "", false)
		cifras := map[string]string{}
		if incompleta {
			cifras["resultado"] = "0.00"
		}
		d := expedientes.DocumentoDeclaracion{Ruta: "originales/presentacion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: cifras}}
		h, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d})
		if err != nil {
			t.Fatal(err)
		}
		if h.Contraste.Verificado {
			t.Fatalf("falta de evidencia se interpretó como cero/completa: %+v", h)
		}
	}
}

func TestVersionRechazaCifrasNoDecimales(t *testing.T) {
	for _, importe := range []string{"", "NaN", "1/2", "1e3"} {
		_, err := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": importe}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
		if err == nil {
			t.Fatalf("aceptó importe %q", importe)
		}
	}
}

func TestCorreccionSoloEsEfectivaConPresentacionYResolucion(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": "25.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "anterior", true)
	d := expedientes.DocumentoDeclaracion{Ruta: "originales/presentacion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: map[string]string{"resultado": "25.00"}}}
	p, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d})
	if err != nil {
		t.Fatal(err)
	}
	r, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "resolucion", VersionID: v.ID, Momento: "2026-04-03T12:00:00Z", Actor: "titular", Resolucion: &expedientes.ResolucionDeclaracion{Resultado: "aceptada", Documento: d}})
	if err != nil {
		t.Fatal(err)
	}
	if expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{r}, nil).Efectiva {
		t.Fatal("resolución sin presentación aplicada")
	}
	if !expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{r, p}, nil).Efectiva {
		t.Fatal("presentación y resolución no aplicadas")
	}
	pago, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "pago", VersionID: v.ID, Momento: "2026-04-04T12:00:00Z", Actor: "titular", Pago: &expedientes.PagoDeclaracion{Estado: "pagado", Importe: "25.00", Fecha: "2026-04-04"}})
	if err != nil {
		t.Fatal(err)
	}
	estado := expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{pago}, nil)
	if estado.Efectiva || estado.Estado == "verificado" || estado.Pago.Estado != "pagado" {
		t.Fatalf("pago sustituyó presentación: %+v", estado)
	}
}

func TestRegistroComunVinculaJustificanteSinPeriodoPeroNoContradicciones(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": "25.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	d := expedientes.DocumentoDeclaracion{Ruta: "originales/declaracion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R1", Cifras: map[string]string{"resultado": "25.00"}}}
	j := expedientes.DocumentoDeclaracion{Ruta: "originales/justificante.pdf", SHA256: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Registro: "R1", FechaPresentacion: "2026-04-02"}}
	h, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &j})
	if err != nil {
		t.Fatal(err)
	}
	if !h.Contraste.Verificado {
		t.Fatalf("registro común explícito no enlaza: %+v", h.Contraste)
	}
	if h.Justificante.Observado.Periodo != "" {
		t.Fatal("se inventó período observado")
	}
	j.Observado.Ejercicio = 2025
	h, err = expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &j})
	if err != nil {
		t.Fatal(err)
	}
	if h.Contraste.Verificado {
		t.Fatal("registro común ocultó contradicción explícita")
	}
}

func TestNuevaPresentacionDiscrepanteNoRevocaLaVerificada(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"resultado": "25.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	d := expedientes.DocumentoDeclaracion{Ruta: "originales/presentacion.pdf", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Observado: &expedientes.DatosDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T", Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: map[string]string{"resultado": "25.00"}}}
	h, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d})
	if err != nil {
		t.Fatal(err)
	}
	d.Observado.Cifras["extra"] = "7.00"
	pendiente, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-03T12:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d})
	if err != nil {
		t.Fatal(err)
	}
	if pendiente.Contraste.Verificado {
		t.Fatal("casilla adicional no cero fue ignorada")
	}
	e := expedientes.EstadoVersion(v, []expedientes.HechoDeclaracion{pendiente, h}, nil)
	if e.Estado != "verificado" || e.Presentacion.ID != h.ID || e.UltimoIntento.ID != pendiente.ID || !e.Efectiva {
		t.Fatalf("presentación histórica revocada: %+v", e)
	}
}

func TestCambiarTextoDeAvisoOCatalogoNoCambiaCifrasAceptadas(t *testing.T) {
	v, err := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "3T"}, expedientes.Instantanea{Cifras: map[string]string{"36": "21.00"}, Advertencias: []string{"Texto anterior"}, CalculoOriginal: json.RawMessage(`{"diferencias":[],"avisos":["Texto anterior"]}`)}, "2026-10-20T10:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	actual := expedientes.Instantanea{Cifras: map[string]string{"36": "21.00"}, Advertencias: []string{"Texto reformulado"}, CalculoOriginal: json.RawMessage(`{"diferencias":[{"declarado":"20.00"}],"avisos":["Texto reformulado"]}`)}
	if expedientes.EstadoVersion(v, nil, &actual).ActualDifiere {
		t.Fatal("cambio documental confundido con cambio de cifras")
	}
	actual.Incompleta = true
	if !expedientes.EstadoVersion(v, nil, &actual).ActualDifiere {
		t.Fatal("nueva limitación no se advierte")
	}
}

func TestPagadoExigeImportePositivoYFecha(t *testing.T) {
	v, _ := expedientes.PrepararVersion(expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}, expedientes.Instantanea{Cifras: map[string]string{"36": "25.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	for _, p := range []expedientes.PagoDeclaracion{{Estado: "pagado"}, {Estado: "pagado", Importe: "25.00"}, {Estado: "pagado", Importe: "-25.00", Fecha: "2026-04-01"}, {Estado: "pagado", Importe: "25.00", Fecha: "2026-02-30"}} {
		if _, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "pago", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Pago: &p}); err == nil {
			t.Fatalf("pago incompleto admitido: %+v", p)
		}
	}
}
