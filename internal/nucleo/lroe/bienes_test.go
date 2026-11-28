package lroe

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

const espacio = "https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/"

const respuestaBienesAlta = `<?xml version="1.0" encoding="UTF-8"?>
<lrpfbacr:LROEPF140BienesAltaConsultaRespuesta xmlns:lrpfbacr="` + espacio + `LROE_PF_140_3_1_Bienes_Alta_ConsultaRespuesta_V1_0_0.xsd">
<Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo><Operacion>C00</Operacion><Version>1.0</Version><Ejercicio>2023</Ejercicio>
<ObligadoTributario><NIF>00000000T</NIF><ApellidosNombreRazonSocial>PEREZ GARCIA ANA</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>
<ResultadoConsulta><FechaConsulta>22-10-2026 09:00:00</FechaConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>2</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<BienesAlta>
<BienAlta><DatosBienAlta><ReferenciaBien>SILLA-01</ReferenciaBien><FechaOperacion>04-12-2023</FechaOperacion><Titulo>P</Titulo><TipoBien>L</TipoBien>
<DatosBien><Otro><DescripcionAdicional>Silla de oficina</DescripcionAdicional></Otro></DatosBien><Epigrafe>276300</Epigrafe></DatosBienAlta>
<DatosPresentacion><FechaPresentacionAlta>05-12-2023 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>00000000T</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>05-12-2023 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>
<BienAlta><DatosBienAlta><ReferenciaBien>RATON-01</ReferenciaBien><FechaOperacion>14-10-2023</FechaOperacion><Titulo>P</Titulo><TipoBien>I</TipoBien>
<DatosBien><Otro><DescripcionAdicional>Raton inalambrico</DescripcionAdicional></Otro></DatosBien><Epigrafe>276300</Epigrafe></DatosBienAlta>
<DatosPresentacion><FechaPresentacionAlta>05-12-2023 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>00000000T</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>05-12-2023 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>
</BienesAlta>
</lrpfbacr:LROEPF140BienesAltaConsultaRespuesta>`

const respuestaBienesMejora = `<?xml version="1.0" encoding="UTF-8"?>
<lrpfbmcr:LROEPF140BienesMejoraConsultaRespuesta xmlns:lrpfbmcr="` + espacio + `LROE_PF_140_3_2_Bienes_Mejora_ConsultaRespuesta_V1_0_0.xsd">
<Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.2</Subcapitulo><Operacion>C00</Operacion><Version>1.0</Version><Ejercicio>2024</Ejercicio>
<ObligadoTributario><NIF>00000000T</NIF><ApellidosNombreRazonSocial>PEREZ GARCIA ANA</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>
<ResultadoConsulta><FechaConsulta>22-10-2026 09:00:00</FechaConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<BienesMejora>
<BienMejora><DatosBienMejora><ReferenciaBien>M3S mejora</ReferenciaBien><ReferenciaBienOriginal>RATON-01</ReferenciaBienOriginal><FechaOperacion>03-02-2024</FechaOperacion><Titulo>P</Titulo></DatosBienMejora>
<DatosPresentacion><FechaPresentacionAlta>05-02-2024 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>00000000T</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>05-02-2024 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienMejora>
</BienesMejora>
</lrpfbmcr:LROEPF140BienesMejoraConsultaRespuesta>`

func TestLasPeticionesDeConsultaDeBienesCumplenSuXSD(t *testing.T) {
	for _, s := range []Subcapitulo{BienesAlta, BienesMejora} {
		validate(t, s.esquema, Peticion(ane, s, "2023", 1))
	}
	got := string(Peticion(ane, BienesAlta, "2023", 1))
	if !strings.Contains(got, "<Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo>") ||
		!strings.Contains(got, "<FiltroConsultaBienesAlta><NumPaginaConsulta>1</NumPaginaConsulta></FiltroConsultaBienesAlta>") {
		t.Errorf("petición %s", got)
	}
}

func TestLasRespuestasDeBienesDeEjemploCumplenSuXSD(t *testing.T) {
	validate(t, "LROE_PF_140_3_1_Bienes_Alta_ConsultaRespuesta_V1_0_0.xsd", []byte(respuestaBienesAlta))
	validate(t, "LROE_PF_140_3_2_Bienes_Mejora_ConsultaRespuesta_V1_0_0.xsd", []byte(respuestaBienesMejora))
}

func TestLaRespuestaDeBienesDaLasFilasDelCsvManual(t *testing.T) {
	page, rows, err := Leer(BienesAlta, []byte(respuestaBienesAlta))
	if err != nil {
		t.Fatal(err)
	}
	if page.Registros != 2 || page.Mas {
		t.Errorf("página %+v", page)
	}
	data, err := os.ReadFile("testdata/bienes-2023.csv")
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\xef\xbb\xbf")))
	reader.Comma = ';'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records)-1 != len(rows) {
		t.Fatalf("%d filas del CSV y %d de la respuesta", len(records)-1, len(rows))
	}
	for i, values := range records[1:] {
		var keys, want []string
		for j, value := range values {
			if value != "" {
				keys = append(keys, records[0][j])
				want = append(want, value)
			}
		}
		if got := strings.Join(rows[i].Keys(), "|"); got != strings.Join(keys, "|") {
			t.Errorf("fila %d, columnas\n got %s\nwant %s", i+1, got, strings.Join(keys, "|"))
			continue
		}
		for k, key := range keys {
			if got, _ := rows[i].Get(key); got != want[k] {
				t.Errorf("fila %d, %s: %q y el CSV dice %q", i+1, key, got, want[k])
			}
		}
	}
}

func TestLeeLasMejorasDeBienes(t *testing.T) {
	_, rows, err := Leer(BienesMejora, []byte(respuestaBienesMejora))
	if err != nil {
		t.Fatal(err)
	}
	compare(t, rows, []*jsonorden.Object{object("Referencia bien", "M3S mejora", "Referencia bien original", "RATON-01",
		"Fecha operación", "03/02/2024", "Tipo operación", "Mejora", "Titularidad", "Propiedad", "Estado", "Correcto")})
}

func TestElSubcapituloDeBienesSeReconoceEnLaRuta(t *testing.T) {
	ruta := Ruta(time.Date(2026, 10, 22, 9, 0, 0, 0, time.Local), BienesAlta, "2023", 1)
	if s, ok := DeRuta(ruta); !ok || s.Codigo != "3.1" || !strings.HasSuffix(ruta, "/140-2023-3.1-p1.xml") {
		t.Errorf("%s: %+v %v", ruta, s.Codigo, ok)
	}
	if _, err := os.Stat(filepath.Join("esquemas", BienesMejora.esquema)); err != nil {
		t.Error(err)
	}
}
