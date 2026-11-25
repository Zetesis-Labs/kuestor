package modelo349

import (
	"strings"
	"testing"
)

func TestDocumentoPDFRechazaPlantillaAusente(t *testing.T) {
	_, err := GenerarDocumentoPDF(Declaracion{Ejercicio: 2026}, DocumentoPDF{Tipo: DocumentoPapelDeclarante, Idioma: "C", Borrador: true})
	if err == nil || !strings.Contains(err.Error(), "plantilla") {
		t.Fatalf("se esperaba error de plantilla: %v", err)
	}
}

func TestDocumentoPDFRechazaPlantillaAjena(t *testing.T) {
	_, err := GenerarDocumentoPDF(Declaracion{Ejercicio: 2026}, DocumentoPDF{Tipo: DocumentoPapelDeclarante, Idioma: "C", Borrador: true, Plantilla: []byte("%PDF-1.4")})
	if err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("se esperaba error de huella: %v", err)
	}
}

func TestDocumentoPDFRechazaPapelFinalDesde2021(t *testing.T) {
	_, err := GenerarImpresoPDF(Declaracion{Ejercicio: 2026}, DocumentoPDF{})
	if err == nil || !strings.Contains(err.Error(), "908.GRV") {
		t.Fatalf("se esperaba rechazo del impreso en papel: %v", err)
	}
}

func TestDocumentoPDFModalidadDesconocida(t *testing.T) {
	_, err := paginaDocumento("NO_EXISTE", "C")
	if err == nil || !strings.Contains(err.Error(), "tipo de documento") {
		t.Fatalf("se esperaba rechazo de modalidad: %v", err)
	}
}

func TestDocumentoPDFNoInventaDatosDePresentacion(t *testing.T) {
	d := Declaracion{Ejercicio: 2026}
	for _, tipo := range []TipoDocumentoPDF{DocumentoNetImpreso, DocumentoNetInsIndividual, DocumentoPapelPresentador} {
		if err := validarContextoDocumento(d, DocumentoPDF{Tipo: tipo}); err == nil {
			t.Errorf("%s aceptó datos externos ausentes", tipo)
		}
	}
}

func TestRegistrosImpresionTelematicaConservanMarcadoresDeSede(t *testing.T) {
	d, err := Preparar(Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}}, Operaciones: []Operacion{{Clave: "A", Base: 15000, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}, {Clave: "I", Base: 2002, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}})
	if err != nil {
		t.Fatal(err)
	}
	registros, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:38:02", SelloElectronico: "BFA C6491C810"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 18 || !strings.Contains(registros[0], "PLANTILLA_PDF='YBM34920\\V5101\\YB34920.pdf'") || !strings.Contains(registros[1], "NUM_CAMPOS='16'") || !strings.Contains(registros[2], "($0001$NUM_LIQUIDACION$)") || !strings.Contains(registros[9], "VALOR='                   2'") || !strings.Contains(registros[10], "VALOR='              170,02'") {
		t.Fatalf("RIM difiere del oráculo: %d registros: %v", len(registros), registros)
	}
}

func TestRegistrosImpresionColectivoPresentadorYDeclarantes(t *testing.T) {
	d1, err := Preparar(Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}}, Operaciones: []Operacion{{Clave: "A", Base: 15000, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}, {Clave: "I", Base: 2002, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := Preparar(Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "12345678Z", NombreCompleto: "GARCIA LOPEZ LUIS", Contacto: &Persona{NombreCompleto: "OTRA PERSONA", Telefono: "944111222"}}, Operaciones: []Operacion{{Clave: "A", Base: 5000, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}})
	if err != nil {
		t.Fatal(err)
	}
	lote := LotePresentacion{Presentador: Presentador{Persona: Persona{NIF: "00000002W", NombreCompleto: "PRESENTADOR PRUEBA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}, Contacto: &Persona{NombreCompleto: "CONTACTO PRESENTADOR", Telefono: "944123456"}, NumeroDeclarantes: 2, NumeroRegistros: 3}, Declaraciones: []Declaracion{d1, d2}}
	pedido := DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA I64KDCC4K"}}
	registros, err := GenerarRegistrosImpresionColectivo(lote, pedido)
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 3 || len(registros[0]) != 18 || len(registros[1]) != 18 || len(registros[2]) != 18 {
		t.Fatalf("se esperaban tres RIM de 18 líneas: %v", registros)
	}
	for i, quiere := range []string{"00000002W", "00000000T", "12345678Z"} {
		if !strings.Contains(registros[i][5], "VALOR='"+quiere+"'") || !strings.Contains(registros[i][2], "($000"+string(rune('1'+i))+"$NUM_LIQUIDACION$)") {
			t.Fatalf("RIM %d no corresponde al sujeto: %v", i, registros[i])
		}
	}
	if !strings.Contains(registros[0][9], "PARTIDA_CONTADOR='933'") || !strings.Contains(registros[0][10], "PARTIDA_CONTADOR='934'") || !strings.Contains(registros[1][11], "PARTIDA_CONTADOR='145'") {
		t.Fatalf("campos colectivos distintos del oráculo: %v", registros)
	}
}

func TestSalidasColectivasRechazanNIFInvalidoDelPresentador(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA"}, Operaciones: []Operacion{{Clave: "A", Base: 1000, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}}
	d, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	d2 := d
	d2.Declarante.NIF = "12345678Z"
	d2.Declarante.NombreCompleto = "GARCIA LOPEZ LUIS"
	lote := LotePresentacion{Presentador: Presentador{Persona: Persona{NIF: "00000000A", NombreCompleto: "PRESENTADOR PRUEBA", Via: "CALLE PRUEBA"}, NumeroDeclarantes: 2, NumeroRegistros: 2}, Declaraciones: []Declaracion{d, d2}}
	if _, err := GenerarRegistrosImpresionColectivo(lote, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA I64KDCC4K"}}); err == nil || !strings.Contains(err.Error(), "presentador inválido") {
		t.Fatalf("RIM aceptó presentador inválido: %v", err)
	}
	if _, err := GenerarImpresoColectivoPDF(lote, DocumentoPDF{Borrador: true, Idioma: "C", Contexto: ContextoDocumento{SelloElectronico: "BFA I64KDCC4K"}}); err == nil || !strings.Contains(err.Error(), "presentador inválido") {
		t.Fatalf("borrador aceptó presentador inválido: %v", err)
	}
	if _, err := GenerarCaratulaColectivaPDF(lote, DocumentoPDF{Tipo: DocumentoNetInsColectivo, Idioma: "C"}); err == nil || !strings.Contains(err.Error(), "presentador inválido") {
		t.Fatalf("carátula aceptó presentador inválido: %v", err)
	}
}

func TestRegistrosImpresionSustitutivaConRectificacion(t *testing.T) {
	d, err := Preparar(Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA", Contacto: &Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}}, Modalidad: Modalidad{Sustitutiva: true, NumeroAnterior: "3492601000001"}, Operaciones: []Operacion{{Clave: "A", Base: 15000, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}, {Clave: "I", Base: 2002, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}, Rectificaciones: []Rectificacion{{Ejercicio: 2026, Periodo: "1M", Original: Operacion{Clave: "A", Base: 1500, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}, Rectificada: Operacion{Clave: "A", Base: 1800, Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}, PorImporte: true, BaseRectificada: Importe{Centimos: 1800, Presente: true}}}})
	if err != nil {
		t.Fatal(err)
	}
	registros, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:52:10", SelloElectronico: "BFA 96D9737KH"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 21 || !strings.Contains(registros[5], "PARTIDA_CONTADOR='928'") || !strings.Contains(registros[12], "PARTIDA_CONTADOR='34'") || !strings.Contains(registros[13], "PARTIDA_NUMERO='78'") {
		t.Fatalf("RIM sustitutivo con rectificación difiere del oráculo: %v", registros)
	}
}
