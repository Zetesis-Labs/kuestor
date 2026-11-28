package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func main() {
	if len(os.Args) != 6 && len(os.Args) != 7 {
		fmt.Fprintln(os.Stderr, "Uso: documentos349 plantilla-YB34920.pdf directorio-salida BFADAT.txt fichero.349 fecha-DD/MM/AAAA [fichero-colectivo.349]")
		os.Exit(2)
	}
	plantilla, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	if err := os.MkdirAll(os.Args[2], 0700); err != nil {
		panic(err)
	}
	soporte, err := os.ReadFile(os.Args[3])
	if err != nil {
		panic(err)
	}
	d, err := modelo349.LeerSoporte(soporte)
	if err != nil {
		panic(err)
	}
	archivo, err := os.Stat(os.Args[4])
	if err != nil {
		panic(err)
	}
	borrador, err := modelo349.GenerarImpresoPDF(d, modelo349.DocumentoPDF{Idioma: "C", Plantilla: plantilla, Borrador: true,
		Contexto: modelo349.ContextoDocumento{SelloElectronico: "BFA ENSAYO349"}})
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "go-349-borrador.pdf"), borrador, 0600); err != nil {
		panic(err)
	}
	caratula, err := modelo349.GenerarDocumentoPDF(d, modelo349.DocumentoPDF{
		Tipo: modelo349.DocumentoNetInsIndividual, Idioma: "C", Plantilla: plantilla,
		Contexto: modelo349.ContextoDocumento{
			NombreFichero: filepath.Base(os.Args[4]), RutaFichero: filepath.Dir(os.Args[4]),
			FechaFichero: os.Args[5], TamanoFichero: fmt.Sprint(archivo.Size()),
		},
	})
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "go-349-telematico.pdf"), caratula, 0600); err != nil {
		panic(err)
	}
	caratulaE, err := modelo349.GenerarDocumentoPDF(d, modelo349.DocumentoPDF{
		Tipo: modelo349.DocumentoNetInsIndividual, Idioma: "E", Plantilla: plantilla,
		Contexto: modelo349.ContextoDocumento{
			NombreFichero: filepath.Base(os.Args[4]), RutaFichero: filepath.Dir(os.Args[4]),
			FechaFichero: os.Args[5], TamanoFichero: fmt.Sprint(archivo.Size()),
		},
	})
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "go-349-telematico-euskera.pdf"), caratulaE, 0600); err != nil {
		panic(err)
	}
	segundo, err := modelo349.Preparar(modelo349.Declaracion{
		Ejercicio: 2026, Periodo: "2M",
		Declarante:  modelo349.Declarante{NIF: "12345678Z", NombreCompleto: "GARCIA LOPEZ LUIS", Contacto: &modelo349.Persona{NombreCompleto: "OTRA PERSONA", Telefono: "944111222"}},
		Operaciones: []modelo349.Operacion{{Clave: "A", Base: 10000, Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: d.Operaciones[0].Operador.Nombre}}},
	})
	if err != nil {
		panic(err)
	}
	presentador := modelo349.Presentador{Persona: modelo349.Persona{NIF: "00000002W", NombreCompleto: "PRESENTADOR PRUEBA", SiglasVia: "CL", Via: "PRUEBA", Numero: "1", Municipio: "BILBAO", CodigoProvincia: "48", CodigoPostal: "48001", Telefono: "944123456"}, Contacto: &modelo349.Persona{NombreCompleto: "CONTACTO PRESENTADOR", Telefono: "944123456"}, NumeroDeclarantes: 2, NumeroRegistros: 3}
	colectivo, err := modelo349.GenerarSoporteColectivo([]modelo349.Declaracion{d, segundo}, presentador)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "BFADAT-colectivo.txt"), colectivo, 0600); err != nil {
		panic(err)
	}
	borradorColectivo, err := modelo349.GenerarImpresoColectivoPDF(modelo349.LotePresentacion{
		Presentador: presentador, Declaraciones: []modelo349.Declaracion{d, segundo},
	}, modelo349.DocumentoPDF{Idioma: "C", Plantilla: plantilla, Borrador: true,
		Contexto: modelo349.ContextoDocumento{SelloElectronico: "BFA ENSAYO349"}})
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "go-349-colectivo-borrador.pdf"), borradorColectivo, 0600); err != nil {
		panic(err)
	}
	if len(os.Args) == 7 {
		archivoColectivo, err := os.Stat(os.Args[6])
		if err != nil {
			panic(err)
		}
		caratulaColectiva, err := modelo349.GenerarCaratulaColectivaPDF(modelo349.LotePresentacion{
			Presentador: presentador, Declaraciones: []modelo349.Declaracion{d, segundo},
		}, modelo349.DocumentoPDF{Tipo: modelo349.DocumentoNetInsColectivo, Idioma: "C", Plantilla: plantilla,
			Contexto: modelo349.ContextoDocumento{
				NombreFichero: filepath.Base(os.Args[6]), RutaFichero: filepath.Dir(os.Args[6]),
				FechaFichero: os.Args[5], TamanoFichero: fmt.Sprint(archivoColectivo.Size()),
			},
		})
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(os.Args[2], "go-349-colectivo.pdf"), caratulaColectiva, 0600); err != nil {
			panic(err)
		}
	}
	rectificada := d
	rectificada.Modalidad = modelo349.Modalidad{Sustitutiva: true, NumeroAnterior: "3492601000001"}
	rectificada.Rectificaciones = []modelo349.Rectificacion{{
		Ejercicio: 2026, Periodo: "1M", Original: modelo349.Operacion{Clave: "A", Base: 1500,
			Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}},
		Rectificada: modelo349.Operacion{Clave: "A", Base: 1800,
			Operador: modelo349.Operador{Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR FRANCES"}},
		PorImporte: true, BaseRectificada: modelo349.Importe{Centimos: 1800, Presente: true},
	}}
	rectificada, err = modelo349.Preparar(rectificada)
	if err != nil {
		panic(err)
	}
	soporteRectificada, err := modelo349.GenerarSoporte(rectificada)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(os.Args[2], "BFADAT-rect-sust.txt"), soporteRectificada, 0600); err != nil {
		panic(err)
	}
	if fecha, hora, sello := os.Getenv("BILA_RECT_RIM_FECHA"), os.Getenv("BILA_RECT_RIM_HORA"), os.Getenv("BILA_RECT_RIM_SELLO"); fecha != "" && hora != "" && sello != "" {
		registros, err := modelo349.GenerarRegistrosImpresion(rectificada, modelo349.DocumentoPDF{
			Tipo: modelo349.DocumentoNetImpreso, Idioma: "C", Contexto: modelo349.ContextoDocumento{
				FechaGeneracion: fecha, HoraGeneracion: hora, SelloElectronico: sello,
			},
		})
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(os.Args[2], "go-RIM-rect-sust.txt"), []byte(strings.Join(registros, "\n")+"\n"), 0600); err != nil {
			panic(err)
		}
	}
	if fecha, hora, sello := os.Getenv("BILA_RIM_FECHA"), os.Getenv("BILA_RIM_HORA"), os.Getenv("BILA_RIM_SELLO"); fecha != "" && hora != "" && sello != "" {
		registros, err := modelo349.GenerarRegistrosImpresionColectivo(modelo349.LotePresentacion{
			Presentador: presentador, Declaraciones: []modelo349.Declaracion{d, segundo},
		}, modelo349.DocumentoPDF{Tipo: modelo349.DocumentoNetImpreso, Idioma: "C", Contexto: modelo349.ContextoDocumento{
			FechaGeneracion: fecha, HoraGeneracion: hora, SelloElectronico: sello,
		}})
		if err != nil {
			panic(err)
		}
		for i, lineas := range registros {
			texto := []byte(strings.Join(lineas, "\n") + "\n")
			if err := os.WriteFile(filepath.Join(os.Args[2], fmt.Sprintf("go-RIM-%02d.txt", i+1)), texto, 0600); err != nil {
				panic(err)
			}
		}
	}
}
