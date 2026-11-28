package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

type partida struct {
	Numero    int    `json:"PARTIDA"`
	Objeto    string `json:"OBJETO"`
	Propiedad string `json:"PROPIEDAD"`
	Tipo      string `json:"TIPO_REG_MI"`
}

func leer(ruta string) ([]byte, error) { return os.ReadFile(ruta) }
func extraer(s, patron string) (string, error) {
	m := regexp.MustCompile(patron).FindStringSubmatch(s)
	if len(m) != 2 {
		return "", fmt.Errorf("metadato no encontrado: %s", patron)
	}
	return m[1], nil
}
func importe(s string, multiplicador int64) (int64, error) {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, fmt.Errorf("importe inválido %q", s)
	}
	r.Mul(r, new(big.Rat).SetInt64(multiplicador))
	if !r.IsInt() || !r.Num().IsInt64() {
		return 0, fmt.Errorf("precisión no representable %q", s)
	}
	return r.Num().Int64(), nil
}

type entradaIVA struct {
	ejercicio            int
	periodo, nif, nombre string
	moneda, porcentaje   map[string]int64
	marcas               map[string]bool
	textos, propiedades  map[string]string
}

func leerEntrada(ruta, modelo string) (entradaIVA, error) {
	var datos entradaIVA
	propiedades, err := leer(ruta)
	if err != nil {
		return datos, err
	}
	p := map[string]string{}
	for _, linea := range strings.Split(string(propiedades), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if !ok {
			return datos, fmt.Errorf("propiedad inválida: %s", linea)
		}
		p[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	esquema, err := leer("modelos/internal/datosiva/esquema.json")
	if err != nil {
		return datos, err
	}
	var mapas map[string]struct{ Partidas []partida }
	if err := json.Unmarshal(esquema, &mapas); err != nil {
		return datos, err
	}
	moneda, porcentaje, marcas, textos := map[string]int64{}, map[string]int64{}, map[string]bool{}, map[string]string{}
	for _, f := range mapas[modelo].Partidas {
		prefijo := ""
		switch f.Objeto {
		case "DeclaracionModelo":
			prefijo = "comun"
		case "DeclaracionModelo" + modelo:
			prefijo = "especifica"
		case "DatosEspecificosDeclaracionIVA":
			prefijo = "iva"
		}
		if prefijo == "" {
			continue
		}
		s, ok := p[prefijo+"."+f.Propiedad]
		if !ok {
			continue
		}
		k := strconv.Itoa(f.Numero)
		if f.Numero < 100 {
			k = fmt.Sprintf("%02d", f.Numero)
		}
		if f.Tipo == "P00MR" || s == "true" || s == "false" {
			marcas[strconv.Itoa(f.Numero)] = s == "true"
			continue
		}
		if f.Tipo == "P00TX" {
			textos[strconv.Itoa(f.Numero)] = s
			continue
		}
		factor := int64(100)
		if f.Tipo == "P00P3" || f.Tipo == "P00P2" {
			factor = 1000
		}
		valor, err := importe(s, factor)
		if err != nil {
			return datos, err
		}
		if factor == 1000 {
			porcentaje[strconv.Itoa(f.Numero)] = valor
		} else {
			moneda[k] = valor
		}
	}
	ejercicio := 2026
	periodo := "1T"
	if modelo == "390" {
		ejercicio = 2025
		periodo = "0A"
	}
	if s := p["cabecera.idPeriodo"]; s != "" {
		periodo = s
	}
	nif, nombre := "00000000T", "ANA"
	apellido1, apellido2 := "PRUEBA", "GOMEZ"
	if s := p["declarante.nif"]; s != "" {
		nif = s
	}
	if s := p["declarante.nombre"]; s != "" {
		nombre = s
	}
	if s := p["declarante.apellido1"]; s != "" {
		apellido1 = s
	}
	if s, ok := p["declarante.apellido2"]; ok {
		apellido2 = s
	}
	nombre = strings.Join(strings.Fields(apellido1+" "+apellido2+" "+nombre), " ")
	datos = entradaIVA{ejercicio: ejercicio, periodo: periodo, nif: nif, nombre: nombre, moneda: moneda, porcentaje: porcentaje, marcas: marcas, textos: textos, propiedades: p}
	return datos, nil
}

func cuentaEntrada(e entradaIVA) string {
	p := e.propiedades
	if p["presentacion.numCuenta"] == "" {
		return ""
	}
	return "ES" + p["presentacion.ibanDC"] + p["presentacion.entidad"] + p["presentacion.sucursal"] + p["presentacion.dc"] + p["presentacion.numCuenta"]
}

func completar390(d *modelo390.Declaracion, p map[string]string) error {
	numero := func(k string, factor int64) (int64, error) {
		if p[k] == "" {
			return 0, nil
		}
		return importe(p[k], factor)
	}
	var posiciones []int
	for clave := range p {
		if strings.HasPrefix(clave, "prorrata") && strings.HasSuffix(clave, ".cnae") {
			i, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(clave, "prorrata"), ".cnae"))
			if err != nil || i < 1 {
				return fmt.Errorf("índice de prorrata inválido: %s", clave)
			}
			posiciones = append(posiciones, i)
		}
	}
	sort.Ints(posiciones)
	for _, i := range posiciones {
		k := fmt.Sprintf("prorrata%d.", i)
		if p[k+"cnae"] == "" {
			continue
		}
		total, err := numero(k+"impTot", 100)
		if err != nil {
			return err
		}
		ded, err := numero(k+"impDed", 100)
		if err != nil {
			return err
		}
		porc, err := numero(k+"porc", 1)
		if err != nil {
			return err
		}
		d.Prorratas = append(d.Prorratas, modelo390.Prorrata{CNAE: p[k+"cnae"], Actividad: p[k+"actividad"], Tipo: p[k+"tipo"], Total: modelo390.Centimos(total), ConDerecho: modelo390.Centimos(ded), Porcentaje: int(porc)})
	}
	porc, err := numero("especifica.porProrrEnt", 1)
	if err != nil {
		return err
	}
	d.PorcentajeProrrataImpresion = int(porc)
	for _, tipo := range []string{"emi", "rec"} {
		for i := 1; i <= 99; i++ {
			suf := fmt.Sprintf("%02d", i)
			k := "facturas." + tipo
			if p[k+"Serie"+suf] == "" && p[k+"Inicio"+suf] == "" && p[k+"Fin"+suf] == "" {
				continue
			}
			inicio, err := numero(k+"Inicio"+suf, 1)
			if err != nil {
				return err
			}
			fin, err := numero(k+"Fin"+suf, 1)
			if err != nil {
				return err
			}
			if inicio < -2147483648 || inicio > 2147483647 || fin < -2147483648 || fin > 2147483647 {
				return fmt.Errorf("rango factura fuera de int32")
			}
			r := modelo390.RangoFacturas{Serie: p[k+"Serie"+suf], Inicio: int32(inicio), Fin: int32(fin)}
			if tipo == "emi" {
				d.Facturas.Emitidas = append(d.Facturas.Emitidas, r)
			} else {
				d.Facturas.Recibidas = append(d.Facturas.Recibidas, r)
			}
		}
	}
	d.Facturas.MarcaNoExisten = p["facturas.marcaNoExisten"] == "true"
	d.Facturas.ExistenEmitidas = p["facturas.existenEmitidas"] == "true"
	d.Facturas.ExistenRecibidas = p["facturas.existenRecibidas"] == "true"
	return nil
}

func pedidoPDF(carpeta, modelo, periodo, idioma string, c modelo303.ContextoDocumento, colectivo bool) (modelo303.DocumentoPDF, error) {
	tipo := modelo303.DocumentoNetInsIndividual
	if colectivo {
		tipo = modelo303.DocumentoNetInsColectivo
	}
	rutas, err := filepath.Glob(filepath.Join(carpeta, "valores-*-"+string(tipo)+".json"))
	if err != nil || len(rutas) != 1 {
		return modelo303.DocumentoPDF{}, fmt.Errorf("captura de contexto %s ausente o ambigua", tipo)
	}
	contenido, err := os.ReadFile(rutas[0])
	if err != nil {
		return modelo303.DocumentoPDF{}, err
	}
	var valores map[string]string
	if err := json.Unmarshal(contenido, &valores); err != nil {
		return modelo303.DocumentoPDF{}, err
	}
	c.RutaFichero = valores["Xmlimp.XML_NOM_FIC_AJUSTADO"]
	c.TamanoFichero = valores["Xmlimp.XML_FIC_TAM"]
	c.FechaFichero = valores["Xmlimp.FECHA_INT"]
	c.FechaFirma = valores["Declaracion.FIRMA_FEC"]
	nombre := "YBIVA25.PDF"
	if modelo == "303" && periodo != "1M" && periodo != "01M" {
		nombre = "YBIVA25B.PDF"
	}
	plantilla, err := os.ReadFile(filepath.Join(carpeta, nombre))
	if err != nil {
		return modelo303.DocumentoPDF{}, err
	}
	return modelo303.DocumentoPDF{Tipo: tipo, Idioma: idioma, Contexto: c, Plantilla: plantilla}, nil
}

func declaracion303(carpeta string, e entradaIVA) (modelo303.Declaracion, error) {
	d := modelo303.Declaracion{Fraccionamiento: modelo303.FraccionamientoConcursal{Desde: e.propiedades["comun.fecIni"], Hasta: e.propiedades["comun.fecFin"]}, Pago: modelo303.Pago{IBAN: cuentaEntrada(e)}, Ejercicio: e.ejercicio, Periodo: e.periodo, Declarante: modelo303.Declarante{NIF: e.nif, Nombre: e.nombre, CodigoPostal: "48000", Telefono: e.propiedades["telefono.textoTelefono"], Correo: e.propiedades["correo.textoEmail"]}, Casillas: map[string]modelo303.Importe{}, Porcentajes: map[string]modelo303.Milesimas{}, Marcas: e.marcas, Textos: e.textos}
	for k, v := range e.moneda {
		d.Casillas[k] = modelo303.Importe{Centimos: modelo303.Centimos(v), Presente: true}
	}
	for k, v := range e.porcentaje {
		d.Porcentajes[k] = modelo303.Milesimas(v)
	}
	if _, ok := e.propiedades["especifica.sinAct"]; !ok {
		d.SinActividad = true
	}
	if valor := e.propiedades["especifica.porProrr"]; valor != "" {
		entero, err := importe(valor, 1)
		if err != nil {
			return d, err
		}
		d.PorcentajeProrrataImpresion = int(entero)
	}
	d.Actividad = modelo303.Actividad{Tipo: e.propiedades["actividad.seccion"], Epigrafe: e.propiedades["actividad.epigrafe"], Descripcion: e.propiedades["actividad.denominacionC"]}
	if _, err := os.Stat(filepath.Join(carpeta, "preparar")); err == nil {
		d, err = modelo303.Preparar(d)
		if err != nil {
			return d, err
		}
	}

	return d, nil
}

func declaracion390(carpeta string, e entradaIVA) (modelo390.Declaracion, error) {
	d := modelo390.Declaracion{Fraccionamiento: modelo390.FraccionamientoConcursal{Desde: e.propiedades["comun.fecIni"], Hasta: e.propiedades["comun.fecFin"]}, Pago: modelo390.Pago{IBAN: cuentaEntrada(e)}, Ejercicio: e.ejercicio, Periodo: e.periodo, Declarante: modelo390.Declarante{NIF: e.nif, Nombre: e.nombre, CodigoPostal: "48000", Telefono: e.propiedades["telefono.textoTelefono"], Correo: e.propiedades["correo.textoEmail"]}, Casillas: map[string]modelo390.Importe{}, Porcentajes: map[string]modelo390.Milesimas{}, Marcas: e.marcas, Textos: e.textos}
	for k, v := range e.moneda {
		d.Casillas[k] = modelo390.Importe{Centimos: modelo390.Centimos(v), Presente: true}
	}
	for k, v := range e.porcentaje {
		d.Porcentajes[k] = modelo390.Milesimas(v)
	}
	d.Actividad = modelo390.Actividad{Tipo: e.propiedades["actividad.seccion"], Epigrafe: e.propiedades["actividad.epigrafe"], Descripcion: e.propiedades["actividad.denominacionC"]}
	if err := completar390(&d, e.propiedades); err != nil {
		return d, err
	}

	return d, nil
}

func ejecutar() error {
	if len(os.Args) != 3 && (len(os.Args) != 4 || os.Args[3] != "--pdf") {
		return fmt.Errorf("uso: formatosiva /resultados modelo [--pdf]")
	}
	carpeta, modelo := os.Args[1], os.Args[2]
	if modelo != "303" && modelo != "390" {
		return fmt.Errorf("modelo inválido")
	}
	entradas := []entradaIVA{}
	for numero := 1; ; numero++ {
		nombre := "entrada.properties"
		if numero > 1 {
			nombre = fmt.Sprintf("entrada%d.properties", numero)
		}
		ruta := filepath.Join(carpeta, nombre)
		if numero > 1 {
			if _, err := os.Stat(ruta); os.IsNotExist(err) {
				break
			}
		}
		datos, err := leerEntrada(ruta, modelo)
		if err != nil {
			return err
		}
		entradas = append(entradas, datos)
	}
	if _, err := os.Stat(filepath.Join(carpeta, "BFANET.txt")); os.IsNotExist(err) && len(os.Args) == 4 {
		return generarBorrador(carpeta, modelo, entradas)
	}
	xmlJava, err := leer(filepath.Join(carpeta, "BFANET.txt"))
	if err != nil {
		return err
	}
	var texto strings.Builder
	for _, b := range xmlJava {
		texto.WriteRune(rune(b))
	}
	xml := texto.String()
	fechas := regexp.MustCompile(`FECHA='([^']+)'`).FindAllStringSubmatch(xml, -1)
	horas := regexp.MustCompile(`HORA='([^']+)'`).FindAllStringSubmatch(xml, -1)
	sellos := regexp.MustCompile(`<CMP ID='SELLOHOJA'[^>]*>([^<]+)</CMP>`).FindAllStringSubmatch(xml, -1)
	if len(fechas) != len(entradas) || len(horas) != len(entradas) || len(sellos) != len(entradas) {
		return fmt.Errorf("metadatos no corresponden a las declaraciones de entrada")
	}
	fechaXML, err := extraer(xml, `<FCREAC>([^<]+)</FCREAC>`)
	if err != nil {
		return err
	}
	horaXML, err := extraer(xml, `<HCREAC>([^<]+)</HCREAC>`)
	if err != nil {
		return err
	}
	if len(fechaXML) != 8 || len(horaXML) != 6 {
		return fmt.Errorf("reloj XML no reconocido")
	}
	ficheroJava, err := leer(filepath.Join(carpeta, "bila-iva.zip"))
	if err != nil {
		return err
	}
	z, err := zip.NewReader(bytes.NewReader(ficheroJava), int64(len(ficheroJava)))
	if err != nil || len(z.File) != 1 {
		return fmt.Errorf("ZIP Java inválido: %v", err)
	}
	entrada := strings.TrimSuffix(z.File[0].Name, ".tmp")
	ultimo := strings.LastIndexByte(entrada, '_')
	if ultimo < 1 {
		return fmt.Errorf("entrada ZIP inesperada: %q", entrada)
	}
	nombreFichero := entrada[:ultimo] + "." + entrada[ultimo+1:]
	idioma := "C"
	if _, err := os.Stat(filepath.Join(carpeta, "euskera")); err == nil {
		idioma = "E"
	}
	contextos := []modelo303.ContextoDocumento{}
	for i := range entradas {
		contextos = append(contextos, modelo303.ContextoDocumento{FechaGeneracion: fechas[i][1], HoraGeneracion: horas[i][1], SelloElectronico: sellos[i][1], FechaCreacionFichero: fechaXML[6:8] + "/" + fechaXML[4:6] + "/" + fechaXML[:4], HoraCreacionFichero: horaXML[:2] + ":" + horaXML[2:4] + ":" + horaXML[4:6], FechaCreacionZIP: z.File[0].Modified.Format("02/01/2006"), HoraCreacionZIP: z.File[0].Modified.Format("15:04:05")})
	}
	var xmlGo, ficheroGo, pdfGo []byte
	conPDF := len(os.Args) == 4
	if modelo == "303" {
		declaraciones := []modelo303.Declaracion{}
		for _, e := range entradas {
			d, err := declaracion303(carpeta, e)
			if err != nil {
				return err
			}
			declaraciones = append(declaraciones, d)
		}
		if len(declaraciones) == 1 {
			r, err := modelo303.GenerarPresentacion(declaraciones[0], nombreFichero, idioma, contextos[0])
			if err != nil {
				return err
			}
			xmlGo, ficheroGo = r.XML, r.Fichero
		} else {
			r, err := modelo303.GenerarPresentacionColectiva(declaraciones, nombreFichero, idioma, contextos)
			if err != nil {
				return err
			}
			xmlGo, ficheroGo = r.XML, r.Fichero
		}

		lectura, err := modelo303.LeerPresentacion(ficheroJava)
		if err != nil {
			return fmt.Errorf("lectura original 303: %w", err)
		}
		var regenerada []byte
		if len(lectura.Declaraciones) == 1 {
			r, fallo := modelo303.GenerarPresentacion(lectura.Declaraciones[0], nombreFichero, idioma, contextos[0])
			regenerada, err = r.Fichero, fallo
		} else {
			r, fallo := modelo303.GenerarPresentacionColectiva(lectura.Declaraciones, nombreFichero, idioma, contextos)
			regenerada, err = r.Fichero, fallo
		}
		if err != nil {
			return fmt.Errorf("regeneración original 303: %w", err)
		}
		if err := os.WriteFile(filepath.Join(carpeta, "go-regenerado.zip"), regenerada, 0600); err != nil {
			return err
		}
		if !bytes.Equal(regenerada, ficheroJava) {
			leidas, fallo := json.MarshalIndent(lectura.Declaraciones, "", "  ")
			if fallo != nil {
				return fallo
			}
			if fallo = os.WriteFile(filepath.Join(carpeta, "go-leidas.json"), leidas, 0600); fallo != nil {
				return fallo
			}
			return fmt.Errorf("ZIP 303 leído y regenerado difiere del original")
		}
		if conPDF {
			pedido, err := pedidoPDF(carpeta, modelo, entradas[0].periodo, idioma, contextos[0], len(declaraciones) > 1)
			if err != nil {
				return err
			}
			if len(declaraciones) == 1 {
				pdfGo, err = modelo303.GenerarDocumentoPDF(declaraciones[0], pedido)
			} else {
				pdfGo, err = modelo303.GenerarDocumentoColectivoPDF(declaraciones, pedido)
			}
			if err != nil {
				return err
			}
		}
	} else {
		declaraciones := []modelo390.Declaracion{}
		contextos390 := []modelo390.ContextoDocumento{}
		for i, e := range entradas {
			d, err := declaracion390(carpeta, e)
			if err != nil {
				return err
			}
			declaraciones = append(declaraciones, d)
			contextos390 = append(contextos390, modelo390.ContextoDocumento(contextos[i]))
		}
		if len(declaraciones) == 1 {
			r, err := modelo390.GenerarPresentacion(declaraciones[0], nombreFichero, idioma, contextos390[0])
			if err != nil {
				return err
			}
			xmlGo, ficheroGo = r.XML, r.Fichero
		} else {
			r, err := modelo390.GenerarPresentacionColectiva(declaraciones, nombreFichero, idioma, contextos390)
			if err != nil {
				return err
			}
			xmlGo, ficheroGo = r.XML, r.Fichero
		}

		lectura, err := modelo390.LeerPresentacion(ficheroJava)
		if err != nil {
			return fmt.Errorf("lectura original 390: %w", err)
		}
		var regenerada []byte
		if len(lectura.Declaraciones) == 1 {
			r, fallo := modelo390.GenerarPresentacion(lectura.Declaraciones[0], nombreFichero, idioma, contextos390[0])
			regenerada, err = r.Fichero, fallo
		} else {
			r, fallo := modelo390.GenerarPresentacionColectiva(lectura.Declaraciones, nombreFichero, idioma, contextos390)
			regenerada, err = r.Fichero, fallo
		}
		if err != nil {
			return fmt.Errorf("regeneración original 390: %w", err)
		}
		if err := os.WriteFile(filepath.Join(carpeta, "go-regenerado.zip"), regenerada, 0600); err != nil {
			return err
		}
		if !bytes.Equal(regenerada, ficheroJava) {
			leidas, fallo := json.MarshalIndent(lectura.Declaraciones, "", "  ")
			if fallo != nil {
				return fallo
			}
			if fallo = os.WriteFile(filepath.Join(carpeta, "go-leidas.json"), leidas, 0600); fallo != nil {
				return fallo
			}
			return fmt.Errorf("ZIP 390 leído y regenerado difiere del original")
		}
		if conPDF {
			p, err := pedidoPDF(carpeta, modelo, entradas[0].periodo, idioma, contextos[0], len(declaraciones) > 1)
			if err != nil {
				return err
			}
			pedido := modelo390.DocumentoPDF{Tipo: modelo390.TipoDocumentoPDF(p.Tipo), Idioma: p.Idioma, Contexto: modelo390.ContextoDocumento(p.Contexto), Plantilla: p.Plantilla}
			if len(declaraciones) == 1 {
				pdfGo, err = modelo390.GenerarDocumentoPDF(declaraciones[0], pedido)
			} else {
				pdfGo, err = modelo390.GenerarDocumentoColectivoPDF(declaraciones, pedido)
			}
			if err != nil {
				return err
			}
		}
	}
	if conPDF {
		if err := os.WriteFile(filepath.Join(carpeta, "go-iva.pdf"), pdfGo, 0600); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(carpeta, "go-BFANET.txt"), xmlGo, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(carpeta, "go-iva.zip"), ficheroGo, 0600); err != nil {
		return err
	}
	for _, par := range []struct {
		nombre             string
		goBytes, javaBytes []byte
	}{{"XML", xmlGo, xmlJava}, {"ZIP", ficheroGo, ficheroJava}} {
		if !bytes.Equal(par.goBytes, par.javaBytes) {
			n := min(len(par.goBytes), len(par.javaBytes))
			i := 0
			for i < n && par.goBytes[i] == par.javaBytes[i] {
				i++
			}
			return fmt.Errorf("%s difiere en byte %d: Go %d bytes, Java %d bytes", par.nombre, i, len(par.goBytes), len(par.javaBytes))
		}
	}
	fmt.Printf("PASS: %s XML y ZIP completo idénticos (%d bytes)\n", modelo, len(ficheroGo))
	return nil
}
func main() {
	if err := ejecutar(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
