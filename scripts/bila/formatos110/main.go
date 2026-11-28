// El programa formatos110 contrasta, para un caso del laboratorio del 110/111, los ficheros
// que genera el paquete Go con los que produjo el módulo oficial: BFADAT, registro host, RIM,
// XML y ZIP telemático. Lee la entrada del caso y los artefactos Java de su directorio y
// termina con error si alguno difiere.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo110"
)

func leerPropiedades(ruta string) (map[string]string, error) {
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	p := map[string]string{}
	for _, linea := range strings.Split(string(contenido), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") || strings.HasPrefix(linea, "[") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if !ok {
			return nil, fmt.Errorf("propiedad inválida: %s", linea)
		}
		p[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	return p, nil
}

func centimos(s string) (modelo110.Centimos, error) {
	entera, decimal, _ := strings.Cut(s, ".")
	decimal = (decimal + "00")[:2]
	v, err := strconv.ParseInt(entera+decimal, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("importe inválido %q", s)
	}
	return modelo110.Centimos(v), nil
}

func declaracionDeEntrada(p map[string]string) (modelo110.Declaracion, error) {
	d := modelo110.Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: modelo110.Declarante{NIF: "12345678Z", DatosEspecificos: true}, Filas: map[modelo110.Concepto]modelo110.Fila{}}
	nombre, apellido1, apellido2 := "ANA", "PRUEBA", "GOMEZ"
	propiedades := map[string]modelo110.Concepto{"impTrabajo": modelo110.Trabajo, "impConsejeros": modelo110.Consejeros, "impConsejerosVO": modelo110.ConsejerosVolumen, "impTemporada": modelo110.Temporada,
		"impDesempleo": modelo110.Desempleo, "impPensiones": modelo110.Pensiones, "impActArtisticas": modelo110.Profesionales, "impActEconomicas": modelo110.EstimacionObjetiva,
		"impActAgricolas": modelo110.Agricolas, "impEspecie": modelo110.Especie, "impPremios": modelo110.Premios, "impOtrosRendimientos": modelo110.Otros}
	for k, v := range p {
		switch {
		case k == "cabecera.idperiodo":
			d.Periodo = v
		case k == "cabecera.idejercicio":
			n, err := strconv.Atoi(v)
			if err != nil {
				return d, err
			}
			d.Ejercicio = n
		case k == "cabecera.complementaria":
			d.Complementaria = v == "S"
		case k == "yt.granempresa":
			d.Declarante.GranEmpresa = v == "true"
		case k == "yt.marcausofamilia110111":
			d.Declarante.DatosEspecificos = v == "true"
		case k == "declarante.nif":
			d.Declarante.NIF = v
		case k == "declarante.nombre":
			nombre = v
		case k == "declarante.apellido1":
			apellido1 = v
		case k == "declarante.apellido2":
			apellido2 = v
		case k == "presentacion.aplazamiento":
			d.Aplazamiento = v == "true" || v == "S"
		case k == "presentacion.deuda":
			d.ReconocimientoDeuda = v == "true" || v == "S"
		case strings.HasPrefix(k, "declaracion.imp"):
			prop := strings.TrimPrefix(k, "declaracion.")
			var concepto modelo110.Concepto
			var sufijo string
			for prefijo, c := range propiedades {
				if strings.HasPrefix(strings.ToLower(prop), strings.ToLower(prefijo)) && len(prefijo) > len(sufijo) {
					concepto, sufijo = c, prefijo
				}
			}
			if sufijo == "" {
				return d, fmt.Errorf("propiedad desconocida %q", k)
			}
			f := d.Filas[concepto]
			resto := strings.ToLower(strings.TrimPrefix(prop, strings.ToLower(sufijo)))
			switch resto {
			case "contribuyentes":
				n, err := strconv.Atoi(v)
				if err != nil {
					return d, err
				}
				f.Contribuyentes = n
			case "cantabonadas":
				c, err := centimos(v)
				if err != nil {
					return d, err
				}
				f.Abonadas = c
			case "retenciones":
				c, err := centimos(v)
				if err != nil {
					return d, err
				}
				f.Retenciones = c
			default:
				return d, fmt.Errorf("propiedad desconocida %q", k)
			}
			d.Filas[concepto] = f
		}
	}
	d.Declarante.Nombre = strings.TrimSpace(apellido1 + " " + apellido2 + " " + nombre)
	if pais, ok := p["presentacion.ibanpais"]; ok {
		d.CuentaIBAN = pais + p["presentacion.ibandc"] + p["presentacion.entidad"] + p["presentacion.sucursal"] + p["presentacion.dc"] + p["presentacion.numcuenta"]
		d.NombreEntidad = p["presentacion.nomentidad"]
	}
	return modelo110.Preparar(d), nil
}

var atributo = regexp.MustCompile(`([A-Z_]+)='([^']*)'`)

func ejecutar() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("uso: formatos110 <directorio del caso>")
	}
	carpeta := os.Args[1]
	entrada, err := leerPropiedades(filepath.Join(carpeta, "entrada.properties"))
	if err != nil {
		return err
	}
	d, err := declaracionDeEntrada(entrada)
	if err != nil {
		return err
	}
	parametros, err := leerPropiedades(filepath.Join(carpeta, "BFAPAR.txt"))
	if err != nil {
		return err
	}
	bfadatJava, err := os.ReadFile(filepath.Join(carpeta, "BFADAT.txt"))
	if err != nil {
		return err
	}
	leida, p, err := modelo110.LeerSoporte(bfadatJava)
	if err != nil {
		return fmt.Errorf("BFADAT Java: %w", err)
	}
	p.Telematica = parametros["ficherointernet"] != ""
	p.Borrador = parametros["imprimirborrador"] == "S"
	if p.Idioma != parametros["idioma"] {
		return fmt.Errorf("idioma del BFADAT %q distinto del de BFAPAR %q", p.Idioma, parametros["idioma"])
	}
	for _, c := range modelo110.Conceptos() {
		if leida.Fila(c) != d.Fila(c) {
			return fmt.Errorf("fila %s: Java %+v, entrada %+v", c, leida.Fila(c), d.Fila(c))
		}
	}
	if leida.Totales != d.Totales {
		return fmt.Errorf("totales: Java %+v, Go %+v", leida.Totales, d.Totales)
	}
	bfadatGo, err := modelo110.GenerarSoporte(d, p)
	if err != nil {
		return fmt.Errorf("GenerarSoporte: %w", err)
	}
	if !bytes.Equal(bfadatGo, bfadatJava) {
		return fmt.Errorf("BFADAT distinto:\n%q\nJava:\n%q", bfadatGo, bfadatJava)
	}
	fmt.Println("BFADAT idéntico")
	if len(modelo110.Errores(modelo110.ValidarImpresion(d, p))) != 0 || !p.Telematica {
		fmt.Println("sin presentación telemática que contrastar")
		return nil
	}
	valores, err := filepath.Glob(filepath.Join(carpeta, "valores-01-*.json"))
	if err != nil || len(valores) != 1 {
		return fmt.Errorf("valores del módulo no encontrados")
	}
	contenido, err := os.ReadFile(valores[0])
	if err != nil {
		return err
	}
	var v map[string]string
	if err := json.Unmarshal(contenido, &v); err != nil {
		return err
	}
	fcreac, hcreac := v["Otros.FCREAC"], v["Otros.HCREAC"]
	if len(fcreac) != 8 || len(hcreac) != 6 {
		return fmt.Errorf("reloj del módulo no reconocido")
	}
	contexto := modelo110.Contexto{FechaGeneracion: fcreac[6:] + "/" + fcreac[4:6] + "/" + fcreac[:4], HoraGeneracion: hcreac[:2] + ":" + hcreac[2:4] + ":" + hcreac[4:], Sello: v["Declaracion.SELLO"]}
	rimJava, err := os.ReadFile(filepath.Join(carpeta, "RIM-01-NET_IMPRESO.txt"))
	if err != nil {
		return err
	}
	doc := map[string]string{}
	for _, m := range atributo.FindAllStringSubmatch(strings.SplitN(string(rimJava), "\n", 2)[0], -1) {
		doc[m[1]] = m[2]
	}
	if doc["FECHA"] != contexto.FechaGeneracion || doc["HORA"] != contexto.HoraGeneracion {
		contexto.FechaImpresion, contexto.HoraImpresion = doc["FECHA"], doc["HORA"]
	}
	contexto.Referencia = strings.TrimSpace(doc["REFERENCIA"])
	nombre := filepath.Base(parametros["ficherointernet"])
	zipJava, err := os.ReadFile(filepath.Join(carpeta, "BFANET.zip"))
	if err == nil {
		z, err := zip.NewReader(bytes.NewReader(zipJava), int64(len(zipJava)))
		if err != nil || len(z.File) != 1 {
			return fmt.Errorf("ZIP Java inválido: %v", err)
		}
		momento := z.File[0].Modified
		contexto.FechaZIP, contexto.HoraZIP = momento.Format("02/01/2006"), momento.Format("15:04:05")
	}
	f, err := modelo110.GenerarPresentacion(d, nombre, p, contexto)
	if err != nil {
		return fmt.Errorf("GenerarPresentacion: %w", err)
	}
	hostJava, err := os.ReadFile(filepath.Join(carpeta, "BFAPDF.txt"))
	if err != nil {
		return err
	}
	hostGo, err := modelo110.Latin1(f.Host)
	if err != nil {
		return err
	}
	if !bytes.Equal(hostGo, hostJava) {
		return fmt.Errorf("registro host distinto:\n%s\nJava:\n%s", hostGo, hostJava)
	}
	fmt.Println("registro host idéntico")
	rimGo, err := modelo110.Latin1(strings.Join(f.RIM, "\n") + "\n")
	if err != nil {
		return err
	}
	if !bytes.Equal(rimGo, rimJava) {
		return fmt.Errorf("RIM distinto:\n%s\nJava:\n%s", rimGo, rimJava)
	}
	fmt.Println("RIM idéntico")
	xmlJava, err := os.ReadFile(filepath.Join(carpeta, "BFANET.txt"))
	if err != nil {
		return err
	}
	if !bytes.Equal(f.XML, xmlJava) {
		return fmt.Errorf("XML distinto:\n%s\nJava:\n%s", f.XML, xmlJava)
	}
	fmt.Println("XML idéntico")
	original := xmlJava
	if zipJava != nil {
		if !bytes.Equal(f.Fichero, zipJava) {
			return fmt.Errorf("ZIP distinto (%d bytes frente a %d)", len(f.Fichero), len(zipJava))
		}
		fmt.Println("ZIP idéntico")
		original = zipJava
	}
	lectura, err := modelo110.LeerPresentacion(original)
	if err != nil {
		return fmt.Errorf("lectura del original Java: %w", err)
	}
	for _, c := range modelo110.Conceptos() {
		if lectura.Declaracion.Fila(c) != d.Fila(c) {
			return fmt.Errorf("fila %s leída %+v, entrada %+v", c, lectura.Declaracion.Fila(c), d.Fila(c))
		}
	}
	nombreLeido := lectura.Nombre
	if nombreLeido == "" {
		nombreLeido = nombre
	}
	regenerado, err := modelo110.GenerarPresentacion(lectura.Declaracion, nombreLeido, lectura.Presentacion, lectura.Contexto)
	if err != nil {
		return fmt.Errorf("regeneración del original Java: %w", err)
	}
	if !bytes.Equal(regenerado.XML, xmlJava) || (zipJava != nil && !bytes.Equal(regenerado.Fichero, zipJava)) {
		return fmt.Errorf("leído y regenerado difiere del original Java")
	}
	fmt.Println("leído y regenerado idéntico")
	return nil
}

func main() {
	if err := ejecutar(); err != nil {
		fmt.Fprintln(os.Stderr, "formatos110:", err)
		os.Exit(1)
	}
}
