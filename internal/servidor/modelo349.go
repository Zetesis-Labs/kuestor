package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/vies"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

const rutaModelo349 = "asistencia/modelo349.json"

type contacto349 struct {
	Telefono string `json:"telefono"`
	Contacto string `json:"contacto"`
}

type clasificacion349 struct {
	Datos          intracomunitarias.Clasificacion `json:"datos"`
	HuellaRegistro string                          `json:"huella_registro"`
}

type descarte349 struct {
	RegistroID     string `json:"registro_id"`
	HuellaRegistro string `json:"huella_registro"`
	Nota           string `json:"nota"`
	Momento        string `json:"momento"`
}

type archivo349 struct {
	DatosModelo     map[string]intracomunitarias.DatosModelo `json:"datos_modelo,omitempty"`
	ConsultasVIES   []vies.Resultado                         `json:"consultas_vies,omitempty"`
	RevisionesROI   map[string]revisionROI                   `json:"revisiones_roi,omitempty"`
	Version         int                                      `json:"version"`
	Periodos        map[string]intracomunitarias.Periodo     `json:"periodos"`
	Clasificaciones map[string]clasificacion349              `json:"clasificaciones"`
	Declarante      contacto349                              `json:"declarante"`
	Descartes       []descarte349                            `json:"descartes"`
}

type peticion349 struct {
	DatosModelo              *intracomunitarias.DatosModelo              `json:"datos_modelo,omitempty"`
	Formato                  string                                      `json:"formato,omitempty"`
	RevisionROI              *revisionROI                                `json:"revision_roi,omitempty"`
	Periodo                  intracomunitarias.Periodo                   `json:"periodo"`
	Clasificaciones          map[string]*intracomunitarias.Clasificacion `json:"clasificaciones"`
	DescartarClasificaciones map[string]string                           `json:"descartar_clasificaciones"`
	Declarante               contacto349                                 `json:"declarante"`
	HuellaLibro              string                                      `json:"huella_libro"`
	HuellaRevision           string                                      `json:"huella_revision"`
}

type incidenciaModelo349 struct {
	Codigo  string `json:"codigo"`
	Campo   string `json:"campo"`
	Mensaje string `json:"mensaje"`
}

type vista349 struct {
	DatosModelo               intracomunitarias.DatosModelo              `json:"datos_modelo"`
	Declaracion               modelo349.Declaracion                      `json:"declaracion"`
	IncidenciasModelo         []incidenciaModelo349                      `json:"incidencias_modelo"`
	PaqueteDisponible         bool                                       `json:"paquete_disponible"`
	PDFDisponible             bool                                       `json:"pdf_disponible"`
	VerificacionesVIES        map[string]vies.Resultado                  `json:"verificaciones_vies"`
	RevisionROI               revisionROI                                `json:"revision_roi"`
	PerfilROI                 *referenciaROI                             `json:"perfil_roi,omitempty"`
	Borrador                  intracomunitarias.Borrador                 `json:"borrador"`
	Clasificaciones           map[string]intracomunitarias.Clasificacion `json:"clasificaciones"`
	Declarante                intracomunitarias.Declarante               `json:"declarante"`
	HuellaLibro               string                                     `json:"huella_libro"`
	HuellaRevision            string                                     `json:"huella_revision"`
	ClasificacionesDesfasadas []string                                   `json:"clasificaciones_desfasadas"`
}

type libro349 struct {
	Filas   []*registros.Lroe
	Huellas map[string]string
	Huella  string
}

func cargarLibro349(raiz string) (libro349, error) {
	libro := libro349{Filas: []*registros.Lroe{}, Huellas: map[string]string{}}
	h := sha256.New()
	directorio := filepath.Join(raiz, "datos", "ejercicios")
	entradas, err := os.ReadDir(directorio)
	if errors.Is(err, os.ErrNotExist) {
		libro.Huella = hex.EncodeToString(h.Sum(nil))
		return libro, nil
	}
	if err != nil {
		return libro349{}, err
	}
	var rutas []string
	for _, entrada := range entradas {
		if !entrada.IsDir() {
			continue
		}
		ruta := filepath.Join(directorio, entrada.Name(), "lroe.json")
		if _, err := os.Stat(ruta); err == nil {
			rutas = append(rutas, ruta)
		} else if !errors.Is(err, os.ErrNotExist) {
			return libro349{}, err
		}
	}
	for _, ruta := range rutas {
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return libro349{}, fmt.Errorf("leer %s: %w", ruta, err)
		}
		h.Write([]byte(filepath.ToSlash(strings.TrimPrefix(ruta, raiz))))
		h.Write([]byte{0})
		h.Write(contenido)
		h.Write([]byte{0})
		var fichero struct {
			Registros []*registros.Lroe `json:"registros"`
		}
		if err := json.Unmarshal(contenido, &fichero); err != nil {
			return libro349{}, fmt.Errorf("interpretar %s: %w", ruta, err)
		}
		for _, fila := range fichero.Registros {
			if fila == nil || fila.ID == "" {
				return libro349{}, fmt.Errorf("anotación sin identidad en %s", ruta)
			}
			if _, repetida := libro.Huellas[fila.ID]; repetida {
				return libro349{}, fmt.Errorf("anotación duplicada %s en %s", fila.ID, ruta)
			}
			datos := jsonorden.Marshal(fila)
			huella := sha256.Sum256(datos)
			libro.Huellas[fila.ID] = hex.EncodeToString(huella[:])
			libro.Filas = append(libro.Filas, fila)
		}
	}
	libro.Huella = hex.EncodeToString(h.Sum(nil))
	return libro, nil
}

func modelo349Presentado(raiz string, periodo intracomunitarias.Periodo) (bool, error) {
	presentado, err := declaracion349Verificada(raiz, periodo)
	if err != nil || presentado {
		return presentado, err
	}

	ruta := filepath.Join(raiz, "datos", "ejercicios", strconv.Itoa(periodo.Ejercicio), "documentos.json")
	contenido, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var archivo struct {
		Registros []*registros.Document `json:"registros"`
	}
	if err := json.Unmarshal(contenido, &archivo); err != nil {
		return false, fmt.Errorf("interpretar %s: %w", ruta, err)
	}
	for _, documento := range archivo.Registros {
		if documento == nil || documento.ModeloCatalogado == nil || *documento.ModeloCatalogado != "349" ||
			documento.EjercicioCatalogado == nil || *documento.EjercicioCatalogado != periodo.Ejercicio ||
			documento.PeriodoCatalogado == nil || *documento.PeriodoCatalogado != periodo.Codigo {
			continue
		}
		if documento.ClaseDocumental == "justificante" || documento.ClaseDocumental == "justificante_presentacion" ||
			documento.RegistroJustificante != nil && strings.TrimSpace(*documento.RegistroJustificante) != "" ||
			documento.Catalog != nil && documento.RegistroSegunCatalogo != nil && strings.TrimSpace(*documento.RegistroSegunCatalogo) != "" {
			return true, nil
		}
	}
	return false, nil
}

func leerArchivo349(raiz string) (archivo349, error) {
	estado := archivo349{Version: 1, Periodos: map[string]intracomunitarias.Periodo{},
		Clasificaciones: map[string]clasificacion349{}}
	contenido, err := os.ReadFile(filepath.Join(raiz, rutaModelo349))
	if errors.Is(err, os.ErrNotExist) {
		return estado, nil
	}
	if err != nil {
		return archivo349{}, err
	}
	if err := json.Unmarshal(contenido, &estado); err != nil {
		return archivo349{}, err
	}
	if estado.Version != 1 {
		return archivo349{}, fmt.Errorf("versión de decisiones 349 desconocida: %d", estado.Version)
	}
	if estado.Periodos == nil {
		estado.Periodos = map[string]intracomunitarias.Periodo{}
	}
	if estado.Clasificaciones == nil {
		estado.Clasificaciones = map[string]clasificacion349{}
	}
	return estado, nil
}

func guardarArchivo349(raiz string, estado archivo349) error {
	ruta := filepath.Join(raiz, rutaModelo349)
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	archivo, err := os.CreateTemp(filepath.Dir(ruta), ".modelo349-*")
	if err != nil {
		return err
	}
	defer os.Remove(archivo.Name())
	contenido, err := json.MarshalIndent(estado, "", "  ")
	if err == nil {
		_, err = archivo.Write(append(contenido, '\n'))
	}
	if err == nil {
		err = archivo.Sync()
	}
	if cierre := archivo.Close(); err == nil {
		err = cierre
	}
	if err != nil {
		return err
	}
	return os.Rename(archivo.Name(), ruta)
}

func clavePeriodo349(periodo intracomunitarias.Periodo) string {
	return fmt.Sprintf("%d|%s", periodo.Ejercicio, periodo.Codigo)
}

func declarante349(identidad Identidad349, contacto contacto349) intracomunitarias.Declarante {
	return intracomunitarias.Declarante{NIF: identidad.NIF, Nombre: identidad.Nombre,
		Telefono: contacto.Telefono, Contacto: contacto.Contacto}
}

func huellaRevision349(estado archivo349) (string, error) {
	datos, err := json.Marshal(estado)
	if err != nil {
		return "", fmt.Errorf("calcular revisión 349: %w", err)
	}
	huella := sha256.Sum256(datos)
	return hex.EncodeToString(huella[:]), nil
}

func prepararVista349(libro libro349, estado archivo349, periodo intracomunitarias.Periodo, identidad Identidad349,
	revision string) vista349 {
	validas := map[string]intracomunitarias.Clasificacion{}
	desfasadas := []string{}
	for id, decision := range estado.Clasificaciones {
		if libro.Huellas[id] != "" && libro.Huellas[id] == decision.HuellaRegistro {
			validas[id] = decision.Datos
		} else {
			desfasadas = append(desfasadas, id)
		}
	}
	slices.Sort(desfasadas)
	extra := estado.DatosModelo[clavePeriodo349(periodo)]
	if extra.Operaciones == nil {
		extra.Operaciones = []intracomunitarias.OperacionAdicional{}
	}
	if extra.Rectificaciones == nil {
		extra.Rectificaciones = []intracomunitarias.RectificacionAdicional{}
	}
	periodoPreparacion := periodo
	if extra.Sustitutiva {
		periodoPreparacion.DeclaracionNoPresentada = true
	}
	borrador := intracomunitarias.Preparar(libro.Filas, periodoPreparacion, validas)
	borrador.Periodo = periodo
	for _, id := range desfasadas {
		borrador.Avisos = append(borrador.Avisos, intracomunitarias.Aviso{Codigo: "clasificacion_desfasada", RegistroID: id,
			Mensaje: "Una clasificación guardada quedó desfasada tras cambiar o desaparecer su anotación; revísala o descártala con una nota.", Bloquea: true})
		borrador.Bloqueado = true
	}
	declaracion, avisos := intracomunitarias.PrepararModelo(borrador, declarante349(identidad, estado.Declarante), extra)
	borrador.Avisos = avisos
	borrador.Bloqueado = slices.ContainsFunc(avisos, func(a intracomunitarias.Aviso) bool { return a.Bloquea })
	incidencias := []incidenciaModelo349{}
	for _, i := range modelo349.Validar(declaracion) {
		incidencias = append(incidencias, incidenciaModelo349{Codigo: i.Codigo, Campo: i.Campo, Mensaje: i.Mensaje})
	}
	_, plantillaErr := plantillaPDF349()
	return vista349{Borrador: borrador, DatosModelo: extra, Declaracion: declaracion, IncidenciasModelo: incidencias, PaqueteDisponible: periodo.Ejercicio == 2026, PDFDisponible: periodo.Ejercicio == 2026 && plantillaErr == nil,
		Clasificaciones: validas, Declarante: declarante349(identidad, estado.Declarante),
		HuellaLibro: libro.Huella, HuellaRevision: revision, ClasificacionesDesfasadas: desfasadas}
}

func vista349Actual(raiz string, libro libro349, estado archivo349, periodo intracomunitarias.Periodo,
	identidad Identidad349) (vista349, bool, error) {
	revision, err := huellaRevision349(estado)
	if err != nil {
		return vista349{}, false, err
	}
	vista := prepararVista349(libro, estado, periodo, identidad, revision)
	if err := completarROI349(raiz, estado, &vista); err != nil {
		return vista349{}, false, err
	}
	completarVIES349(estado, &vista)
	presentado, err := modelo349Presentado(raiz, periodo)
	if err != nil {
		return vista349{}, false, err
	}
	if presentado && !vista.DatosModelo.Sustitutiva {
		vista.Borrador.Avisos = append(vista.Borrador.Avisos, intracomunitarias.Aviso{Codigo: "declaracion_ya_presentada",
			Mensaje: "Ya consta un 349 presentado para este período; la rectificación requiere una sustitutiva.", Bloquea: true})
		vista.Borrador.Bloqueado = true
	}
	return vista, presentado, nil
}

func decodificarPeticion349(r *http.Request) (peticion349, error) {
	var peticion peticion349
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&peticion); err != nil {
		return peticion349{}, err
	}
	var sobrante any
	if err := decoder.Decode(&sobrante); !errors.Is(err, io.EOF) {
		return peticion349{}, fmt.Errorf("solo se admite un objeto JSON")
	}
	return peticion, nil
}

func aplicarPeticion349(estado *archivo349, peticion peticion349, libro libro349, instante time.Time) error {
	if peticion.HuellaLibro == "" || peticion.HuellaLibro != libro.Huella {
		return fmt.Errorf("el libro cambió desde que se abrió el formulario")
	}
	revision, err := huellaRevision349(*estado)
	if err != nil {
		return err
	}
	if peticion.HuellaRevision == "" || peticion.HuellaRevision != revision {
		return fmt.Errorf("las decisiones del 349 cambiaron desde que se abrió el formulario")
	}
	if peticion.RevisionROI != nil {
		if err := validarRevisionROI(*peticion.RevisionROI); err != nil {
			return err
		}
		if estado.RevisionesROI == nil {
			estado.RevisionesROI = map[string]revisionROI{}
		}
		estado.RevisionesROI[clavePeriodo349(peticion.Periodo)] = *peticion.RevisionROI
	}
	for id, nota := range peticion.DescartarClasificaciones {
		decision, existe := estado.Clasificaciones[id]
		if _, reemplazada := peticion.Clasificaciones[id]; reemplazada {
			return fmt.Errorf("la anotación %s no puede clasificarse y descartarse a la vez", id)
		}
		if !existe || libro.Huellas[id] == decision.HuellaRegistro || strings.TrimSpace(nota) == "" || len(nota) > 500 {
			return fmt.Errorf("el descarte de %s requiere una decisión desfasada y una nota de hasta 500 caracteres", id)
		}
	}
	for id, nota := range peticion.DescartarClasificaciones {
		decision := estado.Clasificaciones[id]
		estado.Descartes = append(estado.Descartes, descarte349{RegistroID: id, HuellaRegistro: decision.HuellaRegistro,
			Nota: strings.TrimSpace(nota), Momento: instante.UTC().Format(time.RFC3339)})
		delete(estado.Clasificaciones, id)
	}
	for id, clasificacion := range peticion.Clasificaciones {
		huella, existe := libro.Huellas[id]
		if !existe {
			return fmt.Errorf("la anotación %s no figura en el libro actual", id)
		}
		if clasificacion == nil {
			if decision, existe := estado.Clasificaciones[id]; existe && decision.HuellaRegistro != huella {
				return fmt.Errorf("la anotación %s cambió; descarta su clasificación con una nota", id)
			}
			delete(estado.Clasificaciones, id)
		} else {
			estado.Clasificaciones[id] = clasificacion349{Datos: *clasificacion, HuellaRegistro: huella}
		}
	}
	if peticion.DatosModelo != nil && (!datosModelo349Vacios(estado.DatosModelo[clavePeriodo349(peticion.Periodo)]) || !datosModelo349Vacios(*peticion.DatosModelo)) {
		if estado.DatosModelo == nil {
			estado.DatosModelo = map[string]intracomunitarias.DatosModelo{}
		}
		estado.DatosModelo[clavePeriodo349(peticion.Periodo)] = *peticion.DatosModelo
	}
	estado.Periodos[clavePeriodo349(peticion.Periodo)] = peticion.Periodo
	estado.Declarante = peticion.Declarante
	return nil
}

func consultarPeriodo349(r *http.Request) (intracomunitarias.Periodo, error) {
	ejercicio, err := strconv.Atoi(r.URL.Query().Get("ejercicio"))
	if err != nil || ejercicio < 2000 || ejercicio > 9999 {
		return intracomunitarias.Periodo{}, fmt.Errorf("ejercicio 349 inválido")
	}
	codigo := r.URL.Query().Get("periodo")
	if codigo == "" {
		return intracomunitarias.Periodo{}, fmt.Errorf("falta el período 349")
	}
	return intracomunitarias.Periodo{Ejercicio: ejercicio, Codigo: codigo}, nil
}

func servirPost349(w http.ResponseWriter, r *http.Request, raiz string, identidad Identidad349, exportar bool, now func() time.Time) {
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede guardar o exportar el modelo 349")
		return
	}
	peticion, err := decodificarPeticion349(r)
	if err != nil {
		reply(w, http.StatusBadRequest, "Petición 349 inválida: "+err.Error())
		return
	}
	if exportar && len(peticion.DescartarClasificaciones) > 0 {
		reply(w, http.StatusConflict, "Guarda primero los descartes con su nota antes de exportar")
		return
	}
	if !exportar && r.URL.Query().Has("ejercicio") {
		seleccion, err := consultarPeriodo349(r)
		if err != nil || seleccion.Ejercicio != peticion.Periodo.Ejercicio || seleccion.Codigo != peticion.Periodo.Codigo {
			reply(w, http.StatusBadRequest, "El período del cuerpo no coincide con la URL")
			return
		}
	}
	libro, err := cargarLibro349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	estado, err := leerArchivo349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	antes, err := huellaRevision349(estado)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	instante := now()
	if err := aplicarPeticion349(&estado, peticion, libro, instante); err != nil {
		reply(w, http.StatusConflict, err.Error())
		return
	}
	despues, err := huellaRevision349(estado)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	if exportar && antes != despues {
		reply(w, http.StatusConflict, "Guarda primero los cambios antes de descargar el 349")
		return
	}
	vista, presentado, err := vista349Actual(raiz, libro, estado, peticion.Periodo, identidad)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exportar {
		if identidad.NIF == "" || identidad.Nombre == "" {
			reply(w, http.StatusForbidden, "El 349 necesita la identidad activa del obligado")
			return
		}
		if presentado && !vista.DatosModelo.Sustitutiva {
			reply(w, http.StatusConflict, "Ya consta un modelo 349 presentado para este período; la rectificación requiere una sustitutiva")
			return
		}
		datos, tipo, extension, err := exportarVista349(vista, peticion.Formato, instante)
		if err != nil {
			reply(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="modelo-349-%d-%s.%s"`,
			peticion.Periodo.Ejercicio, peticion.Periodo.Codigo, extension))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		w.Write(datos)
		return
	}
	if err := guardarArchivo349(raiz, estado); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, vista)
}

func serveModelo349(w http.ResponseWriter, r *http.Request, raiz string, identidad Identidad349, now func() time.Time) {
	if r.Method == http.MethodPost {
		servirPost349(w, r, raiz, identidad, false, now)
		return
	}
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "El modelo 349 admite GET y POST")
		return
	}
	periodo, err := consultarPeriodo349(r)
	if err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	libro, err := cargarLibro349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	estado, err := leerArchivo349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if guardado, existe := estado.Periodos[clavePeriodo349(periodo)]; existe {
		periodo = guardado
	} else {
		config, err := configuracionfiscal.Leer(raiz)
		if err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		agenda, err := config.Datos.Obligaciones()
		if err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		for _, obligacion := range agenda.Obligaciones {
			if obligacion.Modelo == "349" && obligacion.Periodicidad == "bimestre_truncado" && obligacion.Desde == fmt.Sprintf("%d-%s", periodo.Ejercicio, periodo.Codigo) {
				periodo.BimestreTruncado = true
			}
		}
	}
	vista, _, err := vista349Actual(raiz, libro, estado, periodo, identidad)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, vista)
}

func serveExportar349(w http.ResponseWriter, r *http.Request, raiz string, identidad Identidad349, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Exportar el modelo 349 requiere POST")
		return
	}
	servirPost349(w, r, raiz, identidad, true, now)
}

func datosModelo349Vacios(d intracomunitarias.DatosModelo) bool {
	return !d.Sustitutiva && d.ReferenciaAnterior == "" && d.Motivo == "" && len(d.Operaciones) == 0 && len(d.Rectificaciones) == 0
}
