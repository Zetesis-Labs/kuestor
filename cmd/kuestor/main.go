package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/estructurar"
	"github.com/Zetesis-Labs/kuestor/internal/extraccion"
	"github.com/Zetesis-Labs/kuestor/internal/holdedapi"
	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/programa"
	"github.com/Zetesis-Labs/kuestor/internal/servidor"
	"github.com/Zetesis-Labs/kuestor/internal/verificar"
)

const usage = `Uso: kuestor <orden> [opciones]

Producto (PostgreSQL y almacén de objetos; configuración por variables KUESTOR_*):
  servir      panel con acceso por usuario y un árbol de trabajo por obligado
  migrar      carga un archivo existente en la base y el almacén (-raiz, -config, -correo, -fichero-contrasena)
  usuarios    crear o cambiar la contraseña de un usuario («kuestor usuarios» lista sus órdenes)
  obligados   dar de alta un obligado sin archivo previo o listar los que hay («kuestor obligados» lista sus órdenes)
  ficheros    subir un fichero a la instancia de un obligado (-obligado, -destino)
  copia       copia de seguridad cifrada de toda la instalación, portable entre servidor y escritorio («kuestor copia» lista sus órdenes)
  mcp         puente por entrada y salida estándar al MCP de la aplicación de escritorio abierta (-datos)

Sobre un árbol de ficheros (-raiz):
  servir-raiz panel y archivos registrados en http://127.0.0.1 sin base de datos (-puerto, -raiz)
  verificar   estructura y evidencia del archivo de asistencia (-raiz)
  importar    baja de la API de Holded el PDF de las facturas emitidas si hay clave, registra las exportaciones nuevas del LROE, regenera datos/ e informa de lo que cambió (-raiz, -sin-holded)
  holded-adjuntos
              baja de Holded el PDF de las facturas y abonos emitidos que falten (-raiz, -hoy, -maximo)
  extraer     texto de los PDF de Hacienda y de las facturas en extracciones/ (-raiz)
  catalogar   añade al catálogo de Hacienda los PDF que no figuran ni documenta asistencia (-raiz)
  extraer-casillas
              valores y casillas de los PDF de Hacienda y del NAS (-raiz)
  estructurar JSON de datos/ a partir de extracciones e inventarios (-raiz, -check)
  lroe        faltan, preparar y enviar anotaciones al LROE («archivo lroe» lista sus órdenes)`

func main() {
	programa.Hijo()
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "servir":
		servirProducto(os.Args[2:])
	case "servir-raiz":
		serve(os.Args[2:])
	case "migrar":
		migrarCommand(os.Args[2:])
	case "usuarios":
		usuariosCommand(os.Args[2:])
	case "obligados":
		obligadosCommand(os.Args[2:])
	case "ficheros":
		ficherosCommand(os.Args[2:])
	case "mcp":
		puenteMCP(os.Args[2:])
	case "copia":
		copiaCommand(os.Args[2:])
	case "verificar":
		verify(os.Args[2:])
	case "estructurar":
		structure(os.Args[2:])
	case "importar":
		importCommand(os.Args[2:])
	case "holded-adjuntos":
		holdedAdjuntos(os.Args[2:])
	case "lroe":
		lroeCommand(os.Args[2:])
	case "extraer":
		run(os.Args[2:], "extraer", extraer)
	case "catalogar":
		run(os.Args[2:], "catalogar", extraccion.Catalog)
	case "extraer-casillas":
		run(os.Args[2:], "extraer-casillas", extraccion.Boxes)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
}

func repository(flags *flag.FlagSet, args []string) string {
	root := flags.String("raiz", ".", "raíz del repositorio")
	flags.Parse(args)
	absolute, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(absolute, "datos", "fuentes.json")); err != nil {
		log.Fatalf("%s no es la raíz del archivo: falta datos/fuentes.json", absolute)
	}
	return absolute
}

func verify(args []string) {
	root := repository(flag.NewFlagSet("verificar", flag.ExitOnError), args)
	errors, documents, sources := verificar.Validate(root)
	if len(errors) > 0 {
		fmt.Fprintln(os.Stderr, strings.Join(errors, "\n"))
		os.Exit(1)
	}
	fmt.Printf("OK: %d JSON y %d fuentes. Estructura y evidencia coherentes; no es validación fiscal.\n", documents, sources)
	if pending := verificar.UnlinkedOriginals(root); len(pending) > 0 {
		fmt.Println(verificar.Report(pending))
	}
}

func run(args []string, name string, command func(root string) (string, error)) {
	summary, err := command(repository(flag.NewFlagSet(name, flag.ExitOnError), args))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(summary)
}

func extraer(root string) (string, error) {
	bizkaia, err := extraccion.Bizkaia(root)
	if err != nil {
		return "", err
	}
	facturas, err := extraccion.Facturas(root)
	return bizkaia + "\n" + facturas, err
}

func importCommand(args []string) {
	flags := flag.NewFlagSet("importar", flag.ExitOnError)
	manual := flags.Bool("sin-holded", false, "no bajar de Holded el PDF de las facturas emitidas")
	root := repository(flags, args)
	summary, err := importar.RunConOpciones(root, importar.Opciones{Holded: !*manual, Hoy: time.Now().Format(time.DateOnly)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(summary)
}

func structure(args []string) {
	flags := flag.NewFlagSet("estructurar", flag.ExitOnError)
	check := flags.Bool("check", false, "verifica estructura reproducible y fuentes sin escribir")
	root := repository(flags, args)
	products, err := estructurar.Build(root)
	if err != nil {
		log.Fatal(err)
	}
	if *check {
		if stale := estructurar.Stale(root, products); len(stale) > 0 {
			log.Fatal("Datos ausentes o desactualizados: " + strings.Join(stale, ", "))
		}
	} else if err := estructurar.Write(root, products); err != nil {
		log.Fatal(err)
	}
	fmt.Println(estructurar.Summary(products))
}

func serve(args []string) {
	flags := flag.NewFlagSet("servir", flag.ExitOnError)
	port := flags.Int("puerto", 5180, "puerto local")
	absolute := repository(flags, args)
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("Archivo en http://%s", address)
	log.Fatal(http.ListenAndServe(address, servidor.Handler(absolute)))
}

func holdedAdjuntos(args []string) {
	flags := flag.NewFlagSet("holded-adjuntos", flag.ExitOnError)
	hoy := flags.String("hoy", time.Now().Format(time.DateOnly), "fecha de la descarga")
	maximo := flags.Int("maximo", 0, "tope de ficheros nuevos en esta ejecución (0 = sin tope)")
	root := repository(flags, args)
	clave, err := holdedapi.Clave()
	if err != nil {
		log.Fatal(err)
	}
	if clave == "" {
		log.Fatal("falta la clave de la API de Holded (HOLDED_API_KEY o ~/.config/archivo-fiscal/holded-api-key)")
	}
	resumen, _, err := holdedapi.PDFEmitidas(root, *hoy, holdedapi.Nuevo(clave), *maximo)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resumen)
}
