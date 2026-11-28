package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

var docFecha = regexp.MustCompile(`FECHA='([^']*)'`)
var docHora = regexp.MustCompile(`HORA='([^']*)'`)
var seccionesREG = regexp.MustCompile(`(?s)<REG NAME='[0-9]+'>.*?</REG>`)
var subregistros = regexp.MustCompile(`(?s)<SUBREG ORDEN='[0-9]+'>((?:.|\n)*?)</SUBREG>`)

func latin1(datos []byte) string {
	var s strings.Builder
	for _, b := range datos {
		s.WriteRune(rune(b))
	}
	return s.String()
}

func etiqueta(texto, nombre string) string {
	inicio := "<" + nombre + ">"
	fin := "</" + nombre + ">"
	a := strings.Index(texto, inicio)
	if a < 0 {
		return ""
	}
	b := strings.Index(texto[a+len(inicio):], fin)
	if b < 0 {
		return ""
	}
	return texto[a+len(inicio) : a+len(inicio)+b]
}

func seccionXML(texto, nombre string) (string, error) {
	inicio := "<" + nombre + ">"
	fin := "</" + nombre + ">"
	a := strings.Index(texto, inicio)
	if a < 0 {
		return "", fmt.Errorf("XML sin %s", nombre)
	}
	b := strings.Index(texto[a+len(inicio):], fin)
	if b < 0 {
		return "", fmt.Errorf("XML sin cierre de %s", nombre)
	}
	return texto[a : a+len(inicio)+b+len(fin)], nil
}

func campoRP(texto, nombre string) string {
	a := strings.Index(texto, "<CMP ID='"+nombre+"'")
	if a < 0 {
		return ""
	}
	s := texto[a:]
	b := strings.IndexByte(s, '>')
	if b < 0 || b > 200 {
		return ""
	}
	if b > 0 && s[b-1] == '/' {
		return ""
	}
	s = s[b+1:]
	z := strings.Index(s, "</CMP>")
	if z < 0 {
		return ""
	}
	return s[:z]
}

func contextoDesdeOraculo(dir, r0, doc, sello string) (modelo349.ContextoDocumento, error) {
	fechaRIM := docFecha.FindStringSubmatch(doc)
	horaRIM := docHora.FindStringSubmatch(doc)
	if len(fechaRIM) != 2 || len(horaRIM) != 2 {
		return modelo349.ContextoDocumento{}, fmt.Errorf("RIM sin fecha u hora")
	}
	fecha := etiqueta(r0, "FCREAC")
	hora := etiqueta(r0, "HCREAC")
	if len(fecha) != 8 || len(hora) != 6 {
		return modelo349.ContextoDocumento{}, fmt.Errorf("R0 sin fecha u hora de fichero válidas")
	}
	archivo, err := zip.OpenReader(filepath.Join(dir, "bila-349.349"))
	if err != nil {
		return modelo349.ContextoDocumento{}, err
	}
	if len(archivo.File) != 1 {
		_ = archivo.Close()
		return modelo349.ContextoDocumento{}, fmt.Errorf("ZIP Java debe tener una entrada")
	}
	momentoZIP := archivo.File[0].Modified
	if err := archivo.Close(); err != nil {
		return modelo349.ContextoDocumento{}, err
	}
	return modelo349.ContextoDocumento{
		FechaGeneracion: fechaRIM[1], HoraGeneracion: horaRIM[1], SelloElectronico: sello,
		FechaCreacionZIP: momentoZIP.Format("02/01/2006"), HoraCreacionZIP: momentoZIP.Format("15:04:05"),
		FechaCreacionFichero: fecha[6:8] + "/" + fecha[4:6] + "/" + fecha[:4],
		HoraCreacionFichero:  hora[:2] + ":" + hora[2:4] + ":" + hora[4:],
	}, nil
}

func diferencia(nombre string, actual, esperado []byte) error {
	if bytes.Equal(actual, esperado) {
		fmt.Printf("%s: idéntico (%d bytes)\n", nombre, len(actual))
		return nil
	}
	if a, b := bytes.Index(actual, []byte("</HASH>")), bytes.Index(esperado, []byte("</HASH>")); a >= 0 && b >= 0 {
		cuerpoActual := actual[a+len("</HASH>"):]
		cuerpoEsperado := esperado[b+len("</HASH>"):]
		if !bytes.Equal(cuerpoActual, cuerpoEsperado) {
			for i := 0; i < min(len(cuerpoActual), len(cuerpoEsperado)); i++ {
				if cuerpoActual[i] != cuerpoEsperado[i] {
					return fmt.Errorf("%s: diferencia en cuerpo tras hash, byte %d: Go %q; Java %q", nombre, i, cuerpoActual[max(0, i-40):min(len(cuerpoActual), i+100)], cuerpoEsperado[max(0, i-40):min(len(cuerpoEsperado), i+100)])
				}
			}
			return fmt.Errorf("%s: cuerpo tras hash con longitudes Go %d, Java %d", nombre, len(cuerpoActual), len(cuerpoEsperado))
		}
	}
	n := len(actual)
	if len(esperado) < n {
		n = len(esperado)
	}
	for i := 0; i < n; i++ {
		if actual[i] != esperado[i] {
			a := i - 25
			if a < 0 {
				a = 0
			}
			z := i + 75
			if z > len(actual) {
				z = len(actual)
			}
			w := i + 75
			if w > len(esperado) {
				w = len(esperado)
			}
			return fmt.Errorf("%s: diferencia byte %d: Go %q; Java %q", nombre, i, actual[a:z], esperado[a:w])
		}
	}
	return fmt.Errorf("%s: longitud Go %d, Java %d", nombre, len(actual), len(esperado))
}

func ejecutar(dir string) error {
	leer := func(nombre string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, nombre)) }
	bfadat, err := leer("BFADAT.txt")
	if err != nil {
		return err
	}
	bfanet, err := leer("BFANET.txt")
	if err != nil {
		return err
	}
	if len(bfadat) > 0 && bfadat[0] == '0' {
		return ejecutarColectivo(dir, bfadat, bfanet)
	}
	rim, err := leer("RIM-NET_IMPRESO.txt")
	if err != nil {
		return err
	}
	d, err := modelo349.LeerSoporte(bfadat)
	if err != nil {
		return err
	}
	texto := latin1(bfanet)
	r0, err := seccionXML(texto, "R0")
	if err != nil {
		return err
	}
	rp, err := seccionXML(texto, "RP")
	if err != nil {
		return err
	}
	rawRIM := strings.Split(strings.TrimSpace(strings.ReplaceAll(latin1(rim), "\r\n", "\n")), "\n")
	if len(rawRIM) < 2 {
		return fmt.Errorf("RIM original vacío")
	}
	sello := campoRP(rp, "SELLOHOJA")
	if sello == "" {
		return fmt.Errorf("RP sin sello de impresión")
	}
	contexto, err := contextoDesdeOraculo(dir, r0, rawRIM[0], sello)
	if err != nil {
		return err
	}
	pedido := modelo349.DocumentoPDF{Tipo: modelo349.DocumentoNetImpreso, Idioma: campoRP(rp, "IDIOMA"),
		Contexto: contexto}
	presentacion, err := modelo349.GenerarPresentacion(d, "bila-349.349", pedido.Idioma, pedido.Contexto)
	if err != nil {
		return err
	}
	if err := guardarGenerado(dir, presentacion.XML, presentacion.Fichero); err != nil {
		return err
	}
	registros, err := modelo349.GenerarRegistrosImpresion(d, pedido)
	if err != nil {
		return err
	}
	if err := diferencia("RIM", []byte(strings.Join(registros, "\n")), []byte(strings.Join(rawRIM, "\n"))); err != nil {
		return err
	}
	sub, err := seccionXML(texto, "DATOS")
	if err != nil {
		return err
	}
	a := strings.Index(sub, "<SUBREG ORDEN='1'>")
	if a < 0 {
		return fmt.Errorf("DATOS sin SUBREG")
	}
	sub = sub[a+len("<SUBREG ORDEN='1'>"):]
	b := strings.Index(sub, "</SUBREG>")
	if b < 0 || len([]rune(sub[:b])) < 500 {
		return fmt.Errorf("DATOS sin registro de declarante")
	}
	adicional := string([]rune(sub)[422:487])
	o := modelo349.OpcionesXMLImpresion{FechaCreacion: etiqueta(r0, "FCREAC"), HoraCreacion: etiqueta(r0, "HCREAC"),
		Origen: etiqueta(r0, "ORIGEN"), Version: etiqueta(r0, "VERSION"), VersionPreimpreso: etiqueta(r0, "VER_PREIMP_ORIG"),
		PeriodoBizkaibai: etiqueta(r0, "PERIODO"), Entorno: etiqueta(r0, "ENTORNO"),
		OrigenDeclaracion: etiqueta(r0, "ORIGEN_DECLARACION"), SistemaOperativo: etiqueta(r0, "SISTEMA_OPERATIVO"),
		VersionPlataforma: etiqueta(r0, "VERSION_PLATAFORMA"), AdicionalDeclarante: adicional,
		Impresos: registros, Campos: map[string]string{"SELLOHOJA": sello, "IDIOMA": campoRP(rp, "IDIOMA")}}
	xml, err := modelo349.GenerarXMLImpresion(d, o)
	if err != nil {
		return err
	}
	if err := diferencia("BFANET", xml, bfanet); err != nil {
		return err
	}
	if err := diferencia("BFANET desde API pública", presentacion.XML, bfanet); err != nil {
		return err
	}
	return compararZIP(dir, presentacion.Fichero)
}

func ejecutarColectivo(dir string, bfadat, bfanet []byte) error {
	leidoXML, err := modelo349.LeerXMLImpresionColectivo(bfanet)
	if err != nil {
		return fmt.Errorf("lectura BFANET colectivo Java: %w", err)
	}
	declaraciones, presentador, err := modelo349.LeerSoporteColectivo(bfadat)
	if err != nil {
		return err
	}
	lote := modelo349.LotePresentacion{Presentador: presentador, Declaraciones: declaraciones}
	if len(leidoXML.Declaraciones) != len(declaraciones) || leidoXML.Presentador.NIF != presentador.NIF {
		return fmt.Errorf("BFANET colectivo Java perdió declarantes o presentador")
	}
	rehecho, err := modelo349.GenerarSoporteColectivo(declaraciones, presentador)
	if err != nil {
		return err
	}
	if err := diferencia("BFADAT colectivo", rehecho, bfadat); err != nil {
		return err
	}
	texto := latin1(bfanet)
	r0, err := seccionXML(texto, "R0")
	if err != nil {
		return err
	}
	rp, err := seccionXML(texto, "RP")
	if err != nil {
		return err
	}
	imp, err := seccionXML(texto, "IMPRESOS")
	if err != nil {
		return err
	}
	var impresos [][]string
	for _, reg := range seccionesREG.FindAllString(imp, -1) {
		var lineas []string
		for _, m := range subregistros.FindAllStringSubmatch(reg, -1) {
			lineas = append(lineas, m[1])
		}
		impresos = append(impresos, lineas)
	}
	if len(impresos) != len(declaraciones)+1 {
		return fmt.Errorf("IMPRESOS colectivo incompleto")
	}
	sello := campoRP(rp, "SELLOHOJA")
	sub, err := seccionXML(texto, "DATOS")
	if err != nil {
		return err
	}
	matches := subregistros.FindAllStringSubmatch(sub, -1)
	if len(matches) < 2 || len([]rune(matches[1][1])) < 487 {
		return fmt.Errorf("datos colectivos incompletos")
	}
	adicional := string([]rune(matches[1][1])[422:487])
	o := modelo349.OpcionesXMLImpresion{FechaCreacion: etiqueta(r0, "FCREAC"), HoraCreacion: etiqueta(r0, "HCREAC"),
		Origen: etiqueta(r0, "ORIGEN"), Version: etiqueta(r0, "VERSION"), VersionPreimpreso: etiqueta(r0, "VER_PREIMP_ORIG"),
		PeriodoBizkaibai: etiqueta(r0, "PERIODO"), Entorno: etiqueta(r0, "ENTORNO"),
		OrigenDeclaracion: etiqueta(r0, "ORIGEN_DECLARACION"), SistemaOperativo: etiqueta(r0, "SISTEMA_OPERATIVO"),
		VersionPlataforma: etiqueta(r0, "VERSION_PLATAFORMA"), AdicionalDeclarante: adicional,
		Campos: map[string]string{"SELLOHOJA": sello, "IDIOMA": campoRP(rp, "IDIOMA")}}
	if len(impresos[0]) == 0 {
		return fmt.Errorf("RIM presentador vacío")
	}
	contextos := make([]modelo349.ContextoDocumento, len(impresos))
	for i, lineas := range impresos {
		if len(lineas) == 0 {
			return fmt.Errorf("RIM del sujeto %d vacío", i)
		}
		contextos[i], err = contextoDesdeOraculo(dir, r0, lineas[0], sello)
		if err != nil {
			return fmt.Errorf("contexto sujeto %d: %w", i, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "espera-entre-documentos")); err == nil {
		relojes := map[string]bool{}
		for _, c := range contextos {
			relojes[c.FechaGeneracion+" "+c.HoraGeneracion] = true
		}
		if len(relojes) < 2 {
			return fmt.Errorf("el ensayo de reloj colectivo no atravesó un segundo")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	presentacion, err := modelo349.GenerarPresentacionColectivaConContextos(lote, "bila-349.349", campoRP(rp, "IDIOMA"), contextos)
	if err != nil {
		return err
	}
	if err := guardarGenerado(dir, presentacion.XML, presentacion.Fichero); err != nil {
		return err
	}
	xml, err := modelo349.GenerarXMLImpresionColectivo(lote, o, impresos)
	if err != nil {
		return err
	}
	if err := diferencia("BFANET colectivo", xml, bfanet); err != nil {
		return err
	}
	if err := diferencia("BFANET colectivo desde API pública", presentacion.XML, bfanet); err != nil {
		return err
	}
	return compararZIP(dir, presentacion.Fichero)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: formatos349 /directorio/resultados-java")
		os.Exit(2)
	}
	if err := ejecutar(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compararZIP(dir string, generado []byte) error {
	original, err := os.ReadFile(filepath.Join(dir, "bila-349.349"))
	if err != nil {
		return err
	}
	return diferencia("ZIP .349 completo", generado, original)
}

func guardarGenerado(dir string, xml, fichero []byte) error {
	if err := os.WriteFile(filepath.Join(dir, "go-BFANET.txt"), xml, 0600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "go-349.349"), fichero, 0600)
}
