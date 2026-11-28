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

	"github.com/Zetesis-Labs/kuestor/internal/pruebas/sandbox"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (fallo error) {
	panel := flag.String("panel", "panel/dist", "panel compilado")
	direccion := flag.String("direccion", "127.0.0.1:5181", "dirección local de pruebas")
	flag.Parse()
	host, _, err := net.SplitHostPort(*direccion)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return errors.New("el servidor de sandbox solo admite una dirección loopback")
	}
	listener, err := net.Listen("tcp", *direccion)
	if err != nil {
		return err
	}
	defer listener.Close()
	entorno, err := sandbox.Nuevo(*panel)
	if err != nil {
		return err
	}
	defer func() {
		if err := entorno.Cerrar(); err != nil {
			fallo = errors.Join(fallo, fmt.Errorf("limpiar instancia de sandbox: %w", err))
		}
	}()
	servidor := &http.Server{Addr: *direccion, Handler: entorno.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	detenido := make(chan error, 1)
	go func() {
		<-ctx.Done()
		c, done := context.WithTimeout(context.Background(), 30*time.Second)
		defer done()
		detenido <- servidor.Shutdown(c)
	}()
	log.Printf("Kuestor conectado solo al sandbox oficial en http://%s; factura %s", *direccion, entorno.Numero())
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
