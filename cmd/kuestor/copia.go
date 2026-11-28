package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/copia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
)

const usoCopia = `Uso: kuestor copia crear -destino <fichero> [-leer-contrasena <fichero>]
      kuestor copia restaurar -origen <fichero> [-leer-contrasena <fichero>]

La copia lleva toda la instalación (base, documentos y secretos) cifrada con una contraseña, y se restaura en el
servidor o en el escritorio, solo sobre una instalación vacía. Sin -leer-contrasena, la contraseña se pide en la
terminal o se lee de la primera línea de la entrada.

Para la ventana del escritorio (datos en $KUESTOR_DATOS_ESCRITORIO, contraseña por la entrada, respuesta en JSON):
      kuestor copia crear -escritorio -destino <fichero>
      kuestor copia restaurar -escritorio -origen <fichero> [-cifrar-base]
      kuestor copia configurar -escritorio -carpeta <carpeta> | -desactivar
      kuestor copia automatica -escritorio
      kuestor copia anotar-fallo -escritorio          (motivo por la entrada)
      kuestor copia estado -escritorio`

func copiaCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usoCopia)
		os.Exit(2)
	}
	flags := flag.NewFlagSet("copia "+args[0], flag.ExitOnError)
	local := flags.Bool("escritorio", false, "instalación local de la ventana de Kuestor")
	destino := flags.String("destino", "", "fichero de la copia que se crea")
	origen := flags.String("origen", "", "fichero de la copia que se restaura")
	leer := flags.String("leer-contrasena", "", "fichero del que tomar la contraseña de la copia")
	cifrar := flags.Bool("cifrar-base", false, "cifrar la base de la instalación de escritorio que se crea al restaurar")
	carpeta := flags.String("carpeta", "", "carpeta de las copias automáticas")
	desactivar := flags.Bool("desactivar", false, "quitar la copia automática")
	flags.Parse(args[1:])
	ctx := context.Background()
	if *local {
		ruta := os.Getenv("KUESTOR_DATOS_ESCRITORIO")
		var resultado any
		var err error
		switch args[0] {
		case "crear":
			resultado, err = crearEnEscritorio(ctx, ruta, *destino)
		case "restaurar":
			resultado, err = restaurarEnEscritorio(ctx, ruta, *origen, *cifrar)
		case "configurar":
			resultado, err = configurarEnEscritorio(ruta, *carpeta, *desactivar)
		case "automatica":
			resultado, err = copiaAutomatica(ctx, ruta, time.Now())
		case "estado":
			resultado, err = estadoEnEscritorio(ruta)
		case "anotar-fallo":
			resultado, err = anotarFalloEnEscritorio(ruta, time.Now())
		default:
			err = fmt.Errorf("orden desconocida: copia %s", args[0])
		}
		responderEscritorio(resultado, err)
		return
	}
	switch args[0] {
	case "crear":
		if *destino == "" {
			log.Fatal("indica -destino")
		}
		contrasena, err := pedirContrasena(*leer, true)
		if err != nil {
			log.Fatal(err)
		}
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		inicio := time.Now()
		manifiesto, err := copia.CrearFichero(ctx, instalacionDe(p), *destino, contrasena, copia.OrigenServidor, inicio)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Copia en %s: %s, en %s.\n", *destino, resumenCopia(manifiesto), time.Since(inicio).Round(time.Second))
	case "restaurar":
		if *origen == "" {
			log.Fatal("indica -origen")
		}
		contrasena, err := pedirContrasena(*leer, false)
		if err != nil {
			log.Fatal(err)
		}
		fichero, err := os.Open(*origen)
		if err != nil {
			log.Fatal(err)
		}
		defer fichero.Close()
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		manifiesto, err := copia.Restaurar(ctx, instalacionDe(p), bufio.NewReaderSize(fichero, 1<<20), contrasena)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Restaurada la copia de %s (%s, Kuestor %s): %s. Reinicia «kuestor servir» si estaba en marcha.\n",
			manifiesto.CreadaEl, manifiesto.Origen, manifiesto.Kuestor, resumenCopia(manifiesto))
	default:
		fmt.Fprintln(os.Stderr, usoCopia)
		os.Exit(2)
	}
}

func instalacionDe(p *plataforma) copia.Instalacion {
	return copia.Instalacion{BD: p.bd, Objetos: p.instancia.Objetos, ClaveSecretos: p.config.ClaveSecretos}
}

func resumenCopia(m copia.Manifiesto) string {
	return fmt.Sprintf("%d usuarios, %d obligados, %d documentos (%d bytes)", m.Tablas["usuario"], m.Tablas["obligado"], m.Objetos, m.Bytes)
}

func pedirContrasena(fichero string, confirmar bool) (string, error) {
	if fichero != "" {
		datos, err := os.ReadFile(fichero)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(datos), "\r\n"), nil
	}
	entrada := int(os.Stdin.Fd())
	if !term.IsTerminal(entrada) {
		return leerLinea(os.Stdin)
	}
	fmt.Fprint(os.Stderr, "Contraseña de la copia: ")
	primera, err := term.ReadPassword(entrada)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if confirmar {
		fmt.Fprint(os.Stderr, "Repítela: ")
		segunda, err := term.ReadPassword(entrada)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		if string(primera) != string(segunda) {
			return "", errors.New("las dos contraseñas no coinciden")
		}
	}
	return string(primera), nil
}

func leerLinea(r io.Reader) (string, error) {
	linea, err := bufio.NewReader(io.LimitReader(r, 4<<10)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	linea = strings.TrimRight(linea, "\r\n")
	if linea == "" {
		return "", errors.New("falta la contraseña de la copia en la entrada")
	}
	return linea, nil
}

func responderEscritorio(resultado any, err error) {
	if err != nil {
		json.NewEncoder(os.Stdout).Encode(map[string]string{"error": err.Error()})
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(resultado); err != nil {
		log.Fatal(err)
	}
}

func rutaDeEscritorio(ruta string) error {
	if ruta == "" || !filepath.IsAbs(ruta) {
		return errors.New("falta la carpeta de datos del escritorio (KUESTOR_DATOS_ESCRITORIO)")
	}
	return nil
}

type copiaHecha struct {
	Fichero    string `json:"fichero"`
	Usuarios   int    `json:"usuarios"`
	Obligados  int    `json:"obligados"`
	Documentos int    `json:"documentos"`
	Bytes      int64  `json:"bytes"`
}

func hecha(fichero string, m copia.Manifiesto) copiaHecha {
	return copiaHecha{Fichero: fichero, Usuarios: m.Tablas["usuario"], Obligados: m.Tablas["obligado"], Documentos: m.Objetos, Bytes: m.Bytes}
}

func abrirEscritorioInstalado(ctx context.Context, ruta string) (*plataforma, *os.File, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return nil, nil, err
	}
	instalada, err := escritorio.Instalada(ruta)
	if err != nil {
		return nil, nil, err
	}
	if !instalada {
		return nil, nil, errors.New("todavía no hay una instalación en este equipo")
	}
	cfg, reserva, err := escritorio.AbrirDatos(ruta, false)
	if err != nil {
		return nil, nil, err
	}
	p, err := abrirConError(ctx, cfg)
	if err != nil {
		reserva.Close()
		return nil, nil, err
	}
	return p, reserva, nil
}

func crearEnEscritorio(ctx context.Context, ruta, destino string) (copiaHecha, error) {
	if !filepath.IsAbs(destino) {
		return copiaHecha{}, errors.New("indica con -destino una ruta absoluta para la copia")
	}
	contrasena, err := leerLinea(os.Stdin)
	if err != nil {
		return copiaHecha{}, err
	}
	p, reserva, err := abrirEscritorioInstalado(ctx, ruta)
	if err != nil {
		return copiaHecha{}, err
	}
	defer reserva.Close()
	defer p.bd.Cerrar()
	manifiesto, err := copia.CrearFichero(ctx, instalacionDe(p), destino, contrasena, copia.OrigenEscritorio, time.Now())
	if err != nil {
		return copiaHecha{}, err
	}
	return hecha(destino, manifiesto), nil
}

type copiaRestaurada struct {
	copiaHecha
	CreadaEl string `json:"creada_el"`
	Origen   string `json:"origen"`
	Apartada string `json:"apartada,omitempty"`
	Aviso    string `json:"aviso,omitempty"`
}

func restaurarEnEscritorio(ctx context.Context, ruta, origen string, cifrar bool) (copiaRestaurada, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return copiaRestaurada{}, err
	}
	contrasena, err := leerLinea(os.Stdin)
	if err != nil {
		return copiaRestaurada{}, err
	}
	comprobada, err := comprobarCopia(origen, contrasena)
	if err != nil {
		return copiaRestaurada{}, err
	}
	apartada, err := escritorio.Apartar(ruta, time.Now())
	if err != nil {
		return copiaRestaurada{}, err
	}
	manifiesto, err := restaurarEnCarpetaNueva(ctx, ruta, origen, contrasena, cifrar)
	if err != nil {
		if errDesechar := escritorio.Desechar(ruta); errDesechar != nil {
			return copiaRestaurada{}, fmt.Errorf("%w; además, no se pudo quitar la instalación a medias de %s: %v", err, ruta, errDesechar)
		}
		if apartada != "" {
			if errDevolver := escritorio.Devolver(apartada, ruta); errDevolver != nil {
				return copiaRestaurada{}, fmt.Errorf("%w; además, %v", err, errDevolver)
			}
		}
		return copiaRestaurada{}, err
	}
	restaurada := copiaRestaurada{copiaHecha: hecha(origen, manifiesto), CreadaEl: comprobada.CreadaEl, Origen: comprobada.Origen, Apartada: apartada}
	if apartada != "" {
		err := conservarCopiaAutomatica(apartada, ruta)
		if err != nil {
			restaurada.Aviso = "La copia automática de la instalación anterior no se pudo conservar; vuelve a configurarla: " + err.Error()
		}
	}
	return restaurada, nil
}

func conservarCopiaAutomatica(apartada, ruta string) error {
	copias, activa, err := escritorio.LeerCopias(apartada)
	if err != nil || !activa {
		return err
	}
	contrasena, err := escritorio.ContrasenaDeCopias(copias)
	if err != nil {
		return err
	}
	nueva, err := escritorio.ConfigurarCopias(ruta, copias.Carpeta, contrasena)
	if err != nil {
		return err
	}
	nueva.Ultima = copias.Ultima
	return escritorio.GuardarCopias(ruta, nueva)
}

func comprobarCopia(origen, contrasena string) (copia.Manifiesto, error) {
	fichero, err := os.Open(origen)
	if err != nil {
		return copia.Manifiesto{}, err
	}
	defer fichero.Close()
	return copia.Comprobar(fichero, contrasena)
}

func restaurarEnCarpetaNueva(ctx context.Context, ruta, origen, contrasena string, cifrar bool) (copia.Manifiesto, error) {
	fichero, err := os.Open(origen)
	if err != nil {
		return copia.Manifiesto{}, err
	}
	defer fichero.Close()
	cfg, reserva, err := escritorio.AbrirDatos(ruta, cifrar)
	if err != nil {
		return copia.Manifiesto{}, err
	}
	defer reserva.Close()
	p, err := abrirConError(ctx, cfg)
	if err != nil {
		return copia.Manifiesto{}, err
	}
	defer p.bd.Cerrar()
	return copia.Restaurar(ctx, instalacionDe(p), bufio.NewReaderSize(fichero, 1<<20), contrasena)
}

type estadoCopias struct {
	Instalada  bool               `json:"instalada"`
	Automatica *escritorio.Copias `json:"automatica"`
	Minimo     int                `json:"minimo"`
	Nombre     string             `json:"nombre"`
}

func estadoEnEscritorio(ruta string) (estadoCopias, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return estadoCopias{}, err
	}
	instalada, err := escritorio.Instalada(ruta)
	if err != nil {
		return estadoCopias{}, err
	}
	estado := estadoCopias{Instalada: instalada, Minimo: copia.MinimoContrasena, Nombre: copia.NombreManual(time.Now())}
	copias, activa, err := escritorio.LeerCopias(ruta)
	if err != nil {
		return estadoCopias{}, err
	}
	if activa {
		estado.Automatica = &copias
	}
	return estado, nil
}

func configurarEnEscritorio(ruta, carpeta string, desactivar bool) (estadoCopias, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return estadoCopias{}, err
	}
	if instalada, err := escritorio.Instalada(ruta); err != nil || !instalada {
		return estadoCopias{}, errors.Join(err, errors.New("todavía no hay una instalación en este equipo"))
	}
	reserva, err := escritorio.Reservar(ruta)
	if err != nil {
		return estadoCopias{}, err
	}
	defer reserva.Close()
	if desactivar {
		if err := escritorio.DesactivarCopias(ruta); err != nil {
			return estadoCopias{}, err
		}
		return estadoEnEscritorio(ruta)
	}
	contrasena, err := leerLinea(os.Stdin)
	if err != nil {
		return estadoCopias{}, err
	}
	if err := copia.ValidarContrasena(contrasena); err != nil {
		return estadoCopias{}, err
	}
	if _, err := escritorio.ConfigurarCopias(ruta, carpeta, contrasena); err != nil {
		return estadoCopias{}, err
	}
	return estadoEnEscritorio(ruta)
}

type copiaAutomaticaHecha struct {
	Hecha    bool        `json:"hecha"`
	Motivo   string      `json:"motivo,omitempty"`
	Copia    *copiaHecha `json:"copia,omitempty"`
	Borradas []string    `json:"borradas,omitempty"`
	Aviso    string      `json:"aviso,omitempty"`
}

func copiaAutomatica(ctx context.Context, ruta string, ahora time.Time) (copiaAutomaticaHecha, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return copiaAutomaticaHecha{}, err
	}
	copias, activa, err := escritorio.LeerCopias(ruta)
	if err != nil {
		return copiaAutomaticaHecha{}, err
	}
	if !activa {
		return copiaAutomaticaHecha{Motivo: "la copia automática no está activada"}, nil
	}
	if !copia.Toca(copias.Ultima, ahora) {
		return copiaAutomaticaHecha{Motivo: "ya hay una copia automática de hoy"}, nil
	}
	resultado, err := hacerCopiaAutomatica(ctx, ruta, copias, ahora)
	if err != nil {
		copias.Fallo, copias.FalloEl = err.Error(), ahora.Format(time.RFC3339)
		if errGuardar := escritorio.GuardarCopias(ruta, copias); errGuardar != nil {
			return copiaAutomaticaHecha{}, fmt.Errorf("%w; además, no se pudo anotar el fallo: %v", err, errGuardar)
		}
		return copiaAutomaticaHecha{}, err
	}
	copias.Ultima, copias.Fallo, copias.FalloEl = ahora.Format(time.RFC3339), "", ""
	copias.Aviso, copias.AvisoEl = resultado.Aviso, ""
	if resultado.Aviso != "" {
		copias.AvisoEl = ahora.Format(time.RFC3339)
	}
	if err := escritorio.GuardarCopias(ruta, copias); err != nil {
		return copiaAutomaticaHecha{}, fmt.Errorf("la copia quedó en %s, pero no se pudo anotar: %w", resultado.Copia.Fichero, err)
	}
	return resultado, nil
}

func anotarFalloEnEscritorio(ruta string, ahora time.Time) (estadoCopias, error) {
	if err := rutaDeEscritorio(ruta); err != nil {
		return estadoCopias{}, err
	}
	motivo, err := leerLinea(os.Stdin)
	if err != nil {
		return estadoCopias{}, err
	}
	if err := escritorio.AnotarFallo(ruta, motivo, ahora); err != nil {
		return estadoCopias{}, err
	}
	return estadoEnEscritorio(ruta)
}

func hacerCopiaAutomatica(ctx context.Context, ruta string, copias escritorio.Copias, ahora time.Time) (copiaAutomaticaHecha, error) {
	contrasena, err := escritorio.ContrasenaDeCopias(copias)
	if err != nil {
		return copiaAutomaticaHecha{}, err
	}
	entradas, err := os.ReadDir(copias.Carpeta)
	if err != nil {
		return copiaAutomaticaHecha{}, fmt.Errorf("la carpeta de las copias no está disponible (%s): %w", copias.Carpeta, err)
	}
	var avisos []error
	for _, e := range entradas {
		if info, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), copia.PrefijoTemporal) && ahora.Sub(info.ModTime()) > time.Hour {
			if err := os.Remove(filepath.Join(copias.Carpeta, e.Name())); err != nil {
				avisos = append(avisos, fmt.Errorf("no se pudo borrar la copia a medias %s: %w", e.Name(), err))
			}
		}
	}
	p, reserva, err := abrirEscritorioInstalado(ctx, ruta)
	if err != nil {
		return copiaAutomaticaHecha{}, err
	}
	defer reserva.Close()
	defer p.bd.Cerrar()
	fichero := filepath.Join(copias.Carpeta, copia.NombreAutomatico(ahora))
	manifiesto, err := copia.CrearFichero(ctx, instalacionDe(p), fichero, contrasena, copia.OrigenEscritorio, ahora)
	if err != nil {
		return copiaAutomaticaHecha{}, err
	}
	copiaDeHoy := hecha(fichero, manifiesto)
	resultado := copiaAutomaticaHecha{Hecha: true, Copia: &copiaDeHoy}
	entradas, err = os.ReadDir(copias.Carpeta)
	if err != nil {
		avisos = append(avisos, fmt.Errorf("no se pudieron repasar las copias antiguas: %w", err))
	}
	nombres := make([]string, 0, len(entradas))
	for _, e := range entradas {
		nombres = append(nombres, e.Name())
	}
	for _, sobrante := range copia.Sobrantes(nombres, copia.CopiasAutomaticas) {
		if err := os.Remove(filepath.Join(copias.Carpeta, sobrante)); err != nil {
			avisos = append(avisos, fmt.Errorf("no se pudo borrar la copia antigua %s: %w", sobrante, err))
			continue
		}
		resultado.Borradas = append(resultado.Borradas, sobrante)
	}
	if len(avisos) > 0 {
		resultado.Aviso = errors.Join(avisos...).Error()
	}
	return resultado, nil
}
