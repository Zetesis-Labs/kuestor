package main

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestApagadoFueraDePlazoNoTerminaComoBueno(t *testing.T) {
	cerrado := make(chan struct{})
	close(cerrado)
	t.Run("una petición que no termina a tiempo", func(t *testing.T) {
		escucha, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		enCurso, liberar := make(chan struct{}), make(chan struct{})
		defer close(liberar)
		server := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			close(enCurso)
			<-liberar
		})}
		go server.Serve(escucha)
		go func() {
			if resp, err := http.Get("http://" + escucha.Addr().String()); err == nil {
				resp.Body.Close()
			}
		}()
		<-enCurso
		if err := apagar(server, cerrado, 50*time.Millisecond); err == nil {
			t.Fatal("el apagado con una petición a medias se dio por bueno")
		}
	})
	t.Run("el árbol de trabajo sin cerrar", func(t *testing.T) {
		if err := apagar(&http.Server{}, make(chan struct{}), 50*time.Millisecond); err == nil {
			t.Fatal("el apagado con el árbol a medias se dio por bueno")
		}
	})
	t.Run("todo a tiempo", func(t *testing.T) {
		if err := apagar(&http.Server{}, cerrado, time.Second); err != nil {
			t.Fatalf("apagado a tiempo: %v", err)
		}
	})
}
