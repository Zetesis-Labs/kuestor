package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func guardarActuacion(t *testing.T, root, nombre, momento, base string, solo bool, real *Intento) *Expediente {
	t.Helper()
	e := &Expediente{Version: 1, Nombre: nombre, Momento: momento, Obligado: ane, Subcapitulo: lroe.Gastos.Codigo,
		Operacion: lroe.Modificacion, Ejercicio: "2024", Peticion: peticionFile, Base: base, SoloPruebas: solo,
		Registros: []Registro{{Clave: claveTienda}}, Real: real, carpeta: CarpetaEnvios + "/" + momento[:10] + "T" + momento[11:13] + momento[14:16] + momento[17:19] + "-" + nombre}
	folder := filepath.Join(root, e.Carpeta())
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := archivos.WriteJSON(filepath.Join(folder, expedienteFile), e, 0o600); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestComprobarActuacionesPreviasBloqueaSolapesEntreIndividualYLote(t *testing.T) {
	root := t.TempDir()
	previo := guardarActuacion(t, root, "lote", "2024-01-01T12:00:00Z", "consulta-a", false, nil)
	actual := guardarActuacion(t, root, "individual", "2024-01-01T12:01:00Z", "consulta-b", false, nil)
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("solape pendiente")
	}
	previo.SoloPruebas = true
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("semilla: %v", err)
	}
	previo.SoloPruebas = false
	previo.Real = &Intento{Tipo: tipoSinRespuesta}
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("resultado incierto")
	}
}

func TestComprobarActuacionesPreviasDistingueRechazoYCorreccionResuelta(t *testing.T) {
	root := t.TempDir()
	previo := guardarActuacion(t, root, "lote", "2024-01-01T12:00:00Z", "consulta-a", false,
		&Intento{Tipo: "ParcialmenteCorrecto", Registros: []lroe.Resultado{{ID: claveTienda, Estado: "Incorrecto"}}})
	actual := guardarActuacion(t, root, "individual", "2024-01-01T12:01:00Z", "consulta-b", false, nil)
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("rechazo explícito: %v", err)
	}
	previo.Real = &Intento{Tipo: "Correcto", Verificacion: &Verificacion{}, Registros: []lroe.Resultado{{ID: claveTienda, Estado: "Correcto"}}}
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("base nueva tras verificación: %v", err)
	}
	actual.Base = "consulta-a"
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("misma base tras verificación")
	}
	actual.Base = "consulta-b"
	actual.Momento = "2024-01-01T11:59:00Z"
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("expediente anterior al resuelto")
	}
}

func TestActuacionParcialResueltaPorRegistro(t *testing.T) {
	root := t.TempDir()
	previo := guardarActuacion(t, root, "lote", "2024-01-01T12:00:00Z", "consulta-a", false, nil)
	previo.Registros = append(previo.Registros, Registro{Clave: claveGasolinera})
	previo.Real = &Intento{Tipo: "ParcialmenteCorrecto", Registros: []lroe.Resultado{{ID: claveTienda, Estado: "Correcto"}, {ID: claveGasolinera, Estado: "Incorrecto"}}}
	guardar := func() {
		t.Helper()
		if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	guardar()
	actual := guardarActuacion(t, root, "individual", "2024-01-01T12:01:00Z", "consulta-b", false, nil)
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("aceptado sin verificación")
	}
	previo.Real.Verificacion = &Verificacion{Discrepancias: []lroe.Discrepancia{{Clave: claveGasolinera, Detalle: "rechazada"}}}
	guardar()
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("aceptado verificado por clave: %v", err)
	}
	previo.Real.Verificacion.Discrepancias = append(previo.Real.Verificacion.Discrepancias, lroe.Discrepancia{Clave: claveTienda, Detalle: "cambió"})
	guardar()
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("aceptado con discrepancia propia")
	}
}

func TestComprobarActuacionesPreviasSeparaEjercicios(t *testing.T) {
	root := t.TempDir()
	guardarActuacion(t, root, "origen", "2024-01-01T12:00:00Z", "consulta-a", false, nil)
	actual := guardarActuacion(t, root, "destino", "2024-01-01T12:01:00Z", "consulta-b", false, nil)
	actual.Ejercicio = "2025"
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatal(err)
	}
}

func TestEnviarRealNoIniciaSiHayActuacionSolapada(t *testing.T) {
	root := t.TempDir()
	guardarActuacion(t, root, "lote", "2024-01-01T12:00:00Z", "consulta-a", false, nil)
	actual := guardarActuacion(t, root, "individual", "2024-01-01T12:01:00Z", "consulta-b", false, nil)
	actual.Pruebas = &Intento{Tipo: "Correcto", Registros: []lroe.Resultado{{ID: claveTienda, Estado: "Correcto"}}, Verificacion: &Verificacion{}}
	if err := os.WriteFile(filepath.Join(root, actual.Carpeta(), peticionFile), []byte("peticion"), 0o600); err != nil {
		t.Fatal(err)
	}
	llamado := false
	err := Enviar(root, actual, time.Now(), func(string, []byte) (Respuesta, error) {
		llamado = true
		return Respuesta{}, nil
	}, false)
	if err == nil || llamado {
		t.Fatalf("el solape llegó al servicio: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, actual.Carpeta(), inicioRealFile)); !os.IsNotExist(err) {
		t.Fatalf("apuntó inicio real pese al bloqueo: %v", err)
	}
}

func TestActuacionAceptadaConErroresPermiteNuevaModificacionSoloConConsultaPosteriorValida(t *testing.T) {
	root := t.TempDir()
	previo := guardarActuacion(t, root, "primera-m00", "2026-10-22T14:00:00Z", "consulta-anterior", false,
		&Intento{Momento: "2026-10-22T14:00:30Z", Tipo: "Correcto", PeticionSHA256: "huella-peticion", Registros: []lroe.Resultado{{ID: claveTienda, Estado: "AceptadoConErrores"}}})
	previo.PeticionSHA256 = "huella-peticion"
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	base := "originales/lroe/servicio/2026-10-22T140100"
	actual := guardarActuacion(t, root, "segunda-m00", "2026-10-22T14:02:00Z", base, false, nil)
	folder := filepath.Join(root, base)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	guardarConsulta := func(contenido []byte, momento string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), contenido, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := archivos.WriteJSON(filepath.Join(folder, recordFile), record{Version: 1, Momento: momento, Servicio: Consulta, Obligado: ane.NIF}, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	original := strings.Replace(string(consultaDePrueba(t)), "<ResultadoConsulta>", `<Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.1</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>`+ane.NIF+`</NIF></ObligadoTributario></Cabecera><ResultadoConsulta>`, 1)
	guardarConsulta([]byte(original), "2026-10-22T14:00:00Z")
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("consulta anterior al acuse")
	}
	guardarConsulta([]byte(strings.ReplaceAll(strings.ReplaceAll(original, "<Cabecera>", "<OtraCabecera>"), "</Cabecera>", "</OtraCabecera>")), "2026-10-22T14:01:00Z")
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("consulta sin cabecera")
	}
	guardarConsulta([]byte(strings.Replace(original, "<NumFactura>4729</NumFactura>", "<NumFactura>otra</NumFactura>", 1)), "2026-10-22T14:01:00Z")
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("consulta sin anotación")
	}
	guardarConsulta([]byte(original), "2026-10-22T14:01:00Z")
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("consulta posterior con gasto vigente: %v", err)
	}
	if err := os.Remove(filepath.Join(folder, recordFile)); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("consulta sin procedencia guardada")
	}
	guardarConsulta([]byte(original), "2026-10-22T14:01:00Z")
	previo.Real.Registros[0].Estado = "Correcto"
	previo.Real.Verificacion = &Verificacion{Discrepancias: []lroe.Discrepancia{{Clave: claveTienda, Detalle: "cambio ajeno"}}}
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err != nil {
		t.Fatalf("aceptado con discrepancia y consulta posterior: %v", err)
	}
	previo.Real.Tipo = tipoSinRespuesta
	if err := archivos.WriteJSON(filepath.Join(root, previo.Carpeta(), expedienteFile), previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarActuacionesPrevias(root, actual); err == nil {
		t.Fatal("sin respuesta sin conciliación")
	}
}
