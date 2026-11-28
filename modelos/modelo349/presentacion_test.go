package modelo349_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func TestPresentacionCompletaCoincideConFicheroJava(t *testing.T) {
	d := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M",
		Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GÓMEZ ANA",
			Contacto: &modelo349.Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
		Operaciones: []modelo349.Operacion{
			{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}, Clave: "A", Base: 15000},
			{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}, Clave: "I", Base: 2002},
		}}
	resultado, err := modelo349.GenerarPresentacion(d, "bila-349.349", "C", modelo349.ContextoDocumento{
		FechaGeneracion: "26/10/2026", HoraGeneracion: "00:01:10", SelloElectronico: "BFA 99E98CE62",
	})
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile("testdata/bfanet-individual.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resultado.XML, original) {
		for i := 0; i < min(len(resultado.XML), len(original)); i++ {
			if resultado.XML[i] != original[i] {
				t.Fatalf("diferencia byte %d: Go %q, Java %q", i, resultado.XML[max(0, i-40):min(len(resultado.XML), i+100)], original[max(0, i-40):min(len(original), i+100)])
			}
		}
		t.Fatalf("longitud Go %d, Java %d", len(resultado.XML), len(original))
	}
	leida, err := modelo349.LeerFicheroTelematico(resultado.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Declarante.NIF != d.Declarante.NIF || leida.Totales.BaseOperaciones != 17002 {
		t.Fatalf("lectura del fichero: %+v", leida)
	}
}

func TestPresentacionRectificacionDatosCoincideConJavaConDosInstantes(t *testing.T) {
	operador := modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}
	d := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M",
		Declarante:  modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GÓMEZ ANA", Contacto: &modelo349.Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
		Modalidad:   modelo349.Modalidad{Sustitutiva: true, NumeroAnterior: "3492601000001"},
		Operaciones: []modelo349.Operacion{{Operador: operador, Clave: "A", Base: 15000}, {Operador: operador, Clave: "I", Base: 2002}},
		Rectificaciones: []modelo349.Rectificacion{{Ejercicio: 2026, Periodo: "1M", Original: modelo349.Operacion{Operador: operador, Clave: "A", Base: 1500},
			Rectificada: modelo349.Operacion{Operador: operador, Clave: "E", Base: 1500}, PorOtrosDatos: true,
			BaseRectificada: modelo349.Importe{Centimos: 1500, Presente: true}}}}
	resultado, err := modelo349.GenerarPresentacion(d, "bila-349.349", "C", modelo349.ContextoDocumento{
		FechaGeneracion: "26/10/2026", HoraGeneracion: "00:06:15", SelloElectronico: "BFA O9E93C549",
		FechaCreacionFichero: "26/10/2026", HoraCreacionFichero: "00:06:14",
	})
	if err != nil {
		t.Fatal(err)
	}
	java, err := os.ReadFile("testdata/bfanet-rectificacion-datos.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resultado.XML, java) {
		for i := 0; i < min(len(resultado.XML), len(java)); i++ {
			if resultado.XML[i] != java[i] {
				t.Fatalf("byte %d: Go %q, Java %q", i, resultado.XML[max(0, i-30):min(len(resultado.XML), i+100)], java[max(0, i-30):min(len(java), i+100)])
			}
		}
		t.Fatalf("longitudes Go %d Java %d", len(resultado.XML), len(java))
	}
}

func TestPresentacionColectivaRechazaNIFInvalidoDelPresentador(t *testing.T) {
	d1 := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA"}, Operaciones: []modelo349.Operacion{{Clave: "A", Base: 15000, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}}
	d2 := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: modelo349.Declarante{NIF: "12345678Z", NombreCompleto: "GARCIA LOPEZ LUIS"}, Operaciones: []modelo349.Operacion{{Clave: "A", Base: 5000, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}}
	lote := modelo349.LotePresentacion{Presentador: modelo349.Presentador{Persona: modelo349.Persona{NIF: "00000000A", NombreCompleto: "PRESENTADOR PRUEBA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}}, Declaraciones: []modelo349.Declaracion{d1, d2}}
	_, err := modelo349.GenerarPresentacionColectiva(lote, "lote.349", "C", modelo349.ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA I64KDCC4K"})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "presentador") {
		t.Fatalf("NIF inválido del presentador aceptado o error ajeno: %v", err)
	}
}

func TestPresentacionRechazaTotalesExplicitosDiscordantes(t *testing.T) {
	d := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA"}, Operaciones: []modelo349.Operacion{{Clave: "A", Base: 15000, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}}}, TotalesPresentes: true, Totales: modelo349.Totales{NumeroOperaciones: 1, BaseOperaciones: 1}}
	_, err := modelo349.GenerarPresentacion(d, "caso.349", "C", modelo349.ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA I64KDCC4K"})
	if err == nil || !strings.Contains(err.Error(), "totales") {
		t.Fatalf("totales de entrada reemplazados sin informar: %v", err)
	}

	d2 := d
	d2.Declarante.NIF = "12345678Z"
	d2.Declarante.NombreCompleto = "GARCIA LOPEZ LUIS"
	d2.TotalesPresentes = false
	lote := modelo349.LotePresentacion{Presentador: modelo349.Presentador{Persona: modelo349.Persona{NIF: "00000002W", NombreCompleto: "PRESENTADOR PRUEBA", Via: "CALLE PRUEBA", CodigoPostal: "48001"}}, Declaraciones: []modelo349.Declaracion{d, d2}}
	_, err = modelo349.GenerarPresentacionColectiva(lote, "lote.349", "C", modelo349.ContextoDocumento{FechaGeneracion: "25/10/2026", HoraGeneracion: "23:47:08", SelloElectronico: "BFA I64KDCC4K"})
	if err == nil || !strings.Contains(err.Error(), "totales") {
		t.Fatalf("totales colectivos reemplazados sin informar: %v", err)
	}
}
