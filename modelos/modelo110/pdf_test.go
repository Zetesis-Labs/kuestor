package modelo110

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func declaracionBase() Declaracion {
	return Preparar(Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true}, Filas: map[Concepto]Fila{Trabajo: {Contribuyentes: 1, Abonadas: 200000, Retenciones: 30000}, Profesionales: {Contribuyentes: 2, Abonadas: 100000, Retenciones: 15000}}})
}

func contextoBase() Contexto {
	return Contexto{FechaGeneracion: "26/10/2026", HoraGeneracion: "14:38:13", Sello: "BFA NO3KQ3VU4", NumeroJustificante: "245600735"}
}

func TestLosDocumentosPDFRechazanUnaPlantillaQueNoEsLaOficial(t *testing.T) {
	d := declaracionBase()
	p := Presentacion{Idioma: "C", Localidad: "BILBAO", Dia: "15", Mes: "Abril", Anyo: "2026"}
	ajena, err := os.ReadFile(filepath.Join("..", "internal", "impresioniva", "testdata", "YBIVA25.PDF"))
	if err != nil {
		t.Fatal(err)
	}
	for _, plantilla := range [][]byte{ajena, []byte("%PDF-falso"), nil} {
		_, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoNetInsIndividual, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase(), RutaFichero: "/salida/bila-110.110", TamanoFichero: 2092})
		if err == nil || !strings.Contains(err.Error(), "huella") {
			t.Fatalf("una plantilla que no es YTM11019.PDF debe rechazarse por huella: %v", err)
		}
	}
}

func TestElNumeroDeJustificanteFormaLosCodigosDeBarrasDelLaboratorio(t *testing.T) {
	for _, c := range casosLaboratorio(t) {
		if rechazadoPorElModulo(t, c) {
			continue
		}
		t.Run(c.Nombre, func(t *testing.T) {
			esperado := valoresDelCaso(t, c.Nombre)
			justificante := esperado["Otros.CB_BMP_JUSTIFICANTE"]
			if len(justificante) != 24 {
				t.Fatalf("el caso no tiene código de barras del justificante: %q", justificante)
			}
			contexto := contextoDelCaso(t, c.Nombre, esperado)
			contexto.NumeroJustificante = justificante[15:]
			d := Preparar(declaracionDelCaso(t, c))
			if c.Nombre == "nombre-acentos" {
				d.Declarante.Nombre = "PEÑA GÓMEZ JOSÉ"
			}
			obtenido, err := d.valores(presentacionDelCaso(c), contexto)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range []string{"Otros.CB_BMP_IDENTIFICACION", "Otros.CB_BMP_JUSTIFICANTE", "Otros.CB_BMP_DATOS_CONTABLES"} {
				if obtenido[k] != esperado[k] {
					t.Errorf("%s: %q, esperado %q", k, obtenido[k], esperado[k])
				}
			}
		})
	}
	if _, err := declaracionBase().valores(Presentacion{Idioma: "C"}, Contexto{FechaGeneracion: "26/10/2026", HoraGeneracion: "14:38:13", Sello: "BFA X", NumeroJustificante: "12"}); err == nil {
		t.Fatal("un número de justificante sin sus nueve dígitos debe rechazarse")
	}
}
