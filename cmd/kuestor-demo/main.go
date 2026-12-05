// Orden kuestor-demo levanta una instancia de demostración de Kuestor conectada a una Hacienda simulada.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/programa"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/demo"
)

func main() {
	programa.Hijo()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (fallo error) {
	panel := flag.String("panel", "panel/dist", "panel compilado")
	direccion := flag.String("direccion", "127.0.0.1:5189", "dirección local de la demostración")
	agentes := flag.Bool("agentes", false, "abre una sesión de agente para la titular y otra para la lectora y escribe sus tokens del MCP")
	flag.Parse()
	host, _, err := net.SplitHostPort(*direccion)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return errors.New("la demostración solo admite una dirección loopback")
	}
	listener, err := net.Listen("tcp", *direccion)
	if err != nil {
		return err
	}
	defer listener.Close()
	log.Printf("Montando la instancia de demostración; tarda unos segundos")
	entorno, err := demo.Nuevo(*panel)
	if err != nil {
		return err
	}
	defer func() {
		if err := entorno.Cerrar(); err != nil {
			fallo = errors.Join(fallo, fmt.Errorf("limpiar la instancia de demostración: %w", err))
		}
	}()
	entorno.Publicar("http://" + *direccion)
	if *agentes {
		for _, correo := range []string{demo.CorreoTitular, demo.CorreoLectura} {
			token, err := entorno.TokenDeAgente(correo)
			if err != nil {
				return err
			}
			log.Printf("Agente de %s: POST http://%s/mcp con Authorization: Bearer %s", correo, *direccion, token)
		}
	}
	servidor := &http.Server{Addr: *direccion, Handler: entorno.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	detenido := make(chan error, 1)
	go func() {
		<-ctx.Done()
		c, hecho := context.WithTimeout(context.Background(), 30*time.Second)
		defer hecho()
		detenido <- servidor.Shutdown(c)
	}()
	log.Printf("Kuestor de demostración en http://%s (hoy es %s); entra como %s con la contraseña %s, o como %s para solo leer",
		*direccion, entorno.Hoy().Format(time.DateOnly), demo.CorreoTitular, demo.Contrasena, demo.CorreoLectura)
	err = servidor.Serve(listener)
	cancel()
	if cierre := <-detenido; cierre != nil {
		fallo = errors.Join(fallo, fmt.Errorf("detener servidor: %w", cierre))
	}
	if err != nil && err != http.ErrServerClosed {
		fallo = errors.Join(fallo, err)
	}
	return fallo
}
