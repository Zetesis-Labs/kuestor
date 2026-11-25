package lroeapi

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const ConsultaPruebas = "https://pruesarrerak.bizkaia.eus/N3B4001M/kontsulta"

// Ajustes son las decisiones del titular sobre facturas recibidas ya anotadas de un ejercicio: qué campos ajustables
// cambia de cada una. Viven en asistencia/ y de ellas sale el expediente de modificación del 2.1.
type Ajustes struct {
	Ejercicio string             `json:"ejercicio"`
	Criterio  string             `json:"criterio"`
	Ajustes   []lroe.AjusteGasto `json:"ajustes"`
}

func subcapitulo(codigo string) (lroe.Subcapitulo, error) {
	switch codigo {
	case lroe.Gastos.Codigo:
		return lroe.Gastos, nil
	case lroe.GastosSinFactura.Codigo:
		return lroe.GastosSinFactura, nil
	case lroe.BienesAlta.Codigo:
		return lroe.BienesAlta, nil
	case lroe.BienesMejora.Codigo:
		return lroe.BienesMejora, nil
	case lroe.BienesBaja.Codigo:
		return lroe.BienesBaja, nil
	case lroe.BienesRegularizacion.Codigo:
		return lroe.BienesRegularizacion, nil
	}
	return lroe.Subcapitulo{}, fmt.Errorf("no se escribe en el subcapítulo %q", codigo)
}

func leerRespuesta(s lroe.Subcapitulo, operacion string, data []byte) (lroe.Presentacion, []lroe.Resultado, error) {
	switch s.Codigo {
	case lroe.Gastos.Codigo:
		if operacion == lroe.Anulacion {
			return lroe.LeerRespuestaAnulacionGastosConFactura(data)
		}
		return lroe.LeerRespuestaGastosConFactura(data)
	case lroe.BienesAlta.Codigo, lroe.BienesMejora.Codigo, lroe.BienesBaja.Codigo, lroe.BienesRegularizacion.Codigo:
		return lroe.LeerRespuestaBienesOperacion(s, operacion, data)
	}
	return lroe.LeerRespuestaGastosSinFactura(data)
}

var paginaGastos = regexp.MustCompile(`-p(\d+)\.xml$`)

// gastosEn lee las facturas del 2.1 de un ejercicio en una carpeta de consulta guardada, con sus páginas en orden.
func gastosEn(folder, ejercicio string) ([]lroe.GastoRecibido, error) {
	pages, err := paginasEn(folder, ejercicio, lroe.Gastos.Codigo)
	if err != nil {
		return nil, err
	}
	return lroe.LeerGastosRecibidos(pages...)
}

// paginasEn son las páginas de un subcapítulo de un ejercicio en una carpeta de consulta guardada, en orden.
func paginasEn(folder, ejercicio, codigo string) ([][]byte, error) {
	files, _ := filepath.Glob(filepath.Join(folder, "140-"+ejercicio+"-"+codigo+"-p*.xml"))
	if len(files) == 0 {
		return nil, fmt.Errorf("la consulta %s no tiene el %s del %s", filepath.Base(folder), codigo, ejercicio)
	}
	numeros := make(map[string]int, len(files))
	vistos := make(map[int]bool, len(files))
	for _, file := range files {
		match := paginaGastos.FindStringSubmatch(file)
		if match == nil {
			return nil, fmt.Errorf("nombre de página de consulta inválido: %s", filepath.Base(file))
		}
		n, err := strconv.Atoi(match[1])
		if err != nil || n < 1 || vistos[n] {
			return nil, fmt.Errorf("número de página de consulta inválido o repetido: %s", filepath.Base(file))
		}
		numeros[file], vistos[n] = n, true
	}
	slices.SortFunc(files, func(a, b string) int { return numeros[a] - numeros[b] })
	var pages [][]byte
	for i, file := range files {
		if numeros[file] != i+1 {
			return nil, fmt.Errorf("la consulta %s no tiene la página %d del %s", filepath.Base(folder), i+1, codigo)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		pages = append(pages, data)
	}
	return pages, nil
}

// PrepararGastos forma el expediente que reescribe en el 2.1 las facturas que tienen ajuste, copiadas de la última
// consulta guardada. Una modificación (M00) aplica los ajustes; un alta (A00) las copia tal cual y solo sirve de
// semilla para ensayar la modificación en el entorno de pruebas, donde esas facturas no existen.
func PrepararGastos(root string, momento time.Time, nombre string, obligado lroe.Obligado, ajustes Ajustes, operacion string) (*Expediente, error) {
	if !safeName.MatchString(nombre) {
		return nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	if len(ajustes.Ajustes) == 0 {
		return nil, fmt.Errorf("sin ajustes para el %s", ajustes.Ejercicio)
	}
	folder, ok := latest(root)
	if !ok {
		return nil, fmt.Errorf("no hay ninguna consulta del LROE guardada: sincroniza antes")
	}
	anotados, err := gastosEn(folder, ajustes.Ejercicio)
	if err != nil {
		return nil, err
	}
	if operacion == lroe.Modificacion {
		bienes, err := bienesDeAlta(folder)
		if err != nil {
			return nil, err
		}
		var faltan []string
		for _, a := range ajustes.Ajustes {
			for _, l := range a.Lineas {
				if ref := l.Campos["ReferenciaBien"]; ref != "" && !bienes[ref] {
					faltan = append(faltan, ref)
				}
			}
		}
		if len(faltan) > 0 {
			return nil, fmt.Errorf("el bien %s no está dado de alta en el 3.1: da de alta antes el bien", strings.Join(faltan, ", "))
		}
	}
	claves := map[string]bool{}
	for _, a := range ajustes.Ajustes {
		claves[a.Clave] = true
	}
	var gastos []lroe.GastoRecibido
	for _, g := range anotados {
		if claves[g.Clave] && lroe.Reescribible(g.Estado) {
			gastos = append(gastos, g)
		}
	}
	applied := ajustes.Ajustes
	soloPruebas := operacion == lroe.Alta
	if soloPruebas {
		applied = nil
	}
	request, escritos, err := lroe.EscribirGastosConFactura(obligado, ajustes.Ejercicio, operacion, gastos, applied)
	if err != nil {
		return nil, err
	}
	if len(gastos) != len(claves) {
		return nil, fmt.Errorf("%d ajustes y %d facturas Correcto con esas claves en %s", len(claves), len(gastos), filepath.Base(folder))
	}
	if err := ValidarXSD(request, lroe.EsquemaAltaGastosConFactura); err != nil {
		return nil, err
	}
	expediente := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado,
		Subcapitulo: lroe.Gastos.Codigo, Operacion: operacion, Ejercicio: ajustes.Ejercicio, Esquema: lroe.EsquemaAltaGastosConFactura,
		Peticion: peticionFile, Base: archivos.Relative(root, folder), SoloPruebas: soloPruebas, Estado: "preparado", Criterio: CriterioEnvios,
		carpeta: CarpetaEnvios + "/" + momento.Format("2006-01-02T150405") + "-" + nombre}
	for _, e := range escritos {
		expediente.Registros = append(expediente.Registros, Registro{Clave: e.Clave, Titulo: e.Titulo, Cambios: e.Cambios})
	}
	target := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	if _, err := os.Stat(target); err == nil {
		return nil, fmt.Errorf("ya existe %s", expediente.carpeta)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	if err := crear(root, expediente, request); err != nil {
		return nil, err
	}
	return expediente, nil
}

func (e *Expediente) claves() []string {
	var claves []string
	for _, r := range e.Registros {
		claves = append(claves, r.Clave)
	}
	return claves
}

func describirDiscrepancias(d []lroe.Discrepancia) string {
	var lines []string
	for _, item := range d {
		lines = append(lines, item.Clave+": "+item.Detalle)
	}
	return strings.Join(lines, "\n")
}

// ComprobarVigentes consulta el 2.1 del ejercicio antes de un envío real y se niega si alguna factura del expediente
// ya no está anotada como en la consulta de la que se copió.
func ComprobarVigentes(root string, expediente *Expediente, consulta Envio) error {
	if esSubcapituloBienes(expediente.Subcapitulo) && expediente.Base != "" {
		return comprobarVigentesBienes(root, expediente, consulta)
	}
	if expediente.Subcapitulo == lroe.GastosSinFactura.Codigo && expediente.Base != "" {
		return comprobarVigentesSinFactura(root, expediente, consulta)
	}
	if expediente.Subcapitulo != lroe.Gastos.Codigo || expediente.Base == "" {
		return nil
	}
	base, err := gastosEn(filepath.Join(root, filepath.FromSlash(expediente.Base)), expediente.Ejercicio)
	if err != nil {
		return err
	}
	pages, err := consultar(consulta, expediente.Obligado, lroe.Gastos, expediente.Ejercicio, time.Time{})
	if err != nil {
		return err
	}
	var data [][]byte
	for _, p := range pages {
		data = append(data, p.data)
	}
	ahora, err := lroe.LeerGastosRecibidos(data...)
	if err != nil {
		return err
	}
	if d := lroe.Vigentes(base, ahora, expediente.claves()); len(d) > 0 {
		return fmt.Errorf("%d facturas cambiaron en el LROE desde que se preparó el expediente; prepara otro:\n%s", len(d), describirDiscrepancias(d))
	}
	return nil
}

// verificable dice si un subcapítulo sabe comparar lo enviado con una consulta posterior.
func verificable(codigo string) bool {
	return codigo == lroe.Gastos.Codigo || esSubcapituloBienes(codigo)
}

func esSubcapituloBienes(codigo string) bool {
	switch codigo {
	case lroe.BienesAlta.Codigo, lroe.BienesMejora.Codigo, lroe.BienesBaja.Codigo, lroe.BienesRegularizacion.Codigo:
		return true
	}
	return false
}

func verificableExpediente(e *Expediente) bool {
	return verificable(e.Subcapitulo) || e.Subcapitulo == lroe.GastosSinFactura.Codigo && e.Base != ""
}

// RequiereVerificacion indica si el expediente exige consulta coincidente tras el ensayo en pruebas.
func (e *Expediente) RequiereVerificacion() bool { return verificableExpediente(e) }

func discrepancias(codigo string, peticion []byte, pages [][]byte) ([]lroe.Discrepancia, error) {
	if codigo == lroe.GastosSinFactura.Codigo {
		return lroe.VerificarGastosSinFactura(peticion, pages...)
	}
	if esSubcapituloBienes(codigo) {
		return lroe.VerificarBienes(peticion, pages...)
	}
	anotados, err := lroe.LeerGastosRecibidos(pages...)
	if err != nil {
		return nil, err
	}
	return lroe.VerificarGastosConFactura(peticion, anotados)
}

// verificar compara la petición con lo anotado y guarda la comparación como un hecho nuevo del intento.
func verificar(root string, expediente *Expediente, pruebas bool, momento time.Time, consulta string, pages [][]byte) error {
	if expediente.Subcapitulo == lroe.GastosSinFactura.Codigo && expediente.Base != "" {
		for i, data := range pages {
			var pagina struct {
				Cabecera struct {
					Modelo      string
					Capitulo    string
					Subcapitulo string
					Operacion   string
					Ejercicio   string
					Obligado    struct{ NIF string } `xml:"ObligadoTributario"`
				}
			}
			if err := xml.Unmarshal(data, &pagina); err != nil {
				return err
			}
			c := pagina.Cabecera
			if c.Modelo != "140" || c.Capitulo != "2" || c.Subcapitulo != "2.2" || c.Operacion != "C00" || c.Ejercicio != expediente.Ejercicio || c.Obligado.NIF != expediente.Obligado.NIF {
				return fmt.Errorf("página %d: la consulta del 2.2 no corresponde al expediente", i+1)
			}
		}
	}
	folder := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	request, err := os.ReadFile(filepath.Join(folder, expediente.Peticion))
	if err != nil {
		return err
	}
	var d []lroe.Discrepancia
	if expediente.Subcapitulo == lroe.BienesAlta.Codigo && expediente.Base == "" && expediente.Operacion == lroe.Alta {
		anotados, readErr := lroe.LeerBienesAnotados(pages...)
		if readErr != nil {
			return readErr
		}
		d, err = lroe.VerificarAltaBienes(request, anotados)
	} else {
		d, err = discrepancias(expediente.Subcapitulo, request, pages)
	}
	if err != nil {
		return err
	}
	attempt := expediente.intento(pruebas)
	v := &Verificacion{Momento: momento.Format(time.RFC3339), Intento: attempt.Momento, Consulta: consulta, Discrepancias: d}
	if v.Discrepancias == nil {
		v.Discrepancias = []lroe.Discrepancia{}
	}
	if err := archivos.CrearJSON(filepath.Join(folder, momento.Format(sello)+"-"+entorno(pruebas)+"-verificacion.json"), v); err != nil {
		return err
	}
	attempt.Verificacion = v
	expediente.recalcular()
	return nil
}

// VerificarEnPruebas consulta en el entorno de pruebas el subcapítulo del expediente tras un envío de pruebas, guarda
// las páginas en el expediente y anota si cada anotación quedó tal como se envió.
func VerificarEnPruebas(root string, expediente *Expediente, momento time.Time, consulta Envio) error {
	if !verificableExpediente(expediente) || expediente.Pruebas == nil {
		return nil
	}
	subchapter, err := subcapitulo(expediente.Subcapitulo)
	if err != nil {
		return err
	}
	pages, err := consultar(consulta, expediente.Obligado, subchapter, expediente.Ejercicio, momento)
	if err != nil {
		return err
	}
	folder := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	var data [][]byte
	var names []string
	for _, p := range pages {
		name := fmt.Sprintf("%s-pruebas-consulta-p%d.xml", momento.Format(sello), p.Pagina)
		if err := archivos.CrearNuevo(filepath.Join(folder, name), p.data); err != nil {
			return err
		}
		data = append(data, p.data)
		names = append(names, name)
	}
	return verificar(root, expediente, true, momento, strings.Join(names, ", "), data)
}

// VerificarEnReal compara lo enviado al LROE real con la última consulta guardada, la que la sincronización hace
// justo después del envío.
func VerificarEnReal(root string, expediente *Expediente, momento time.Time) error {
	if !verificableExpediente(expediente) || expediente.Real == nil {
		return nil
	}
	folder, ok := latest(root)
	if !ok {
		return fmt.Errorf("no hay consulta guardada con la que verificar")
	}
	pages, err := paginasEn(folder, expediente.Ejercicio, expediente.Subcapitulo)
	if err != nil {
		return err
	}
	return verificar(root, expediente, false, momento, archivos.Relative(root, folder), pages)
}

// Resumen describe la verificación para la terminal o el panel.
func (v *Verificacion) Resumen() string {
	if v == nil {
		return ""
	}
	if len(v.Discrepancias) == 0 {
		return "verificado: cada anotación está tal como se envió"
	}
	var claves, detalles []string
	for _, item := range v.Discrepancias {
		claves, detalles = append(claves, item.Clave), append(detalles, item.Detalle)
	}
	return fmt.Sprintf("verificación con %d diferencias:\n%s", len(v.Discrepancias), strings.Join(agrupar(claves, detalles, "anotaciones"), "\n"))
}
