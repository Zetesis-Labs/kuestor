package lroeapi

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// RegistroConciliado describe lo que acredita la consulta actual, sin sustituir el resultado del envío.
type RegistroConciliado struct {
	Clave   string `json:"clave"`
	Estado  string `json:"estado"`
	Detalle string `json:"detalle"`
}

// Conciliacion conserva la consulta posterior a un intento sin respuesta y su comparación con la petición original.
type Conciliacion struct {
	Momento          string               `json:"momento"`
	Intento          string               `json:"intento"`
	PeticionSHA256   string               `json:"peticion_sha256"`
	ServicioConsulta string               `json:"servicio_consulta"`
	Consultas        []string             `json:"consultas"`
	HuellasConsultas map[string]string    `json:"huellas_consultas"`
	Discrepancias    []lroe.Discrepancia  `json:"discrepancias"`
	Registros        []RegistroConciliado `json:"registros"`
	Resultado        string               `json:"resultado"`
}

var conciliacionHecho = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{6}\.\d{9}-conciliacion\.json$`)

// Reconciliar consulta un intento sin respuesta, guarda evidencia nueva y compara lo anotado sin repetir el envío.
func Reconciliar(root string, expediente *Expediente, momento time.Time, consulta Envio, servicio string) error {
	actual, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		return err
	}
	if err := actual.conciliable(servicio); err != nil {
		return err
	}
	inicio, err := time.Parse(time.RFC3339Nano, actual.Real.Momento)
	if err != nil || momento.Before(inicio) {
		return fmt.Errorf("la consulta debe ser posterior al inicio del envío")
	}
	folder := filepath.Join(root, actual.Carpeta())
	peticion, err := actual.peticionConciliable(folder)
	if err != nil {
		return err
	}
	if err := ValidarXSD(peticion, actual.Esquema); err != nil {
		return err
	}
	subchapter, err := subcapitulo(actual.Subcapitulo)
	if err != nil {
		return err
	}
	pages, err := consultar(consulta, actual.Obligado, subchapter, actual.Ejercicio, momento)
	if err != nil {
		return err
	}
	data := make([][]byte, len(pages))
	registros := 0
	for _, p := range pages {
		registros += p.Registros
	}
	for i, p := range pages {
		if err := actual.validarPaginaConciliada(p.data, i+1, len(pages), registros); err != nil {
			return err
		}
		data[i] = p.data
	}
	diferencias, err := compararConciliacion(actual.Subcapitulo, peticion, data)
	if err != nil {
		return err
	}
	c := Conciliacion{Momento: momento.Format(time.RFC3339Nano), Intento: actual.Real.Momento, PeticionSHA256: actual.PeticionSHA256,
		ServicioConsulta: servicio, Consultas: []string{}, HuellasConsultas: map[string]string{}, Discrepancias: diferencias,
		Registros: []RegistroConciliado{}, Resultado: "coincide"}
	if len(c.Discrepancias) == 0 {
		c.Discrepancias = []lroe.Discrepancia{}
	} else {
		c.Resultado = "difiere"
	}
	for _, r := range actual.Registros {
		resultado := RegistroConciliado{Clave: r.Clave, Estado: "coincide", Detalle: "La consulta recoge lo solicitado; no se ha recuperado el acuse del envío."}
		for _, d := range diferencias {
			if d.Clave == r.Clave {
				resultado.Estado, resultado.Detalle = "difiere", d.Detalle
			}
		}
		c.Registros = append(c.Registros, resultado)
	}
	prefix := momento.UTC().Format("2006-01-02T150405.000000000") + "-conciliacion"
	for i, p := range pages {
		name := fmt.Sprintf("%s-consulta-p%d.xml", prefix, i+1)
		if err := archivos.CrearNuevo(filepath.Join(folder, name), p.data); err != nil {
			return err
		}
		c.Consultas = append(c.Consultas, name)
		c.HuellasConsultas[name] = archivos.DigestBytes(p.data)
	}
	if err := archivos.CrearJSON(filepath.Join(folder, prefix+".json"), c); err != nil {
		return err
	}
	actual.Conciliaciones = append(actual.Conciliaciones, c)
	actual.Conciliacion = &actual.Conciliaciones[len(actual.Conciliaciones)-1]
	actual.recalcular()
	*expediente = *actual
	return nil
}

func (e *Expediente) conciliable(servicio string) error {
	if e.Real == nil || e.Real.Tipo != tipoSinRespuesta || e.SoloPruebas || e.Retirado != "" {
		return fmt.Errorf("solo se consulta el resultado de un envío sin respuesta que no esté retirado ni sea una semilla")
	}
	if !((e.Real.Servicio == Presentacion && servicio == Consulta) || (e.Real.Servicio == PresentacionPruebas && servicio == ConsultaPruebas)) {
		return fmt.Errorf("el destino de consulta no corresponde al entorno del intento")
	}
	admitida := e.Subcapitulo == lroe.Gastos.Codigo && (e.Operacion == lroe.Alta || e.Operacion == lroe.Modificacion || e.Operacion == lroe.Anulacion) ||
		esSubcapituloBienes(e.Subcapitulo) && (e.Operacion == lroe.Alta || e.Operacion == lroe.Modificacion || e.Operacion == lroe.Anulacion) ||
		e.Subcapitulo == lroe.GastosSinFactura.Codigo && (e.Operacion == lroe.Alta || e.Operacion == lroe.Modificacion || e.Operacion == lroe.Anulacion)
	if !admitida || len(e.Registros) == 0 {
		return fmt.Errorf("no se puede reconciliar la operación %s del subcapítulo %s", e.Operacion, e.Subcapitulo)
	}
	return nil
}

func (e *Expediente) peticionConciliable(folder string) ([]byte, error) {
	if e.Peticion != peticionFile {
		return nil, fmt.Errorf("la petición no es el original del expediente")
	}
	peticion, err := os.ReadFile(filepath.Join(folder, e.Peticion))
	if err != nil {
		return nil, err
	}
	digest := archivos.DigestBytes(peticion)
	if e.PeticionSHA256 == "" || e.Real == nil || e.Real.PeticionSHA256 == "" || digest != e.PeticionSHA256 || digest != e.Real.PeticionSHA256 {
		return nil, fmt.Errorf("la huella de la petición no coincide con el expediente y el intento original")
	}
	return peticion, nil
}

func (e *Expediente) validarPaginaConciliada(data []byte, numero, paginas, registros int) error {
	var pagina struct {
		Cabecera struct {
			Modelo      string
			Capitulo    string
			Subcapitulo string
			Ejercicio   string
			Operacion   string
			Obligado    struct{ NIF string } `xml:"ObligadoTributario"`
		}
		Resultado struct {
			Pagina     int    `xml:"NumPaginaConsulta"`
			Existen    string `xml:"ExistenRegistros"`
			Paginacion struct {
				TotalPaginas   int    `xml:"NumPaginasTotales"`
				TotalRegistros int    `xml:"NumRegistrosTotales"`
				Mas            string `xml:"ExistenMasRegistros"`
			}
		} `xml:"ResultadoConsulta"`
		Gastos               []struct{} `xml:"Gastos>Gasto"`
		BienesAlta           []struct{} `xml:"BienesAlta>BienAlta"`
		BienesMejora         []struct{} `xml:"BienesMejora>BienMejora"`
		BienesBaja           []struct{} `xml:"BienesBaja>BienBaja"`
		BienesRegularizacion []struct{} `xml:"BienesRegularizacionAnual>BienRegularizacionAnual"`
	}
	if err := xml.Unmarshal(data, &pagina); err != nil {
		return err
	}
	h := pagina.Cabecera
	if h.Modelo != "140" || h.Subcapitulo != e.Subcapitulo || h.Ejercicio != e.Ejercicio || h.Operacion != "C00" || h.Obligado.NIF != e.Obligado.NIF || pagina.Resultado.Pagina != numero {
		return fmt.Errorf("página %d: la cabecera o paginación no corresponde a la consulta del obligado, ejercicio y subcapítulo solicitados", numero)
	}
	if esSubcapituloBienes(e.Subcapitulo) && h.Capitulo != "3" {
		return fmt.Errorf("página %d: la cabecera no corresponde al capítulo de bienes", numero)
	}
	r := pagina.Resultado
	if r.Existen == "N" && registros == 0 && paginas == 1 {
		if len(pagina.Gastos)+len(pagina.BienesAlta)+len(pagina.BienesMejora)+len(pagina.BienesBaja)+len(pagina.BienesRegularizacion) != 0 {
			return fmt.Errorf("página %d: la consulta niega que existan registros pero contiene anotaciones", numero)
		}
		return nil
	}
	mas := "N"
	if numero < paginas {
		mas = "S"
	}
	if r.Existen != "S" || r.Paginacion.TotalPaginas != paginas || r.Paginacion.TotalRegistros != registros || r.Paginacion.Mas != mas {
		return fmt.Errorf("página %d: la consulta está incompleta o su paginación no es coherente", numero)
	}
	return nil
}

func compararConciliacion(codigo string, peticion []byte, paginas [][]byte) ([]lroe.Discrepancia, error) {
	claves := map[string]bool{}
	comprobar := func(clave string) error {
		if claves[clave] {
			return fmt.Errorf("la consulta repite la anotación %s", clave)
		}
		claves[clave] = true
		return nil
	}
	switch codigo {
	case lroe.GastosSinFactura.Codigo:
		return lroe.VerificarGastosSinFactura(peticion, paginas...)
	case lroe.Gastos.Codigo:
		anotados, err := lroe.LeerGastosRecibidos(paginas...)
		if err != nil {
			return nil, err
		}
		for _, a := range anotados {
			if err := comprobar(a.Clave); err != nil {
				return nil, err
			}
		}
		return lroe.VerificarGastosConFactura(peticion, anotados)
	case lroe.BienesAlta.Codigo, lroe.BienesMejora.Codigo, lroe.BienesBaja.Codigo, lroe.BienesRegularizacion.Codigo:
		return lroe.VerificarBienes(peticion, paginas...)
	default:
		return nil, fmt.Errorf("comparación no disponible para %s", codigo)
	}
}

func (e *Expediente) validarConciliacion(folder string, c Conciliacion) error {
	if err := e.conciliable(c.ServicioConsulta); err != nil {
		return err
	}
	if _, err := e.peticionConciliable(folder); err != nil {
		return err
	}
	if c.Intento != e.Real.Momento || c.PeticionSHA256 != e.PeticionSHA256 || len(c.Consultas) == 0 ||
		(c.Resultado != "coincide" && c.Resultado != "difiere") || (c.Resultado == "coincide") != (len(c.Discrepancias) == 0) {
		return fmt.Errorf("la conciliación no corresponde al intento y su petición original")
	}
	for _, nombre := range c.Consultas {
		if filepath.Base(nombre) != nombre || !strings.HasSuffix(nombre, ".xml") {
			return fmt.Errorf("ruta de consulta inválida")
		}
		data, err := os.ReadFile(filepath.Join(folder, nombre))
		if err != nil {
			return err
		}
		if c.HuellasConsultas[nombre] == "" || c.HuellasConsultas[nombre] != archivos.DigestBytes(data) {
			return fmt.Errorf("la consulta conservada cambió: %s", nombre)
		}
	}
	return nil
}
