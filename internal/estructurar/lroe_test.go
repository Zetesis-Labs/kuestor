package estructurar

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func escribir(t *testing.T, root, ruta, contenido string) {
	t.Helper()
	destino := filepath.Join(root, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destino, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

const cabeceraBienes = `<?xml version="1.0" encoding="UTF-8"?>
<lrpfbacr:LROEPF140BienesAltaConsultaRespuesta xmlns:lrpfbacr="https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/LROE_PF_140_3_1_Bienes_Alta_ConsultaRespuesta_V1_0_0.xsd">
<Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo><Operacion>C00</Operacion><Version>1.0</Version><Ejercicio>EJERCICIO</Ejercicio>
<ObligadoTributario><NIF>00000000T</NIF><ApellidosNombreRazonSocial>PEREZ GARCIA ANA</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>
<ResultadoConsulta><FechaConsulta>22-10-2026 09:00:00</FechaConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>TOTAL</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<BienesAlta>`

const bienSilla = `<BienAlta><DatosBienAlta><ReferenciaBien>SILLA-01</ReferenciaBien><FechaOperacion>04-12-2023</FechaOperacion><Titulo>P</Titulo><TipoBien>L</TipoBien>
<DatosBien><Otro><DescripcionAdicional>Silla de oficina</DescripcionAdicional></Otro></DatosBien><Epigrafe>276300</Epigrafe></DatosBienAlta>
<DatosPresentacion><FechaPresentacionAlta>05-12-2023 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>00000000T</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>05-12-2023 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>`

const bienTarjeta = `<BienAlta><DatosBienAlta><ReferenciaBien>GRAFICA-01</ReferenciaBien><FechaOperacion>FECHA</FechaOperacion><Titulo>P</Titulo><TipoBien>I</TipoBien>
<DatosBien><Otro><DescripcionAdicional>Tarjeta grafica</DescripcionAdicional></Otro></DatosBien><Epigrafe>276300</Epigrafe></DatosBienAlta>
<DatosPresentacion><FechaPresentacionAlta>22-12-2023 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>00000000T</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-12-2023 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>`

func paginaBienes(ejercicio string, bienes ...string) string {
	cabecera := strings.ReplaceAll(strings.ReplaceAll(cabeceraBienes, "EJERCICIO", ejercicio), "TOTAL", string(rune('0'+len(bienes))))
	return cabecera + strings.Join(bienes, "\n") + "</BienesAlta></lrpfbacr:LROEPF140BienesAltaConsultaRespuesta>"
}

func constructorConPaginas(t *testing.T, paginas map[string]string) *builder {
	t.Helper()
	root := t.TempDir()
	current := inventario.Importacion{Fecha: "2026-10-22"}
	for ruta, contenido := range paginas {
		escribir(t, root, ruta, contenido)
		filas := strings.Count(contenido, "<BienAlta>") + strings.Count(contenido, "<BienMejora>") + strings.Count(contenido, "<BienBaja>") + strings.Count(contenido, "<BienRegularizacionAnual>")
		current.Archivos = append(current.Archivos, inventario.Entrada{Ruta: ruta, Tipo: importaciones.LroeBienes,
			SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas})
	}
	return &builder{root: root, sources: newSources(root), current: current}
}

func paginaOperacionBienes(ejercicio, subcapitulo, tipo, datos string) string {
	raiz := map[string]string{"3.3": "BienesBaja", "3.4": "BienesRegularizacion"}[subcapitulo]
	coleccion := map[string]string{"3.3": "BienesBaja", "3.4": "BienesRegularizacionAnual"}[subcapitulo]
	return `<r:LROEPF140` + raiz + `ConsultaRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>` + subcapitulo + `</Subcapitulo><Operacion>C00</Operacion><Ejercicio>` + ejercicio + `</Ejercicio><ObligadoTributario><NIF>00000000T</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta><` + coleccion + `><` + tipo + `><Datos` + tipo + `><ReferenciaBien>SILLA-01</ReferenciaBien>` + datos + `</Datos` + tipo + `><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></` + tipo + `></` + coleccion + `></r:LROEPF140` + raiz + `ConsultaRespuesta>`
}

func TestBajaYRegularizacionAnualDelMismoBienNoSeColapsan(t *testing.T) {
	carpeta := "originales/lroe/servicio/2026-10-22T142654/"
	b := constructorConPaginas(t, map[string]string{
		carpeta + "140-2024-3.1-p1.xml": paginaBienes("2024", bienSilla),
		carpeta + "140-2024-3.3-p1.xml": paginaOperacionBienes("2024", "3.3", "BienBaja", "<FechaOperacion>20-12-2024</FechaOperacion><Motivo>O</Motivo>"),
		carpeta + "140-2024-3.4-p1.xml": paginaOperacionBienes("2024", "3.4", "BienRegularizacionAnual", "<ProrrataAnoInicio>20</ProrrataAnoInicio><ProrrataAnualDefinitiva>40</ProrrataAnualDefinitiva><RegularizacionAnualDeduccion>12.00</RegularizacionAnualDeduccion>"),
		carpeta + "140-2025-3.4-p1.xml": paginaOperacionBienes("2025", "3.4", "BienRegularizacionAnual", "<ProrrataAnoInicio>20</ProrrataAnoInicio><ProrrataAnualDefinitiva>50</ProrrataAnualDefinitiva><RegularizacionAnualDeduccion>-5.00</RegularizacionAnualDeduccion>"),
	})
	rows := b.loadLroe().all()
	if len(rows) != 4 {
		t.Fatalf("cuatro actuaciones distintas: %d", len(rows))
	}
	var anuales int
	for _, r := range rows {
		if tipo, _ := r.CamposOrigen.Get("Tipo operación"); tipo == "Regularización anual" {
			anuales++
			if r.Fecha != "" || r.FechaIva != fmt.Sprintf("%04d-12-31", r.EjercicioDerivadoFecha) || r.CampoFechaOrigen != "Ejercicio del libro" {
				t.Fatalf("ancla diciembre sin inventar fecha de operación: %+v", r)
			}
		}
	}
	if anuales != 2 {
		t.Fatalf("se perdieron regularizaciones anuales: %d", anuales)
	}
}

func TestAltasAnualesDelMismoBienSeConservanPorEjercicioDelLibro(t *testing.T) {
	carpeta := "originales/lroe/servicio/2026-10-22T142654/"
	b := constructorConPaginas(t, map[string]string{
		carpeta + "140-2023-3.1-p1.xml": paginaBienes("2023", bienSilla, strings.ReplaceAll(bienTarjeta, "FECHA", "20-12-2023")),
		carpeta + "140-2024-3.1-p1.xml": paginaBienes("2024", bienSilla, strings.ReplaceAll(bienTarjeta, "FECHA", "21-12-2023")),
		carpeta + "140-2025-3.1-p1.xml": paginaBienes("2025", bienSilla),
	})

	lroe := b.loadLroe()

	todos := lroe.all()
	if len(todos) != 5 {
		t.Fatalf("se esperaban 5 anotaciones de tres libros, hay %d", len(todos))
	}
	if len(lroe.get(2023)) != 2 || len(lroe.get(2024)) != 2 || len(lroe.get(2025)) != 1 {
		t.Errorf("cada alta pertenece al ejercicio de su libro: %d en 2023, %d en 2024, %d en 2025",
			len(lroe.get(2023)), len(lroe.get(2024)), len(lroe.get(2025)))
	}
	silla := todos[0]
	if silla.Tipo != "bien" || silla.Fecha != "2023-12-04" || silla.Origen.Fila != 1 {
		t.Errorf("%+v", silla)
	}
	if ruta := b.sources.items[silla.Origen.Fuente].Ruta; !strings.Contains(ruta, "140-2023-3.1") {
		t.Errorf("la silla 2023 tiene origen inesperado: %s", ruta)
	}
}

func TestAltaAnuladaDeUnLibroNoOcultaAltaVigenteDelSiguiente(t *testing.T) {
	carpeta := "originales/lroe/servicio/2026-10-22T142654/"
	anulada := strings.Replace(bienSilla, "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>Anulado</EstadoRegistro>", 1)
	anulada = strings.Replace(anulada, "</DatosBienAlta>", "<AmortizacionAcumulada31DiciEjercicioAnt>100.00</AmortizacionAcumulada31DiciEjercicioAnt></DatosBienAlta>", 1)
	vigente := strings.Replace(bienSilla, "</DatosBienAlta>", "<AmortizacionAcumulada31DiciEjercicioAnt>200.00</AmortizacionAcumulada31DiciEjercicioAnt></DatosBienAlta>", 1)
	b := constructorConPaginas(t, map[string]string{
		carpeta + "140-2024-3.1-p1.xml": paginaBienes("2024", anulada),
		carpeta + "140-2025-3.1-p1.xml": paginaBienes("2025", vigente),
	})
	lroe := b.loadLroe()
	if len(lroe.get(2024)) != 1 || len(lroe.get(2025)) != 1 {
		t.Fatalf("las dos altas anuales deben conservarse: 2024=%d 2025=%d", len(lroe.get(2024)), len(lroe.get(2025)))
	}
	primera, segunda := lroe.get(2024)[0], lroe.get(2025)[0]
	if primera.Fecha != "2023-12-04" || segunda.Fecha != primera.Fecha || primera.EstadoLroe == nil || *primera.EstadoLroe != "Anulado" || segunda.EstadoLroe == nil || *segunda.EstadoLroe != "Correcto" {
		t.Fatalf("fecha original, estado o libro alterados: %+v %+v", primera, segunda)
	}
}

func TestUnGastoRepetidoEntrePaginasSigueSiendoUnSolape(t *testing.T) {
	root := t.TempDir()
	ruta := "originales/lroe/2026 10 18 Gastos.csv"
	escribir(t, root, ruta, "Fecha expedición;Fecha recepción;ID Emisor;Serie factura;Número factura;Estado\n12/01/2025;12/01/2025;B1;2025;55;Correcto\n12/01/2025;15/01/2025;B1;2025;55;Correcto\n")
	filas := 2
	b := &builder{root: root, sources: newSources(root), current: inventario.Importacion{Fecha: "2026-10-18",
		Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos, Ejercicios: []string{"2025"},
			SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas}}}}

	defer func() {
		caida, ok := recover().(failure)
		if !ok || !strings.Contains(caida.Error(), "solapadas") {
			t.Errorf("se esperaba el fallo de exportaciones solapadas, hubo %v", caida)
		}
	}()
	b.loadLroe()
	t.Error("un gasto repetido tiene que fallar")
}

func TestUnGastoRecibidoAlAnioSiguienteVaAlLibroDeSuRecepcion(t *testing.T) {
	root := t.TempDir()
	ruta := "originales/lroe/2026 10 18 Gastos.csv"
	escribir(t, root, ruta, "Fecha expedición;Fecha recepción;ID Emisor;Serie factura;Número factura;Estado\n"+
		"28/12/2025;02/01/2026;B1;2025;X1;Correcto\n10/02/2026;10/02/2026;B1;2026;X2;Correcto\n")
	filas := 2
	b := &builder{root: root, sources: newSources(root), current: inventario.Importacion{Fecha: "2026-10-18",
		Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos, Ejercicios: []string{"2025", "2026"},
			SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas}}}}

	lroe := b.loadLroe()

	if len(lroe.get(2025)) != 0 || len(lroe.get(2026)) != 2 {
		t.Fatalf("%d en 2025, %d en 2026", len(lroe.get(2025)), len(lroe.get(2026)))
	}
	recibido := lroe.get(2026)[0]
	if recibido.Fecha != "2025-12-28" || recibido.FechaIva != "2026-01-02" || recibido.EjercicioDerivadoFecha != 2026 {
		t.Errorf("la fecha sigue siendo la de expedición y la del IVA, la de recepción: %+v", recibido)
	}
	if lroe.get(2026)[1].FechaIva != "" {
		t.Error("si coinciden, no hace falta fecha del IVA aparte")
	}
}

func TestUnBienQueElLibroArrastraDeOtroAñoNoCreaEseEjercicio(t *testing.T) {
	root := t.TempDir()
	if err := libro.Sembrar(root); err != nil {
		t.Fatal(err)
	}
	ruta := "originales/lroe/servicio/2026-11-29T201511/140-2026-3.1-p1.xml"
	escribir(t, root, ruta, paginaBienes("2026", bienSilla))
	filas := 1
	if err := inventario.Escribir(root, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{Fecha: "2026-11-29",
		Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeBienes, SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas, Ejercicios: []string{"2026"}}}}}}); err != nil {
		t.Fatal(err)
	}
	products, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	var ejercicios []int
	for _, p := range products {
		if p.Name == "indice.json" {
			for _, resumen := range p.Value.(index).Ejercicios {
				ejercicios = append(ejercicios, resumen.Ejercicio)
			}
		}
	}
	if !slices.Equal(ejercicios, []int{2026}) {
		t.Fatalf("la silla comprada en 2023 sigue en el libro de 2026 y no abre el ejercicio 2023: %v", ejercicios)
	}
}
