package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func generarCasoOficial(variante string) error {
	proveedor := modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR SINTETICO"}
	cliente := modelo349.Operador{Pais: "PT", NIF: "234567899", Nombre: "CLIENTE SINTETICO"}
	d := modelo349.Declaracion{
		Ejercicio: 2026, Periodo: "2M",
		Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA",
			Contacto: &modelo349.Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
	}
	switch variante {
	case "-oficial-adquisiciones":
		d.Operaciones = []modelo349.Operacion{
			{Operador: proveedor, Clave: "A", Base: 345525 + 284191},
			{Operador: cliente, Clave: "E", Base: 334455},
			{Operador: cliente, Clave: "T", Base: 1060931},
		}
	case "-oficial-rectificacion":
		d.Rectificaciones = []modelo349.Rectificacion{{
			Ejercicio: 2026, Periodo: "1M",
			Original:    modelo349.Operacion{Operador: proveedor, Clave: "A", Base: 629716},
			Rectificada: modelo349.Operacion{Operador: proveedor, Clave: "A", Base: 284191},
			PorImporte:  true, BaseRectificada: modelo349.Importe{Centimos: 284191, Presente: true},
		}}
	case "-oficial-cambio-nif":
		d.Periodo = "2T"
		anterior := modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "CLIENTE SINTETICO"}
		corregido := modelo349.Operador{Pais: "FR", NIF: "16234567891", Nombre: "CLIENTE SINTETICO"}
		d.Rectificaciones = []modelo349.Rectificacion{{
			Ejercicio: 2026, Periodo: "1T",
			Original:      modelo349.Operacion{Operador: anterior, Clave: "E", Base: 1032102},
			Rectificada:   modelo349.Operacion{Operador: corregido, Clave: "E", Base: 1032102},
			PorOtrosDatos: true, BaseRectificada: modelo349.Importe{Centimos: 1032102, Presente: true},
		}}
	default:
		return fmt.Errorf("caso oficial desconocido: %s", variante)
	}
	if errores := modelo349.Validar(d); len(errores) != 0 {
		return fmt.Errorf("adaptación del ejemplo de Bizkaia inválida: %v", errores)
	}
	b, err := modelo349.GenerarSoporte(d)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(b)
	return err
}

func generarCasoAmpliado(variante string) error {
	operador := modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "OPERADOR SINTETICO"}
	d := modelo349.Declaracion{
		Ejercicio: 2026, Periodo: "2M",
		Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA",
			Contacto: &modelo349.Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
	}
	switch variante {
	case "-claves-bienes":
		for i, clave := range []string{"A", "E", "H", "M", "T"} {
			d.Operaciones = append(d.Operaciones, modelo349.Operacion{Operador: operador, Clave: clave, Base: modelo349.Centimos((i + 1) * 10001)})
		}
	case "-servicios-consigna":
		for i, clave := range []string{"I", "S", "R", "D"} {
			d.Operaciones = append(d.Operaciones, modelo349.Operacion{Operador: operador, Clave: clave, Base: modelo349.Centimos((i + 6) * 10001)})
		}
	case "-clave-c-sustituto":
		d.Operaciones = []modelo349.Operacion{{Operador: operador, Clave: "C", Base: 12345,
			Sustituto: &modelo349.Operador{Pais: "FR", NIF: "16234567891", Nombre: "SUSTITUTO SINTETICO"}}}
	case "-periodo-trimestral":
		d.Periodo = "1T"
		d.Operaciones = []modelo349.Operacion{{Operador: operador, Clave: "A", Base: 13579}, {Operador: operador, Clave: "E", Base: 24680}}
	case "-periodo-bimestral":
		d.Periodo, d.CambioPeriodo = "2B", "X"
		d.Operaciones = []modelo349.Operacion{{Operador: operador, Clave: "A", Base: 11111}, {Operador: operador, Clave: "I", Base: 22222}}
	case "-representante-acentos":
		d.Declarante.NombreCompleto = "PEÑA GÓMEZ ANA"
		d.Declarante.Contacto = &modelo349.Persona{NombreCompleto: "ANA PEÑA", Telefono: "944123456"}
		d.Declarante.Representante = &modelo349.Persona{NIF: "12345678Z", NombreCompleto: "MUÑOZ GARCÍA LUIS",
			Cargo: "REPRESENTANTE", SiglasVia: "CL", Via: "PRUEBA", Numero: "2", CodigoPostal: "48001",
			Telefono: "944123456", Municipio: "BILBAO", Provincia: "BIZKAIA", CodigoProvincia: "48"}
		operador.Nombre = "PROVEEDOR FRANCÉS"
		d.Operaciones = []modelo349.Operacion{{Operador: operador, Clave: "A", Base: 32145}}
	default:
		return fmt.Errorf("caso ampliado desconocido: %s", variante)
	}
	if errores := modelo349.Validar(d); len(errores) != 0 {
		return fmt.Errorf("declaración de contraste inválida: %v", errores)
	}
	b, err := modelo349.GenerarSoporte(d)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(b)
	return err
}

func generarColectivoMaximo() error {
	const letrasNIF = "TRWAGMYFPDXBNJZSQVHLCKE"
	declaraciones := make([]modelo349.Declaracion, 70)
	for i := range declaraciones {
		numero := 12345678 + i
		declaraciones[i] = modelo349.Declaracion{
			Ejercicio: 2026, Periodo: "2M",
			Declarante: modelo349.Declarante{NIF: fmt.Sprintf("%08d%c", numero, letrasNIF[numero%len(letrasNIF)]),
				NombreCompleto: fmt.Sprintf("PRUEBA GOMEZ PERSONA%02d", i),
				Contacto:       &modelo349.Persona{NombreCompleto: "CONTACTO SINTETICO", Telefono: "944123456"}},
			Operaciones: []modelo349.Operacion{{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR SINTETICO"},
				Clave: "A", Base: modelo349.Centimos(10000 + i)}},
		}
		if errores := modelo349.Validar(declaraciones[i]); len(errores) != 0 {
			return fmt.Errorf("declarante sintético %d inválido: %v", i, errores)
		}
	}
	presentador := modelo349.Presentador{Persona: modelo349.Persona{
		NIF: fmt.Sprintf("%08d%c", 100, letrasNIF[100%len(letrasNIF)]), NombreCompleto: "PRESENTADOR PRUEBA",
		SiglasVia: "CL", Via: "PRUEBA", Numero: "1", Municipio: "BILBAO", CodigoProvincia: "48", CodigoPostal: "48001", Telefono: "944123456",
	}, Contacto: &modelo349.Persona{NombreCompleto: "CONTACTO PRESENTADOR", Telefono: "944123456"},
		NumeroDeclarantes: 70, NumeroRegistros: 70}
	if errores := modelo349.Validar(modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M", Declarante: declaraciones[0].Declarante,
		Presentador: &presentador, Operaciones: declaraciones[0].Operaciones}); len(errores) != 0 {
		return fmt.Errorf("presentador sintético inválido: %v", errores)
	}
	b, err := modelo349.GenerarSoporteColectivo(declaraciones, presentador)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(b)
	return err
}

func generar() error {
	if len(os.Args) == 2 && os.Args[1] == "-colectivo-70" {
		return generarColectivoMaximo()
	}
	if len(os.Args) == 2 && (os.Args[1] == "-oficial-adquisiciones" || os.Args[1] == "-oficial-rectificacion" || os.Args[1] == "-oficial-cambio-nif") {
		return generarCasoOficial(os.Args[1])
	}
	if len(os.Args) == 2 && (os.Args[1] == "-claves-bienes" || os.Args[1] == "-servicios-consigna" || os.Args[1] == "-clave-c-sustituto" || os.Args[1] == "-periodo-trimestral" || os.Args[1] == "-periodo-bimestral" || os.Args[1] == "-representante-acentos") {
		return generarCasoAmpliado(os.Args[1])
	}
	if len(os.Args) == 2 && (os.Args[1] == "-paquete" || os.Args[1] == "-colectivo" || strings.HasPrefix(os.Args[1], "-rectificacion")) {
		d := modelo349.Declaracion{Ejercicio: 2026, Periodo: "2M",
			Declarante: modelo349.Declarante{NIF: "00000000T", NombreCompleto: "PRUEBA GÓMEZ ANA",
				Contacto: &modelo349.Persona{NombreCompleto: "ANA PRUEBA", Telefono: "944123456"}},
			Operaciones: []modelo349.Operacion{
				{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}, Clave: "A", Base: 15000},
				{Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}, Clave: "I", Base: 2002},
			}}
		if strings.HasPrefix(os.Args[1], "-rectificacion") {
			d.Modalidad = modelo349.Modalidad{Sustitutiva: true, NumeroAnterior: "3492601000001"}
			d.Rectificaciones = []modelo349.Rectificacion{{
				Ejercicio: 2026, Periodo: "1M", Original: modelo349.Operacion{
					Clave: "A", Base: 1500, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}},
				Rectificada: modelo349.Operacion{
					Clave: "A", Base: 1800, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}},
				PorImporte: true, BaseRectificada: modelo349.Importe{Centimos: 1800, Presente: true},
			}}
			if os.Args[1] == "-rectificacion-datos" || os.Args[1] == "-rectificacion-ambas" {
				d.Rectificaciones[0].PorOtrosDatos = true
				d.Rectificaciones[0].Rectificada.Clave = "E"
				if os.Args[1] == "-rectificacion-datos" {
					d.Rectificaciones[0].PorImporte = false
					d.Rectificaciones[0].Rectificada.Base = 1500
					d.Rectificaciones[0].BaseRectificada.Centimos = 1500
				}
			}
		}
		if errores := modelo349.Validar(d); len(errores) != 0 {
			return fmt.Errorf("declaración de contraste inválida: %v", errores)
		}
		var b []byte
		var err error
		if os.Args[1] == "-colectivo" {
			segundo := d
			segundo.Declarante = modelo349.Declarante{NIF: "12345678Z", NombreCompleto: "GARCIA LOPEZ LUIS",
				Contacto: &modelo349.Persona{NombreCompleto: "OTRA PERSONA", Telefono: "944111222"}}
			segundo.Operaciones = append([]modelo349.Operacion(nil), d.Operaciones[:1]...)
			segundo.Operaciones[0].Base = 10000
			p := modelo349.Presentador{Persona: modelo349.Persona{NIF: "00000002W", NombreCompleto: "PRESENTADOR PRUEBA",
				SiglasVia: "CL", Via: "PRUEBA", Numero: "1", Municipio: "BILBAO", CodigoProvincia: "48", CodigoPostal: "48001", Telefono: "944123456"},
				Contacto: &modelo349.Persona{NombreCompleto: "CONTACTO PRESENTADOR", Telefono: "944123456"}, NumeroDeclarantes: 2, NumeroRegistros: 3}
			b, err = modelo349.GenerarSoporteColectivo([]modelo349.Declaracion{d, segundo}, p)
		} else {
			b, err = modelo349.GenerarSoporte(d)
		}
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(b)
		return err
	}
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	var filas []*registros.Lroe
	clasificaciones := map[string]intracomunitarias.Clasificacion{}
	for _, caso := range []struct{ id, clave, base string }{
		{"A-1", "A", "100,01 €"},
		{"A-2", "A", "49,99 €"},
		{"I-1", "I", "20,02 €"},
	} {
		origen := &jsonorden.Object{}
		for nombre, valor := range map[string]string{
			"Tipo ID Emisor":   "02-NIF-IVA",
			"ID Emisor":        "FR11123456782",
			"Cod. país Emisor": "FR",
			"Apellidos y Nombre o Razón Social Emisor": "PROVEEDOR FRANCÉS",
			"Clave régimen de IVA 1":                   "09 - Adquisiciones intracomunitarias",
			"Base imponible 1":                         caso.base,
			"Fecha recepción":                          "10/02/2026",
		} {
			origen.Set(nombre, valor)
		}
		numero, estado := caso.id, "Correcto"
		filas = append(filas, &registros.Lroe{ID: caso.id, Tipo: "gasto", Numero: &numero,
			Fecha: "2026-02-10", EstadoLroe: &estado, CamposOrigen: origen})
		clasificaciones[caso.id] = intracomunitarias.Clasificacion{
			ClaveOperacion: caso.clave, Pais: "FR", NIFIVA: "FR11123456782",
			PeriodoDevengo: periodo, FuenteDevengo: "caso sintético de laboratorio " + caso.id,
		}
	}
	borrador := intracomunitarias.Preparar(filas, periodo, clasificaciones)
	soporte, err := intracomunitarias.Exportar(borrador, intracomunitarias.Declarante{
		NIF: "00000000T", Nombre: "PRUEBA GÓMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA",
	})
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(soporte)
	return err
}

func main() {
	if err := generar(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
