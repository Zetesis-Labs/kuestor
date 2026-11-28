package remoto

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func filas22(t *testing.T, paginas [][]byte, clave string) []map[string]string {
	t.Helper()
	var elegidas []map[string]string
	for _, pagina := range paginas {
		_, filas, err := lroe.Leer(lroe.GastosSinFactura, pagina)
		if err != nil {
			t.Fatal(err)
		}
		for _, fila := range filas {
			gasto, err := lroe.GastoSinFacturaDeFila(fila)
			if err != nil {
				t.Fatal(err)
			}
			if gasto.ID() != clave {
				continue
			}
			campos := map[string]string{}
			for _, nombre := range fila.Keys() {
				valor, _ := fila.Get(nombre)
				campos[nombre], _ = valor.(string)
			}
			elegidas = append(elegidas, campos)
		}
	}
	return elegidas
}

func importada22(t *testing.T, filas []*registros.Lroe, clave string) *registros.Lroe {
	t.Helper()
	var encontrada *registros.Lroe
	for _, fila := range filas {
		if fila.Tipo != "gasto" || fila.CamposOrigen == nil {
			continue
		}
		capitulo, _ := fila.CamposOrigen.Get("Subcapítulo")
		if texto, _ := capitulo.(string); len(texto) < 3 || texto[:3] != "2.2" {
			continue
		}
		gasto, err := lroe.GastoSinFacturaDeFila(fila.CamposOrigen)
		if err != nil {
			t.Fatal(err)
		}
		if gasto.ID() == clave {
			if encontrada != nil {
				t.Fatalf("la importación duplicó la anotación %s", clave)
			}
			encontrada = fila
		}
	}
	if encontrada == nil {
		t.Fatalf("falta la anotación importada %s", clave)
	}
	return encontrada
}

func TestContratoRemotoModificacion22(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	antes := s.paginas(t, "antes-modificacion22", lroe.GastosSinFactura)
	ocupadas := map[string]bool{}
	for _, pagina := range antes {
		_, filas, err := lroe.Leer(lroe.GastosSinFactura, pagina)
		if err != nil {
			t.Fatal(err)
		}
		for _, fila := range filas {
			gasto, err := lroe.GastoSinFacturaDeFila(fila)
			if err != nil {
				t.Fatal(err)
			}
			ocupadas[gasto.ID()] = true
		}
	}
	azar, err := strconv.ParseUint(s.sufijo, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	gasto := lroe.GastoSinFactura{FechaOperacion: s.fecha, Epigrafe: "164500", Concepto: "64201", Importe: "371.51"}
	for intento := 0; intento < 99; intento++ {
		gasto.Linea = int((azar+uint64(intento))%99) + 1
		if !ocupadas[gasto.ID()] {
			break
		}
	}
	if ocupadas[gasto.ID()] {
		t.Fatal("no queda línea libre para el gasto sintético 2.2 del mes anterior")
	}
	if err := gasto.Validar(s.ejercicio); err != nil {
		t.Fatal(err)
	}
	clave := gasto.ID()
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio, "gasto": clave,
		"importe_inicial": "371.51", "importe_modificado": "371.52", "servicio": "solo pruebas"})

	momentoAlta := time.Now().Add(-time.Minute)
	alta, err := lroeapi.Preparar(s.raiz, momentoAlta, "alta-modificacion22-"+s.sufijo, s.obligado, s.ejercicio,
		lroe.Alta, []lroe.GastoSinFactura{gasto}, map[string]string{clave: "Cuota sintética para modificar"})
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(s.raiz, alta, momentoAlta, s.presentar, true); err != nil {
		t.Fatalf("alta sin respuesta concluyente: %v; reconcilia NIF %s, ejercicio %s, clave %s, artefactos %s antes de repetir",
			err, s.obligado.NIF, s.ejercicio, clave, s.raiz)
	}
	if alta.Pruebas == nil || alta.Pruebas.Tipo != "Correcto" || len(alta.Pruebas.Registros) != 1 ||
		alta.Pruebas.Registros[0].ID != clave || alta.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("acuse de alta no correcto para %s: %+v", clave, alta.Pruebas)
	}
	consultaAlta := s.paginas(t, "tras-alta-modificacion22", lroe.GastosSinFactura)
	if filas := filas22(t, consultaAlta, clave); len(filas) != 1 || filas[0]["Estado"] != "Correcto" ||
		filas[0]["Importe gasto IRPF 1"] != "371,51 €" {
		t.Fatalf("alta 2.2 no confirmada para %s: %+v", clave, filas)
	}
	importadaAntes := importada22(t, sincronizarLibro(t, s, momentoAlta.Add(time.Second)), clave)
	if importe, _ := importadaAntes.CamposOrigen.Get("Importe gasto IRPF 1"); importe != "371,51 €" {
		t.Fatalf("importe inicial importado: %v", importe)
	}
	exigirDeduccion303(t, []*registros.Lroe{importadaAntes}, "0.00")

	revision, err := lroeapi.RevisarGastosSinFactura(s.raiz, s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	huella := ""
	for _, revisado := range revision.Gastos {
		if revisado.Clave == clave {
			if revisado.Estado != "Correcto" || revisado.Gasto.Importe != "371.51" {
				t.Fatalf("revisión 2.2 inesperada para %s: %+v", clave, revisado)
			}
			huella = revisado.Huella
		}
	}
	if huella == "" {
		t.Fatalf("revisión sin huella de %s", clave)
	}
	carpetaAlta := filepath.Join(s.raiz, filepath.FromSlash(alta.Carpeta()))
	peticionAlta, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	acuseAlta, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil {
		t.Fatal(err)
	}

	_, modificacion, err := lroeapi.PrepararModificacionSinFactura(s.raiz, time.Now(), "modificacion22-"+s.sufijo,
		s.obligado, s.ejercicio, clave, "371.52", "Corrección sintética del importe IRPF", huella)
	if err != nil {
		t.Fatal(err)
	}
	if modificacion.Operacion != lroe.Modificacion || modificacion.Esquema != lroe.EsquemaAltaGastosSinFactura ||
		len(modificacion.Registros) != 1 || modificacion.Registros[0].Clave != clave {
		t.Fatalf("expediente M00 incorrecto: operación %s, esquema %s, registros %+v", modificacion.Operacion,
			modificacion.Esquema, modificacion.Registros)
	}
	if err := lroeapi.Enviar(s.raiz, modificacion, time.Now().Add(time.Second), s.presentar, true); err != nil {
		t.Fatalf("M00 sin respuesta concluyente: %v; reconcilia NIF %s, ejercicio %s, clave %s, artefactos %s antes de repetir",
			err, s.obligado.NIF, s.ejercicio, clave, s.raiz)
	}
	if modificacion.Pruebas == nil || modificacion.Pruebas.Tipo != "Correcto" || len(modificacion.Pruebas.Registros) != 1 ||
		modificacion.Pruebas.Registros[0].ID != clave || modificacion.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("acuse M00 no correcto para %s: %+v", clave, modificacion.Pruebas)
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, modificacion, time.Now().Add(2*time.Second), s.consultar); err != nil {
		t.Fatalf("verificación M00: %v; artefactos %s", err, s.raiz)
	}
	if modificacion.Pruebas.Verificacion == nil || len(modificacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("M00 no verificada: %+v; artefactos %s", modificacion.Pruebas.Verificacion, s.raiz)
	}
	consultaModificada := s.paginas(t, "tras-modificacion22", lroe.GastosSinFactura)
	filasModificadas := filas22(t, consultaModificada, clave)
	if len(filasModificadas) != 1 || filasModificadas[0]["Estado"] != "Correcto" ||
		filasModificadas[0]["Importe gasto IRPF 1"] != "371,52 €" {
		t.Fatalf("consulta M00: %d filas para %s, esperado importe 371,52 €", len(filasModificadas), clave)
	}
	importadaDespues := importada22(t, sincronizarLibro(t, s, time.Now().Add(3*time.Second)), clave)
	if importe, _ := importadaDespues.CamposOrigen.Get("Importe gasto IRPF 1"); importe != "371,52 €" ||
		importadaDespues.EstadoLroe == nil || *importadaDespues.EstadoLroe != "Correcto" {
		t.Fatalf("gasto importado tras M00: estado %v, importe %v", importadaDespues.EstadoLroe, importe)
	}
	exigirDeduccion303(t, []*registros.Lroe{importadaDespues}, "0.00")
	peticionConservada, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	acuseConservado, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(peticionAlta, peticionConservada) || !bytes.Equal(acuseAlta, acuseConservado) {
		t.Fatal("la petición o el acuse originales del alta cambiaron tras M00")
	}
	t.Logf("M00 2.2 verificada en el sandbox; ejercicio %s, artefactos %s", s.ejercicio, s.raiz)
}
