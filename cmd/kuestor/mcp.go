package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
)

func puenteMCP(args []string) {
	flags := flag.NewFlagSet("mcp", flag.ExitOnError)
	datos := flags.String("datos", os.Getenv("KUESTOR_DATOS_ESCRITORIO"), "carpeta de datos de la aplicación de escritorio")
	flags.Parse(args)
	log.SetOutput(os.Stderr)
	if *datos == "" || !filepath.IsAbs(*datos) {
		log.Fatal("kuestor mcp necesita -datos con la ruta absoluta de la carpeta de datos del escritorio (Conexiones › Agentes la muestra)")
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := escritorio.Puente(ctx, os.Stdin, os.Stdout, *datos, &http.Client{}); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
