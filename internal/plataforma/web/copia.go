package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/copia"
)

const (
	duracionDescarga  = time.Minute
	maximoDescargas   = 16
	motivoEscritorio  = "En el escritorio, la copia se hace desde la pantalla de inicio de Kuestor, con la instancia cerrada."
	motivoSinTitular  = "La copia lleva todos los obligados de la instalación, así que solo la descarga quien es titular de todos. Quien administra el servidor puede hacerla con «kuestor copia crear»."
	motivoSinObligado = "Todavía no hay nada que copiar."
)

type descargasDeCopia struct {
	mu         sync.Mutex
	pendientes map[string]descargaDeCopia
}

type descargaDeCopia struct {
	usuario    uuid.UUID
	contrasena string
	caduca     time.Time
}

func (s *Servidor) puedeCopiar(ctx context.Context, estado *acceso.Estado) (bool, string, error) {
	if s.Escritorio {
		return false, motivoEscritorio, nil
	}
	obligados, err := s.Instancia.BD.Consultas.ListarObligados(ctx)
	if err != nil {
		return false, "", err
	}
	if len(obligados) == 0 {
		return false, motivoSinObligado, nil
	}
	for _, o := range obligados {
		if estado.RolEn(o.ID) != "titular" {
			return false, motivoSinTitular, nil
		}
	}
	return true, "", nil
}

func (s *Servidor) copiaDisponible(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	disponible, motivo, err := s.puedeCopiar(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"disponible": disponible, "motivo": motivo, "minimo": copia.MinimoContrasena})
}

func (s *Servidor) prepararCopia(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede pedir la copia")
		return
	}
	disponible, motivo, err := s.puedeCopiar(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	if !disponible {
		texto(w, http.StatusForbidden, motivo)
		return
	}
	var peticion struct {
		Contrasena string `json:"contrasena"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&peticion); err != nil {
		texto(w, http.StatusBadRequest, "Petición inválida")
		return
	}
	if err := copia.ValidarContrasena(peticion.Contrasena); err != nil {
		texto(w, http.StatusBadRequest, err.Error())
		return
	}
	token, id, err := acceso.NuevoToken()
	if err != nil {
		s.fallo(w, err)
		return
	}
	ahora := s.ahora()
	s.descargas.mu.Lock()
	if s.descargas.pendientes == nil {
		s.descargas.pendientes = map[string]descargaDeCopia{}
	}
	for clave, otra := range s.descargas.pendientes {
		if !otra.caduca.After(ahora) {
			delete(s.descargas.pendientes, clave)
		}
	}
	if len(s.descargas.pendientes) >= maximoDescargas {
		s.descargas.mu.Unlock()
		texto(w, http.StatusTooManyRequests, "Hay demasiadas copias pedidas a la vez; espera un minuto")
		return
	}
	s.descargas.pendientes[id] = descargaDeCopia{usuario: estado.Usuario.ID, contrasena: peticion.Contrasena, caduca: ahora.Add(duracionDescarga)}
	s.descargas.mu.Unlock()
	escribirJSON(w, http.StatusOK, map[string]string{"descarga": "/copia/bajar/" + token})
}

func (s *Servidor) bajarCopia(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	id := acceso.IDDeToken(r.PathValue("vale"))
	s.descargas.mu.Lock()
	descarga, ok := s.descargas.pendientes[id]
	delete(s.descargas.pendientes, id)
	s.descargas.mu.Unlock()
	if !ok || !descarga.caduca.After(s.ahora()) || descarga.usuario != estado.Usuario.ID {
		texto(w, http.StatusNotFound, "La descarga caducó o ya se usó: pide la copia otra vez")
		return
	}
	disponible, motivo, err := s.puedeCopiar(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	if !disponible {
		texto(w, http.StatusForbidden, motivo)
		return
	}
	ahora := s.ahora()
	inicio := time.Now()
	salida := &salidaDeCopia{w: w, nombre: copia.NombreManual(ahora)}
	manifiesto, err := copia.Crear(r.Context(), copia.Instalacion{BD: s.Instancia.BD, Objetos: s.Instancia.Objetos, ClaveSecretos: s.Instancia.ClaveSecretos},
		salida, descarga.contrasena, copia.OrigenServidor, ahora)
	if err == nil {
		err = salida.volcar()
	}
	if err != nil {
		if !salida.enviada {
			s.fallo(w, fmt.Errorf("copia de %s: %w", estado.Usuario.Correo, err))
			return
		}
		if errors.Is(err, context.Canceled) {
			s.log().Printf("copia de %s: la descarga se cortó: %v", estado.Usuario.Correo, err)
		} else {
			s.log().Printf("copia de %s: falló a medias y se corta la descarga para que el navegador no la dé por buena: %v", estado.Usuario.Correo, err)
		}
		panic(http.ErrAbortHandler)
	}
	s.log().Printf("copia descargada por %s: %d obligados, %d documentos, %d bytes de documentos en %s", estado.Usuario.Correo,
		manifiesto.Tablas["obligado"], manifiesto.Objetos, manifiesto.Bytes, time.Since(inicio).Round(time.Millisecond))
}

const umbralDeCopia = 256 << 10

type salidaDeCopia struct {
	w         http.ResponseWriter
	nombre    string
	pendiente bytes.Buffer
	enviada   bool
}

func (s *salidaDeCopia) Write(datos []byte) (int, error) {
	if s.enviada {
		return s.w.Write(datos)
	}
	s.pendiente.Write(datos)
	if s.pendiente.Len() >= umbralDeCopia {
		return len(datos), s.volcar()
	}
	return len(datos), nil
}

func (s *salidaDeCopia) volcar() error {
	if !s.enviada {
		s.enviada = true
		s.w.Header().Set("Content-Type", "application/octet-stream")
		s.w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", s.nombre))
		s.w.Header().Set("Cache-Control", "no-store")
		s.w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	_, err := s.w.Write(s.pendiente.Bytes())
	s.pendiente.Reset()
	return err
}
