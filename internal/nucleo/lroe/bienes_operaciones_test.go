package lroe

import (
	"strings"
	"testing"
)

func TestBienConsultadoSeCopiaParaM00YAN0SinPerderOpcionales(t *testing.T) {
	bienes, err := LeerBienesConsultados(BienesAlta, []byte(respuestaBienesAlta))
	if err != nil || len(bienes) != 2 {
		t.Fatalf("consulta: %d %v", len(bienes), err)
	}
	bien := bienes[0]
	obligado := ana
	obligado.NIF = bien.NIF
	if bien.Referencia() != "SILLA-01" || bien.Clave != "3.1|SILLA-01" || bien.Estado != "Correcto" || bien.Huella == "" || bien.Campos()["FechaOperacion"] != "2023-12-04" {
		t.Fatalf("bien: %+v %+v", bien, bien.Campos())
	}
	modificacion, err := EscribirBienesConsultados(obligado, "2023", BienesAlta, Modificacion, []BienConsultado{bien}, map[string]map[string]string{bien.Clave: {"PorcentajeAfectacion": "75.00"}})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, EsquemaAltaBienes, modificacion)
	if !strings.Contains(string(modificacion), "<DatosBien><Otro><DescripcionAdicional>Silla de oficina</DescripcionAdicional></Otro></DatosBien>") || !strings.Contains(string(modificacion), "<PorcentajeAfectacion>75.00</PorcentajeAfectacion>") {
		t.Fatalf("M00 perdió campos: %s", modificacion)
	}
	if _, err := EscribirBienesConsultados(obligado, "2023", BienesAlta, Modificacion, []BienConsultado{bien}, map[string]map[string]string{bien.Clave: {"ReferenciaBien": "OTRA"}}); err == nil {
		t.Fatal("dejó cambiar identidad")
	}
	anulacion, err := EscribirBienesConsultados(obligado, "2023", BienesAlta, Anulacion, []BienConsultado{bien}, nil)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, "LROE_PF_140_3_1_Bienes_Alta_AnulacionPeticion_V1_0_0.xsd", anulacion)
	if !strings.Contains(string(anulacion), "<IDBien><ReferenciaBien>SILLA-01</ReferenciaBien></IDBien>") || strings.Contains(string(anulacion), "DatosBien") {
		t.Fatalf("AN0: %s", anulacion)
	}
	conInicio := strings.Replace(respuestaBienesAlta, "<FechaOperacion>04-12-2023</FechaOperacion>", "<FechaOperacion>04-12-2023</FechaOperacion><FechaInicioUtilizacion>04-12-2023</FechaInicioUtilizacion>", 1)
	conFecha, err := LeerBienesConsultados(BienesAlta, []byte(conInicio))
	if err != nil {
		t.Fatal(err)
	}
	sinInicio, err := EscribirBienesConsultados(obligado, "2023", BienesAlta, Modificacion, conFecha[:1], map[string]map[string]string{conFecha[0].Clave: {"FechaInicioUtilizacion": ""}})
	if err != nil || strings.Contains(string(sinInicio), "FechaInicioUtilizacion") {
		t.Fatalf("quitar inicio opcional: %s %v", sinInicio, err)
	}
	validate(t, EsquemaAltaBienes, sinInicio)
}

func TestLeerPeticionesBienesSeparaCamposEnviadosDeHuellaDeConsulta(t *testing.T) {
	bienes, err := LeerBienesConsultados(BienesAlta, []byte(respuestaBienesAlta))
	if err != nil {
		t.Fatal(err)
	}
	o := ana
	o.NIF = bienes[0].NIF
	m00, err := EscribirBienesConsultados(o, "2023", BienesAlta, Modificacion, bienes[:1], map[string]map[string]string{bienes[0].Clave: {"PorcentajeAfectacion": "75.00"}})
	if err != nil {
		t.Fatal(err)
	}
	enviados, err := LeerPeticionesBienes(m00)
	if err != nil || len(enviados) != 1 {
		t.Fatalf("M00: %d %v", len(enviados), err)
	}
	b := enviados[0]
	if b.Clave != bienes[0].Clave || b.NIF != o.NIF || b.Ejercicio != "2023" || b.Subcapitulo != "3.1" || b.Operacion != Modificacion || b.Huella != "" || b.Campos()["PorcentajeAfectacion"] != "75.00" || b.Campos()["FechaOperacion"] != "2023-12-04" {
		t.Fatalf("M00 leída: %+v %+v", b, b.Campos())
	}
	an0, err := EscribirBienesConsultados(o, "2023", BienesAlta, Anulacion, bienes[:1], nil)
	if err != nil {
		t.Fatal(err)
	}
	anulados, err := LeerPeticionesBienes(an0)
	if err != nil || len(anulados) != 1 || anulados[0].Operacion != Anulacion || len(anulados[0].Campos()) != 1 || anulados[0].Campos()["ReferenciaBien"] != bienes[0].Referencia() {
		t.Fatalf("AN0 leída: %+v %v", anulados, err)
	}
	for _, corrupta := range []string{
		strings.Replace(string(m00), "<Operacion>M00</Operacion>", "<Operacion>C00</Operacion>", 1),
		strings.Replace(string(m00), "<Ejercicio>2023</Ejercicio>", "<Ejercicio>2024</Ejercicio><Ejercicio>2023</Ejercicio>", 1),
		strings.Replace(string(m00), "<ReferenciaBien>SILLA-01</ReferenciaBien>", "<ReferenciaBien></ReferenciaBien>", 1),
		strings.Replace(string(an0), "</BienesAlta>", "<Bien><IDBien><ReferenciaBien>SILLA-01</ReferenciaBien></IDBien></Bien></BienesAlta>", 1),
	} {
		if _, err := LeerPeticionesBienes([]byte(corrupta)); err == nil {
			t.Fatalf("aceptó petición ambigua: %s", corrupta)
		}
	}
}

func TestAltasDeMejoraBajaYRegularizacionCumplenEsquemas(t *testing.T) {
	casos := []struct {
		sub     Subcapitulo
		campos  map[string]string
		esquema string
	}{
		{BienesMejora, map[string]string{"ReferenciaBien": "MEJORA-1", "ReferenciaBienOriginal": "PORTATIL-1", "FechaOperacion": "2024-11-03", "Titulo": "P", "PorcentajeAfectacion": "100.00"}, EsquemaAltaMejoras},
		{BienesBaja, map[string]string{"ReferenciaBien": "PORTATIL-1", "FechaOperacion": "2024-11-03", "Motivo": "O", "DescripcionMotivoBaja": "Retirado"}, EsquemaAltaBajas},
		{BienesBaja, map[string]string{"ReferenciaBien": "PORTATIL-1", "FechaOperacion": "2024-11-03", "Motivo": "T", "IDFacturaJustificante/IDFactura/SerieFactura": "A", "IDFacturaJustificante/IDFactura/NumFactura": "23", "IDFacturaJustificante/IDFactura/FechaExpedicionFactura": "2024-11-03", "Renta/Ganancia/GananciaTransmision": "0.00"}, EsquemaAltaBajas},
		{BienesRegularizacion, map[string]string{"ReferenciaBien": "PORTATIL-1", "ProrrataAnoInicio": "20", "ProrrataAnualDefinitiva": "40", "RegularizacionAnualDeduccion": "1.00"}, EsquemaAltaRegularizacion},
	}
	for _, caso := range casos {
		t.Run(caso.sub.Codigo, func(t *testing.T) {
			data, err := EscribirAltaBienDesdeCampos(ana, "2024", caso.sub, caso.campos)
			if err != nil {
				t.Fatal(err)
			}
			validate(t, caso.esquema, data)
		})
	}
	if _, err := EscribirAltaBienDesdeCampos(ana, "2024", BienesRegularizacion, map[string]string{"ReferenciaBien": "A", "ProrrataAnoInicio": "20", "ProrrataAnualDefinitiva": "25", "RegularizacionAnualDeduccion": "1.00"}); err == nil {
		t.Fatal("regularización no nula con diferencia menor de 10")
	}
	if _, err := EscribirAltaBienDesdeCampos(ana, "2024", BienesBaja, map[string]string{"ReferenciaBien": "A", "FechaOperacion": "2024-11-03", "Motivo": "T"}); err == nil {
		t.Fatal("transmisión sin justificante ni renta")
	}
}

func TestConsultaDeBienesRechazaCabeceraPaginacionYReferenciaAmbiguas(t *testing.T) {
	original := respuestaBienesAlta
	casos := []struct{ nombre, xml string }{
		{"sin cabecera", strings.ReplaceAll(strings.ReplaceAll(original, "<Cabecera>", "<SinCabecera>"), "</Cabecera>", "</SinCabecera>")},
		{"otro ejercicio", strings.Replace(original, "<Ejercicio>2023</Ejercicio>", "<Ejercicio></Ejercicio>", 1)},
		{"total incorrecto", strings.Replace(original, "<NumRegistrosTotales>2</NumRegistrosTotales>", "<NumRegistrosTotales>1</NumRegistrosTotales>", 1)},
		{"referencia repetida", strings.Replace(original, "<ReferenciaBien>RATON-01</ReferenciaBien>", "<ReferenciaBien>SILLA-01</ReferenciaBien>", 1)},
		{"niega registros", strings.Replace(original, "<ExistenRegistros>S</ExistenRegistros>", "<ExistenRegistros>N</ExistenRegistros>", 1)},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := LeerBienesConsultados(BienesAlta, []byte(caso.xml)); err == nil {
				t.Fatal("consulta ambigua aceptada")
			}
		})
	}
}

func TestAcuseYVerificacionDeAnulacionDeBienesSonPorReferenciaYEstadoExplicito(t *testing.T) {
	consulta := []byte(respuestaBienesAlta)
	bienes, err := LeerBienesConsultados(BienesAlta, consulta)
	if err != nil {
		t.Fatal(err)
	}
	obligado := ana
	obligado.NIF = bienes[0].NIF
	peticion, err := EscribirBienesConsultados(obligado, "2023", BienesAlta, Anulacion, bienes[:1], nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := VerificarBienes(peticion, consulta); err != nil || len(d) != 1 || !strings.Contains(d[0].Detalle, "Correcto") {
		t.Fatalf("estado aún activo: %+v %v", d, err)
	}
	anulada := []byte(strings.Replace(string(consulta), "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>Anulado</EstadoRegistro>", 1))
	if d, err := VerificarBienes(peticion, anulada); err != nil || len(d) != 0 {
		t.Fatalf("anulada: %+v %v", d, err)
	}
	acuse := []byte(`<r:LROEPF140BienesAnulacionRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo><Operacion>AN0</Operacion><Ejercicio>2023</Ejercicio><ObligadoTributario><NIF>00000000T</NIF></ObligadoTributario></Cabecera><Registros><Registro><IDBien><ReferenciaBien>SILLA-01</ReferenciaBien></IDBien><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140BienesAnulacionRespuesta>`)
	_, resultados, err := LeerRespuestaBienesOperacion(BienesAlta, Anulacion, acuse)
	if err != nil || len(resultados) != 1 || resultados[0].ID != "3.1|SILLA-01" || resultados[0].Estado != "Correcto" {
		t.Fatalf("acuse: %+v %v", resultados, err)
	}
	if _, _, err := LeerRespuestaBienesOperacion(BienesMejora, Anulacion, acuse); err == nil {
		t.Fatal("acuse del subcapítulo equivocado")
	}
}
