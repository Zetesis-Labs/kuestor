package integracion_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
	"github.com/Zetesis-Labs/kuestor/internal/servidor"
)

func respuestaVacia(peticion []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(peticion))
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		if inicio, ok := token.(xml.StartElement); ok {
			raiz := strings.TrimSuffix(inicio.Name.Local, "Peticion") + "Respuesta"
			if raiz == inicio.Name.Local {
				return nil, fmt.Errorf("petición de consulta desconocida: %s", raiz)
			}
			texto := string(peticion)
			inicioCabecera, finCabecera := strings.Index(texto, "<Cabecera>"), strings.Index(texto, "</Cabecera>")
			if inicioCabecera < 0 || finCabecera < 0 {
				return nil, fmt.Errorf("petición de consulta sin cabecera")
			}
			cabecera := texto[inicioCabecera : finCabecera+len("</Cabecera>")]
			return []byte(`<?xml version="1.0" encoding="UTF-8"?><r:` + raiz +
				` xmlns:r="x">` + cabecera + `<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:` + raiz + `>`), nil
		}
	}
}

func leerLibro(t *testing.T, raiz string) ([]byte, []*registros.Lroe) {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(raiz, "datos/ejercicios/2022/lroe.json"))
	if err != nil {
		t.Fatal(err)
	}
	var libro struct {
		Registros []*registros.Lroe `json:"registros"`
	}
	if err := json.Unmarshal(datos, &libro); err != nil {
		t.Fatal(err)
	}
	return datos, libro.Registros
}

func leerIVA(t *testing.T, raiz string) ([]byte, declaraciones.Year) {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(raiz, "datos/ejercicios/2022/iva.json"))
	if err != nil {
		t.Fatal(err)
	}
	var iva declaraciones.Year
	if err := json.Unmarshal(datos, &iva); err != nil {
		t.Fatal(err)
	}
	return datos, iva
}

func TestIngreso11ActivoSeImportaUnaVezYAlimentaElIVA(t *testing.T) {
	original, err := os.ReadFile("../../nucleo/lroe/testdata/consulta-1.1-ejemplo-batuz.xml")
	if err != nil {
		t.Fatal(err)
	}
	huella := sha256.Sum256(original)
	if hex.EncodeToString(huella[:]) != "0cb93780d964c7c58b4da291a18d65c3c39407e31df7061328ce6849587117e7" {
		t.Fatal("el XML oficial de Bizkaia dejó de coincidir con su manifiesto")
	}
	if strings.Count(string(original), "<EstadoRegistro>Anulado</EstadoRegistro>") != 2 {
		t.Fatal("el XML publicado ya no contiene dos ingresos anulados")
	}
	adaptada := []byte(strings.Replace(string(original), "<EstadoRegistro>Anulado</EstadoRegistro>",
		"<EstadoRegistro>Correcto</EstadoRegistro>", 1))
	_, filas, err := lroe.Leer(lroe.IngresosConSG, adaptada)
	if err != nil || len(filas) != 2 {
		t.Fatalf("lector 1.1: %d filas, %v", len(filas), err)
	}
	raiz := t.TempDir()
	if err := libro.Sembrar(raiz); err != nil {
		t.Fatal(err)
	}
	titular := lroeapi.Titular{Obligado: lroe.Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}}
	consultar := func(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
		if strings.Contains(cabecera, `"apa":"1.1"`) {
			return lroeapi.Respuesta{Tipo: "Correcto", XML: adaptada}, nil
		}
		vacia, err := respuestaVacia(peticion)
		return lroeapi.Respuesta{Tipo: "Correcto", XML: vacia}, err
	}
	momento := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	if _, escrito, err := lroeapi.SincronizarEn(raiz, momento, titular, []string{"2022"}, consultar, lroeapi.ConsultaPruebas); err != nil || !escrito {
		t.Fatalf("consulta inicial: escrita %v, %v", escrito, err)
	}
	if _, err := importar.RunConOpciones(raiz, importar.Opciones{Hoy: "2026-10-24"}); err != nil {
		t.Fatal(err)
	}
	libroInicial, registrosIniciales := leerLibro(t, raiz)
	if len(registrosIniciales) != 2 {
		t.Fatalf("dos anotaciones de consulta: %d", len(registrosIniciales))
	}
	var activa, anulada *registros.Lroe
	for _, fila := range registrosIniciales {
		switch {
		case fila.Numero != nil && *fila.Numero == "0399":
			activa = fila
		case fila.Numero != nil && *fila.Numero == "0400":
			anulada = fila
		}
	}
	if activa == nil || activa.EstadoLroe == nil || *activa.EstadoLroe != "Correcto" || activa.Fecha != "2022-05-06" || activa.Serie == nil || *activa.Serie != "A2022" ||
		anulada == nil || anulada.EstadoLroe == nil || *anulada.EstadoLroe != "Anulado" {
		t.Fatalf("estados y claves 1.1: %+v", registrosIniciales)
	}
	if importe, _ := activa.CamposOrigen.Get("Importe total"); importe != "31,46 €" {
		t.Fatalf("importe 0399: %v", importe)
	}
	if importe, _ := anulada.CamposOrigen.Get("Importe total"); importe != "1.936,00 €" {
		t.Fatalf("importe anulado 0400: %v", importe)
	}
	ivaInicial, iva := leerIVA(t, raiz)
	if iva.Ejercicio != 2022 || len(iva.Trimestres) != 4 || iva.Trimestres[1].Trimestre != "2T" ||
		iva.Trimestres[1].Importes.BaseDevengada.Lroe != "26.00" ||
		iva.Trimestres[1].Importes.CuotaDevengada.Lroe != "5.46" ||
		iva.Anual.Lroe.BaseDevengada != "26.00" || iva.Anual.Lroe.CuotaDevengada != "5.46" {
		t.Fatalf("cálculo IVA 2022 con un ingreso activo: %+v", iva)
	}
	if _, escrito, err := lroeapi.SincronizarEn(raiz, momento.Add(time.Hour), titular, []string{"2022"}, consultar, lroeapi.ConsultaPruebas); err != nil || escrito {
		t.Fatalf("consulta repetida: escrita %v, %v", escrito, err)
	}
	if _, err := importar.RunConOpciones(raiz, importar.Opciones{Hoy: "2026-10-24"}); err != nil {
		t.Fatal(err)
	}
	if cambiados, err := servidor.Regenerar(raiz); err != nil || cambiados != 0 {
		t.Fatalf("regeneración repetida: %d cambios, %v", cambiados, err)
	}
	importaciones, _, err := inventario.Leer(raiz)
	if err != nil || len(importaciones.Importaciones) != 1 {
		t.Fatalf("la misma consulta creó %d importaciones: %v", len(importaciones.Importaciones), err)
	}
	libroFinal, registrosFinales := leerLibro(t, raiz)
	ivaFinal, _ := leerIVA(t, raiz)
	if len(registrosFinales) != 2 || !bytes.Equal(libroFinal, libroInicial) || !bytes.Equal(ivaFinal, ivaInicial) {
		t.Fatal("repetir consulta/importación/regeneración duplicó anotaciones o cambió las sumas")
	}
	exportaciones, err := filepath.Glob(filepath.Join(raiz, "originales/lroe/servicio/*/consulta.json"))
	if err != nil || len(exportaciones) != 1 {
		t.Fatalf("consultas originales guardadas: %d, %v", len(exportaciones), err)
	}
	originalGuardado, err := os.ReadFile(filepath.Join(filepath.Dir(exportaciones[0]), "140-2022-1.1-p1.xml"))
	if err != nil || !bytes.Equal(originalGuardado, adaptada) {
		t.Fatalf("la respuesta local adaptada no quedó guardada byte a byte: %v", err)
	}
}
