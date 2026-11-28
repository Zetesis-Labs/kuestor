package estructurar

import (
	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
	"path/filepath"
	"testing"
)

func TestArrastreSoloDesde390PresentadoSinCasillaAmbigua(t *testing.T) {
	model, registro, fecha := "390", "REG-PRUEBA", "2026-01-20 10:00:00"
	boxes := &jsonorden.Object{}
	boxes.Set("112", "125.00")
	d := &registros.Document{ID: "390-presentado", Fuente: "pdf-390", ModeloCatalogado: &model, ClaseDocumental: "justificante", RegistroJustificante: &registro, FechaPresentacion: &fecha, BoxesExtraction: &registros.BoxesExtraction{Casillas: boxes}}
	c := contextoIVA([]*registros.Document{d}, false)
	if !c.CompensacionAnteriorConocida || c.CompensacionAnterior != importes.Cents(12500) || c.FuenteCompensacionAnterior != "pdf-390" {
		t.Fatalf("%+v", c)
	}
	d.ClaseDocumental = "borrador"
	if contextoIVA([]*registros.Document{d}, false).CompensacionAnteriorConocida {
		t.Fatal("arrastró borrador")
	}
	d.ClaseDocumental = "justificante"
	boxes.Set("112", []registros.BoxConflict{{Valor: "125.00"}, {Valor: "250.00"}})
	if contextoIVA([]*registros.Document{d}, false).CompensacionAnteriorConocida {
		t.Fatal("escogió un importe conflictivo")
	}
	boxes.Set("112", "125.00")
	changed := *d
	secondBoxes := &jsonorden.Object{}
	secondBoxes.Set("112", "200.00")
	changed.BoxesExtraction = &registros.BoxesExtraction{Casillas: secondBoxes}
	changed.Fuente = "otro-390"
	if contextoIVA([]*registros.Document{d, &changed}, false).CompensacionAnteriorConocida {
		t.Fatal("escogió entre dos declaraciones incompatibles sin orden confirmado")
	}
}

func TestUn390AIngresarConJustificanteAcreditaQueNoQuedaNadaQueCompensar(t *testing.T) {
	model, registro, fecha := "390", "REG-PRUEBA", "2024-01-16 19:02:28"
	boxes := &jsonorden.Object{}
	boxes.Set("110", "412.36")
	d := &registros.Document{ID: "390-presentado", Fuente: "pdf-390", ModeloCatalogado: &model, ClaseDocumental: "justificante", RegistroJustificante: &registro, FechaPresentacion: &fecha, BoxesExtraction: &registros.BoxesExtraction{Casillas: boxes}}
	if c := contextoIVA([]*registros.Document{d}, false); !c.CompensacionAnteriorConocida || c.CompensacionAnterior != 0 || c.FuenteCompensacionAnterior != "pdf-390" {
		t.Errorf("sin 112 y con resultado a ingresar no queda saldo que compensar: %+v", c)
	}
	boxes.Set("110", "-50.00")
	if contextoIVA([]*registros.Document{d}, false).CompensacionAnteriorConocida {
		t.Error("con resultado negativo y sin 112 no se sabe si se pidió devolución o se compensa")
	}
	boxes.Set("110", "412.36")
	boxes.Set("112", "ilegible")
	if contextoIVA([]*registros.Document{d}, false).CompensacionAnteriorConocida {
		t.Error("una 112 ilegible no se sustituye por la 110")
	}
	boxes = &jsonorden.Object{}
	boxes.Set("110", "412.36")
	d.BoxesExtraction = &registros.BoxesExtraction{Casillas: boxes}
	d.ClaseDocumental = "declaracion"
	if contextoIVA([]*registros.Document{d}, false).CompensacionAnteriorConocida {
		t.Error("sin justificante no se acredita nada")
	}
}

func TestMotorSeparaDevengoYDeduccionIntracomunitariaEntreEjercicios(t *testing.T) {
	root := t.TempDir()
	if err := libro.Sembrar(root); err != nil {
		t.Fatal(err)
	}
	ruta := "originales/lroe/consulta.csv"
	escribir(t, root, ruta, "Fecha expedición;Fecha recepción;Fecha operación;ID Emisor;Tipo ID Emisor;Serie factura;Número factura;Estado;Tipo factura;Clave régimen de IVA 1;Inversión sujeto pasivo 1;Recargo de equivalencia o Régimen simplificado 1;Base imponible 1;Tipo impositivo 1;Cuota IVA soportada 1;Cuota IVA deducible 1\n"+
		"20/12/2025;15/01/2026;20/12/2025;FR12345678901;02 - NIF-IVA;A;1;Correcto;F1;09;N;N;1000,00;21,00;210,00;105,00\n")
	filas := 1
	if err := inventario.Escribir(root, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{Fecha: "2026-10-25", Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos, SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas, Ejercicios: []string{"2025"}}}}}}); err != nil {
		t.Fatal(err)
	}
	products, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	years := map[int]declaraciones.Year{}
	for _, p := range products {
		if y, ok := p.Value.(declaraciones.Year); ok {
			years[y.Ejercicio] = y
		}
	}
	for _, c := range []struct {
		year, quarter int
		box, want     string
	}{{2025, 4, "18", "210.00"}, {2025, 4, "26", "0.00"}, {2026, 1, "18", "0.00"}, {2026, 1, "26", "105.00"}} {
		y, ok := years[c.year]
		if !ok {
			t.Fatalf("no se generó ejercicio de devengo %d", c.year)
		}
		got := ""
		for _, box := range y.Trimestres[c.quarter-1].Simulacion303.Casillas {
			if box.Casilla == c.box {
				got = box.Importe
			}
		}
		if got != c.want {
			t.Errorf("%d/%d casilla%s=%q; esperaba%s", c.year, c.quarter, c.box, got, c.want)
		}
	}
}

func TestUn390QueElTitularConfirmoPresentadoValeAunqueSeaLaDeclaracionSinJustificante(t *testing.T) {
	model := "390"
	boxes := &jsonorden.Object{}
	boxes.Set("95", "2876.19")
	boxes.Set("110", "957.43")
	declaracion := &registros.Document{ID: "390-declaracion", Fuente: "pdf-390", ModeloCatalogado: &model, ClaseDocumental: "declaracion",
		BoxesExtraction: &registros.BoxesExtraction{Casillas: boxes}}
	if contextoIVA([]*registros.Document{declaracion}, false).CompensacionAnteriorConocida {
		t.Fatal("sin confirmación una declaración sin justificante no acredita el saldo")
	}
	c := contextoIVA([]*registros.Document{declaracion}, true)
	if !c.CompensacionAnteriorConocida || c.CompensacionAnterior != 0 || c.FuenteCompensacionAnterior != "pdf-390" {
		t.Fatalf("confirmada por el titular, la declaración del 390 a ingresar deja el saldo en cero: %+v", c)
	}
	registro, fecha := "REG-1", "2026-01-20 10:00:00"
	justificanteBoxes := &jsonorden.Object{}
	justificanteBoxes.Set("112", "40.00")
	justificante := &registros.Document{ID: "390-justificante", Fuente: "pdf-justificante", ModeloCatalogado: &model, ClaseDocumental: "justificante",
		RegistroJustificante: &registro, FechaPresentacion: &fecha, BoxesExtraction: &registros.BoxesExtraction{Casillas: justificanteBoxes}}
	if c := contextoIVA([]*registros.Document{declaracion, justificante}, true); c.CompensacionAnterior != importes.Cents(4000) || c.FuenteCompensacionAnterior != "pdf-justificante" {
		t.Fatalf("si hay justificante, manda el justificante: %+v", c)
	}
}
