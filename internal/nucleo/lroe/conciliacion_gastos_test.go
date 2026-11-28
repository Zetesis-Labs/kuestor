package lroe

import (
	"fmt"
	"strings"
	"testing"
)

func consultaGastosConciliacion(importe, estado string) []byte {
	return []byte(fmt.Sprintf(`<LROEPF140GastosSinFacturaConsultaRespuesta><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta><Gastos><Gasto><DatosGasto><FechaOperacion>28-01-2026</FechaOperacion><Renta><Epigrafe>276300</Epigrafe><Concepto>631</Concepto><Linea>1</Linea><ImporteGastoIRPF>%s</ImporteGastoIRPF></Renta></DatosGasto><SituacionRegistro><EstadoRegistro>%s</EstadoRegistro></SituacionRegistro></Gasto></Gastos></LROEPF140GastosSinFacturaConsultaRespuesta>`, importe, estado))
}

func peticionGastoConciliacion(t *testing.T, operacion string) []byte {
	t.Helper()
	gastos := []GastoSinFactura{{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Linea: 1, Importe: "133.46"}}
	var data []byte
	var err error
	if operacion == Anulacion {
		data, err = AnularGastosSinFactura(ana, "2026", gastos)
	} else {
		data, err = EscribirGastosSinFactura(ana, "2026", operacion, gastos)
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestConciliarGastoSinFacturaExigeImporteYEstadoExactos(t *testing.T) {
	for _, operacion := range []string{Alta, Modificacion} {
		peticion := peticionGastoConciliacion(t, operacion)
		for _, caso := range []struct {
			importe, estado, discrepancia string
		}{
			{"133.46", "Correcto", ""},
			{"127.89", "Correcto", "ImporteGastoIRPF"},
			{"133.46", "AceptadoConErrores", "AceptadoConErrores"},
			{"133.46", "Anulado", "Anulado"},
		} {
			t.Run(operacion+caso.importe+caso.estado, func(t *testing.T) {
				d, err := VerificarGastosSinFactura(peticion, consultaGastosConciliacion(caso.importe, caso.estado))
				if err != nil {
					t.Fatal(err)
				}
				if caso.discrepancia == "" {
					if len(d) != 0 {
						t.Fatalf("el gasto coincide: %+v", d)
					}
				} else if len(d) != 1 || d[0].Clave != "2.2|2026-01-28|276300|631|1" || !strings.Contains(d[0].Detalle, caso.discrepancia) {
					t.Fatalf("se debe explicar la discrepancia %q: %+v", caso.discrepancia, d)
				}
			})
		}
	}
}

func TestConciliarAnulacionExigeAnuladoYNoConfundeAusenciaConExito(t *testing.T) {
	peticion := peticionGastoConciliacion(t, Anulacion)
	for _, estado := range []string{"Anulado", "Correcto", "AceptadoConErrores"} {
		d, err := VerificarGastosSinFactura(peticion, consultaGastosConciliacion("133.46", estado))
		if err != nil {
			t.Fatal(err)
		}
		if (estado == "Anulado") != (len(d) == 0) {
			t.Fatalf("estado %s: %+v", estado, d)
		}
	}
	vacia := []byte(`<LROEPF140GastosSinFacturaConsultaRespuesta><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></LROEPF140GastosSinFacturaConsultaRespuesta>`)
	d, err := VerificarGastosSinFactura(peticion, vacia)
	if err != nil || len(d) != 1 || !strings.Contains(d[0].Detalle, "no está") {
		t.Fatalf("una ausencia no confirma la anulación: %+v %v", d, err)
	}
}

func TestConciliarGastosRechazaPruebasIncompletasOAmbiguas(t *testing.T) {
	peticion := string(peticionGastoConciliacion(t, Alta))
	consulta := string(consultaGastosConciliacion("133.46", "Correcto"))
	inicio, fin := strings.Index(peticion, "<Gasto>"), strings.Index(peticion, "</Gasto>")+len("</Gasto>")
	gasto := peticion[inicio:fin]
	inicioConsulta, finConsulta := strings.Index(consulta, "<Gasto>"), strings.Index(consulta, "</Gasto>")+len("</Gasto>")
	for _, caso := range []struct {
		nombre, peticion string
		paginas          [][]byte
	}{
		{"sin páginas", peticion, nil},
		{"petición sin gastos", strings.Replace(peticion, gasto, "", 1), [][]byte{[]byte(consulta)}},
		{"petición duplicada", strings.Replace(peticion, gasto, gasto+gasto, 1), [][]byte{[]byte(consulta)}},
		{"consulta duplicada", peticion, [][]byte{[]byte(strings.Replace(consulta, "</Gastos>", consulta[inicioConsulta:finConsulta]+"</Gastos>", 1))}},
		{"operación desconocida", strings.Replace(peticion, "<Operacion>A00", "<Operacion>X00", 1), [][]byte{[]byte(consulta)}},
		{"XML roto", peticion, [][]byte{[]byte("<roto>")}},
		{"importe ausente en ambos", strings.Replace(peticion, "<ImporteGastoIRPF>133.46</ImporteGastoIRPF>", "", 1), [][]byte{[]byte(strings.Replace(consulta, "<ImporteGastoIRPF>133.46</ImporteGastoIRPF>", "", 1))}},
		{"faltan páginas", peticion, [][]byte{[]byte(strings.Replace(consulta, "<NumPaginasTotales>1", "<NumPaginasTotales>2", 1))}},
		{"otro obligado", peticion, [][]byte{[]byte(strings.Replace(consulta, "<ResultadoConsulta>", "<Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.2</Subcapitulo><Ejercicio>2026</Ejercicio><ObligadoTributario><NIF>00000000T</NIF></ObligadoTributario></Cabecera><ResultadoConsulta>", 1))}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := VerificarGastosSinFactura([]byte(caso.peticion), caso.paginas...); err == nil {
				t.Fatal("no puede confirmarse con evidencia incompleta o ambigua")
			}
		})
	}
}

func TestConciliarGastosConsultaTodasLasPaginasYLosCamposOpcionales(t *testing.T) {
	peticion := peticionGastoConciliacion(t, Modificacion)
	primera := string(consultaGastosConciliacion("7.00", "Correcto"))
	primera = strings.Replace(primera, "28-01-2026", "27-01-2026", 1)
	primera = strings.ReplaceAll(primera, "<NumPaginasTotales>1", "<NumPaginasTotales>2")
	primera = strings.ReplaceAll(primera, "<NumRegistrosTotales>1", "<NumRegistrosTotales>2")
	primera = strings.ReplaceAll(primera, "<ExistenMasRegistros>N", "<ExistenMasRegistros>S")
	segunda := string(consultaGastosConciliacion("133.46", "Correcto"))
	segunda = strings.ReplaceAll(segunda, "<NumPaginaConsulta>1", "<NumPaginaConsulta>2")
	segunda = strings.ReplaceAll(segunda, "<NumPaginasTotales>1", "<NumPaginasTotales>2")
	segunda = strings.ReplaceAll(segunda, "<NumRegistrosTotales>1", "<NumRegistrosTotales>2")
	if d, err := VerificarGastosSinFactura(peticion, []byte(primera), []byte(segunda)); err != nil || len(d) != 0 {
		t.Fatalf("el gasto está en la segunda página: %+v %v", d, err)
	}
	segunda = strings.Replace(segunda, "</Renta>", "<ReferenciaBien>OTRO</ReferenciaBien></Renta>", 1)
	if d, err := VerificarGastosSinFactura(peticion, []byte(primera), []byte(segunda)); err != nil || len(d) != 1 || !strings.Contains(d[0].Detalle, "ReferenciaBien") {
		t.Fatalf("los campos opcionales diferentes también cuentan: %+v %v", d, err)
	}
}
