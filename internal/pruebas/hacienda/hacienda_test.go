package hacienda

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const clave = "clave-de-prueba"

var (
	ane   = lroe.Obligado{NIF: "00000000T", Nombre: "Ane", Apellido1: "Etxebarria", Apellido2: "Ejemplo"}
	ahora = time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
)

func nuevaRaiz(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	if _, err := arbol.Inicializar(raiz); err != nil {
		t.Fatal(err)
	}
	return raiz
}

func conectar(t *testing.T, s *Simulador, url string) lroeapi.Envio {
	t.Helper()
	envio, err := s.Conectar("", clave, url)
	if err != nil {
		t.Fatal(err)
	}
	return envio
}

func facturaPrueba(numero, base string) lroe.FacturaRecibida {
	return lroe.FacturaRecibida{EmisorNIF: "B00000011", EmisorNombre: "PROVEEDOR DE PRUEBA SL", Serie: "S", Numero: numero,
		FechaExpedicion: "2026-03-10", FechaRecepcion: "2026-03-10", FechaOperacion: "2026-03-10", TipoFactura: "F1", Descripcion: "Servicios de prueba",
		Clave: "01", ImporteTotal: "121.00", Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N", "Concepto": "623",
			"InversionSujetoPasivo": "N", "BaseImponible": base, "TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00", "CuotaIVADeducible": "21.00", "ImporteGastoIRPF": base}}}
}

func bienPrueba(referencia string) lroe.AltaBien {
	return lroe.AltaBien{Referencia: referencia, InversionIVA: "N", FechaOperacion: "2026-04-09", FechaInicioUtilizacion: "2026-04-09", Titulo: "P", TipoBien: "I", Descripcion: "Portátil de prueba",
		Epigrafe: "276300", PorcentajeAfectacion: "100.00", ValorAmortizableInicial: "1420.00", SistemaAmortizacion: "1"}
}

func sembrarTodo(t *testing.T, m *Mundo) {
	t.Helper()
	destino := Contraparte{Pais: "DE", TipoID: "02", ID: "DE000000000", Nombre: "BEISPIEL GMBH"}
	for _, e := range []Emitida{
		{Serie: "F2026", Numero: "001", Fecha: "2026-01-28", Destinatario: Contraparte{NIF: "F00000003", Nombre: "COOPERATIVA FICTICIA S.COOP."},
			Descripcion: "Servicios", Clave: "01", Epigrafe: "276300", Base: "3100.00", TipoIVA: "21.00", Cuota: "651.00", Retencion: "465.00", ImporteTotal: "3751.00"},
		{Serie: "F2026", Numero: "002", Fecha: "2026-10-10", Destinatario: destino, Descripcion: "Servicios", Clave: "01", Epigrafe: "276300", Base: "1800.00", CausaNoSujecion: "RL"},
	} {
		if err := m.SembrarEmitida(ane, "2026", e); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"A-1", "A-2"} {
		if err := m.SembrarRecibida(ane, "2026", facturaPrueba(n, "100.00")); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.SembrarGastoSinFactura(ane, "2026", lroe.GastoSinFactura{FechaOperacion: "2026-01-31", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "367.10"}); err != nil {
		t.Fatal(err)
	}
	if err := m.SembrarBien(ane, "2026", bienPrueba("PORTATIL-1")); err != nil {
		t.Fatal(err)
	}
}

func TestLaSiembraSeLeeConElCodigoDelProducto(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	s.RegistrosPorPagina(1)
	sembrarTodo(t, s.Real())
	raiz := nuevaRaiz(t)
	_, escrito, err := lroeapi.SincronizarEn(raiz, ahora, lroeapi.Titular{Obligado: ane}, []string{"2026", "2025"}, conectar(t, s, lroeapi.Consulta), lroeapi.Consulta)
	if err != nil || !escrito {
		t.Fatalf("sincronizar: %v %v", err, escrito)
	}
	carpetas, _ := filepath.Glob(filepath.Join(raiz, lroe.Carpeta, "*T*"))
	if len(carpetas) != 1 {
		t.Fatalf("carpetas %v", carpetas)
	}
	esperados := map[string]int{"1.1": 2, "1.2": 0, "2.1": 2, "2.2": 1, "3.1": 1, "3.2": 0, "3.3": 0, "3.4": 0}
	for _, sub := range lroe.Subcapitulos {
		total := 0
		paginas, _ := filepath.Glob(filepath.Join(carpetas[0], "140-2026-"+sub.Codigo+"-p*.xml"))
		for i := range paginas {
			datos, err := os.ReadFile(filepath.Join(carpetas[0], "140-2026-"+sub.Codigo+"-p"+string(rune('1'+i))+".xml"))
			if err != nil {
				t.Fatal(err)
			}
			info, filas, err := lroe.Leer(sub, datos)
			if err != nil || info.Numero != i+1 {
				t.Fatalf("%s página %d: %v %+v", sub.Codigo, i+1, err, info)
			}
			total += len(filas)
		}
		if total != esperados[sub.Codigo] {
			t.Errorf("%s: %d registros y se esperaban %d", sub.Codigo, total, esperados[sub.Codigo])
		}
	}
	if paginas, _ := filepath.Glob(filepath.Join(carpetas[0], "140-2026-1.1-p*.xml")); len(paginas) != 2 {
		t.Errorf("paginación de 1 registro: %d páginas", len(paginas))
	}
	if paginas, _ := filepath.Glob(filepath.Join(carpetas[0], "140-2025-2.1-p*.xml")); len(paginas) != 1 {
		t.Errorf("un ejercicio sin registros da una página: %d", len(paginas))
	}
}

func TestLaContrasenaYLaDireccionSeComprueban(t *testing.T) {
	s := Nuevo(clave, nil)
	if _, err := s.Conectar("", "otra", lroeapi.Consulta); err == nil || err.Error() != "contraseña incorrecta" {
		t.Fatalf("contraseña: %v", err)
	}
	if _, err := s.Conectar("", clave, "https://www.agenciatributaria.es/x"); err == nil {
		t.Fatal("una dirección ajena no es del simulador")
	}
	if _, err := s.Conectar(t.TempDir(), clave, lroeapi.Consulta); err == nil {
		t.Fatal("sin certificado guardado")
	}
}

func TestLosDosMundosNoSeMezclan(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	if err := s.Real().SembrarRecibida(ane, "2026", facturaPrueba("R-1", "100.00")); err != nil {
		t.Fatal(err)
	}
	raiz := nuevaRaiz(t)
	titular := lroeapi.Titular{Obligado: ane}
	if _, _, err := lroeapi.SincronizarEn(raiz, ahora, titular, []string{"2026"}, conectar(t, s, lroeapi.ConsultaPruebas), lroeapi.ConsultaPruebas); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(filepath.Join(raiz, filepath.Dir(rutaConsulta(t, raiz)), "140-2026-2.1-p1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if info, _, err := lroe.Leer(lroe.Gastos, datos); err != nil || info.Registros != 0 {
		t.Fatalf("pruebas ve lo del real: %v %+v", err, info)
	}
	envio := conectar(t, s, lroeapi.PresentacionPruebas)
	expediente, err := lroeapi.PrepararAltaGastos(raiz, ahora, "mundos", ane, lroeapi.AltasGastos{Ejercicio: "2026", Facturas: []lroe.FacturaRecibida{facturaPrueba("R-1", "100.00")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(raiz, expediente, ahora, envio, true); err != nil || expediente.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("la misma factura es nueva en pruebas: %v %+v", err, expediente.Pruebas)
	}
	if err := s.Real().SembrarRecibida(ane, "2026", facturaPrueba("R-1", "100.00")); err == nil {
		t.Fatal("la siembra duplicada en el real tiene que fallar")
	}
}

func rutaConsulta(t *testing.T, raiz string) string {
	t.Helper()
	carpetas, _ := filepath.Glob(filepath.Join(raiz, lroe.Carpeta, "*T*"))
	if len(carpetas) == 0 {
		t.Fatal("sin consulta guardada")
	}
	return strings.TrimPrefix(carpetas[len(carpetas)-1], raiz+"/") + "/x"
}

func ensayarYEnviar(t *testing.T, s *Simulador, raiz string, e *lroeapi.Expediente, momento time.Time) time.Time {
	t.Helper()
	if err := lroeapi.Enviar(raiz, e, momento, conectar(t, s, lroeapi.PresentacionPruebas), true); err != nil {
		t.Fatal(err)
	}
	if e.Pruebas.Tipo != "Correcto" {
		t.Fatalf("ensayo %s: %+v", e.Pruebas.Tipo, e.Pruebas.Registros)
	}
	momento = momento.Add(time.Minute)
	if err := lroeapi.VerificarEnPruebas(raiz, e, momento, conectar(t, s, lroeapi.ConsultaPruebas)); err != nil {
		t.Fatal(err)
	}
	if e.RequiereVerificacion() && (e.Pruebas.Verificacion == nil || len(e.Pruebas.Verificacion.Discrepancias) != 0) {
		t.Fatalf("verificación en pruebas: %+v", e.Pruebas.Verificacion)
	}
	momento = momento.Add(time.Minute)
	if err := lroeapi.Enviar(raiz, e, momento, conectar(t, s, lroeapi.Presentacion), false); err != nil {
		t.Fatal(err)
	}
	if e.Estado != "enviado" {
		t.Fatalf("estado %s: %+v", e.Estado, e.Real)
	}
	momento = momento.Add(time.Minute)
	if _, _, err := lroeapi.SincronizarEn(raiz, momento, lroeapi.Titular{Obligado: ane}, []string{"2026"}, conectar(t, s, lroeapi.Consulta), lroeapi.Consulta); err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.VerificarEnReal(raiz, e, momento); err != nil {
		t.Fatal(err)
	}
	if e.RequiereVerificacion() && (e.Real.Verificacion == nil || len(e.Real.Verificacion.Discrepancias) != 0) {
		t.Fatalf("verificación en real: %+v", e.Real.Verificacion)
	}
	return momento.Add(time.Minute)
}

func TestElAltaDeUnaFacturaRecibidaNoDaDiferenciasEnPruebasNiEnElReal(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	raiz := nuevaRaiz(t)
	e, err := lroeapi.PrepararAltaGastos(raiz, ahora, "alta-21", ane, lroeapi.AltasGastos{Ejercicio: "2026", Facturas: []lroe.FacturaRecibida{facturaPrueba("N-1", "100.00")}})
	if err != nil {
		t.Fatal(err)
	}
	ensayarYEnviar(t, s, raiz, e, ahora)
}

func TestElAltaDeUnBienNoDaDiferenciasEnPruebasNiEnElReal(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	raiz := nuevaRaiz(t)
	if _, _, err := lroeapi.SincronizarEn(raiz, ahora, lroeapi.Titular{Obligado: ane}, []string{"2026"}, conectar(t, s, lroeapi.Consulta), lroeapi.Consulta); err != nil {
		t.Fatal(err)
	}
	e, err := lroeapi.PrepararBienes(raiz, ahora.Add(time.Second), "bien-31", ane, lroeapi.Bienes{Ejercicio: "2026", Bienes: []lroe.AltaBien{bienPrueba("MONITOR-1")}})
	if err != nil {
		t.Fatal(err)
	}
	ensayarYEnviar(t, s, raiz, e, ahora.Add(time.Minute))
	repetido, err := lroeapi.PrepararBienes(raiz, ahora.Add(time.Hour), "bien-32", ane, lroeapi.Bienes{Ejercicio: "2026", Bienes: []lroe.AltaBien{bienPrueba("MONITOR-1")}})
	if err == nil {
		if err := lroeapi.Enviar(raiz, repetido, ahora.Add(time.Hour), conectar(t, s, lroeapi.PresentacionPruebas), true); err != nil || repetido.Pruebas.Registros[0].Estado != "Incorrecto" {
			t.Fatalf("un bien repetido se rechaza: %v %+v", err, repetido.Pruebas)
		}
	}
}

func TestElAltaDeUnGastoSinFacturaQuedaTalComoSeEnvio(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	raiz := nuevaRaiz(t)
	gasto := lroe.GastoSinFactura{FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "367.10"}
	e, err := lroeapi.Preparar(raiz, ahora, "alta-22", ane, "2026", lroe.Alta, []lroe.GastoSinFactura{gasto}, map[string]string{gasto.ID(): "Cuota"})
	if err != nil {
		t.Fatal(err)
	}
	peticion, _ := os.ReadFile(filepath.Join(raiz, e.Carpeta(), "peticion.xml"))
	for _, url := range []string{lroeapi.PresentacionPruebas, lroeapi.Presentacion} {
		if err := lroeapi.Enviar(raiz, e, ahora, conectar(t, s, url), url == lroeapi.PresentacionPruebas); err != nil {
			t.Fatal(err)
		}
	}
	for _, url := range []string{lroeapi.ConsultaPruebas, lroeapi.Consulta} {
		pagina, err := conectar(t, s, url)(lroe.Cabecera(ane, lroe.GastosSinFactura, "2026"), lroe.Peticion(ane, lroe.GastosSinFactura, "2026", 1))
		if err != nil {
			t.Fatal(err)
		}
		if d, err := lroe.VerificarGastosSinFactura(peticion, pagina.XML); err != nil || len(d) != 0 {
			t.Fatalf("%s: %v %v", url, err, d)
		}
	}
	duplicada, err := lroeapi.Preparar(raiz, ahora.Add(time.Minute), "alta-22-bis", ane, "2026", lroe.Alta, []lroe.GastoSinFactura{gasto}, map[string]string{gasto.ID(): "Cuota"})
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(raiz, duplicada, ahora.Add(time.Minute), conectar(t, s, lroeapi.PresentacionPruebas), true); err != nil {
		t.Fatal(err)
	}
	if r := duplicada.Pruebas.Registros[0]; duplicada.Pruebas.Tipo != "Incorrecto" || r.Estado != "Incorrecto" || r.Codigo != "B4_2000003" || r.Descripcion != "Registro duplicado" {
		t.Fatalf("duplicado: %+v %+v", duplicada.Pruebas, r)
	}
	inexistente := lroe.GastoSinFactura{FechaOperacion: "2026-03-31", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "367.10"}
	peticionMod, err := lroe.EscribirGastosSinFactura(ane, "2026", lroe.Modificacion, []lroe.GastoSinFactura{inexistente})
	if err != nil {
		t.Fatal(err)
	}
	respuesta, err := conectar(t, s, lroeapi.PresentacionPruebas)("", peticionMod)
	if err != nil || respuesta.Tipo != "Incorrecto" {
		t.Fatalf("modificar lo que no existe: %v %s", err, respuesta.Tipo)
	}
	_, resultados, err := lroe.LeerRespuestaGastosSinFactura(respuesta.XML)
	if err != nil || len(resultados) != 1 || resultados[0].Codigo != "B4_2000004" {
		t.Fatalf("%v %+v", err, resultados)
	}
}

func TestUnaModificacionYUnaAnulacionDel21NoDanDiferencias(t *testing.T) {
	s := Nuevo(clave, func() time.Time { return ahora })
	for _, mundo := range []*Mundo{s.Real(), s.Pruebas()} {
		if err := mundo.SembrarRecibida(ane, "2026", facturaPrueba("M-1", "100.00")); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Real().SembrarRecibida(ane, "2026", facturaPrueba("M-2", "100.00")); err != nil {
		t.Fatal(err)
	}
	raiz := nuevaRaiz(t)
	titular := lroeapi.Titular{Obligado: ane}
	if _, _, err := lroeapi.SincronizarEn(raiz, ahora, titular, []string{"2026"}, conectar(t, s, lroeapi.Consulta), lroeapi.Consulta); err != nil {
		t.Fatal(err)
	}
	claveM1 := "2.1|B00000011|S|M-1|2026-03-10"
	ajustes := lroeapi.Ajustes{Ejercicio: "2026", Ajustes: []lroe.AjusteGasto{{Clave: claveM1, Nota: "concepto", Lineas: []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"Concepto": "629"}}}}}}
	modificacion, err := lroeapi.PrepararGastos(raiz, ahora.Add(time.Minute), "modif-21", ane, ajustes, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	momento := ensayarYEnviar(t, s, raiz, modificacion, ahora.Add(2*time.Minute))
	semilla, anulacion, err := lroeapi.PrepararAnulacionGastos(raiz, momento, "anula-21", ane, "2026", "2.1|B00000011|S|M-2|2026-03-10", "duplicada", huella(t, raiz, "2026", "2.1|B00000011|S|M-2|2026-03-10"))
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(raiz, semilla, momento, conectar(t, s, lroeapi.PresentacionPruebas), true); err != nil || semilla.Pruebas.Tipo != "Correcto" {
		t.Fatalf("semilla: %v %+v", err, semilla.Pruebas)
	}
	ensayarYEnviar(t, s, raiz, anulacion, momento.Add(time.Minute))
	pagina, err := conectar(t, s, lroeapi.Consulta)(lroe.Cabecera(ane, lroe.Gastos, "2026"), lroe.Peticion(ane, lroe.Gastos, "2026", 1))
	if err != nil {
		t.Fatal(err)
	}
	gastos, err := lroe.LeerGastosRecibidos(pagina.XML)
	if err != nil {
		t.Fatal(err)
	}
	estados := map[string]string{}
	for _, g := range gastos {
		estados[g.Clave] = g.Estado
	}
	if estados["2.1|B00000011|S|M-2|2026-03-10"] != "Anulado" || estados[claveM1] != "Correcto" {
		t.Fatalf("estados %v", estados)
	}
	if _, resultados, err := lroe.LeerRespuestaAnulacionGastosConFactura(mustLeer(t, raiz, anulacion)); err != nil || len(resultados) != 1 || resultados[0].Estado != "Correcto" {
		t.Fatalf("acuse de anulación: %v %+v", err, resultados)
	}
	otra, err := conectar(t, s, lroeapi.Presentacion)("", mustPeticion(t, raiz, anulacion))
	if err != nil || otra.Tipo != "Incorrecto" {
		t.Fatalf("anular lo ya anulado: %v %s", err, otra.Tipo)
	}
}

func huella(t *testing.T, raiz, ejercicio, clave string) string {
	t.Helper()
	carpetas, _ := filepath.Glob(filepath.Join(raiz, lroe.Carpeta, "*T*"))
	ultima := carpetas[len(carpetas)-1]
	var paginas [][]byte
	for i := 1; ; i++ {
		datos, err := os.ReadFile(filepath.Join(ultima, "140-"+ejercicio+"-2.1-p"+string(rune('0'+i))+".xml"))
		if err != nil {
			break
		}
		paginas = append(paginas, datos)
	}
	gastos, err := lroe.LeerGastosRecibidos(paginas...)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gastos {
		if g.Clave == clave {
			return lroe.HuellaGastoRecibido(g)
		}
	}
	t.Fatalf("no está %s", clave)
	return ""
}

func mustPeticion(t *testing.T, raiz string, e *lroeapi.Expediente) []byte {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(raiz, e.Carpeta(), "peticion.xml"))
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func mustLeer(t *testing.T, raiz string, e *lroeapi.Expediente) []byte {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(raiz, e.Carpeta(), e.Real.Respuesta))
	if err != nil {
		t.Fatal(err)
	}
	return datos
}
