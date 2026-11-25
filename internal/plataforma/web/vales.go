package web

import (
	"net/http"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

const (
	duracionVale  = 10 * time.Minute
	maximoSubida  = 64 << 20
	maximoDeVales = 256
)

// vale es el permiso de un solo uso que una herramienta del MCP entrega para subir o bajar un fichero con una
// petición HTTP corriente: un modelo no puede escribir ni leer un PDF como argumento. Está ligado a lo que la herramienta
// fijó al emitirlo (usuario, obligado y destino), y caduca a los pocos minutos. Vive en la memoria del proceso.
type vale struct {
	subida bool
	caduca time.Time
	usar   func(w http.ResponseWriter, r *http.Request)
}

type vales struct {
	mu       sync.Mutex
	emitidos map[string]vale
}

func (s *Servidor) ahora() time.Time {
	if s.Ahora != nil {
		return s.Ahora()
	}
	return time.Now()
}

func (s *Servidor) emitirVale(v vale) (string, time.Time, error) {
	token, id, err := acceso.NuevoToken()
	if err != nil {
		return "", time.Time{}, err
	}
	ahora := s.ahora()
	v.caduca = ahora.Add(duracionVale)
	s.vales.mu.Lock()
	defer s.vales.mu.Unlock()
	if s.vales.emitidos == nil {
		s.vales.emitidos = map[string]vale{}
	}
	for clave, otro := range s.vales.emitidos {
		if !otro.caduca.After(ahora) {
			delete(s.vales.emitidos, clave)
		}
	}
	if len(s.vales.emitidos) >= maximoDeVales {
		return "", time.Time{}, errDemasiadosVales
	}
	s.vales.emitidos[id] = v
	return s.URLPublica + "/ficheros/vale/" + token, v.caduca, nil
}

func (s *Servidor) gastarVale(token string, subida bool) (vale, bool) {
	id := acceso.IDDeToken(token)
	s.vales.mu.Lock()
	defer s.vales.mu.Unlock()
	v, ok := s.vales.emitidos[id]
	if !ok || v.subida != subida {
		return vale{}, false
	}
	delete(s.vales.emitidos, id)
	if !v.caduca.After(s.ahora()) {
		return vale{}, false
	}
	return v, true
}

func (s *Servidor) subirConVale(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gastarVale(r.PathValue("vale"), true)
	if !ok {
		texto(w, http.StatusNotFound, "La dirección de subida no existe, ya se usó o ha caducado; pide otra")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maximoSubida)
	v.usar(w, r)
}

func (s *Servidor) bajarConVale(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gastarVale(r.PathValue("vale"), false)
	if !ok {
		texto(w, http.StatusNotFound, "La dirección de descarga no existe, ya se usó o ha caducado; pide otra")
		return
	}
	v.usar(w, r)
}
