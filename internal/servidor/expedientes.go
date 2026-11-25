package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/revision"
)

type expedientesData struct {
	Criterio           string                   `json:"criterio"`
	CriterioDecisiones string                   `json:"criterio_decisiones"`
	Hoy                string                   `json:"hoy"`
	Avisos             []string                 `json:"avisos"`
	Expedientes        []expedientes.Expediente `json:"expedientes"`
}

type vatYearFile struct {
	Ejercicio  int `json:"ejercicio"`
	Trimestres []struct {
		Trimestre   string             `json:"trimestre"`
		Estado      string             `json:"estado"`
		Declaracion *string            `json:"declaracion"`
		Resultado   *string            `json:"resultado_303"`
		Simulacion  modelos.Simulacion `json:"simulacion_303"`
	} `json:"trimestres"`
	Anual struct {
		Declaracion *string            `json:"declaracion_390"`
		Resultado   *string            `json:"resultado_390"`
		Simulacion  modelos.Simulacion `json:"simulacion_390"`
	} `json:"anual"`
}

// loadExpedientes compone un expediente por vencimiento con lo que el iva.json de cada ejercicio sabe del periodo.
func loadExpedientes(root, hoy string) (expedientesData, error) {
	data := expedientesData{Criterio: expedientes.Criterio, CriterioDecisiones: expedientes.CriterioDecisiones, Hoy: hoy, Avisos: []string{},
		Expedientes: []expedientes.Expediente{}}
	calendar, err := loadCalendar(root, hoy)
	if err != nil {
		return data, err
	}
	data.Avisos = calendar.Avisos
	periods, err := recomposedPeriods(root)
	if err != nil {
		return data, err
	}
	decisions, err := readDecisions(root)
	if err != nil {
		return data, err
	}
	data.Expedientes = expedientes.Componer(calendar.Vencimientos, periods)
	if err := aplicarVersionesDeclaracion(root, &data); err != nil {
		return data, err
	}
	data.Expedientes = expedientes.Aplicar(data.Expedientes, decisions.Decisiones)
	return data, nil
}

func readDecisions(root string) (expedientes.Archivo, error) {
	file := expedientes.Archivo{Version: 1, Criterio: expedientes.CriterioDecisiones, Decisiones: []expedientes.Decision{}}
	err := readJSON(root, expedientes.Ruta, &file)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if file.Decisiones == nil {
		file.Decisiones = []expedientes.Decision{}
	}
	return file, err
}

// serveDecide registra la decisión del titular sobre un expediente en asistencia/expedientes.json y devuelve el
// expediente actualizado.
func serveDecide(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Decidir requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede decidir sobre un expediente")
		return
	}
	var request expedientes.Peticion
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	file, err := readDecisions(root)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	today := now().Format(time.DateOnly)
	data, err := loadExpedientes(root, today)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	item := findExpediente(data.Expedientes, request.Modelo, request.Ejercicio, request.Periodo)
	if item == nil {
		reply(w, http.StatusNotFound, "Ese expediente no está en el calendario")
		return
	}
	request.ResultadoLibro = item.ResultadoLibro
	file.Decisiones, err = expedientes.Registrar(file.Decisiones, request, today)
	if err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := writeDecisions(root, file); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := recalcularTrasConfirmar390(root, request.Modelo); err != nil {
		reply(w, http.StatusInternalServerError, "La decisión se guardó, pero no se pudo recalcular el IVA del ejercicio siguiente: "+err.Error())
		return
	}
	if data, err = loadExpedientes(root, today); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range data.Expedientes {
		if item.Modelo == request.Modelo && item.Ejercicio == request.Ejercicio && item.Periodo == request.Periodo {
			writeJSON(w, http.StatusOK, item)
			return
		}
	}
	reply(w, http.StatusInternalServerError, "La decisión se guardó pero el expediente ya no aparece en el calendario")
}

func findExpediente(items []expedientes.Expediente, modelo string, ejercicio int, periodo string) *expedientes.Expediente {
	for i := range items {
		if items[i].Modelo == modelo && items[i].Ejercicio == ejercicio && items[i].Periodo == periodo {
			return &items[i]
		}
	}
	return nil
}

func writeDecisions(root string, file expedientes.Archivo) error {
	file.Version, file.Criterio = 1, expedientes.CriterioDecisiones
	return archivos.WriteJSON(filepath.Join(root, filepath.FromSlash(expedientes.Ruta)), file, 0o644)
}

type expedienteEnBloque struct {
	Modelo    string `json:"modelo"`
	Ejercicio int    `json:"ejercicio"`
	Periodo   string `json:"periodo"`
}

type peticionDecisionEnBloque struct {
	Expedientes []expedienteEnBloque `json:"expedientes"`
	Estado      string               `json:"estado"`
	Nota        string               `json:"nota"`
}

type omisionEnBloque struct {
	Clave  string `json:"clave"`
	Motivo string `json:"motivo"`
}

type respuestaDecisionEnBloque struct {
	Decididos   int                      `json:"decididos"`
	Omitidos    []omisionEnBloque        `json:"omitidos"`
	Expedientes []expedientes.Expediente `json:"expedientes"`
}

func serveDecideBlock(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Decidir en bloque requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede decidir sobre expedientes")
		return
	}
	var request peticionDecisionEnBloque
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if len(request.Expedientes) == 0 {
		reply(w, http.StatusBadRequest, "El bloque no contiene expedientes")
		return
	}
	for _, ref := range request.Expedientes {
		peticion := expedientes.Peticion{Modelo: ref.Modelo, Ejercicio: ref.Ejercicio, Periodo: ref.Periodo, Estado: request.Estado, Nota: request.Nota}
		if err := peticion.Validar(); err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	file, err := readDecisions(root)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	today := now().Format(time.DateOnly)
	data, err := loadExpedientes(root, today)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := respuestaDecisionEnBloque{Omitidos: []omisionEnBloque{}, Expedientes: []expedientes.Expediente{}}
	var decided []expedienteEnBloque
	seen := map[expedienteEnBloque]bool{}
	for _, ref := range request.Expedientes {
		if seen[ref] {
			continue
		}
		seen[ref] = true
		key := fmt.Sprintf("%s|%d|%s", ref.Modelo, ref.Ejercicio, ref.Periodo)
		item := findExpediente(data.Expedientes, ref.Modelo, ref.Ejercicio, ref.Periodo)
		switch {
		case item == nil:
			response.Omitidos = append(response.Omitidos, omisionEnBloque{key, "no está en el calendario"})
			continue
		case request.Estado == "cerrado" && item.Estado == "cerrado":
			response.Omitidos = append(response.Omitidos, omisionEnBloque{key, "ya está cerrado"})
			continue
		}
		file.Decisiones, err = expedientes.Registrar(file.Decisiones, expedientes.Peticion{Modelo: ref.Modelo, Ejercicio: ref.Ejercicio,
			Periodo: ref.Periodo, Estado: request.Estado, Nota: request.Nota, ResultadoLibro: item.ResultadoLibro}, today)
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		decided = append(decided, ref)
	}
	if len(decided) > 0 {
		if err := writeDecisions(root, file); err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		modelos := make([]string, 0, len(decided))
		for _, ref := range decided {
			modelos = append(modelos, ref.Modelo)
		}
		if err := recalcularTrasConfirmar390(root, modelos...); err != nil {
			reply(w, http.StatusInternalServerError, fmt.Sprintf("Las %d decisiones se guardaron, pero no se pudo recalcular el IVA del ejercicio siguiente: %v", len(decided), err))
			return
		}
		if data, err = loadExpedientes(root, today); err != nil {
			reply(w, http.StatusInternalServerError, fmt.Sprintf("Las %d decisiones se guardaron, pero no se pudo recomponer la lista de expedientes: %v", len(decided), err))
			return
		}
		for _, ref := range decided {
			if item := findExpediente(data.Expedientes, ref.Modelo, ref.Ejercicio, ref.Periodo); item != nil {
				response.Expedientes = append(response.Expedientes, *item)
			}
		}
	}
	response.Decididos = len(decided)
	writeJSON(w, http.StatusOK, response)
}

// cierresVigentes son los expedientes cerrados por el titular cuyo cierre sigue valiendo con el libro de ahora.
func cierresVigentes(root, hoy string) ([]revision.Cierre, error) {
	data, err := loadExpedientes(root, hoy)
	if err != nil {
		return nil, err
	}
	var result []revision.Cierre
	for _, item := range data.Expedientes {
		if item.Estado == "cerrado" {
			result = append(result, revision.Cierre{Modelo: item.Modelo, Ejercicio: item.Ejercicio, Periodo: item.Periodo})
		}
	}
	return result, nil
}

// expedientesConfirmados son los que el titular cerró, esté o no vigente el cierre: confirman que se presentaron.
func expedientesConfirmados(root string) ([]revision.Cierre, error) {
	file, err := readDecisions(root)
	if err != nil {
		return nil, err
	}
	var result []revision.Cierre
	for _, item := range file.Decisiones {
		if item.Estado == "cerrado" {
			result = append(result, revision.Cierre{Modelo: item.Modelo, Ejercicio: item.Ejercicio, Periodo: item.Periodo})
		}
	}
	return result, nil
}

// recalcularTrasConfirmar390 rehace datos/ cuando cambia la decisión sobre un 390: confirmado, su declaración acredita
// el saldo a compensar del primer trimestre siguiente (ADR 0014).
func recalcularTrasConfirmar390(root string, modelos ...string) error {
	for _, modelo := range modelos {
		if modelo == "390" {
			return regenerateData(root)
		}
	}
	return nil
}

func recomposedPeriods(root string) ([]expedientes.Periodo, error) {
	var index indexYears
	if err := archivos.ReadJSON(filepath.Join(root, "datos", "indice.json"), &index); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	treatments, err := readTreatments(root)
	if err != nil {
		return nil, err
	}
	accepted := revision.AvisosAceptados(treatments)
	var result []expedientes.Periodo
	for _, year := range index.Ejercicios {
		path := year.Archivos["iva"]
		if path == "" {
			continue
		}
		var vat vatYearFile
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(path)), &vat); err != nil {
			return nil, err
		}
		for _, quarter := range vat.Trimestres {
			result = append(result, period("303", year.Ejercicio, quarter.Trimestre, quarter.Estado, quarter.Declaracion, quarter.Resultado, quarter.Simulacion, "36", accepted))
		}
		estado := "sin_303"
		if vat.Anual.Declaracion != nil {
			estado = "cuadra"
			if len(vat.Anual.Simulacion.Diferencias) > 0 {
				estado = "difiere"
			}
		}
		result = append(result, period("390", year.Ejercicio, "ANUAL", estado, vat.Anual.Declaracion, vat.Anual.Resultado, vat.Anual.Simulacion, "110", accepted))
	}
	return result, nil
}

func period(modelo string, ejercicio int, periodo, estado string, declaracion, declarado *string, simulation modelos.Simulacion, resultBox string, accepted func(revision.AvisoPeriodo) bool) expedientes.Periodo {
	item := expedientes.Periodo{Modelo: modelo, Ejercicio: ejercicio, Periodo: periodo, Estado: estado, ResultadoDeclarado: declarado,
		Diferencias: len(simulation.Diferencias)}
	for _, difference := range simulation.Diferencias {
		switch difference.Clase {
		case "sin_dato":
			item.ComparacionesSinDato++
		case "desglose":
			item.DiferenciasDesglose++
		}
	}
	claveperiodo := periodo
	if modelo == "390" {
		claveperiodo = "390"
	}
	if declaracion != nil {
		item.Declaracion = *declaracion
	}
	for _, box := range simulation.Casillas {
		if box.Casilla == resultBox {
			value := box.Importe
			item.ResultadoLibro = &value
		}
	}
	for _, warning := range simulation.Avisos {
		if warning.Codigo == "comparacion_pendiente" || warning.Codigo == "diferencia_desglose" {
			continue
		}
		switch warning.Gravedad {
		case "alta":
			item.AvisosAltos++
		case "media":
			item.AvisosMedios++
		}
		if !revision.EntraEnCola(warning) {
			continue
		}
		if accepted(revision.AvisoPeriodo{Ejercicio: ejercicio, Periodo: claveperiodo, Modelo: modelo, Aviso: warning}) {
			item.AvisosAceptados++
			continue
		}
		item.AvisosPendientes++
		if warning.Codigo == "casilla_difiere" && warning.Impacto != "sin_determinar" {
			item.DiferenciasPendientes++
		}
	}
	return item
}

func serveExpedientes(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "Los expedientes solo se consultan con GET")
		return
	}
	data, err := loadExpedientes(root, now().Format(time.DateOnly))
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func aplicarVersionesDeclaracion(raiz string, data *expedientesData) error {
	claves, err := expedientedeclaracion.ListarClaves(raiz)
	if err != nil {
		return err
	}
	for _, clave := range claves {
		var actual *expedientes.Instantanea
		if clave.Modelo != "349" {
			calculo, _, err := instantaneaDeclaracion(raiz, clave, Identidad349{NIF: clave.NIF})
			if err == nil {
				actual = &calculo
			} else {
				data.Avisos = append(data.Avisos, "No se pudo actualizar el cálculo de "+clave.Modelo+" "+clave.Periodo+": "+err.Error())
			}
		}
		detalle, err := expedientedeclaracion.Leer(raiz, clave, actual)
		if err != nil {
			return err
		}
		if len(detalle.Versiones) == 0 {
			continue
		}
		elegida := detalle.Versiones[len(detalle.Versiones)-1]
		if detalle.VigenteID != "" {
			for _, v := range detalle.Versiones {
				if v.Version.ID == detalle.VigenteID {
					elegida = v
					break
				}
			}
		}
		indice := -1
		for i, e := range data.Expedientes {
			if e.Modelo == clave.Modelo && e.Ejercicio == clave.Ejercicio && e.Periodo == clave.Periodo {
				indice = i
				break
			}
		}
		if indice < 0 {
			data.Expedientes = append(data.Expedientes, expedientes.Expediente{Modelo: clave.Modelo, Nombre: "Modelo " + clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo})
			indice = len(data.Expedientes) - 1
		}
		e := &data.Expedientes[indice]
		e.VersionID = elegida.Version.ID
		e.VersionVigenteID = detalle.VigenteID
		e.Pago = &elegida.Estado.Pago
		e.ActualDifiere = elegida.Estado.ActualDifiere
		estadoAnterior := e.Estado
		e.Estado = elegida.Estado.Estado
		switch e.Estado {
		case "verificado":
			e.Siguiente = "Presentación contrastada con la versión aceptada"
		case "presentado_pendiente":
			e.Siguiente = "Presentación conservada con comprobaciones pendientes"
		case "en_preparacion":
			e.Siguiente = "La versión aceptada conserva limitaciones pendientes"
		default:
			e.Siguiente = "Versión aceptada; preparar el documento y registrar la presentación"
		}
		if elegida.Estado.Presentacion != nil {
			h := elegida.Estado.Presentacion
			if h.Declaracion != nil {
				e.Declaracion = h.Declaracion.Ruta
			}
			if h.Justificante != nil {
				e.Justificante = h.Justificante.Ruta
				if h.Justificante.Observado != nil {
					e.Registro = h.Justificante.Observado.Registro
					e.FechaPresentacion = h.Justificante.Observado.FechaPresentacion
				}
			}
			resultado := "36"
			if clave.Modelo == "390" {
				resultado = "110"
			}
			if clave.Modelo == "349" {
				resultado = "total"
			}
			e.ResultadoDeclarado = nil
			if h.Declaracion != nil && h.Declaracion.Observado != nil {
				if valor, ok := h.Declaracion.Observado.Cifras[resultado]; ok {
					e.ResultadoDeclarado = &valor
				}
			}
		}
		if elegida.Estado.Presentacion == nil && (estadoAnterior == "presentado" || estadoAnterior == "presentado_difiere") {
			e.Estado = estadoAnterior
			e.Siguiente = "Presentación del catálogo pendiente de contraste; " + e.Siguiente
		}
		for _, v := range detalle.Versiones {
			if v.Version.CorrigeVersionID != "" && v.Version.CorrigeVersionID == detalle.VigenteID && !v.Estado.Efectiva && (v.Estado.Resolucion == nil || v.Estado.Resolucion.Resultado != "rechazada") {
				e.CorreccionPendiente = true
			}
		}
		if e.CorreccionPendiente {
			e.Siguiente += "; hay una corrección pendiente, se mantiene la presentación efectiva anterior"
		}
		if e.ActualDifiere {
			e.Siguiente += "; el cálculo actual difiere de esta versión"
		}
		if clave.Modelo == "349" {
			e.Siguiente += "; consulta la ficha para contrastar la preparación con los datos actuales"
		}
	}
	return nil
}

func declaracion349Verificada(raiz string, periodo intracomunitarias.Periodo) (bool, error) {
	claves, err := expedientedeclaracion.ListarClaves(raiz)
	if err != nil {
		return false, err
	}
	for _, clave := range claves {
		if clave.Modelo != "349" || clave.Ejercicio != periodo.Ejercicio || clave.Periodo != periodo.Codigo {
			continue
		}
		detalle, err := expedientedeclaracion.Leer(raiz, clave, nil)
		if err != nil {
			return false, err
		}
		if detalle.VigenteID != "" {
			return true, nil
		}
	}
	return false, nil
}
