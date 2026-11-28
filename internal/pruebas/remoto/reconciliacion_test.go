package remoto

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestContratoRemotoConciliacion(t *testing.T) {
	s := nuevoEscenario(t)
	factura := facturaImportes(s, "C"+s.sufijo)
	clave := claveFactura(factura)
	s.identificar(t, map[string]string{"ejercicio": s.ejercicio, "factura": clave, "fuente": "KA-01716",
		"escenario":     "Alta en sandbox oficial; pérdida del acuse simulada mediante un nuevo real-inicio.json con destino de pruebas. Sin envío a producción.",
		"acuse_control": "acuse-control-sandbox.xml, fuera del expediente para no sustituir la respuesta perdida",
		"limpieza":      "sin anulación automatizada; conservar evidencia y reconciliar antes de cualquier repetición"})
	if gastoDePaginas(t, s.paginas(t, "antes-conciliacion", lroe.Gastos), clave) {
		t.Fatal("la clave ya existe en pruebas; no se enviará")
	}
	expediente, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "conciliacion-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	carpeta := filepath.Join(s.raiz, expediente.Carpeta())
	originales := map[string][]byte{}
	for _, nombre := range []string{"envio.json", "peticion.xml"} {
		originales[nombre], err = os.ReadFile(filepath.Join(carpeta, nombre))
		if err != nil {
			t.Fatal(err)
		}
	}
	inicio := time.Now()
	respuesta, envioErr := s.presentar(lroe.Cabecera(s.obligado, lroe.Gastos, s.ejercicio), originales["peticion.xml"])
	if len(respuesta.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "acuse-control-sandbox.xml"), respuesta.XML); err != nil {
			t.Fatal(err)
		}
	}
	if err := archivos.CrearJSON(filepath.Join(s.raiz, "acuse-control-sandbox.json"), respuesta); err != nil {
		t.Fatal(err)
	}
	if envioErr != nil || respuesta.Tipo != "Correcto" {
		t.Fatalf("alta en sandbox no confirmada; conservar artefactos y reconciliar antes de repetir: %v", envioErr)
	}
	_, registros, err := lroe.LeerRespuestaGastosConFactura(respuesta.XML)
	if err != nil || len(registros) != 1 || registros[0].ID != clave || registros[0].Estado != "Correcto" {
		t.Fatalf("el acuse de control no confirma la única factura del ensayo: %v", err)
	}
	if err := archivos.CrearJSON(filepath.Join(carpeta, "real-inicio.json"), map[string]string{
		"momento": inicio.Format(time.RFC3339Nano), "servicio": lroeapi.PresentacionPruebas,
		"peticion_sha256": archivos.DigestBytes(originales["peticion.xml"]),
	}); err != nil {
		t.Fatal(err)
	}
	expediente, err = lroeapi.LeerExpediente(s.raiz, expediente.Carpeta())
	if err != nil || expediente.Estado != "sin_respuesta" || expediente.Real == nil || expediente.Real.Tipo != "SinRespuesta" {
		t.Fatalf("la pérdida del acuse debe reconstruirse como envío sin respuesta: %v", err)
	}
	intentoOriginal, err := json.Marshal(expediente.Real)
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 2; n++ {
		if err := lroeapi.Reconciliar(s.raiz, expediente, time.Now(), s.consultar, lroeapi.ConsultaPruebas); err != nil {
			t.Fatalf("conciliación %d con consulta oficial: %v", n, err)
		}
		expediente, err = lroeapi.LeerExpediente(s.raiz, expediente.Carpeta())
		if err != nil {
			t.Fatal(err)
		}
		if expediente.Estado != "confirmado_por_consulta" || expediente.Conciliacion == nil ||
			expediente.Conciliacion.Resultado != "coincide" || len(expediente.Conciliacion.Discrepancias) != 0 ||
			len(expediente.Conciliaciones) != n {
			t.Fatalf("la consulta debe confirmar la anotación y conservar %d conciliaciones", n)
		}
		actual, err := json.Marshal(expediente.Real)
		if err != nil || !bytes.Equal(actual, intentoOriginal) {
			t.Fatal("la conciliación ha alterado el intento original sin respuesta")
		}
		if expediente.Real.Respuesta != "" || expediente.Real.Identificativo != "" ||
			expediente.Real.Presentacion.Fecha != "" || len(expediente.Real.Registros) != 0 {
			t.Fatal("la consulta no puede inventar el acuse perdido")
		}
		c := expediente.Conciliacion
		if len(c.Registros) != 1 || c.Registros[0].Clave != clave || c.Registros[0].Estado != "coincide" ||
			len(c.Consultas) == 0 || c.ServicioConsulta != lroeapi.ConsultaPruebas {
			t.Fatal("falta la evidencia oficial de la factura conciliada")
		}
		for _, nombre := range c.Consultas {
			datos, err := os.ReadFile(filepath.Join(carpeta, nombre))
			if err != nil || archivos.DigestBytes(datos) != c.HuellasConsultas[nombre] {
				t.Fatal("la evidencia de consulta debe quedar archivada con su huella")
			}
		}
	}
	llamadas := 0
	err = lroeapi.Enviar(s.raiz, expediente, time.Now(), func(string, []byte) (lroeapi.Respuesta, error) {
		llamadas++
		return lroeapi.Respuesta{}, nil
	}, false)
	if err == nil || llamadas != 0 {
		t.Fatal("el expediente conciliado no debe poder reenviarse")
	}
	for nombre, original := range originales {
		actual, err := os.ReadFile(filepath.Join(carpeta, nombre))
		if err != nil || !bytes.Equal(actual, original) {
			t.Fatalf("se ha alterado el original %s", nombre)
		}
	}
	exigirUnaClave(t, s.paginas(t, "tras-conciliacion", lroe.Gastos), clave)
	t.Logf("evidencia de conciliación oficial: %s", s.raiz)
}
