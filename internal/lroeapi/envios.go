package lroeapi

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const (
	Presentacion        = "https://sarrerak.bizkaia.eus/N3B4000M/aurkezpena"
	PresentacionPruebas = "https://pruesarrerak.bizkaia.eus/N3B4000M/aurkezpena"
	CarpetaEnvios       = "originales/lroe/envios"
	expedienteFile      = "envio.json"
	peticionFile        = "peticion.xml"
	retiradaFile        = "retirada.json"
	inicioRealFile      = "real-inicio.json"
	tipoSinRespuesta    = "SinRespuesta"
	codigoDuplicado     = "B4_2000003"
	sello               = "2006-01-02T150405"
)

const CriterioEnvios = "Cada escritura en el LROE es un expediente en originales/lroe/envios/<fecha>T<hora>-<nombre>/ con " +
	"la petición XML validada contra el XSD oficial (peticion.xml) y su ficha (envio.json), que no se modifican. Cada " +
	"hecho posterior es un fichero nuevo con su momento: el envío al entorno de pruebas o al real (<momento>-pruebas.json " +
	"o <momento>-real.json, con la respuesta tal cual llega en <momento>-<servicio>-respuesta.xml), su verificación " +
	"(<momento>-<servicio>-verificacion.json, con las páginas consultadas en pruebas) y la retirada (retirada.json). El " +
	"envío real se apunta en real-inicio.json antes de llamar al servicio: si no queda su respuesta, el expediente " +
	"queda sin respuesta y no se repite. Al real solo va una petición ensayada en pruebas con respuesta Correcto (y " +
	"verificada sin diferencias en el 2.1 y el 3.1) e idéntica, por su huella, a la ensayada. Un ensayo posterior " +
	"que solo responde «Registro duplicado» confirma que la anotación ya está en pruebas y no le quita validez. El " +
	"expediente nace preparado; el envío real lo deja enviado si el servicio responde Correcto, parcial si acepta solo " +
	"parte de los registros y rechazado en otro caso, con el estado de cada registro. Un expediente real no se reenvía: " +
	"antes de preparar otra actuación se comprueba su resultado y lo anotado en el libro. Tras un envío real aceptado se consulta el LROE y se importa, para que el archivo refleje lo " +
	"anotado. Un envío sin respuesta puede contrastarse con una consulta nueva: la conciliación y sus páginas se " +
	"conservan sin sustituir el intento ni inventar un acuse. Si todo coincide queda confirmado por consulta; si " +
	"hay diferencias sigue sin respuesta. Ningún resultado de consulta habilita repetir el envío."

// Registro es cada anotación del expediente con la situación que el servicio le dio y, si reescribe una anotación
// existente, lo que cambia de ella.
type Registro struct {
	Clave       string        `json:"clave"`
	Titulo      string        `json:"titulo"`
	Estado      string        `json:"estado"`
	Codigo      string        `json:"codigo"`
	Descripcion string        `json:"descripcion"`
	Cambios     []lroe.Cambio `json:"cambios,opcional"`
}

// Verificacion es la consulta posterior a un envío comparada con lo enviado: cada anotación tiene que estar tal cual.
type Verificacion struct {
	Momento       string              `json:"momento"`
	Intento       string              `json:"intento,opcional"`
	Consulta      string              `json:"consulta"`
	Discrepancias []lroe.Discrepancia `json:"discrepancias"`
}

// Intento es un envío al entorno de pruebas o al real: lo que respondió el servicio y dónde quedó.
type Intento struct {
	Momento        string            `json:"momento"`
	Servicio       string            `json:"servicio"`
	Tipo           string            `json:"tipo"`
	Codigo         string            `json:"codigo"`
	Mensaje        string            `json:"mensaje"`
	Identificativo string            `json:"identificativo"`
	PeticionSHA256 string            `json:"peticion_sha256,opcional"`
	Respuesta      string            `json:"respuesta"`
	Presentacion   lroe.Presentacion `json:"presentacion"`
	Registros      []lroe.Resultado  `json:"registros"`
	Verificacion   *Verificacion     `json:"verificacion,opcional"`
}

type Expediente struct {
	Version         int                   `json:"version"`
	Nombre          string                `json:"nombre"`
	Momento         string                `json:"momento"`
	Obligado        lroe.Obligado         `json:"obligado"`
	Subcapitulo     string                `json:"subcapitulo"`
	Operacion       string                `json:"operacion"`
	Ejercicio       string                `json:"ejercicio"`
	Esquema         string                `json:"esquema"`
	Peticion        string                `json:"peticion"`
	PeticionSHA256  string                `json:"peticion_sha256,opcional"`
	Base            string                `json:"base,opcional"`
	Motivo          string                `json:"motivo,omitempty"`
	HuellaOrigen    string                `json:"huella_origen,omitempty"`
	TrasladoOrigen  string                `json:"traslado_origen,omitempty"`
	TrasladoDestino string                `json:"traslado_destino,omitempty"`
	SoloPruebas     bool                  `json:"solo_pruebas,opcional"`
	Estado          string                `json:"estado"`
	Retirado        string                `json:"retirado,opcional"`
	Criterio        string                `json:"criterio"`
	Registros       []Registro            `json:"registros"`
	Documento       *DocumentoRecibido    `json:"documento,omitempty"`
	Justificantes   []DocumentoRecibido   `json:"justificantes,omitempty"`
	FacturaRecibida *lroe.FacturaRecibida `json:"factura_recibida,omitempty"`
	Pruebas         *Intento              `json:"pruebas,opcional"`
	EnsayoValido    string                `json:"ensayo_valido,omitempty"`
	Real            *Intento              `json:"real,opcional"`
	Conciliacion    *Conciliacion         `json:"conciliacion,omitempty"`
	Conciliaciones  []Conciliacion        `json:"conciliaciones,omitempty"`
	carpeta         string
	ensayos         []*Intento
}

// Carpeta es la ruta del expediente relativa a la raíz.
func (e *Expediente) Carpeta() string { return e.carpeta }

type retirada struct {
	Momento string `json:"momento"`
	Motivo  string `json:"motivo"`
}

type inicioReal struct {
	Momento        string `json:"momento"`
	Servicio       string `json:"servicio"`
	PeticionSHA256 string `json:"peticion_sha256"`
}

var (
	safeName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}$`)
	hecho    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{6}-(pruebas|real)(-verificacion)?\.json$`)
)

// ValidarXSD comprueba una petición con xmllint y los XSD oficiales embebidos.
func ValidarXSD(peticion []byte, esquema string) error {
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		return fmt.Errorf("sin xmllint para validar contra el XSD")
	}
	dir, err := os.MkdirTemp("", "archivo-xsd-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := fs.WalkDir(lroe.Esquemas, "esquemas", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, _ := lroe.Esquemas.ReadFile(path)
		return os.WriteFile(filepath.Join(dir, filepath.Base(path)), data, 0o600)
	}); err != nil {
		return err
	}
	request := filepath.Join(dir, peticionFile)
	if err := os.WriteFile(request, peticion, 0o600); err != nil {
		return err
	}
	output, err := exec.Command(xmllint, "--noout", "--schema", filepath.Join(dir, esquema), request).CombinedOutput()
	if err != nil {
		return fmt.Errorf("la petición no cumple %s: %s", esquema, strings.TrimSpace(string(output)))
	}
	return nil
}

// Preparar escribe el expediente de una alta, modificación o anulación de gastos sin factura, validado, sin enviarlo.
// titulos describe cada gasto por su clave para la ficha.
func Preparar(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, operacion string,
	gastos []lroe.GastoSinFactura, titulos map[string]string) (*Expediente, error) {
	return preparar(root, momento, nombre, obligado, ejercicio, operacion, gastos, titulos, false)
}

func preparar(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, operacion string,
	gastos []lroe.GastoSinFactura, titulos map[string]string, soloPruebas bool) (*Expediente, error) {
	return prepararCon(root, momento, nombre, obligado, ejercicio, operacion, gastos, titulos, soloPruebas, nil)
}

func prepararCon(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, operacion string,
	gastos []lroe.GastoSinFactura, titulos map[string]string, soloPruebas bool, completar func(*Expediente)) (*Expediente, error) {
	if !safeName.MatchString(nombre) {
		return nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	var request []byte
	var err error
	schema := lroe.EsquemaAltaGastosSinFactura
	if operacion == lroe.Anulacion {
		request, err = lroe.AnularGastosSinFactura(obligado, ejercicio, gastos)
		schema = lroe.EsquemaAnulacionGastosSinFactura
	} else {
		request, err = lroe.EscribirGastosSinFactura(obligado, ejercicio, operacion, gastos)
	}
	if err != nil {
		return nil, err
	}
	if err := ValidarXSD(request, schema); err != nil {
		return nil, err
	}
	expediente := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado,
		Subcapitulo: lroe.GastosSinFactura.Codigo, Operacion: operacion, Ejercicio: ejercicio, Esquema: schema, Peticion: peticionFile,
		SoloPruebas: soloPruebas, Estado: "preparado", Criterio: CriterioEnvios, carpeta: CarpetaEnvios + "/" + momento.Format("2006-01-02T150405") + "-" + nombre}
	for _, gasto := range gastos {
		expediente.Registros = append(expediente.Registros, Registro{Clave: gasto.ID(), Titulo: titulos[gasto.ID()]})
	}
	if completar != nil {
		completar(expediente)
	}
	folder := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	if _, err := os.Stat(folder); err == nil {
		return nil, fmt.Errorf("ya existe %s", expediente.carpeta)
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	if err := crear(root, expediente, request); err != nil {
		return nil, err
	}
	return expediente, nil
}

// crear escribe la petición y la ficha de un expediente nuevo, una sola vez.
func crear(root string, expediente *Expediente, peticion []byte) error {
	expediente.PeticionSHA256 = archivos.DigestBytes(peticion)
	folder := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	if err := archivos.CrearNuevo(filepath.Join(folder, peticionFile), peticion); err != nil {
		return err
	}
	return archivos.CrearJSON(filepath.Join(folder, expedienteFile), expediente)
}

// LeerExpediente abre un expediente por su carpeta relativa a la raíz.
func LeerExpediente(root, carpeta string) (*Expediente, error) {
	carpeta = strings.TrimSuffix(filepath.ToSlash(carpeta), "/")
	if !strings.HasPrefix(carpeta, CarpetaEnvios+"/") || strings.Contains(carpeta[len(CarpetaEnvios)+1:], "/") {
		return nil, fmt.Errorf("%s no es un expediente de %s", carpeta, CarpetaEnvios)
	}
	folder := filepath.Join(root, filepath.FromSlash(carpeta))
	var expediente Expediente
	if err := archivos.ReadJSON(filepath.Join(folder, expedienteFile), &expediente); err != nil {
		return nil, err
	}
	expediente.carpeta = carpeta
	if err := expediente.plegar(folder); err != nil {
		return nil, err
	}
	return &expediente, nil
}

// plegar aplica a la ficha los hechos guardados en la carpeta, en orden: primero los envíos, después sus
// verificaciones y la retirada. Una ficha anterior a los hechos en ficheros ya trae dentro sus envíos, que valen como
// los primeros.
func (e *Expediente) plegar(folder string) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	var verificaciones [][]string
	var inicio *inicioReal
	var conciliaciones []Conciliacion
	e.Conciliacion, e.Conciliaciones, e.ensayos = nil, nil, nil
	if e.Pruebas != nil {
		e.ensayos = []*Intento{e.Pruebas}
	}
	for _, entry := range entries {
		name := entry.Name()
		m := hecho.FindStringSubmatch(name)
		switch {
		case conciliacionHecho.MatchString(name):
			var c Conciliacion
			if err := archivos.ReadJSON(filepath.Join(folder, name), &c); err != nil {
				return err
			}
			conciliaciones = append(conciliaciones, c)
		case name == inicioRealFile:
			inicio = &inicioReal{}
			if err := archivos.ReadJSON(filepath.Join(folder, name), inicio); err != nil {
				return err
			}
		case name == retiradaFile:
			var r retirada
			if err := archivos.ReadJSON(filepath.Join(folder, name), &r); err != nil {
				return err
			}
			e.Retirado = r.Motivo
		case m == nil:
		case m[2] != "":
			verificaciones = append(verificaciones, m)
		default:
			var intento Intento
			if err := archivos.ReadJSON(filepath.Join(folder, name), &intento); err != nil {
				return err
			}
			e.poner(m[1] == "pruebas", &intento)
		}
	}
	if inicio != nil && e.Real == nil {
		e.Real = &Intento{Momento: inicio.Momento, Servicio: inicio.Servicio, Tipo: tipoSinRespuesta, PeticionSHA256: inicio.PeticionSHA256,
			Mensaje:   "el envío real empezó el " + inicio.Momento + " y no quedó su respuesta: consulta el LROE antes de hacer nada más",
			Registros: []lroe.Resultado{}}
	}
	for _, m := range verificaciones {
		var v Verificacion
		if err := archivos.ReadJSON(filepath.Join(folder, m[0]), &v); err != nil {
			return err
		}
		if m[1] != "pruebas" {
			if e.Real != nil && e.Real.Momento == v.Intento {
				e.Real.Verificacion = &v
			}
			continue
		}
		for _, ensayo := range e.ensayos {
			if ensayo.Momento == v.Intento {
				ensayo.Verificacion = &v
			}
		}
	}
	for _, c := range conciliaciones {
		if err := e.validarConciliacion(folder, c); err != nil {
			return err
		}
		e.Conciliaciones = append(e.Conciliaciones, c)
	}
	if len(e.Conciliaciones) > 0 {
		e.Conciliacion = &e.Conciliaciones[len(e.Conciliaciones)-1]
	}
	e.recalcular()
	return nil
}

func (e *Expediente) intento(pruebas bool) *Intento {
	if pruebas {
		return e.Pruebas
	}
	return e.Real
}

func (e *Expediente) poner(pruebas bool, intento *Intento) {
	if pruebas {
		e.Pruebas = intento
		e.ensayos = append(e.ensayos, intento)
	} else {
		e.Real = intento
	}
}

// recalcular deriva el estado del expediente y el de cada registro de sus hechos.
func (e *Expediente) recalcular() {
	e.EnsayoValido = ""
	if ensayo := ensayoValido(e); ensayo != nil {
		e.EnsayoValido = ensayo.Momento
	}
	e.Estado = "preparado"
	if e.Real != nil {
		e.Estado = estado(e.Real.Tipo)
		if e.Real.Tipo == tipoSinRespuesta {
			e.Estado = "sin_respuesta"
			if e.Conciliacion != nil && e.Conciliacion.Resultado == "coincide" {
				e.Estado = "confirmado_por_consulta"
			}
		}
	}
	if e.Retirado != "" {
		e.Estado = "retirado"
	}
	for i := range e.Registros {
		e.Registros[i].Estado, e.Registros[i].Codigo, e.Registros[i].Descripcion = "", "", ""
	}
	if e.Real == nil {
		return
	}
	for _, result := range e.Real.Registros {
		for i := range e.Registros {
			if e.Registros[i].Clave == result.ID {
				e.Registros[i].Estado, e.Registros[i].Codigo, e.Registros[i].Descripcion = result.Estado, result.Codigo, result.Descripcion
			}
		}
	}
}

func entorno(pruebas bool) string {
	if pruebas {
		return "pruebas"
	}
	return "real"
}

// Expedientes lista los expedientes guardados, del más antiguo al más reciente.
func Expedientes(root string) ([]*Expediente, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(CarpetaEnvios)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []*Expediente
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		expediente, err := LeerExpediente(root, CarpetaEnvios+"/"+entry.Name())
		if err != nil {
			return nil, err
		}
		result = append(result, expediente)
	}
	return result, nil
}

// Enviar manda la petición de un expediente al entorno de pruebas o al real y guarda el intento y la respuesta como
// ficheros nuevos. Al real solo va un expediente preparado, una vez, con la misma petición que se ensayó en pruebas
// con respuesta Correcto (y verificada sin diferencias donde se puede verificar); antes de llamar al servicio real se
// apunta el envío, que es lo que impide repetirlo si algo cae a medias.
func Enviar(root string, expediente *Expediente, momento time.Time, enviar Envio, pruebas bool) error {
	if !pruebas {
		if bloqueo := BloqueoReal(root, expediente); bloqueo != "" {
			return fmt.Errorf("%s", bloqueo)
		}
	}
	if expediente.Estado == "retirado" {
		return fmt.Errorf("%s está retirado: %s", expediente.carpeta, expediente.Retirado)
	}
	if !pruebas && expediente.Real != nil {
		if expediente.Real.Tipo == tipoSinRespuesta {
			return fmt.Errorf("%s tiene un envío real sin respuesta del %s; consulta su resultado en el LROE antes de decidir otra actuación", expediente.carpeta, expediente.Real.Momento)
		}
		return fmt.Errorf("%s ya se envió al LROE real el %s; prepara otro expediente", expediente.carpeta, expediente.Real.Momento)
	}
	if !pruebas && expediente.SoloPruebas {
		return fmt.Errorf("%s es solo para el entorno de pruebas", expediente.carpeta)
	}
	if !pruebas && !ensayado(expediente) {
		que := "Correcto"
		if verificableExpediente(expediente) {
			que = "Correcto y verificado sin diferencias"
		}
		return fmt.Errorf("%s no va al LROE real sin un ensayo en pruebas %s", expediente.carpeta, que)
	}
	subchapter, err := subcapitulo(expediente.Subcapitulo)
	if err != nil {
		return err
	}
	folder := filepath.Join(root, filepath.FromSlash(expediente.carpeta))
	request, err := os.ReadFile(filepath.Join(folder, expediente.Peticion))
	if err != nil {
		return err
	}
	digest := archivos.DigestBytes(request)
	switch {
	case expediente.PeticionSHA256 != "" && digest != expediente.PeticionSHA256:
		return fmt.Errorf("%s: la petición cambió desde que se preparó; prepara otro expediente", expediente.carpeta)
	case !pruebas && ensayoValido(expediente).PeticionSHA256 != "" && digest != ensayoValido(expediente).PeticionSHA256:
		return fmt.Errorf("%s: la petición cambió desde el ensayo en pruebas; ensáyala de nuevo", expediente.carpeta)
	}
	if !pruebas {
		if err := ComprobarActuacionesPrevias(root, expediente); err != nil {
			return err
		}
	}
	service := Presentacion
	if pruebas {
		service = PresentacionPruebas
	}
	if !pruebas {
		if err := archivos.CrearJSON(filepath.Join(folder, inicioRealFile), inicioReal{Momento: momento.Format(time.RFC3339),
			Servicio: service, PeticionSHA256: digest}); err != nil {
			return fmt.Errorf("%s: no se pudo apuntar el envío real antes de hacerlo (%w); no se envía", expediente.carpeta, err)
		}
	}
	prefix := momento.Format(sello) + "-" + entorno(pruebas)
	response, sendErr := enviar(lroe.Cabecera(expediente.Obligado, subchapter, expediente.Ejercicio), request)
	attempt := &Intento{Momento: momento.Format(time.RFC3339), Servicio: service, Tipo: response.Tipo, Codigo: response.Codigo,
		Mensaje: response.Mensaje, Identificativo: response.Identificativo, PeticionSHA256: digest}
	if len(response.XML) > 0 {
		attempt.Respuesta = prefix + "-respuesta.xml"
	}
	if sendErr != nil && attempt.Mensaje == "" {
		attempt.Mensaje = sendErr.Error()
	}
	if sendErr != nil && attempt.Tipo == "" && len(response.XML) == 0 {
		attempt.Tipo = tipoSinRespuesta
	}
	presentation, results, readErr := leerRespuesta(subchapter, expediente.Operacion, response.XML)
	if readErr == nil && esSubcapituloBienes(expediente.Subcapitulo) && expediente.Base != "" {
		readErr = comprobarCabeceraAcuseBien(response.XML, expediente)
	}

	if readErr == nil {
		attempt.Presentacion, attempt.Registros = presentation, results
	} else if attempt.Tipo != "Incorrecto" || len(response.XML) > 0 {
		malformed := fmt.Errorf("respuesta del LROE ilegible: %w", readErr)
		sendErr = errors.Join(sendErr, malformed)
		if attempt.Tipo != "Incorrecto" {
			attempt.Tipo = tipoSinRespuesta
		}
		if attempt.Mensaje != "" {
			attempt.Mensaje += "; "
		}
		attempt.Mensaje += malformed.Error()
	}
	if attempt.Registros == nil {
		attempt.Registros = []lroe.Resultado{}
	}
	if err := archivos.CrearJSON(filepath.Join(folder, prefix+".json"), attempt); err != nil {
		return err
	}
	if attempt.Respuesta != "" {
		if err := archivos.CrearNuevo(filepath.Join(folder, attempt.Respuesta), response.XML); err != nil {
			return err
		}
	}
	expediente.poner(pruebas, attempt)
	expediente.recalcular()
	return sendErr
}

// Retirar deja un expediente que no se envió al LROE real fuera de uso, con el motivo, para que no pueda enviarse ni a
// pruebas ni al real. No borra nada: la petición y sus intentos se conservan y la retirada es un hecho más.
func Retirar(root string, expediente *Expediente, momento time.Time, motivo string) error {
	motivo = strings.TrimSpace(motivo)
	switch {
	case motivo == "":
		return fmt.Errorf("falta el motivo de la retirada")
	case expediente.Real != nil:
		return fmt.Errorf("%s ya se envió al LROE real; un envío real no se retira", expediente.carpeta)
	case expediente.Retirado != "":
		return fmt.Errorf("%s ya está retirado: %s", expediente.carpeta, expediente.Retirado)
	}
	path := filepath.Join(root, filepath.FromSlash(expediente.carpeta), retiradaFile)
	if err := archivos.CrearJSON(path, retirada{Momento: momento.Format(time.RFC3339), Motivo: motivo}); err != nil {
		return err
	}
	expediente.Retirado = motivo
	expediente.recalcular()
	return nil
}

func ensayado(e *Expediente) bool { return ensayoValido(e) != nil }

// ensayoValido devuelve el último ensayo en pruebas que autoriza el envío real: respuesta Correcto en cada registro y,
// donde se puede, verificado sin diferencias. Un ensayo posterior sin resultado por registro, o en el que cada registro
// rechazado lo es solo por «Registro duplicado», no le quita validez: lo duplicado ya está en pruebas tal como se
// ensayó. Un registro rechazado por otro motivo, o una verificación con diferencias, en un ensayo posterior sí.
func ensayoValido(e *Expediente) *Intento {
	ensayos := e.ensayos
	if e.Pruebas != nil && (len(ensayos) == 0 || ensayos[len(ensayos)-1] != e.Pruebas) {
		ensayos = append(slices.Clip(ensayos), e.Pruebas)
	}
	for i := len(ensayos) - 1; i >= 0; i-- {
		ensayo := ensayos[i]
		if ensayoCorrecto(e, ensayo) {
			return ensayo
		}
		if !soloDuplicados(ensayo) {
			return nil
		}
	}
	return nil
}

func ensayoCorrecto(e *Expediente, ensayo *Intento) bool {
	if estado(ensayo.Tipo) != "enviado" || len(ensayo.Registros) != len(e.Registros) {
		return false
	}
	esperados := make(map[string]bool, len(e.Registros))
	for _, registro := range e.Registros {
		esperados[registro.Clave] = true
	}
	for _, registro := range ensayo.Registros {
		if registro.Estado != "Correcto" || !esperados[registro.ID] {
			return false
		}
		delete(esperados, registro.ID)
	}
	return !verificableExpediente(e) || (ensayo.Verificacion != nil && len(ensayo.Verificacion.Discrepancias) == 0)
}

func soloDuplicados(ensayo *Intento) bool {
	if ensayo.Verificacion != nil && len(ensayo.Verificacion.Discrepancias) > 0 {
		return false
	}
	for _, registro := range ensayo.Registros {
		if registro.Estado != "Correcto" && registro.Codigo != codigoDuplicado {
			return false
		}
	}
	return true
}

func estado(tipo string) string {
	switch strings.ToLower(strings.ReplaceAll(tipo, " ", "")) {
	case "correcto":
		return "enviado"
	case "parcialmentecorrecto":
		return "parcial"
	}
	return "rechazado"
}

// Resumen describe un intento en una línea para la terminal o el panel.
func (i *Intento) Resumen(registros []Registro) string {
	if i == nil {
		return "sin enviar"
	}
	parts := []string{i.Tipo}
	if i.Tipo == tipoSinRespuesta {
		parts[0] = "Sin respuesta"
	}
	if i.Codigo != "" || i.Mensaje != "" {
		parts = append(parts, strings.TrimSpace(i.Codigo+" "+i.Mensaje))
	}
	titles := map[string]string{}
	for _, item := range registros {
		titles[item.Clave] = item.Titulo
	}
	var titulos, motivos []string
	for _, item := range i.Registros {
		if item.Estado != "Correcto" {
			title := titles[item.ID]
			if title == "" {
				title = item.ID
			}
			titulos = append(titulos, title)
			motivos = append(motivos, strings.TrimSpace(item.Estado+" "+item.Codigo+" "+item.Descripcion))
		}
	}
	return strings.Join(append([]string{strings.Join(parts, " · ")}, agrupar(titulos, motivos, "anotaciones")...), "; ")
}

// agrupar junta los elementos con el mismo motivo: hasta tres se nombran uno a uno y a partir de ahí se cuentan, para
// que un error repetido en cada anotación no ocupe una línea por anotación.
func agrupar(nombres, motivos []string, que string) []string {
	var orden []string
	porMotivo := map[string][]string{}
	for i, motivo := range motivos {
		if _, ok := porMotivo[motivo]; !ok {
			orden = append(orden, motivo)
		}
		porMotivo[motivo] = append(porMotivo[motivo], nombres[i])
	}
	var lines []string
	for _, motivo := range orden {
		if len(porMotivo[motivo]) > 3 {
			lines = append(lines, fmt.Sprintf("%d %s: %s", len(porMotivo[motivo]), que, motivo))
			continue
		}
		for _, nombre := range porMotivo[motivo] {
			lines = append(lines, nombre+": "+motivo)
		}
	}
	return lines
}

// Marshal deja la ficha como la escribe el expediente, para servirla sin releerla.
func (e *Expediente) Marshal() []byte { return jsonorden.Marshal(e) }
