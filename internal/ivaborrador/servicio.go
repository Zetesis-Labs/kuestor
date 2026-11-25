// Package ivaborrador conserva las solicitudes y recogidas del borrador oficial como hechos inmutables.
package ivaborrador

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
)

const Carpeta = "originales/bizkaia/borradores-iva"
const destino = "https://api.bizkaia.eus"
const limite = 16 << 20

type Servicio struct {
	ConfirmarIntencion func(context.Context) error
	Cliente            *http.Client
	Ahora              func() time.Time
}

type Estado struct {
	borradoriva.Periodo
	Estado            string                    `json:"estado"`
	Resuelto          bool                      `json:"resuelto"`
	IDSolicitud       string                    `json:"id_solicitud,omitempty"`
	SolicitadoEn      string                    `json:"solicitado_en,omitempty"`
	DisponibleDesde   string                    `json:"disponible_desde,omitempty"`
	RecogidoEn        string                    `json:"recogido_en,omitempty"`
	CorteLROE         string                    `json:"corte_lroe,omitempty"`
	Fuente            string                    `json:"fuente,omitempty"`
	Comparaciones     []borradoriva.Comparacion `json:"comparaciones"`
	CalculoIncompleto bool                      `json:"calculo_incompleto"`
	ErrorCodigo       string                    `json:"error_codigo,omitempty"`
	Mensaje           string                    `json:"mensaje,omitempty"`
	CarpetaLocal      string                    `json:"carpeta_local,omitempty"`
	Original          string                    `json:"original,omitempty"`
}

type solicitud struct {
	Actor    string                   `json:"actor"`
	Periodo  borradoriva.Periodo      `json:"periodo"`
	Persona  borradoriva.Persona      `json:"persona"`
	Momento  string                   `json:"momento"`
	Peticion borradoriva.PeticionHTTP `json:"peticion"`
	Calculo  modelos.Simulacion       `json:"calculo"`
}

type recibida struct {
	EstadoHTTP   int    `json:"estado_http"`
	Tipo         string `json:"tipo"`
	Codificacion string `json:"codificacion"`
	Fecha        string `json:"fecha"`
	Fallo        string `json:"fallo,omitempty"`
}

func (s Servicio) ahora() time.Time {
	if s.Ahora != nil {
		return s.Ahora()
	}
	return time.Now()
}

func nuevoArchivo(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(writeErr, syncErr, closeErr)
}
func nuevoJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return nuevoArchivo(path, append(data, '\n'))
}
func leerJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func clave(p borradoriva.Periodo) (string, error) {
	if p.Modelo != "390" && (p.Modelo != "303" || (p.Periodo != "1T" && p.Periodo != "2T" && p.Periodo != "3T")) {
		return "", fmt.Errorf("el cálculo disponible admite 303 trimestral 1T–3T y 390 anual")
	}
	if _, err := borradoriva.PrepararSolicitud(destino, p, borradoriva.Persona{NIF: "B00000000", NombreRazonSocial: "VALIDACION"}); err != nil {
		return "", err
	}
	return p.Modelo + "-" + p.Ejercicio + "-" + p.Periodo, nil
}

func carpetas(root, key string) ([]string, error) {
	files, err := os.ReadDir(filepath.Join(root, Carpeta))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		if f.IsDir() && strings.HasPrefix(f.Name(), key+"-") {
			names = append(names, f.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func cargar(root, name string) (solicitud, Estado, error) {
	dir := filepath.Join(root, Carpeta, name)
	var req solicitud
	if err := leerJSON(filepath.Join(dir, "solicitud.json"), &req); err != nil {
		return req, Estado{}, err
	}
	state := Estado{Periodo: req.Periodo, Estado: "sin_respuesta", SolicitadoEn: req.Momento, CarpetaLocal: name, CalculoIncompleto: req.Calculo.Incompleta, Comparaciones: []borradoriva.Comparacion{}, Mensaje: "La solicitud quedó registrada sin respuesta confirmada. Comprueba su estado en Bizkaia antes de solicitar otra."}
	if err := leerJSON(filepath.Join(dir, "resultado.json"), &state); err != nil && !errors.Is(err, os.ErrNotExist) {
		return req, state, err
	}
	var resolution Resolucion
	if err := leerJSON(filepath.Join(dir, "resolucion.json"), &resolution); err != nil && !errors.Is(err, os.ErrNotExist) {
		return req, state, err
	} else if err == nil {
		state.Resuelto = true
		state.Mensaje = "Comprobación del titular en Bizkaia: " + resolution.Nota
		state.IDSolicitud = resolution.IDSolicitud
		if resolution.IDSolicitud != "" {
			state.Estado = "pendiente"
		} else {
			state.Estado = "error"
		}
	}
	attempts, err := os.ReadDir(filepath.Join(dir, "recogidas"))
	if errors.Is(err, os.ErrNotExist) {
		return req, state, nil
	}
	if err != nil {
		return req, state, err
	}
	for _, attempt := range attempts {
		if !attempt.IsDir() {
			continue
		}
		var next Estado
		if err := leerJSON(filepath.Join(dir, "recogidas", attempt.Name(), "resultado.json"), &next); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				state.Estado = "sin_respuesta"
				state.Mensaje = "La recogida no tiene respuesta confirmada; puedes repetir la recogida del mismo identificador."
				continue
			}
			return req, state, err
		}
		state = next
	}
	return req, state, nil
}

// Leer devuelve el estado guardado del período sin consultar ni enviar a Hacienda.
func Leer(root string, p borradoriva.Periodo) (Estado, error) {
	key, err := clave(p)
	if err != nil {
		return Estado{}, err
	}
	names, err := carpetas(root, key)
	if err != nil {
		return Estado{}, err
	}
	if len(names) == 0 {
		return Estado{Periodo: p, Estado: "sin_solicitud", Comparaciones: []borradoriva.Comparacion{}}, nil
	}
	_, state, err := cargar(root, names[len(names)-1])
	return state, err
}

// Solicitar registra la intención y el cálculo antes de pedir un borrador; nunca reintenta un POST.
func (s Servicio) Solicitar(ctx context.Context, root string, p borradoriva.Periodo, persona borradoriva.Persona, calculo modelos.Simulacion) (Estado, error) {
	key, err := clave(p)
	if err != nil {
		return Estado{}, err
	}
	req, err := borradoriva.PrepararSolicitud(destino, p, persona)
	if err != nil {
		return Estado{}, err
	}
	previous, err := Leer(root, p)
	if err != nil {
		return Estado{}, err
	}
	if previous.Estado == "pendiente" || previous.Estado == "sin_respuesta" {
		return Estado{}, fmt.Errorf("existe una solicitud pendiente o sin respuesta confirmada; no se repetirá")
	}
	zone, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return Estado{}, err
	}
	now := s.ahora()
	name := key + "-" + now.In(zone).Format(time.DateOnly)
	if err := os.MkdirAll(filepath.Join(root, Carpeta), 0700); err != nil {
		return Estado{}, err
	}
	dir := filepath.Join(root, Carpeta, name)
	if err := os.Mkdir(dir, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return Estado{}, fmt.Errorf("ya hay una solicitud de este período hoy; no se repetirá")
		}
		return Estado{}, err
	}
	intent := solicitud{actor(ctx), p, persona, now.Format(time.RFC3339Nano), req, calculo}
	if err := nuevoJSON(filepath.Join(dir, "solicitud.json"), intent); err != nil {
		return Estado{}, err
	}
	state := Estado{Periodo: p, Estado: "sin_respuesta", SolicitadoEn: intent.Momento, CarpetaLocal: name, CalculoIncompleto: calculo.Incompleta, Comparaciones: []borradoriva.Comparacion{}}
	if s.ConfirmarIntencion != nil {
		if err := s.ConfirmarIntencion(ctx); err != nil {
			return state, fmt.Errorf("no se pudo conservar el intento en BD/S3; no se ha contactado con Bizkaia: %w", err)
		}
	}
	raw, meta, err := s.llamar(ctx, dir, req)
	if err != nil {
		return state, err
	}
	if meta.Fallo != "" {
		state.Mensaje = meta.Fallo
	} else if meta.EstadoHTTP != http.StatusOK {
		falloOficial(&state, raw, meta.EstadoHTTP, false)
	} else {
		result, parseErr := borradoriva.LeerSolicitud(raw)
		if parseErr != nil {
			state.Mensaje = "Bizkaia respondió, pero no se pudo validar el identificador y la disponibilidad. No se repetirá la solicitud."
		} else {
			state.Estado = "pendiente"
			state.IDSolicitud = result.ID
			state.DisponibleDesde = result.DisponibleDesde
		}
	}
	if err := nuevoJSON(filepath.Join(dir, "resultado.json"), state); err != nil {
		return state, err
	}
	return state, nil
}

// Recoger conserva un nuevo intento de lectura y compara con el cálculo guardado al solicitar.
func (s Servicio) Recoger(ctx context.Context, root string, p borradoriva.Periodo, persona borradoriva.Persona, id string) (Estado, error) {
	state, err := Leer(root, p)
	if err != nil {
		return state, err
	}
	if id == "" || state.IDSolicitud != id {
		return state, fmt.Errorf("el identificador no corresponde a la solicitud guardada")
	}
	intent, _, err := cargar(root, state.CarpetaLocal)
	if err != nil {
		return state, err
	}
	if intent.Persona.NIF != persona.NIF {
		return state, fmt.Errorf("la solicitud pertenece a otro obligado")
	}
	if state.Estado == "recogido" {
		return state, nil
	}
	req, err := borradoriva.PrepararRecogida(destino, p, intent.Persona, id)
	if err != nil {
		return state, err
	}
	now := s.ahora()
	nonce := make([]byte, 8)
	if _, err := rand.Read(nonce); err != nil {
		return state, err
	}
	relative := filepath.Join("recogidas", now.UTC().Format("20060102T150405.000000000")+"-"+hex.EncodeToString(nonce))
	dir := filepath.Join(root, Carpeta, state.CarpetaLocal, relative)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return state, err
	}
	if err := nuevoJSON(filepath.Join(dir, "peticion.json"), struct {
		Actor    string                   `json:"actor"`
		Momento  string                   `json:"momento"`
		Peticion borradoriva.PeticionHTTP `json:"peticion"`
	}{actor(ctx), now.Format(time.RFC3339Nano), req}); err != nil {
		return state, err
	}
	if s.ConfirmarIntencion != nil {
		if err := s.ConfirmarIntencion(ctx); err != nil {
			return state, fmt.Errorf("no se pudo conservar el intento en BD/S3; no se ha contactado con Bizkaia: %w", err)
		}
	}
	raw, meta, err := s.llamar(ctx, dir, req)
	if err != nil {
		return state, err
	}
	state.ErrorCodigo = ""
	state.Mensaje = ""
	if meta.Fallo != "" {
		state.Estado = "sin_respuesta"
		state.Mensaje = meta.Fallo
	} else if meta.EstadoHTTP != http.StatusOK {
		falloOficial(&state, raw, meta.EstadoHTTP, true)
	} else {
		result, parseErr := borradoriva.LeerBorrador(raw, p, persona.NIF)
		if parseErr != nil || result.IDSolicitud != id {
			state.Estado = "error"
			state.Mensaje = "La respuesta no es un borrador válido para este obligado, modelo, período e identificador. Se conserva sin incorporarla al cálculo."
		} else {
			if err := nuevoArchivo(filepath.Join(dir, "borrador.json"), raw); err != nil {
				return state, err
			}
			state.Estado = "recogido"
			state.RecogidoEn = now.Format(time.RFC3339Nano)
			state.CorteLROE = result.CorteLROE
			state.Comparaciones = borradoriva.Comparar(result, intent.Calculo)
			state.Original = filepath.ToSlash(filepath.Join(relative, "borrador.json"))
			state.Fuente = "/archivo/iva/borrador/original?id=" + state.CarpetaLocal
		}
	}
	if err := nuevoJSON(filepath.Join(dir, "resultado.json"), state); err != nil {
		return state, err
	}
	return state, nil
}

func falloOficial(state *Estado, raw []byte, status int, recogida bool) {
	state.Estado = "error"
	state.Mensaje = fmt.Sprintf("Bizkaia respondió HTTP %d. La respuesta íntegra queda conservada.", status)
	if e, err := borradoriva.LeerError(raw); err == nil {
		state.ErrorCodigo = e.Codigo
		state.Mensaje = e.Castellano
		if recogida && e.Codigo == "B3_00016" {
			state.Estado = "pendiente"
		}
		if !recogida && (e.Codigo == "B3_00010" || e.Codigo == "B3_00011") {
			state.Estado = "sin_respuesta"
			state.Mensaje += " Recupera el identificador de la solicitud existente en Bizkaia y registra la comprobación."
		}
	} else if !recogida {
		state.Estado = "sin_respuesta"
		state.Mensaje += " No se ha podido confirmar si se registró la solicitud; no se repetirá automáticamente."
	}
	if !recogida && status >= 500 {
		state.Estado = "sin_respuesta"
	}
}

func (s Servicio) llamar(ctx context.Context, dir string, p borradoriva.PeticionHTTP) ([]byte, recibida, error) {
	req, err := http.NewRequestWithContext(ctx, p.Metodo, p.URL, bytes.NewReader(p.Cuerpo))
	if err != nil {
		return nil, recibida{}, err
	}
	for k, v := range p.Cabeceras {
		req.Header.Set(k, v)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	meta := recibida{}
	if s.Cliente == nil {
		return nil, meta, fmt.Errorf("falta cliente autenticado")
	}
	response, networkErr := s.Cliente.Do(req)
	var raw []byte
	if networkErr != nil {
		meta.Fallo = "No se recibió una respuesta confirmada de Bizkaia. Se conserva el intento; no se repetirá la solicitud automáticamente."
	} else {
		defer response.Body.Close()
		meta.EstadoHTTP = response.StatusCode
		meta.Tipo = response.Header.Get("Content-Type")
		meta.Codificacion = response.Header.Get("Content-Encoding")
		meta.Fecha = response.Header.Get("Date")
		raw, err = io.ReadAll(io.LimitReader(response.Body, limite+1))
		if err != nil || len(raw) > limite {
			meta.Fallo = "Respuesta incompleta o demasiado grande; no se incorpora al cálculo."
		}
		if err := nuevoArchivo(filepath.Join(dir, "respuesta.bin"), raw); err != nil {
			return nil, meta, err
		}
	}
	decoded := raw
	if meta.Fallo == "" {
		if meta.Codificacion == "gzip" {
			z, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				meta.Fallo = "Respuesta GZIP inválida."
			} else {
				decoded, err = io.ReadAll(io.LimitReader(z, limite+1))
				closeErr := z.Close()
				if err != nil || closeErr != nil || len(decoded) > limite {
					meta.Fallo = "Respuesta GZIP incompleta o demasiado grande."
				}
			}
		} else if meta.Codificacion != "" {
			meta.Fallo = "Codificación de respuesta no admitida."
		}
		media, _, err := mime.ParseMediaType(meta.Tipo)
		if err != nil || media != "application/json" {
			meta.Fallo = "Bizkaia devolvió un contenido distinto del JSON esperado."
		}
	}
	if err := nuevoJSON(filepath.Join(dir, "respuesta.json"), meta); err != nil {
		return nil, meta, err
	}
	return decoded, meta, nil
}

var carpetaValida = regexp.MustCompile(`^(303-[0-9]{4}-[123]T|390-[0-9]{4}-AN)-[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// Original abre exclusivamente el JSON de un borrador recogido y validado de la instancia.
func Original(root, id string) ([]byte, error) {
	if !carpetaValida.MatchString(id) {
		return nil, fmt.Errorf("identificador local inválido")
	}
	_, state, err := cargar(root, id)
	if err != nil {
		return nil, err
	}
	if state.Estado != "recogido" || !strings.HasPrefix(state.Original, "recogidas/") || filepath.Base(state.Original) != "borrador.json" || strings.Contains(state.Original, "..") {
		return nil, fmt.Errorf("no hay borrador original validado")
	}
	return os.ReadFile(filepath.Join(root, Carpeta, id, filepath.FromSlash(state.Original)))
}

type Resolucion struct {
	Actor                  string `json:"actor"`
	IDSolicitud            string `json:"id_solicitud,omitempty"`
	Nota                   string `json:"nota"`
	ComprobadoSinSolicitud bool   `json:"comprobado_sin_solicitud"`
	Momento                string `json:"momento"`
}

// Resolver incorpora la comprobación del titular en Bizkaia; no consulta ni repite la solicitud.
func Resolver(root string, p borradoriva.Periodo, resolucion Resolucion, now time.Time) (Estado, error) {
	state, err := Leer(root, p)
	if err != nil {
		return state, err
	}
	if state.Estado != "sin_respuesta" || state.IDSolicitud != "" {
		return state, fmt.Errorf("solo se puede resolver una solicitud sin respuesta y sin identificador")
	}
	resolucion.Nota = strings.TrimSpace(resolucion.Nota)
	if len(resolucion.Nota) < 10 || len(resolucion.Nota) > 2000 {
		return state, fmt.Errorf("describe la comprobación en Bizkaia (entre 10 y 2000 caracteres)")
	}
	if resolucion.IDSolicitud != "" {
		intent, _, err := cargar(root, state.CarpetaLocal)
		if err != nil {
			return state, err
		}
		if _, err := borradoriva.PrepararRecogida(destino, p, intent.Persona, resolucion.IDSolicitud); err != nil {
			return state, err
		}
		if resolucion.ComprobadoSinSolicitud {
			return state, fmt.Errorf("no se puede declarar que no existe una solicitud y aportar su identificador")
		}
	} else if !resolucion.ComprobadoSinSolicitud {
		return state, fmt.Errorf("indica el identificador recuperado o confirma que comprobaste que no hay una solicitud registrada")
	}
	resolucion.Momento = now.Format(time.RFC3339Nano)
	if err := nuevoJSON(filepath.Join(root, Carpeta, state.CarpetaLocal, "resolucion.json"), resolucion); err != nil {
		return state, err
	}
	return Leer(root, p)
}

type claveActor struct{}

// ConActor transmite al expediente la identidad autenticada por la plataforma, nunca una cabecera del cliente.
func ConActor(ctx context.Context, usuario string) context.Context {
	return context.WithValue(ctx, claveActor{}, usuario)
}
func actor(ctx context.Context) string {
	usuario, _ := ctx.Value(claveActor{}).(string)
	if usuario == "" {
		return "operador-local"
	}
	return usuario
}

// Actor devuelve la identidad para conservar una resolución local junto con su autor.
func Actor(ctx context.Context) string { return actor(ctx) }
