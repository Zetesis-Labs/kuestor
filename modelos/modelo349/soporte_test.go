package modelo349

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestSoporteLeeYGeneraCasoAceptadoPorBILA(t *testing.T) {
	cabecera := []byte(strings.Repeat(" ", 500))
	copy(cabecera, "1349202600000000TPRUEBA GOMEZ ANA")
	cabecera[57] = 'T'
	copy(cabecera[58:], "944123456ANA PRUEBA")
	copy(cabecera[107:], "0000000000000")
	copy(cabecera[122:], "0000000000000")
	copy(cabecera[135:], "020000000020000000000170020000000000000000000000000")
	operacion := func(clave, base string) []byte {
		linea := []byte(strings.Repeat(" ", 500))
		copy(linea, "2349202600000000T")
		copy(linea[75:], "FR11123456782")
		copy(linea[92:], "PROVEEDOR FRANCES")
		linea[132] = clave[0]
		copy(linea[133:], base)
		return linea
	}
	original := bytes.Join([][]byte{cabecera, operacion("A", "0000000015000"), operacion("I", "0000000002002")}, []byte("\r\n"))
	original = append(original, '\r', '\n')
	declaracion, err := LeerSoporte(original)
	if err != nil {
		t.Fatal(err)
	}
	if declaracion.Ejercicio != 2026 || declaracion.Periodo != "2M" || len(declaracion.Operaciones) != 2 || declaracion.Totales.BaseOperaciones != 17002 {
		t.Fatalf("declaración leída: %+v", declaracion)
	}
	generado, err := GenerarSoporte(declaracion)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generado, original) {
		t.Fatalf("soporte distinto: %q", generado)
	}
}

func TestLeerSoporteRechazaBasesDeCabeceraDistintasDelDetalle(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782"}, Clave: "A", Base: 1234}}}
	soporte, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerSoporte(soporte); err != nil {
		t.Fatalf("soporte base inválido: %v", err)
	}
	copy(soporte[146:161], []byte("000000000009999"))
	if _, err := LeerSoporte(soporte); err == nil || !strings.Contains(err.Error(), "base") {
		t.Fatalf("se esperaba rechazo por base de cabecera, recibido %v", err)
	}
	d.SoporteOriginal = soporte
	regenerado, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(regenerado, soporte) {
		t.Fatal("se reutilizó un soporte incoherente")
	}
}

func TestSoporteDistingueRectificacionYRepresentantePorPosiciones(t *testing.T) {
	cabecera := []byte(strings.Repeat(" ", 500))
	copy(cabecera, "1349202600000000T")
	copy(cabecera[135:], "02")
	copy(cabecera[161:], "000000001")
	copy(cabecera[170:], "000000000001000")
	representante := []byte(strings.Repeat(" ", 400))
	copy(representante, "834920260200000000T")
	rectificacion := []byte(strings.Repeat(" ", 500))
	copy(rectificacion, "2349202600000000T")
	copy(rectificacion[75:], "FR11123456782")
	copy(rectificacion[92:], "PROVEEDOR FRANCES")
	rectificacion[132] = 'A'
	copy(rectificacion[146:], fmt.Sprintf("202502%013d%013d", 1000, 1500))
	datos := bytes.Join([][]byte{cabecera, representante, rectificacion}, []byte("\r\n"))
	datos = append(datos, '\r', '\n')
	d, err := LeerSoporte(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Operaciones) != 0 || len(d.Rectificaciones) != 1 ||
		d.Rectificaciones[0].Original.Base != 1500 || d.Rectificaciones[0].BaseRectificada.Centimos != 1000 {
		t.Fatalf("rectificación leída: %+v", d)
	}
}

func TestSoporteConservaEnyeYPermiteEditar(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{
		NIF: "00000000T", NombreCompleto: "PEÑA ANA", Contacto: &Persona{NombreCompleto: "ANA PEÑA", Telefono: "944123456"}},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "SEÑOR FRANCÉS"}, Clave: "A", Base: 1234}}}
	b, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Declarante.NombreCompleto != "PEÑA ANA" || leida.Operaciones[0].Operador.Nombre != "SEÑOR FRANCES" {
		t.Fatalf("Latin-1: %+v", leida)
	}
	leida.Operaciones[0].Base = 4321
	editado, err := GenerarSoporte(leida)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(editado, b) || !bytes.Contains(editado, []byte("0000000004321")) {
		t.Fatalf("la edición no llegó al registro: %q", editado)
	}
}

func TestSoporteColectivoConDosDeclarantes(t *testing.T) {
	declaraciones := []Declaracion{
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "PRIMERA"}},
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000001R", NombreCompleto: "SEGUNDA"}},
	}
	p := Presentador{Persona: Persona{NIF: "00000000T", NombreCompleto: "PRESENTA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}, NumeroDeclarantes: 2}
	b, err := GenerarSoporteColectivo(declaraciones, p)
	if err != nil {
		t.Fatal(err)
	}
	leidas, presentador, err := LeerSoporteColectivo(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(leidas) != 2 || presentador.NumeroDeclarantes != 2 || leidas[1].Declarante.NombreCompleto != "SEGUNDA" {
		t.Fatalf("colectivo: %+v %+v", leidas, presentador)
	}
	lineas := bytes.Split(bytes.TrimSuffix(b, []byte("\r\n")), []byte("\r\n"))
	if string(lineas[1][210:215]) != "00000" {
		t.Fatalf("código postal vacío del representante: %q", lineas[1][210:215])
	}
	copy(lineas[2][199:], "ORIG1")
	copy(lineas[4][199:], "ORIG2")
	marcado := bytes.Join(lineas, []byte("\r\n"))
	marcado = append(marcado, '\r', '\n')
	leidas, presentador, err = LeerSoporteColectivo(marcado)
	if err != nil {
		t.Fatal(err)
	}
	leidas[1].Declarante.NombreCompleto = "SEGUNDA EDITADA"
	rehecho, err := GenerarSoporteColectivo(leidas, presentador)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(rehecho, []byte("ORIG1")) || !bytes.Contains(rehecho, []byte("ORIG2")) {
		t.Fatal("se perdieron campos técnicos del colectivo")
	}
}

func TestSoporteColectivoRechazaContadorPresentadorIncoherente(t *testing.T) {
	declaraciones := []Declaracion{
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782"}, Clave: "A", Base: 100}}},
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z"}},
	}
	_, err := GenerarSoporteColectivo(declaraciones, Presentador{Persona: Persona{NIF: "00000000T", NombreCompleto: "PRESENTA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}, NumeroDeclarantes: 2, NumeroRegistros: 0})
	if err == nil {
		t.Fatal("se aceptó un contador de registros falso")
	}
}

func TestSoporteColectivoRechazaNIFPresentadorInvalido(t *testing.T) {
	declaraciones := []Declaracion{
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}},
		{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z"}},
	}
	p := Presentador{Persona: Persona{NIF: "00000000R", NombreCompleto: "PRESENTA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}, NumeroDeclarantes: 2}
	if _, err := GenerarSoporteColectivo(declaraciones, p); err == nil || !strings.Contains(err.Error(), "nif_presentador") {
		t.Fatalf("NIF inválido aceptado: %v", err)
	}
}

func TestEditarSoporteConservaCamposTecnicosNoModelados(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", NombreCompleto: "ANA"},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1000}}}
	b, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	copy(b[199:], "ORIGEN")
	leida, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	leida.Operaciones[0].Base = 2000
	editado, err := GenerarSoporte(leida)
	if err != nil {
		t.Fatal(err)
	}
	if string(editado[199:205]) != "ORIGEN" || !bytes.Contains(editado, []byte("0000000002000")) {
		t.Fatalf("campo ajeno o base perdidos: %q", editado[:220])
	}
}

func TestRectificacionDeOtrosDatosProduceDosRegistros(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"},
		Rectificaciones: []Rectificacion{{Ejercicio: 2025, Periodo: "4T",
			Original:        Operacion{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "ORIGINAL"}, Clave: "A", Base: 1500},
			Rectificada:     Operacion{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "CORREGIDA"}, Clave: "A", Base: 1500},
			BaseRectificada: Importe{Centimos: 1500, Presente: true}, PorOtrosDatos: true}}}
	b, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	lineas := bytes.Split(bytes.TrimSuffix(b, []byte("\r\n")), []byte("\r\n"))
	if len(lineas) != 4 || string(lineas[2][92:132]) == string(lineas[3][92:132]) {
		t.Fatalf("rectificación de otros datos sin baja y alta: %d", len(lineas))
	}
	leida, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(leida.Rectificaciones) != 1 || !leida.Rectificaciones[0].PorOtrosDatos ||
		leida.Rectificaciones[0].Rectificada.Operador.Nombre != "CORREGIDA" {
		t.Fatalf("se perdió el vínculo entre las dos líneas: %+v", leida.Rectificaciones)
	}
}

func TestHostPDF417UsaRegistrosUnoDosYNueve(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1000}},
		Rectificaciones: []Rectificacion{{Ejercicio: 2025, Periodo: "4T",
			Original:        Operacion{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1000},
			BaseRectificada: Importe{Centimos: 500, Presente: true}}}}
	b, err := GenerarHost(d)
	if err != nil {
		t.Fatal(err)
	}
	lineas := bytes.Split(bytes.TrimSuffix(b, []byte("\r\n")), []byte("\r\n"))
	if len(lineas) != 3 || lineas[0][0] != '1' || lineas[1][0] != '2' || lineas[2][0] != '9' {
		t.Fatalf("tipos de host: %d %q", len(lineas), b)
	}
}

func TestReagrupaCambioDeClaveOSustituto(t *testing.T) {
	operador := Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}
	for _, caso := range []struct {
		nombre                string
		original, rectificada Operacion
	}{
		{"clave", Operacion{Operador: operador, Clave: "A", Base: 1000}, Operacion{Operador: operador, Clave: "E", Base: 1000}},
		{"sustituto", Operacion{Operador: operador, Clave: "C", Base: 1000, Sustituto: &Operador{Pais: "DE", NIF: "123456789", Nombre: "ANTIGUO"}},
			Operacion{Operador: operador, Clave: "C", Base: 1000, Sustituto: &Operador{Pais: "DE", NIF: "123456789", Nombre: "NUEVO"}}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"},
				Rectificaciones: []Rectificacion{{Ejercicio: 2025, Periodo: "4T", Original: caso.original,
					Rectificada: caso.rectificada, BaseRectificada: Importe{Centimos: 1000, Presente: true}, PorOtrosDatos: true}}}
			b, err := GenerarSoporte(d)
			if err != nil {
				t.Fatal(err)
			}
			leida, err := LeerSoporte(b)
			if err != nil {
				t.Fatal(err)
			}
			if len(leida.Rectificaciones) != 1 || !leida.Rectificaciones[0].PorOtrosDatos {
				t.Fatalf("par roto: %+v", leida.Rectificaciones)
			}
		})
	}
}

func TestLeerSoporteRechazaPertenenciaYContadoresFalsos(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"},
		Operaciones: []Operacion{{Operador: Operador{Pais: "FR", NIF: "11123456782", Nombre: "FRANCESA"}, Clave: "A", Base: 1000}}}
	b, err := GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	tipos := []struct {
		nombre string
		mutar  func([]byte)
	}{
		{"nif operador", func(x []byte) { copy(x[904+8:904+17], "99999999R") }},
		{"contador", func(x []byte) { copy(x[137:146], "000000002") }},
		{"signo", func(x []byte) { copy(x[137:146], "0000000+1") }},
	}
	for _, caso := range tipos {
		t.Run(caso.nombre, func(t *testing.T) {
			x := bytes.Clone(b)
			caso.mutar(x)
			if _, err := LeerSoporte(x); err == nil {
				t.Fatal("soporte incoherente aceptado")
			}
		})
	}
}
