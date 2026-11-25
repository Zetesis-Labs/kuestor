package servidor

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/estructurar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

type prepareRequest struct {
	Subcapitulo           string                      `json:"subcapitulo"`
	Campos                map[string]string           `json:"campos"`
	Tipo                  string                      `json:"tipo"`
	Nombre                string                      `json:"nombre"`
	Operacion             string                      `json:"operacion"`
	Regla                 string                      `json:"regla"`
	Hasta                 string                      `json:"hasta"`
	Ejercicio             string                      `json:"ejercicio"`
	Clave                 string                      `json:"clave"`
	Nota                  string                      `json:"nota"`
	Huella                string                      `json:"huella"`
	Importe               string                      `json:"importe"`
	FechaRecepcionDestino string                      `json:"fecha_recepcion_destino"`
	OperacionLote         string                      `json:"operacion_lote"`
	Seleccion             []lroeapi.SeleccionLote     `json:"seleccion"`
	Gasto                 *lroe.GastoSinFactura       `json:"gasto"`
	Descripcion           string                      `json:"descripcion"`
	Justificantes         []lroeapi.DocumentoRecibido `json:"justificantes"`
}

type prepareResult struct {
	Carpeta     string             `json:"carpeta"`
	Ejercicio   string             `json:"ejercicio"`
	Operacion   string             `json:"operacion"`
	Subcapitulo string             `json:"subcapitulo"`
	Esquema     string             `json:"esquema"`
	Registros   []lroeapi.Registro `json:"registros"`
}

type preparedAdjustments struct {
	Semilla      prepareResult `json:"semilla"`
	Modificacion prepareResult `json:"modificacion"`
}

type adjustmentRequest struct {
	Clave          string             `json:"clave"`
	Lineas         []lroe.AjusteLinea `json:"lineas"`
	Nota           string             `json:"nota"`
	FechaRecepcion *string            `json:"fecha_recepcion"`
	FechaOperacion *string            `json:"fecha_operacion"`
	Correccion     *bool              `json:"correccion"`
	ImporteTotal   *string            `json:"importe_total"`
}

type sendRequest struct {
	Carpeta    string `json:"carpeta"`
	Pruebas    bool   `json:"pruebas"`
	Contrasena string `json:"contrasena"`
}

type sendResult struct {
	Estado         string `json:"estado"`
	Resumen        string `json:"resumen"`
	Verificacion   string `json:"verificacion"`
	Sincronizacion string `json:"sincronizacion"`
	Importacion    string `json:"importacion"`
}

func resultado(e *lroeapi.Expediente) prepareResult {
	return prepareResult{Carpeta: e.Carpeta(), Ejercicio: e.Ejercicio, Operacion: e.Operacion, Subcapitulo: e.Subcapitulo, Esquema: e.Esquema,
		Registros: e.Registros}
}

var ejercicioRuta = regexp.MustCompile(`^\d{4}$`)

// serveLroeAdjustments da las facturas del 2.1 de un ejercicio con sus ajustes frente a la última consulta (GET) o
// guarda lo que el titular decide de una de ellas (POST), en asistencia/lroe-gastos-<año>.json.
func serveLroeAdjustments(w http.ResponseWriter, r *http.Request, root, ejercicio string) {
	if !ejercicioRuta.MatchString(ejercicio) {
		reply(w, http.StatusBadRequest, "El ejercicio son cuatro cifras")
		return
	}
	switch r.Method {
	case http.MethodGet:
		revision, err := lroeapi.RevisarAjustes(root, ejercicio)
		if err != nil {
			reply(w, http.StatusConflict, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, revision)
	case http.MethodPost:
		if !fromPanel(r) {
			reply(w, http.StatusForbidden, "Solo el panel puede guardar ajustes")
			return
		}
		var request adjustmentRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&request); err != nil {
			reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
			return
		}
		var fechas []lroe.AjusteFechas
		if request.FechaRecepcion != nil || request.FechaOperacion != nil {
			f := lroe.AjusteFechas{Operacion: request.FechaOperacion}
			if request.FechaRecepcion != nil {
				if strings.TrimSpace(*request.FechaRecepcion) == "" {
					reply(w, http.StatusBadRequest, "La fecha de recepción es obligatoria")
					return
				}
				f.Recepcion = *request.FechaRecepcion
			}
			fechas = append(fechas, f)
		}
		factura, err := lroeapi.GuardarAjusteConImportes(root, ejercicio, request.Clave, request.Lineas, request.Nota, lroe.AjusteImportes{Correccion: request.Correccion, ImporteTotal: request.ImporteTotal}, fechas...)
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, factura)
	default:
		reply(w, http.StatusMethodNotAllowed, "Los ajustes se leen con GET y se guardan con POST")
	}
}

// prepareAdjustments forma con los ajustes pendientes del 2.1 de un ejercicio la semilla de pruebas y la
// modificación, a nombre del titular del certificado, sin enviarlas.
func prepareAdjustments(w http.ResponseWriter, root, dir string, request prepareRequest, config lroeConfig, now func() time.Time) {
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado: el expediente va a nombre de su titular")
		return
	}
	semilla, modificacion, err := lroeapi.PrepararAjustes(root, now(), request.Nombre, holder.Obligado, request.Ejercicio)
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "ya existe ") {
			status = http.StatusConflict
		}
		reply(w, status, err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, preparedAdjustments{Semilla: resultado(semilla), Modificacion: resultado(modificacion)})
}

// serveLroePrepare forma un expediente de alta o modificación con las esperadas pendientes, o con los ajustes
// pendientes del 2.1 si el tipo es «ajustes», y lo deja validado en originales/lroe/envios/, sin enviarlo.
func serveLroePrepare(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Preparar requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede preparar expedientes")
		return
	}
	var request prepareRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	dir, err := config.dir()
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if request.Tipo == "bien" {
		prepareBien(w, root, dir, request, config, now)
		return
	}
	if request.Tipo == "lote" || request.Tipo == "anulacion_2_2" || request.Tipo == "traslado_2_1" {
		prepareR02(w, root, dir, request, config, now)
		return
	}
	if request.Tipo == "ajustes" {
		prepareAdjustments(w, root, dir, request, config, now)
		return
	}
	if request.Tipo == "modificacion_2_2" {
		prepareModification22(w, root, dir, request, config, now)
		return
	}
	if request.Tipo == "anulacion_2_1" {
		prepareCancellation(w, root, dir, request, config, now)
		return
	}
	if request.Tipo == "sin_factura" {
		prepareGastoPuntual(w, root, dir, request, config, now)
		return
	}
	today := now()
	compared, err := lroeapi.Comparadas(root, today.Format(time.DateOnly))
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	var file tratamientos.Archivo
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(RutaTratamientos)), &file); err != nil && !errors.Is(err, os.ErrNotExist) {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	expediente, err := lroeapi.PrepararPendientes(root, dir, today, compared, lroeapi.OpcionesPreparar{Nombre: request.Nombre,
		Operacion: request.Operacion, Regla: request.Regla, Hasta: request.Hasta, Ejercicio: request.Ejercicio,
		Aceptadas: tratamientos.FaltasAceptadas(file.Tratamientos, compared)})
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "ya existe ") {
			status = http.StatusConflict
		}
		reply(w, status, err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resultado(expediente))
}

// serveLroeRecord da un expediente de escritura con sus envíos, verificaciones y retirada aplicados, que su ficha sola
// no recoge porque cada hecho es un fichero aparte.
func serveLroeRecord(w http.ResponseWriter, r *http.Request, root, nombre string) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "El expediente se lee con GET")
		return
	}
	expediente, err := lroeapi.LeerExpediente(root, lroeapi.CarpetaEnvios+"/"+nombre)
	if err != nil {
		reply(w, http.StatusNotFound, "No hay expediente "+nombre)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		*lroeapi.Expediente
		Reintentables []string `json:"reintentables"`
		BloqueoReal   string   `json:"bloqueo_real,omitempty"`
	}{expediente, expediente.Reintentables(), lroeapi.BloqueoReal(root, expediente)})
}

// serveLroeSend manda un expediente al entorno de pruebas o al LROE real con la contraseña recibida, que no se
// guarda. Tras un envío real aceptado consulta el LROE e importa, como «lroe enviar» desde la terminal.
func serveLroeSend(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Enviar requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede enviar expedientes")
		return
	}
	var request sendRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if request.Contrasena == "" {
		reply(w, http.StatusBadRequest, "Falta la contraseña del certificado")
		return
	}
	expediente, err := lroeapi.LeerExpediente(root, request.Carpeta)
	if err != nil {
		reply(w, http.StatusNotFound, err.Error())
		return
	}
	if !request.Pruebas && expediente.Real != nil {
		mensaje := "El expediente ya se envió al LROE real el " + expediente.Real.Momento + "; no se puede reenviar"
		if expediente.Real.Tipo == "SinRespuesta" {
			mensaje += ". Usa Consultar resultado para contrastarlo con el libro; no prepares otro envío a ciegas"
		}
		reply(w, http.StatusConflict, mensaje)
		return
	}
	if expediente.Estado == "retirado" {
		reply(w, http.StatusConflict, "El expediente está retirado: "+expediente.Retirado)
		return
	}
	if !request.Pruebas && expediente.SoloPruebas {
		reply(w, http.StatusConflict, "El expediente es una semilla para el entorno de pruebas y nunca va al LROE real")
		return
	}
	if !request.Pruebas {
		if err := lroeapi.ComprobarActuacionesPrevias(root, expediente); err != nil {
			reply(w, http.StatusConflict, err.Error())
			return
		}
		if bloqueo := lroeapi.BloqueoReal(root, expediente); bloqueo != "" {
			reply(w, http.StatusConflict, bloqueo)
			return
		}
	}
	dir, err := config.dir()
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado")
		return
	}
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación o un envío en marcha")
		return
	}
	defer importing.Unlock()
	url := lroeapi.Presentacion
	if request.Pruebas {
		url = lroeapi.PresentacionPruebas
	}
	send, err := config.connectTo(dir, request.Contrasena, url)
	if err != nil {
		reply(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !request.Pruebas {
		consult, err := config.connectTo(dir, request.Contrasena, config.destinoConsulta())
		if err == nil {
			err = lroeapi.ComprobarVigentes(root, expediente, consult)
		}
		if err == nil && expediente.TrasladoOrigen != "" {
			err = lroeapi.ComprobarTrasladoDestino(root, expediente, consult)
		}
		if err == nil && expediente.TrasladoDestino != "" {
			err = lroeapi.ComprobarTrasladoOrigen(root, expediente, consult)
		}
		if err != nil {
			reply(w, http.StatusConflict, "No se envía: "+err.Error())
			return
		}
	}
	moment := now()
	sendErr := lroeapi.Enviar(root, expediente, moment, send, request.Pruebas)
	attempt := expediente.Real
	if request.Pruebas {
		attempt = expediente.Pruebas
	}
	result := sendResult{Estado: expediente.Estado, Resumen: attempt.Resumen(expediente.Registros)}
	if errors.Is(sendErr, lroeapi.ErrSinRespuesta) {
		if err := config.regenerar(root); err != nil {
			log.Printf("regenerar tras un envío sin respuesta: %v", err)
		}
		if request.Pruebas {
			reply(w, http.StatusGatewayTimeout, "El entorno de pruebas de Batuz no ha contestado en 2 minutos. No ha cambiado nada en el LROE real: vuelve a probar más tarde.")
		} else {
			reply(w, http.StatusGatewayTimeout, "El LROE real no ha contestado en 2 minutos y no se sabe si llegó a registrar el envío. No lo reenvíes: usa Consultar resultado en el expediente para contrastarlo con el libro y conservar la evidencia.")
		}
		return
	}
	if sendErr != nil {
		if err := config.regenerar(root); err != nil {
			log.Printf("regenerar tras un envío fallido: %v", err)
		}
		reply(w, http.StatusBadGateway, result.Resumen+"\n"+sendErr.Error())
		return
	}
	if request.Pruebas {
		consult, err := config.connectTo(dir, request.Contrasena, lroeapi.ConsultaPruebas)
		if err == nil {
			err = lroeapi.VerificarEnPruebas(root, expediente, moment, consult)
		}
		if err != nil {
			result.Verificacion = "no se pudo verificar en pruebas: " + err.Error()
		} else {
			result.Verificacion = expediente.Pruebas.Verificacion.Resumen()
		}
	}
	if request.Pruebas || expediente.Estado == "rechazado" {
		if err := config.regenerar(root); err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
		return
	}
	consult, err := config.connectTo(dir, request.Contrasena, config.destinoConsulta())
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	years, err := lroeapi.Ejercicios(root, moment)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !slices.Contains(years, expediente.Ejercicio) {
		years = append(years, expediente.Ejercicio)
		slices.Sort(years)
	}
	message, written, err := lroeapi.SincronizarEn(root, now(), *holder, years, consult, config.destinoConsulta())
	if err != nil {
		if regenErr := config.regenerar(root); regenErr != nil {
			log.Printf("regenerar tras fallar la consulta posterior al envío: %v", regenErr)
		}
		reply(w, http.StatusBadGateway, "El envío al LROE se registró ("+result.Resumen+") pero la consulta posterior falló: "+err.Error())
		return
	}
	result.Sincronizacion = message
	if err := lroeapi.VerificarEnReal(root, expediente, moment); err != nil {
		result.Verificacion = "no se pudo verificar: " + err.Error()
	} else {
		result.Verificacion = expediente.Real.Verificacion.Resumen()
	}
	if written {
		summary, err := config.run(root)
		if err != nil {
			reply(w, http.StatusInternalServerError, result.Resumen+"\n"+message+"\n"+err.Error())
			return
		}
		result.Importacion = strings.TrimSpace(summary)
	} else if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// serveLroeWithdraw deja fuera de uso un expediente que no se envió al LROE real, con el motivo, como «kuestor lroe
// retirar». No borra nada: la retirada es un hecho más del expediente.
func serveLroeWithdraw(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Retirar requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede retirar expedientes")
		return
	}
	var request struct {
		Carpeta string `json:"carpeta"`
		Motivo  string `json:"motivo"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación o un envío en marcha")
		return
	}
	defer importing.Unlock()
	expediente, err := lroeapi.LeerExpediente(root, request.Carpeta)
	if err != nil {
		reply(w, http.StatusNotFound, err.Error())
		return
	}
	retirable := strings.TrimSpace(request.Motivo) != "" && expediente.Real == nil && expediente.Retirado == ""
	if err := lroeapi.Retirar(root, expediente, now(), request.Motivo); err != nil {
		if retirable {
			reply(w, http.StatusInternalServerError, "No se pudo dejar constancia de la retirada; el expediente sigue en uso: "+err.Error())
			return
		}
		reply(w, http.StatusConflict, err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "El expediente se retiró, pero no se pudo actualizar el libro: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Carpeta  string `json:"carpeta"`
		Estado   string `json:"estado"`
		Retirado string `json:"retirado"`
	}{expediente.Carpeta(), expediente.Estado, expediente.Retirado})
}

func regenerateData(root string) error {
	products, err := estructurar.Build(root)
	if err != nil {
		return err
	}
	return estructurar.Write(root, products)
}
