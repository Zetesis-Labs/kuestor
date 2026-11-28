package lroeapi

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func seleccion21(t *testing.T, root string, claves ...string) []SeleccionLote {
	t.Helper()
	r, err := RevisarAjustes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	var seleccion []SeleccionLote
	for _, clave := range claves {
		f := porClaveAjustable(t, r, clave)
		seleccion = append(seleccion, SeleccionLote{Clave: clave, Huella: f.Huella})
	}
	return seleccion
}

func TestLoteSeleccionadoNoIncluyeOtrosPendientesYConservaRevision(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	if err := archivos.WriteJSON(filepath.Join(root, "asistencia/lroe-gastos-2024.json"), ajustesDePrueba, 0o600); err != nil {
		t.Fatal(err)
	}
	sel := seleccion21(t, root, claveTienda)
	semilla, e, err := PrepararLote(root, now, "revisa-tienda", ane, "2024", "ajustes_2_1", "Cotejado con factura", sel)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Registros) != 1 || e.Registros[0].Clave != claveTienda || len(e.Registros[0].Cambios) != 4 || !semilla.SoloPruebas {
		t.Fatalf("selección: %+v", e)
	}
	data, err := os.ReadFile(filepath.Join(root, e.Carpeta(), peticionFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "010203/1/24/000111-2") || !strings.Contains(string(data), "<CuotaIVADeducible>10.13</CuotaIVADeducible>") {
		t.Fatal("petición incluyó otra factura o perdió corrección")
	}
	s2, e2, err := PrepararLote(root, now.Add(time.Minute), "revisa-tienda", ane, "2024", "ajustes_2_1", "Cotejado con factura", sel)
	if err != nil || e2.Carpeta() != e.Carpeta() || s2.Carpeta() != semilla.Carpeta() {
		t.Fatalf("idempotencia: %v", err)
	}
	if _, _, err := PrepararLote(root, now.Add(time.Minute), "otro", ane, "2024", "anulacion_2_1", "Cambio de criterio", sel); err == nil {
		t.Fatal("permitió actuación simultánea sobre la misma factura")
	}
}

func TestLoteValidaTodoAntesDeEscribirYRecuperaPreparacionParcial(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	sel := seleccion21(t, root, claveTienda, claveGasolinera)
	buena := sel[1].Huella
	sel[1].Huella = "caducada"
	if _, _, err := PrepararLote(root, now, "anula-lote", ane, "2024", "anulacion_2_1", "Duplicadas", sel); !errors.Is(err, ErrOrigenDesfasado) {
		t.Fatalf("huella: %v", err)
	}
	if e, err := Expedientes(root); err != nil || len(e) != 0 {
		t.Fatal("escribió parte de una selección inválida")
	}
	sel[1].Huella = buena
	semilla, e, err := PrepararLote(root, now, "anula-lote", ane, "2024", "anulacion_2_1", "Duplicadas", sel)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Registros) != 2 {
		t.Fatal("faltan filas")
	}
	if err := os.Remove(filepath.Join(root, e.Carpeta(), expedienteFile)); err != nil {
		t.Fatal(err)
	}
	s2, e2, err := PrepararLote(root, now.Add(time.Minute), "anula-lote", ane, "2024", "anulacion_2_1", "Duplicadas", sel)
	if err != nil || s2.Carpeta() != semilla.Carpeta() || e2.Carpeta() != e.Carpeta() {
		t.Fatalf("recuperación: %v", err)
	}
	if todos, err := Expedientes(root); err != nil || len(todos) != 2 {
		t.Fatalf("duplicó preparación: %v", err)
	}
}

func TestLoteParcialPermiteSoloRechazadosYBloqueaResultadoIncierto(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	sel := seleccion21(t, root, claveTienda, claveGasolinera)
	_, e, err := PrepararLote(root, now, "anula-lote", ane, "2024", "anulacion_2_1", "Duplicadas", sel)
	if err != nil {
		t.Fatal(err)
	}
	acuse := strings.Replace(string(respuestaCorrecta(lroe.Modificacion)), "AltaModifRespuesta", "AnulacionRespuesta", 2)
	ultimo := strings.LastIndex(acuse, "<EstadoRegistro>Correcto</EstadoRegistro>")
	acuse = acuse[:ultimo] + strings.Replace(acuse[ultimo:], "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>Incorrecto</EstadoRegistro>", 1)
	correcta := strings.Replace(string(respuestaCorrecta(lroe.Modificacion)), "AltaModifRespuesta", "AnulacionRespuesta", 2)
	if err := Enviar(root, e, now.Add(10*time.Second), func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: []byte(correcta)}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	consultaAnulados := []byte(strings.ReplaceAll(string(consultaDePrueba(t)), "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>Anulado</EstadoRegistro>"))
	if err := VerificarEnPruebas(root, e, now.Add(11*time.Second), consultaQueDevuelve(consultaAnulados)); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "ParcialmenteCorrecto", XML: []byte(acuse)}, nil
	}, false); err != nil {
		t.Fatal(err)
	}
	leido, err := LeerExpediente(root, e.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(leido.Reintentables(), []string{claveGasolinera}) {
		t.Fatalf("reintentables: %v", leido.Reintentables())
	}
	if _, _, err := PrepararLote(root, now.Add(2*time.Minute), "repite-aceptada", ane, "2024", "anulacion_2_1", "Revisada", seleccion21(t, root, claveTienda)); err == nil {
		t.Fatal("permitió repetir aceptada")
	}
	_, reintento, err := PrepararLote(root, now.Add(2*time.Minute), "solo-rechazada", ane, "2024", "anulacion_2_1", "Revisada", seleccion21(t, root, claveGasolinera))
	if err != nil {
		t.Fatal(err)
	}
	if len(reintento.Registros) != 1 || reintento.Registros[0].Clave != claveGasolinera {
		t.Fatal("reenviaría aceptados")
	}
	reintento.Pruebas = &Intento{Tipo: "Correcto", Registros: []lroe.Resultado{{ID: claveGasolinera, Estado: "Correcto"}}, Verificacion: &Verificacion{Discrepancias: []lroe.Discrepancia{}}}
	if err := Enviar(root, reintento, now.Add(3*time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, false); !errors.Is(err, ErrSinRespuesta) {
		t.Fatal(err)
	}
	if len(reintento.Reintentables()) != 0 {
		t.Fatal("resultado incierto reintentable")
	}
	if _, _, err := PrepararLote(root, now.Add(4*time.Minute), "otro-intento", ane, "2024", "anulacion_2_1", "Revisada", seleccion21(t, root, claveGasolinera)); err == nil {
		t.Fatal("permitió repetir sin respuesta")
	}
}

func TestLote22ModificaImportesDistintosYAnulaConIdentidades(t *testing.T) {
	for _, tipo := range []string{"modificacion_2_2", "anulacion_2_2"} {
		t.Run(tipo, func(t *testing.T) {
			root := consulta22Guardada(t)
			file := filepath.Join(root, "originales/lroe/servicio/2026-10-25T100100/140-2026-2.2-p1.xml")
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			s := string(data)
			start, end := strings.Index(s, "<Gasto>"), strings.Index(s, "</Gasto>")+len("</Gasto>")
			otro := strings.ReplaceAll(s[start:end], "<Linea>1</Linea>", "<Linea>2</Linea>")
			s = strings.Replace(s, "</Gastos>", otro+"</Gastos>", 1)
			s = strings.Replace(s, "<NumRegistrosTotales>1</NumRegistrosTotales>", "<NumRegistrosTotales>2</NumRegistrosTotales>", 1)
			if err := os.WriteFile(file, []byte(s), 0o600); err != nil {
				t.Fatal(err)
			}
			r, err := RevisarGastosSinFactura(root, "2026")
			if err != nil {
				t.Fatal(err)
			}
			var sel []SeleccionLote
			for i, g := range r.Gastos {
				importe := ""
				if tipo == "modificacion_2_2" {
					importe = []string{"390.00", "400.00"}[i]
				}
				sel = append(sel, SeleccionLote{Clave: g.Clave, Huella: g.Huella, Importe: importe})
			}
			semilla, e, err := PrepararLote(root, now, "lote-22", obligado22, "2026", tipo, "Cotejado", sel)
			if err != nil {
				t.Fatal(err)
			}
			if len(semilla.Registros) != 2 || len(e.Registros) != 2 {
				t.Fatal("lote incompleto")
			}
			request, err := os.ReadFile(filepath.Join(root, e.Carpeta(), peticionFile))
			if err != nil {
				t.Fatal(err)
			}
			if tipo == "modificacion_2_2" && (!strings.Contains(string(request), ">390.00<") || !strings.Contains(string(request), ">400.00<")) {
				t.Fatal("perdió importes por registro")
			}
			if tipo == "anulacion_2_2" && (e.Operacion != lroe.Anulacion || strings.Contains(string(request), "ImporteGastoIRPF")) {
				t.Fatal("AN0 no identifica solo anotaciones")
			}
		})
	}
}
