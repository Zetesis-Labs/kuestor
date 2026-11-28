package servidor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/extraccion"
	"github.com/Zetesis-Labs/kuestor/internal/ivaborrador"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	evidencia "github.com/Zetesis-Labs/kuestor/internal/nucleo/evidenciadeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

type peticionDeclaracion struct {
	Modelo             string `json:"modelo"`
	Ejercicio          int    `json:"ejercicio"`
	Periodo            string `json:"periodo"`
	VersionID          string `json:"version_id"`
	HuellaActual       string `json:"huella_actual"`
	CorrigeVersionID   string `json:"corrige_version_id"`
	RequiereResolucion bool   `json:"requiere_resolucion"`
	DeclaracionID      string `json:"declaracion_id"`
	JustificanteID     string `json:"justificante_id"`
	DocumentoID        string `json:"documento_id"`
	Estado             string `json:"estado"`
	Importe            string `json:"importe"`
	Fecha              string `json:"fecha"`
	Referencia         string `json:"referencia"`
	Resultado          string `json:"resultado"`
}

func instantaneaDeclaracion(root string, clave expedientes.ClaveDeclaracion, identidad Identidad349) (expedientes.Instantanea, []byte, error) {
	s := expedientes.Instantanea{Cifras: map[string]string{}, Fuentes: []expedientes.DocumentoDeclaracion{}, Advertencias: []string{}}
	rutas := []string{
		"datos/ejercicios/" + strconv.Itoa(clave.Ejercicio) + "/iva.json",
		"datos/ejercicios/" + strconv.Itoa(clave.Ejercicio) + "/lroe.json",
		"asistencia/lroe-gastos-" + strconv.Itoa(clave.Ejercicio) + ".json",
	}
	if clave.Modelo == "349" {
		rutas = append(rutas, rutaModelo349)
	} else if clave.Modelo == "303" || clave.Modelo == "390" {
		rutas = append(rutas, rutaPreparacionIVA)
	}
	for _, ruta := range rutas {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ruta)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return s, nil, err
		}
		h := sha256.Sum256(data)
		s.Fuentes = append(s.Fuentes, expedientes.DocumentoDeclaracion{Ruta: ruta, SHA256: hex.EncodeToString(h[:]), Clase: "fuente_calculo"})
	}
	if clave.Modelo == "349" {
		libro, err := cargarLibro349(root)
		if err != nil {
			return s, nil, err
		}
		estado, err := leerArchivo349(root)
		if err != nil {
			return s, nil, err
		}
		p := intracomunitarias.Periodo{Ejercicio: clave.Ejercicio, Codigo: clave.Periodo}
		if guardado, ok := estado.Periodos[clavePeriodo349(p)]; ok {
			p = guardado
		}
		revision, err := huellaRevision349(estado)
		if err != nil {
			return s, nil, err
		}
		vista := prepararVista349(libro, estado, p, identidad, revision)
		if err := completarROI349(root, estado, &vista); err != nil {
			return s, nil, err
		}
		completarVIES349(estado, &vista)
		s.Cifras["operadores"] = strconv.Itoa(vista.Declaracion.Totales.NumeroOperaciones)
		s.Cifras["total"] = importes.Cents(vista.Declaracion.Totales.BaseOperaciones).String()
		s.Cifras["rectificaciones"] = strconv.Itoa(vista.Declaracion.Totales.NumeroRectificaciones)
		s.Cifras["base_rectificaciones"] = importes.Cents(vista.Declaracion.Totales.BaseRectificaciones).String()
		s.Incompleta = vista.Borrador.Bloqueado
		for _, a := range vista.Borrador.Avisos {
			s.Advertencias = append(s.Advertencias, a.Mensaje)
		}
		vista.PDFDisponible = false
		original, err := json.Marshal(vista)
		if err != nil {
			return s, nil, err
		}
		s.CalculoOriginal = original
		txt, _, _, err := exportarVista349(vista, "txt", time.Time{})
		if err != nil {
			s.Incompleta = true
			s.Advertencias = append(s.Advertencias, err.Error())
			txt = nil
		}
		return s, txt, nil
	}
	calculo, err := calculoBorrador(root, borradoriva.Periodo{Modelo: clave.Modelo, Ejercicio: strconv.Itoa(clave.Ejercicio), Periodo: clave.Periodo})
	if err != nil {
		return s, nil, err
	}
	resultado, porcentaje := "36", "32"
	if clave.Modelo == "390" {
		resultado, porcentaje = "110", "88"
	}
	for _, c := range calculo.Casillas {
		importe, ok := new(big.Rat).SetString(c.Importe)
		if !ok {
			return s, nil, fmt.Errorf("importe inválido en casilla %s", c.Casilla)
		}
		if importe.Sign() != 0 || c.Casilla == resultado || c.Casilla == porcentaje {
			s.Cifras[c.Casilla] = c.Importe
		}
	}
	if _, ok := s.Cifras[resultado]; !ok {
		return s, nil, fmt.Errorf("falta el resultado del cálculo")
	}
	s.Incompleta = calculo.Incompleta
	for _, a := range calculo.Avisos {
		s.Advertencias = append(s.Advertencias, a.Texto)
	}
	original, err := json.Marshal(calculo)
	if err != nil {
		return s, nil, err
	}
	s.CalculoOriginal = original
	if ejercicioAcreditadoIVA(clave.Modelo, clave.Ejercicio) {
		estado, huella, err := leerPreparacionesIVA(root)
		if err != nil {
			return s, nil, err
		}
		clavePeriodo, err := clavePreparacionIVA(clave.Modelo, clave.Ejercicio, clave.Periodo)
		if err != nil {
			return s, nil, err
		}
		var antecedentes []modelo390.Antecedente303
		if clave.Modelo == "390" {
			antecedentes, err = antecedentesIVA390(root, clave.Ejercicio, identidad)
			if err != nil {
				return s, nil, err
			}
		}
		vista := prepararIVA(clave.Modelo, clave.Ejercicio, clave.Periodo, identidad, calculo, estado.Periodos[clavePeriodo], huella, antecedentes)
		s.HuellaDocumento, err = huellaDocumentoIVA(vista)
		if err != nil {
			return s, nil, err
		}
		s.Incompleta = !vista.Exportable
		s.Advertencias = append(s.Advertencias, vista.Errores...)
		s.Advertencias = append(s.Advertencias, vista.Avisos...)
		for codigo, importe := range cifrasPreparacionIVA(vista) {
			s.Cifras[codigo] = importe
		}
		s.CalculoOriginal, err = json.Marshal(vista)
		if err != nil {
			return s, nil, err
		}
	} else if clave.Modelo == "303" || clave.Modelo == "390" {
		s.Advertencias = append(s.Advertencias, "El paquete fiscal no genera fichero para este ejercicio; la versión conserva las cifras y puede verificarse con documentación presentada")
	}
	return s, nil, nil
}

func detalleDeclaracion(root string, clave expedientes.ClaveDeclaracion, identidad Identidad349) (archivo.Detalle, error) {
	actual, _, problema := instantaneaDeclaracion(root, clave, identidad)
	var instantanea *expedientes.Instantanea
	if problema == nil {
		instantanea = &actual
	}
	detalle, err := archivo.Leer(root, clave, instantanea)
	if problema != nil {
		detalle.ProblemaActual = problema.Error()
	}
	return detalle, err
}

func responderDeclaracion(w http.ResponseWriter, root string, clave expedientes.ClaveDeclaracion, identidad Identidad349) {
	detalle, err := detalleDeclaracion(root, clave, identidad)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(detalle); err != nil {
		return
	}
}

func serveDeclaracion(w http.ResponseWriter, r *http.Request, root string, identidad Identidad349, now func() time.Time) {
	w.Header().Set("Cache-Control", "no-store")
	if identidad.NIF == "" {
		reply(w, 400, "Falta la identidad del obligado activo")
		return
	}
	accion := strings.TrimPrefix(r.URL.Path, prefix+"expedientes/")
	var p peticionDeclaracion
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		p.Modelo = q.Get("modelo")
		p.Ejercicio, _ = strconv.Atoi(q.Get("ejercicio"))
		p.Periodo = q.Get("periodo")
		p.VersionID = q.Get("version_id")
		p.DocumentoID = q.Get("id")
	} else if r.Method == http.MethodPost {
		if !fromPanel(r) {
			reply(w, 403, "Solo el panel puede modificar el expediente")
			return
		}
		if !importing.TryLock() {
			reply(w, 409, "Hay otra operación en curso")
			return
		}
		defer importing.Unlock()
		if accion == "documento" {
			r.Body = http.MaxBytesReader(w, r.Body, 21<<20)
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				reply(w, 400, "No se pudo leer el PDF (máximo 20 MB)")
				return
			}
			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}
			p.Modelo = r.FormValue("modelo")
			p.Ejercicio, _ = strconv.Atoi(r.FormValue("ejercicio"))
			p.Periodo = r.FormValue("periodo")
			p.VersionID = r.FormValue("version_id")
		} else {
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&p); err != nil {
				reply(w, 400, "Petición inválida")
				return
			}
			var extra any
			if err := dec.Decode(&extra); err != io.EOF {
				reply(w, 400, "Se admite una sola petición")
				return
			}
		}
	} else {
		reply(w, 405, "Método no admitido")
		return
	}
	clave := expedientes.ClaveDeclaracion{NIF: identidad.NIF, Modelo: p.Modelo, Ejercicio: p.Ejercicio, Periodo: p.Periodo}
	if _, err := archivo.Leer(root, clave, nil); err != nil {
		reply(w, 400, err.Error())
		return
	}
	if r.Method == http.MethodGet {
		switch accion {
		case "detalle":
			responderDeclaracion(w, root, clave, identidad)
		case "documento":
			doc, data, err := archivo.ObtenerDocumento(root, clave, p.VersionID, p.DocumentoID)
			if err != nil {
				reply(w, 404, "Documento no disponible en esta versión")
				return
			}
			tipo := map[string]string{".txt": "text/plain; charset=ISO-8859-1", ".json": "application/json", ".349": "application/octet-stream", ".303": "application/octet-stream", ".390": "application/octet-stream", ".pdf": "application/pdf"}[filepath.Ext(doc.Documento.Ruta)]
			if tipo == "" {
				tipo = "application/octet-stream"
			}
			w.Header().Set("Content-Type", tipo)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Disposition", `attachment; filename="documento`+filepath.Ext(doc.Documento.Ruta)+`"`)
			http.ServeContent(w, r, doc.Nombre, time.Time{}, bytes.NewReader(data))
		default:
			reply(w, 405, "Esta acción requiere POST")
		}
		return
	}
	actor := ivaborrador.Actor(r.Context())
	if actor == "" {
		actor = "operador-local"
	}
	instante := now()
	momento := instante.UTC().Format(time.RFC3339Nano)
	h := expedientes.HechoDeclaracion{VersionID: p.VersionID, Actor: actor, Momento: momento}
	var err error
	switch accion {
	case "preparar":
		s, _, e := instantaneaDeclaracion(root, clave, identidad)
		if e != nil {
			reply(w, 409, e.Error())
			return
		}
		huella, e := archivo.Huella(&s)
		if e != nil {
			reply(w, 500, e.Error())
			return
		}
		if p.HuellaActual == "" || p.HuellaActual != huella {
			reply(w, 409, "El cálculo cambió; revisa las cifras antes de guardar")
			return
		}
		var documentos349 []archivo.DocumentoPreparado
		var documentosIVA []documentoGeneradoIVA
		if clave.Modelo == "349" {
			var vista vista349
			if e = json.Unmarshal(s.CalculoOriginal, &vista); e != nil {
				reply(w, 500, e.Error())
				return
			}
			presentado, problema := modelo349Presentado(root, vista.Borrador.Periodo)
			if problema != nil {
				reply(w, 500, problema.Error())
				return
			}
			if presentado && !vista.DatosModelo.Sustitutiva {
				reply(w, 409, "Ya consta un 349 presentado; prepara una sustitutiva documentada")
				return
			}
			if p.CorrigeVersionID != "" && !vista.DatosModelo.Sustitutiva {
				reply(w, 409, "La corrección del 349 requiere elegir la modalidad sustitutiva")
				return
			}
			if s.Incompleta {
				reply(w, 422, "Completa la revisión del 349 antes de conservar una versión preparada")
				return
			}
			documentos349, e = documentosInstantanea349(s, instante)
			if e != nil {
				reply(w, 422, e.Error())
				return
			}
		}
		if ejercicioAcreditadoIVA(clave.Modelo, clave.Ejercicio) {
			var vista vistaPreparacionIVA
			if e = json.Unmarshal(s.CalculoOriginal, &vista); e != nil {
				reply(w, 500, e.Error())
				return
			}
			if vista.Exportable {
				documentosIVA, e = documentosInstantaneaIVA(vista, instante)
				if e != nil {
					reply(w, 422, e.Error())
					return
				}
			}
		}
		v, e := expedientes.PrepararVersion(clave, s, momento, actor, p.CorrigeVersionID, p.RequiereResolucion)
		if e != nil {
			reply(w, 400, e.Error())
			return
		}
		if len(documentosIVA) > 0 {
			preparados := make([]archivo.DocumentoPreparado, len(documentosIVA))
			for i, documento := range documentosIVA {
				preparados[i] = archivo.DocumentoPreparado{Nombre: documento.Nombre, Datos: documento.Datos}
			}
			e = archivo.GuardarVersionPreparada(root, v, preparados)
		} else if len(documentos349) > 0 {
			e = archivo.GuardarVersionPreparada(root, v, documentos349)
		} else {
			e = archivo.GuardarVersion(root, v)
		}
		if e != nil {
			reply(w, 409, e.Error())
			return
		}
	case "documento":
		f, header, e := r.FormFile("fichero")
		if e != nil {
			reply(w, 400, "Falta el fichero PDF")
			return
		}
		defer f.Close()
		data, e := io.ReadAll(io.LimitReader(f, (20<<20)+1))
		if e != nil || len(data) > 20<<20 {
			reply(w, 400, "PDF ilegible o mayor de 20 MB")
			return
		}
		clase := r.FormValue("clase")
		if clase == "preparado" && clave.Modelo == "349" {
			reply(w, 400, "El TXT se genera al guardar la versión")
			return
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			reply(w, 400, "El fichero debe ser PDF")
			return
		}
		observado := observarDeclaracion(r, clave, data, evidencia.Declaracion)
		if clase == "justificante" {
			observado = observarDeclaracion(r, clave, data, evidencia.Justificante)
		}
		doc, e := archivo.GuardarDocumento(root, clave, p.VersionID, clase, header.Filename, data, &observado)
		if e != nil {
			reply(w, 400, e.Error())
			return
		}
		if clase == "preparado" {
			h.Tipo = "documento_preparado"
			h.Documento = &doc.Documento
			_, err = archivo.Registrar(root, clave, p.VersionID, h)
		}
	case "presentacion":
		d, datos, e := archivo.ObtenerDocumento(root, clave, p.VersionID, p.DeclaracionID)
		if e != nil {
			reply(w, 400, e.Error())
			return
		}
		j, justificante, e := archivo.ObtenerDocumento(root, clave, p.VersionID, p.JustificanteID)
		if e != nil {
			reply(w, 400, e.Error())
			return
		}
		od := observarDeclaracion(r, clave, datos, evidencia.Declaracion)
		oj := observarDeclaracion(r, clave, justificante, evidencia.Justificante)
		d.Documento.Observado = &od
		j.Documento.Observado = &oj
		h.Tipo = "presentacion"
		h.Declaracion = &d.Documento
		h.Justificante = &j.Documento
		_, err = archivo.Registrar(root, clave, p.VersionID, h)
	case "pago":
		h.Tipo = "pago"
		h.Pago = &expedientes.PagoDeclaracion{Estado: p.Estado, Importe: p.Importe, Fecha: p.Fecha, Referencia: p.Referencia}
		if p.DocumentoID != "" {
			d, _, e := archivo.ObtenerDocumento(root, clave, p.VersionID, p.DocumentoID)
			if e != nil {
				reply(w, 400, e.Error())
				return
			}
			h.Documento = &d.Documento
		}
		_, err = archivo.Registrar(root, clave, p.VersionID, h)
	case "resolucion":
		d, _, e := archivo.ObtenerDocumento(root, clave, p.VersionID, p.DocumentoID)
		if e != nil {
			reply(w, 400, e.Error())
			return
		}
		if d.Documento.Clase != "resolucion" {
			reply(w, 400, "Selecciona un documento de resolución")
			return
		}
		h.Tipo = "resolucion"
		h.Resolucion = &expedientes.ResolucionDeclaracion{Resultado: p.Resultado, Documento: d.Documento}
		_, err = archivo.Registrar(root, clave, p.VersionID, h)
	default:
		reply(w, 404, "Acción desconocida")
		return
	}
	if err != nil {
		reply(w, 400, err.Error())
		return
	}
	responderDeclaracion(w, root, clave, identidad)
}

func observarDeclaracion(r *http.Request, clave expedientes.ClaveDeclaracion, data []byte, clase evidencia.Clase) expedientes.DatosDeclaracion {
	pendiente := func(mensaje string) expedientes.DatosDeclaracion {
		return expedientes.DatosDeclaracion{Bloqueos: []string{mensaje}}
	}
	f, err := os.CreateTemp("", "kuestor-declaracion-*.pdf")
	if err != nil {
		return pendiente("No se pudo preparar la lectura del PDF en el servidor; vuelve a intentarlo")
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return pendiente("No se pudo preparar la lectura del PDF en el servidor; vuelve a intentarlo")
	}
	if err = f.Close(); err != nil {
		return pendiente("No se pudo preparar la lectura del PDF en el servidor; vuelve a intentarlo")
	}
	texto, palabras, valores, err := extraccion.ExtraerDocumento(r.Context(), f.Name())
	if err != nil {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			return pendiente("El servidor no dispone del lector PDF; instala pdftotext antes de comprobar documentos")
		case errors.Is(err, context.DeadlineExceeded):
			return pendiente("La lectura del PDF superó el tiempo máximo; el original se conserva sin verificar")
		case errors.Is(err, context.Canceled):
			return pendiente("La lectura del PDF se interrumpió; vuelve a comprobar el documento")
		default:
			return pendiente("No se pudo extraer el PDF: " + err.Error() + ". El original se conserva sin verificar")
		}
	}
	informe := evidencia.AnalizarConPalabras(texto, palabras, valores, clase, evidencia.Clave{Obligado: clave.NIF, Modelo: clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo})
	cifras := informe.Casillas
	if clave.Modelo == "349" {
		cifras = map[string]string{}
		if informe.Resumen349.Operadores != "" {
			cifras["operadores"] = informe.Resumen349.Operadores
		}
		if informe.Resumen349.Total != "" {
			cifras["total"] = informe.Resumen349.Total
		}
		if informe.Resumen349.Rectificaciones != "" {
			cifras["rectificaciones"] = informe.Resumen349.Rectificaciones
		}
		if informe.Resumen349.BaseRectificaciones != "" {
			cifras["base_rectificaciones"] = informe.Resumen349.BaseRectificaciones
		}
	}
	return expedientes.DatosDeclaracion{NIF: informe.Observada.Obligado, Modelo: informe.Observada.Modelo, Ejercicio: informe.Observada.Ejercicio, Periodo: informe.Observada.Periodo, Registro: informe.Registro, FechaPresentacion: informe.FechaPresentacion, Cifras: cifras, Bloqueos: informe.Bloqueos}
}
