package modelo349

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestXMLImpresionIncluyeDatosYHashConfirmadoPorJava(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "ANA"}}
	xml, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{
		FechaCreacion: "20261026", HoraCreacion: "120000", Origen: "BILA", Version: "1.1.5",
		Impresos: []string{"<PAGINA>PRUEBA</PAGINA>"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, parte := range [][]byte{[]byte("<ENVIO>"), []byte("<R0>"), []byte("<RD NUMERO='1'>"),
		[]byte("<CMP ID='NIFD' IMP='S' PRC='S'>00000000T</CMP>"), []byte("<DATOS>"),
		[]byte("<SUBREG ORDEN='1'>"), []byte("<IMPRESOS>"), []byte("<HASH>")} {
		if !bytes.Contains(xml, parte) {
			t.Fatalf("falta %s", parte)
		}
	}
}

func TestFicheroTelematicoComprimeXMLConNombreDeEntradaBILA(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}}
	z, err := GenerarFicheroTelematico(d, OpcionesXMLImpresion{FechaCreacion: "20261026", HoraCreacion: "001035", Impresos: []string{"<PAGINA />"}}, "349.xml")
	if err != nil {
		t.Fatal(err)
	}
	archivo, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		t.Fatal(err)
	}
	if len(archivo.File) != 1 || archivo.File[0].Name != "349_xml.tmp" {
		t.Fatalf("entradas: %+v", archivo.File)
	}
	f, err := archivo.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	contenido, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(contenido, []byte("<ENVIO>")) {
		t.Fatalf("contenido: %s", contenido)
	}
	leida, err := LeerFicheroTelematico(z)
	if err != nil || leida.Declarante.NIF != d.Declarante.NIF {
		t.Fatalf("lectura ZIP: %+v %v", leida, err)
	}
}

func TestFicheroTelematicoLeeSalidaPropiaMayorDeCuatroMiB(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}}
	d.Operaciones = make([]Operacion, 8000)
	for i := range d.Operaciones {
		d.Operaciones[i] = Operacion{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 100}
	}
	z, err := GenerarFicheroTelematico(d, OpcionesXMLImpresion{FechaCreacion: "20261026", HoraCreacion: "001035", Impresos: []string{"DOC"}}, "349.349")
	if err != nil {
		t.Fatal(err)
	}
	archivo, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		t.Fatal(err)
	}
	if len(archivo.File) != 1 || archivo.File[0].UncompressedSize64 <= 4<<20 {
		t.Fatalf("el caso no supera 4 MiB: %+v", archivo.File)
	}
	leida, err := LeerFicheroTelematico(z)
	if err != nil {
		t.Fatal(err)
	}
	if len(leida.Operaciones) != len(d.Operaciones) {
		t.Fatalf("operaciones leídas: %d", len(leida.Operaciones))
	}
}

func TestFicheroTelematicoRechazaExpansionExcesiva(t *testing.T) {
	var buffer bytes.Buffer
	z := zip.NewWriter(&buffer)
	f, err := z.Create("grande.tmp")
	if err != nil {
		t.Fatal(err)
	}
	bloque := bytes.Repeat([]byte{'x'}, 1<<20)
	for i := 0; i < 129; i++ {
		if _, err := f.Write(bloque); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := LeerFicheroTelematico(buffer.Bytes()); err == nil || !strings.Contains(err.Error(), "demasiado grande") {
		t.Fatalf("expansión excesiva aceptada: %v", err)
	}
}

func TestLeerXMLImpresionRecuperaDatosYDetectaHashAlterado(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "ANA"},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1234}}}
	b, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{Impresos: []string{"<PAGINA />"}})
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerXMLImpresion(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(leida.Operaciones) != 1 || leida.Operaciones[0].Base != 1234 {
		t.Fatalf("datos perdidos: %+v", leida)
	}
	alterado := bytes.Replace(b, []byte("0000000001234"), []byte("0000000001235"), 1)
	if _, err := LeerXMLImpresion(alterado); err == nil {
		t.Fatal("hash alterado aceptado")
	}
}

func TestXMLImpresionEscapaTextoYProtegeCamposDeclaracion(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "ANA & LUIS"}}
	b, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{Impresos: []string{"<PAGINA />"}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("ANA &amp; LUIS")) {
		t.Fatalf("texto sin escape: %s", b)
	}
	if _, err := LeerXMLImpresion(b); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{Impresos: []string{"<PAGINA />"},
		Campos: map[string]string{"NIFD": "99999999R"}}); err == nil {
		t.Fatal("NIF externo aceptado")
	}
}

func TestHashXMLCoincideConJavaIncluidaEnye(t *testing.T) {
	contenido, err := bytesLatin1("<R0>PEÑA</R0>\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if actual, err := hashXML349(contenido); err != nil || actual != "408E017820D92978AC2564908B0C59BF" {
		t.Fatalf("hash Java %s", actual)
	}
}

func TestXMLImpresionRoundtripLatin1(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PEÑA ANA"}}
	b, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{Impresos: []string{"DOC"}})
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerXMLImpresion(b)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Declarante.NombreCompleto != "PEÑA ANA" {
		t.Fatalf("nombre: %q", leida.Declarante.NombreCompleto)
	}
}

func TestXMLRectificacionConservaTipoDosEnDatos(t *testing.T) {
	operador := Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
		Operaciones:     []Operacion{{Operador: operador, Clave: "A", Base: 15000}},
		Rectificaciones: []Rectificacion{{Ejercicio: 2026, Periodo: "1M", Original: Operacion{Operador: operador, Clave: "A", Base: 1500}, Rectificada: Operacion{Operador: operador, Clave: "A", Base: 1800}, PorImporte: true, BaseRectificada: Importe{Centimos: 1800, Presente: true}}}}
	xml, err := GenerarXMLImpresion(d, OpcionesXMLImpresion{Impresos: []string{"DOC"}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(xml, []byte("<SUBREG ORDEN='3'>23492026")) {
		t.Fatal("la rectificación de DATOS no conserva tipo 2")
	}
	if bytes.Contains(xml, []byte("<SUBREG ORDEN='3'>93492026")) {
		t.Fatal("se usó tipo 9 exclusivo de PDF417")
	}
}

func TestXMLNormalizaRectificacionHostTipoNueve(t *testing.T) {
	operador := Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
		Operaciones:     []Operacion{{Operador: operador, Clave: "A", Base: 15000}},
		Rectificaciones: []Rectificacion{{Ejercicio: 2026, Periodo: "1M", Original: Operacion{Operador: operador, Clave: "A", Base: 1500}, Rectificada: Operacion{Operador: operador, Clave: "A", Base: 1800}, PorImporte: true, BaseRectificada: Importe{Centimos: 1800, Presente: true}}}}
	soporte, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	lineas := bytes.Split(bytes.TrimSuffix(soporte, []byte("\r\n")), []byte("\r\n"))
	lineas[len(lineas)-1][0] = '9'
	host := append(bytes.Join(lineas, []byte("\r\n")), '\r', '\n')
	leida, err := LeerSoporte(host)
	if err != nil {
		t.Fatal(err)
	}
	if len(leida.Rectificaciones) != 1 || leida.Rectificaciones[0].Original.Base != 1500 {
		t.Fatalf("rectificación HOST perdida: %+v", leida.Rectificaciones)
	}
	xml, err := GenerarXMLImpresion(leida, OpcionesXMLImpresion{Impresos: []string{"DOC"}})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(xml, []byte("<SUBREG ORDEN='3'>93492026")) || !bytes.Contains(xml, []byte("<SUBREG ORDEN='3'>23492026")) {
		t.Fatal("tipo 9 HOST no normalizado en DATOS")
	}
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "00:01:10", SelloElectronico: "BFA 99E98CE62"}
	presentacion, err := GenerarPresentacion(leida, "349.349", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(presentacion.XML, []byte("<SUBREG ORDEN='3'>93492026")) || !bytes.Contains(presentacion.XML, []byte("<SUBREG ORDEN='3'>23492026")) {
		t.Fatal("fachada emitió tipo 9 HOST")
	}
}

func TestOpcionesPresentacionDistingueInstantesRIMYFichero(t *testing.T) {
	base := ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:59:59", SelloElectronico: "BFA 99E98CE62",
		FechaCreacionFichero: "26/10/2026", HoraCreacionFichero: "00:00:00"}
	opciones, err := opcionesPresentacion("2M", "C", base)
	if err != nil {
		t.Fatal(err)
	}
	if opciones.FechaCreacion != "20261026" || opciones.HoraCreacion != "000000" || !strings.Contains(opciones.AdicionalDeclarante, "20261025INTERNET") {
		t.Fatalf("instantes mezclados: %+v", opciones)
	}
	soloFecha := base
	soloFecha.HoraCreacionFichero = ""
	if _, err := opcionesPresentacion("2M", "C", soloFecha); err == nil {
		t.Fatal("hora de fichero ausente aceptada")
	}
	soloHora := base
	soloHora.FechaCreacionFichero = ""
	if _, err := opcionesPresentacion("2M", "C", soloHora); err == nil {
		t.Fatal("fecha de fichero ausente aceptada")
	}
	invalidos := []ContextoDocumento{base, base}
	invalidos[0].FechaCreacionFichero = "31/02/2026"
	invalidos[1].HoraCreacionFichero = "25:00:00"
	for _, contexto := range invalidos {
		if _, err := opcionesPresentacion("2M", "C", contexto); err == nil {
			t.Fatalf("instante inválido aceptado: %+v", contexto)
		}
	}
}

func TestXMLColectivoSeLeeDesdeZIP(t *testing.T) {
	declaraciones := []Declaracion{
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "ANA"}, Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1234}}},
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", NombreCompleto: "LUIS"}, Operaciones: []Operacion{{Operador: Operador{Pais: "DE", NIF: "123456789", Nombre: "ALEMANA"}, Clave: "E", Base: 5678}}},
	}
	lote := LotePresentacion{Presentador: Presentador{Persona: Persona{NIF: "00000000T", NombreCompleto: "PRESENTA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}, NumeroDeclarantes: 2, NumeroRegistros: 2}, Declaraciones: declaraciones}
	opciones := OpcionesXMLImpresion{FechaCreacion: "20261026", HoraCreacion: "001035", Impresos: []string{"DOC"}}
	impresos := [][]string{{"DOC PRESENTADOR"}, {"DOC ANA"}, {"DOC LUIS"}}
	archivo, err := GenerarFicheroTelematicoColectivo(lote, opciones, impresos, "349.349")
	if err != nil {
		t.Fatal(err)
	}
	leido, err := LeerFicheroTelematicoColectivo(archivo)
	if err != nil {
		t.Fatal(err)
	}
	if len(leido.Declaraciones) != 2 || leido.Presentador.NIF != "00000000T" || leido.Declaraciones[1].Operaciones[0].Base != 5678 {
		t.Fatalf("lote recuperado: %+v", leido)
	}
}

func TestPresentacionColectivaDerivaMetadatosEImpresos(t *testing.T) {
	lote := LotePresentacion{Presentador: Presentador{Persona: Persona{NIF: "00000000T", NombreCompleto: "PRESENTADOR PRUEBA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}}, Declaraciones: []Declaracion{
		{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}}, Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCES"}, Clave: "A", Base: 15000}}},
		{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "12345678Z", NombreCompleto: "GARCIA LOPEZ LUIS", Contacto: &Persona{NombreCompleto: "LUIS GARCIA", Telefono: "944123456"}}, Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCES"}, Clave: "A", Base: 2002}}},
	}}
	resultado, err := GenerarPresentacionColectiva(lote, "bila-349.349", "C", ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA 8BD9T3557"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(resultado.XML, []byte("<RD NUMERO='3'>")) || !bytes.Contains(resultado.XML, []byte("CKO22S10100")) {
		t.Fatalf("faltan marcas colectivas: %s", resultado.XML)
	}
	leido, err := LeerFicheroTelematicoColectivo(resultado.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	if len(leido.Declaraciones) != 2 || leido.Presentador.NumeroRegistros != 2 {
		t.Fatalf("presentación colectiva perdida: %+v", leido)
	}
}

func TestPresentacionIndividualMarcaOrigenSegunSoporteGenerado(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}, Clave: "A", Base: 15000}}}
	soporte, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerSoporte(soporte)
	if err != nil {
		t.Fatal(err)
	}
	contexto := ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:58:02", SelloElectronico: "BFA 8BD9T3557"}
	for _, tc := range []struct {
		declaracion Declaracion
		marca       string
	}{
		{d, "CKO22S10100"}, {leida, "CKO22S10100"},
	} {
		presentacion, err := GenerarPresentacion(tc.declaracion, "349.349", "C", contexto)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(presentacion.XML, []byte(tc.marca)) {
			t.Fatalf("marca %s ausente", tc.marca)
		}
	}
	lineas := bytes.Split(bytes.TrimSuffix(soporte, []byte("\r\n")), []byte("\r\n"))
	sinRepresentante := append(bytes.Join(append(lineas[:1], lineas[2:]...), []byte("\r\n")), '\r', '\n')
	leidaSin8, err := LeerSoporte(sinRepresentante)
	if err != nil {
		t.Fatal(err)
	}
	presentacion, err := GenerarPresentacion(leidaSin8, "349.349", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(presentacion.XML, []byte("CKO2 S10100")) {
		t.Fatal("se añadió marca sin registro 8")
	}
}

func TestFicheroTelematicoExigeFechaZIPRepresentable(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}}
	for _, caso := range []struct{ fecha, hora string }{
		{"", ""}, {"20261026", ""}, {"", "001035"},
		{"20260230", "001035"}, {"20261026", "240000"},
		{"19791231", "235959"}, {"21080101", "000000"},
	} {
		t.Run(caso.fecha+"_"+caso.hora, func(t *testing.T) {
			_, err := GenerarFicheroTelematico(d, OpcionesXMLImpresion{
				FechaCreacion: caso.fecha, HoraCreacion: caso.hora, Impresos: []string{"DOC"},
			}, "349.349")
			if err == nil || !strings.Contains(err.Error(), "fecha y hora") {
				t.Fatalf("fecha ZIP inválida aceptada: %v", err)
			}
		})
	}
}
