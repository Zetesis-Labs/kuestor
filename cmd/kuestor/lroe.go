package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/estructurar"
	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
	"github.com/Zetesis-Labs/kuestor/internal/servidor"
)

const lroeUsage = `Uso: archivo lroe <orden> [opciones]

Órdenes:
  faltan      compara las reglas recurrentes (asistencia/recurrentes.json) con el libro y lista lo que falta,
              está anulado o difiere (-raiz, -hoy)
  preparar    escribe un expediente en originales/lroe/envios/ con las anotaciones pendientes de una operación,
              validado contra el XSD, sin enviarlo (-raiz, -nombre, -operacion A00|M00, -regla, -hasta, -ejercicio)
  gastos      prepara la reescritura de facturas recibidas ya anotadas (2.1) con las decisiones del titular de un
              fichero de ajustes: una semilla de alta solo para el entorno de pruebas y la modificación, las dos
              copiadas de la última consulta guardada y validadas contra el XSD (-raiz, -ajustes, -nombre)
  bienes      prepara el alta de bienes afectos o de inversión (3.1) de un fichero de altas y avisa de las
              referencias del 2.1 que no tienen alta (-raiz, -altas, -ajustes, -nombre)
  altas       prepara el alta en el 2.1 de facturas recibidas que faltan en el LROE, con sus datos tomados del
              documento (-raiz, -facturas, -altas-bienes, -nombre)
  anular      prepara la anulación de gastos sin factura (2.2) ya anotados, por su clave, y la semilla de alta solo
              para el entorno de pruebas; las dos validadas contra el XSD, sin enviarlas (-raiz, -nombre) <clave>...
  retirar     deja fuera de uso un expediente no enviado al real, con su motivo (-raiz, -motivo) <carpeta>
  enviar      manda un expediente al LROE, al entorno de pruebas con -pruebas o al real sin él; pide la contraseña
              del certificado; tras un envío real aceptado consulta el LROE e importa (-raiz, -pruebas) <carpeta>`

func lroeCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, lroeUsage)
		os.Exit(2)
	}
	switch args[0] {
	case "faltan":
		lroeMissing(args[1:])
	case "preparar":
		lroePrepare(args[1:])
	case "gastos":
		lroeExpenses(args[1:])
	case "bienes":
		lroeAssets(args[1:])
	case "altas":
		lroeNewExpenses(args[1:])
	case "anular":
		lroeCancel(args[1:])
	case "retirar":
		lroeWithdraw(args[1:])
	case "enviar":
		lroeSend(args[1:])
	default:
		fmt.Fprintln(os.Stderr, lroeUsage)
		os.Exit(2)
	}
}

func euros(amount string) string {
	whole, cents, _ := strings.Cut(amount, ".")
	return whole + "," + cents + " €"
}

func describe(item recurrentes.Comparada) string {
	line := fmt.Sprintf("%-8s %s  %s · %s  %s", item.Estado, item.Gasto.FechaOperacion, item.Descripcion, item.Mes, euros(item.Gasto.Importe))
	switch item.Estado {
	case recurrentes.Difiere:
		line += fmt.Sprintf("  (en el LROE %s)", euros(item.Existente.Importe))
	case recurrentes.Anulada:
		line += "  (anulada en el LROE)"
	}
	if item.Estado != recurrentes.Cuadra {
		line += "  → " + map[string]string{lroe.Alta: "alta", lroe.Modificacion: "modificación"}[recurrentes.Operacion(item)]
	}
	return line
}

// accepted son las claves de las esperadas que el titular marcó como aceptadas en la cola: no se anotan.
func accepted(root string, compared []recurrentes.Comparada) map[string]bool {
	var file tratamientos.Archivo
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(servidor.RutaTratamientos)), &file); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	return tratamientos.FaltasAceptadas(file.Tratamientos, compared)
}

func lroeMissing(args []string) {
	flags := flag.NewFlagSet("lroe faltan", flag.ExitOnError)
	today := flags.String("hoy", time.Now().Format(time.DateOnly), "fecha hasta la que se esperan anotaciones")
	root := repository(flags, args)
	compared, err := lroeapi.Comparadas(root, *today)
	if err != nil {
		log.Fatal(err)
	}
	pending := recurrentes.Pendientes(compared)
	skip := accepted(root, compared)
	for _, item := range pending {
		line := describe(item)
		if skip[item.Gasto.ID()] {
			line += "  (aceptada en la cola: no se anota)"
		}
		fmt.Println(line)
	}
	fmt.Printf("%d esperadas, %d cuadran, %d pendientes, %d aceptadas.\n", len(compared), len(compared)-len(pending), len(pending)-len(skip), len(skip))
}

func lroePrepare(args []string) {
	flags := flag.NewFlagSet("lroe preparar", flag.ExitOnError)
	name := flags.String("nombre", "", "nombre del expediente: minúsculas, cifras y guiones (p. ej. reta-2026)")
	operation := flags.String("operacion", lroe.Alta, "A00 para las que faltan, M00 para las anuladas o con otro importe")
	rule := flags.String("regla", "", "solo las de esta regla")
	until := flags.String("hasta", "", "solo hasta este mes (aaaa-mm)")
	year := flags.String("ejercicio", "", "ejercicio del expediente; obligatorio si las pendientes abarcan varios")
	today := flags.String("hoy", time.Now().Format(time.DateOnly), "fecha hasta la que se esperan anotaciones")
	root := repository(flags, args)
	if *name == "" {
		log.Fatal("falta -nombre")
	}
	compared, err := lroeapi.Comparadas(root, *today)
	if err != nil {
		log.Fatal(err)
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	expediente, err := lroeapi.PrepararPendientes(root, dir, time.Now(), compared, lroeapi.OpcionesPreparar{Nombre: *name,
		Operacion: *operation, Regla: *rule, Hasta: *until, Ejercicio: *year, Aceptadas: accepted(root, compared)})
	if err != nil {
		log.Fatalf("%v; mira «kuestor lroe faltan»", err)
	}
	regenerate(root)
	for _, item := range expediente.Registros {
		fmt.Println("  " + item.Titulo)
	}
	fmt.Printf("Expediente %s preparado: %s %s del %s con %d anotaciones, validado contra %s.\n", expediente.Carpeta(),
		map[string]string{lroe.Alta: "alta", lroe.Modificacion: "modificación", lroe.Anulacion: "anulación"}[expediente.Operacion],
		expediente.Subcapitulo, expediente.Ejercicio, len(expediente.Registros), expediente.Esquema)
	fmt.Printf("Pruébalo con «archivo lroe enviar -pruebas %s» y, si responde Correcto, envíalo sin -pruebas.\n", expediente.Carpeta())
}

func lroeExpenses(args []string) {
	flags := flag.NewFlagSet("lroe gastos", flag.ExitOnError)
	file := flags.String("ajustes", "", "fichero de ajustes relativo a la raíz, p. ej. asistencia/lroe-gastos-2024.json")
	name := flags.String("nombre", "", "nombre del expediente de modificación; la semilla de pruebas añade -semilla")
	withSeed := flags.Bool("semilla", true, "preparar también la semilla de alta para el entorno de pruebas")
	root := repository(flags, args)
	if *file == "" || *name == "" {
		log.Fatal("faltan -ajustes y -nombre")
	}
	var ajustes lroeapi.Ajustes
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(*file)), &ajustes); err != nil {
		log.Fatal(err)
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil {
		log.Fatalf("no hay certificado guardado en %s: %v", dir, err)
	}
	moment := time.Now()
	var seed *lroeapi.Expediente
	if *withSeed {
		if seed, err = lroeapi.PrepararGastos(root, moment, *name+"-semilla", holder.Obligado, ajustes, lroe.Alta); err != nil {
			log.Fatal(err)
		}
	}
	change, err := lroeapi.PrepararGastos(root, moment.Add(time.Second), *name, holder.Obligado, ajustes, lroe.Modificacion)
	if err != nil {
		log.Fatal(err)
	}
	regenerate(root)
	total := 0
	for _, item := range change.Registros {
		fmt.Println(item.Titulo)
		for _, c := range item.Cambios {
			fmt.Printf("  %s: %q → %q\n", c.Campo, c.Antes, c.Despues)
		}
		total += len(item.Cambios)
	}
	if seed != nil {
		fmt.Printf("Semilla %s: alta de %d facturas copiadas tal cual de %s, solo para el entorno de pruebas.\n", seed.Carpeta(), len(seed.Registros), seed.Base)
	}
	fmt.Printf("Modificación %s: %d facturas del %s con %d cambios, validada contra %s.\n", change.Carpeta(), len(change.Registros),
		change.Ejercicio, total, change.Esquema)
	fmt.Println("Ensayo: «Probar en pruebas» la semilla y después la modificación; al real solo con la verificación de pruebas sin diferencias.")
}

func lroeAssets(args []string) {
	flags := flag.NewFlagSet("lroe bienes", flag.ExitOnError)
	file := flags.String("altas", "", "fichero de altas relativo a la raíz, p. ej. asistencia/lroe-bienes-2024.json")
	expenses := flags.String("ajustes", "", "fichero de ajustes del 2.1 cuyas referencias de bien tienen que darse de alta")
	name := flags.String("nombre", "", "nombre del expediente")
	root := repository(flags, args)
	if *file == "" || *name == "" {
		log.Fatal("faltan -altas y -nombre")
	}
	var bienes lroeapi.Bienes
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(*file)), &bienes); err != nil {
		log.Fatal(err)
	}
	if *expenses != "" {
		var ajustes lroeapi.Ajustes
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(*expenses)), &ajustes); err != nil {
			log.Fatal(err)
		}
		if missing := lroeapi.ReferenciasSinAlta(ajustes, bienes); len(missing) > 0 {
			log.Fatalf("referencias del 2.1 sin alta: %s", strings.Join(missing, ", "))
		}
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil {
		log.Fatalf("no hay certificado guardado en %s: %v", dir, err)
	}
	expediente, err := lroeapi.PrepararBienes(root, time.Now(), *name, holder.Obligado, bienes)
	if err != nil {
		log.Fatal(err)
	}
	regenerate(root)
	for _, item := range expediente.Registros {
		fmt.Println("  " + item.Titulo)
	}
	fmt.Printf("Alta de %d bienes del %s en %s, validada contra %s.\n", len(expediente.Registros), expediente.Ejercicio,
		expediente.Carpeta(), expediente.Esquema)
}

func lroeNewExpenses(args []string) {
	flags := flag.NewFlagSet("lroe altas", flag.ExitOnError)
	file := flags.String("facturas", "", "fichero de facturas relativo a la raíz, p. ej. asistencia/lroe-altas-gastos-2024.json")
	assets := flags.String("altas-bienes", "", "fichero de altas de bienes donde tienen que estar las referencias de bien de las facturas")
	name := flags.String("nombre", "", "nombre del expediente")
	root := repository(flags, args)
	if *file == "" || *name == "" {
		log.Fatal("faltan -facturas y -nombre")
	}
	var altas lroeapi.AltasGastos
	if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(*file)), &altas); err != nil {
		log.Fatal(err)
	}
	if *assets != "" {
		var bienes lroeapi.Bienes
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(*assets)), &bienes); err != nil {
			log.Fatal(err)
		}
		known := map[string]bool{}
		for _, b := range bienes.Bienes {
			known[b.Referencia] = true
		}
		for _, f := range altas.Facturas {
			for _, l := range f.Lineas {
				if ref := l["ReferenciaBien"]; ref != "" && !known[ref] {
					log.Fatalf("la referencia de bien %s de la factura %s no tiene alta en %s", ref, f.Numero, *assets)
				}
			}
		}
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil || holder == nil {
		log.Fatalf("no hay certificado guardado en %s: %v", dir, err)
	}
	expediente, err := lroeapi.PrepararAltaGastos(root, time.Now(), *name, holder.Obligado, altas)
	if err != nil {
		log.Fatal(err)
	}
	regenerate(root)
	for _, item := range expediente.Registros {
		fmt.Println("  " + item.Titulo)
	}
	fmt.Printf("Alta de %d facturas del %s en %s, validada contra %s.\n", len(expediente.Registros), expediente.Ejercicio,
		expediente.Carpeta(), expediente.Esquema)
}

func lroeCancel(args []string) {
	flags := flag.NewFlagSet("lroe anular", flag.ExitOnError)
	name := flags.String("nombre", "", "nombre del expediente de anulación; la semilla de pruebas añade -semilla")
	root := repository(flags, args)
	if *name == "" || flags.NArg() == 0 {
		log.Fatal("indica -nombre y la clave de cada gasto sin factura, p. ej. 2.2|2025-12-31|276300|625|1")
	}
	existing, err := lroeapi.GastosSinFacturaDelLibro(root)
	if err != nil {
		log.Fatal(err)
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil {
		log.Fatal(err)
	}
	if holder == nil {
		log.Fatal("no hay certificado guardado: el expediente va a nombre de su titular")
	}
	seed, expediente, err := lroeapi.PrepararAnulacionSinFactura(root, time.Now(), *name, holder.Obligado, existing, flags.Args())
	if err != nil {
		log.Fatal(err)
	}
	regenerate(root)
	for _, item := range expediente.Registros {
		fmt.Println("  " + item.Titulo)
	}
	fmt.Printf("Semilla %s y anulación %s preparadas, validadas contra %s.\n", seed.Carpeta(), expediente.Carpeta(), expediente.Esquema)
	fmt.Printf("Ensaya la semilla y luego la anulación con «kuestor lroe enviar -pruebas»; si responde Correcto, envía la anulación sin -pruebas.\n")
}

func lroeWithdraw(args []string) {
	flags := flag.NewFlagSet("lroe retirar", flag.ExitOnError)
	reason := flags.String("motivo", "", "por qué se retira")
	root := repository(flags, args)
	expediente, err := lroeapi.LeerExpediente(root, flags.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	if err := lroeapi.Retirar(root, expediente, time.Now(), *reason); err != nil {
		log.Fatal(err)
	}
	regenerate(root)
	fmt.Printf("Expediente %s retirado: %s.\n", expediente.Carpeta(), expediente.Retirado)
}

func regenerate(root string) {
	products, err := estructurar.Build(root)
	if err != nil {
		log.Fatal(err)
	}
	if err := estructurar.Write(root, products); err != nil {
		log.Fatal(err)
	}
}

// askPassword pide la contraseña sin eco en la terminal; sin terminal (por ejemplo desde el «!» de una sesión de
// agente) abre un diálogo del sistema con respuesta oculta, y si tampoco lo hay lee una línea de la entrada.
func askPassword(prompt string) string {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, prompt)
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			log.Fatal(err)
		}
		return string(password)
	}
	if osascript, err := exec.LookPath("osascript"); err == nil {
		script := fmt.Sprintf(`text returned of (display dialog %q default answer "" with hidden answer with title "Archivo fiscal: LROE")`, prompt)
		output, err := exec.Command(osascript, "-e", script).Output()
		if err != nil {
			return ""
		}
		return strings.TrimRight(string(output), "\r\n")
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func lroeSend(args []string) {
	flags := flag.NewFlagSet("lroe enviar", flag.ExitOnError)
	trial := flags.Bool("pruebas", false, "enviar al entorno de pruebas de Batuz en vez de al LROE real")
	root := repository(flags, args)
	if flags.NArg() != 1 {
		log.Fatal("indica la carpeta del expediente, p. ej. originales/lroe/envios/2026-10-22T090000-reta-2026")
	}
	expediente, err := lroeapi.LeerExpediente(root, flags.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	if !*trial && expediente.Real != nil {
		log.Fatalf("%s ya se envió al LROE real el %s (%s); prepara otro expediente", expediente.Carpeta(), expediente.Real.Momento, expediente.Estado)
	}
	dir, err := lroeapi.Directorio()
	if err != nil {
		log.Fatal(err)
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil {
		log.Fatal(err)
	}
	if holder == nil {
		log.Fatal("no hay certificado guardado: súbelo desde el panel")
	}
	target, origin, url := "al LROE REAL", "del LROE REAL", lroeapi.Presentacion
	if *trial {
		target, origin, url = "al entorno de PRUEBAS", "del entorno de PRUEBAS", lroeapi.PresentacionPruebas
	}
	fmt.Fprintf(os.Stderr, "Se va a enviar %s el expediente %s: %s %s del %s, %d anotaciones.\n", target, expediente.Carpeta(),
		map[string]string{lroe.Alta: "alta", lroe.Modificacion: "modificación", lroe.Anulacion: "anulación"}[expediente.Operacion],
		expediente.Subcapitulo, expediente.Ejercicio, len(expediente.Registros))
	for _, item := range expediente.Registros {
		fmt.Fprintln(os.Stderr, "  "+item.Titulo)
	}
	password := askPassword("Contraseña del certificado (vacía para cancelar): ")
	if password == "" {
		log.Fatal("cancelado")
	}
	send, err := lroeapi.ConectarA(dir, password, url)
	if err != nil {
		log.Fatal(err)
	}
	if !*trial {
		consult, err := lroeapi.ConectarA(dir, password, lroeapi.Consulta)
		if err != nil {
			log.Fatal(err)
		}
		if err := lroeapi.ComprobarVigentes(root, expediente, consult); err != nil {
			log.Fatalf("No se envía: %v", err)
		}
		if expediente.TrasladoOrigen != "" {
			if err := lroeapi.ComprobarTrasladoDestino(root, expediente, consult); err != nil {
				log.Fatalf("No se envía: %v", err)
			}
		}
		if expediente.TrasladoDestino != "" {
			if err := lroeapi.ComprobarTrasladoOrigen(root, expediente, consult); err != nil {
				log.Fatalf("No se envía: %v", err)
			}
		}
	}
	now := time.Now()
	sendErr := lroeapi.Enviar(root, expediente, now, send, *trial)
	attempt := expediente.Real
	if *trial {
		attempt = expediente.Pruebas
	}
	fmt.Printf("Respuesta %s: %s\n", origin, attempt.Resumen(expediente.Registros))
	if sendErr != nil {
		regenerate(root)
		log.Fatal(sendErr)
	}
	if *trial {
		consult, err := lroeapi.ConectarA(dir, password, lroeapi.ConsultaPruebas)
		if err == nil {
			err = lroeapi.VerificarEnPruebas(root, expediente, now, consult)
		}
		if err != nil {
			fmt.Println("No se pudo verificar en pruebas:", err)
		} else if summary := expediente.Pruebas.Verificacion.Resumen(); summary != "" {
			fmt.Println(summary)
		}
	}
	if *trial || expediente.Estado == "rechazado" {
		regenerate(root)
		fmt.Printf("Expediente %s: %s.\n", expediente.Carpeta(), expediente.Estado)
		return
	}
	consult, err := lroeapi.ConectarA(dir, password, lroeapi.Consulta)
	if err != nil {
		log.Fatal(err)
	}
	years, err := lroeapi.Ejercicios(root, now)
	if err != nil {
		log.Fatal(err)
	}
	if !slices.Contains(years, expediente.Ejercicio) {
		years = append(years, expediente.Ejercicio)
		slices.Sort(years)
	}
	message, written, err := lroeapi.Sincronizar(root, time.Now(), *holder, years, consult)
	if err != nil {
		regenerate(root)
		log.Fatal(err)
	}
	fmt.Println(message)
	if err := lroeapi.VerificarEnReal(root, expediente, now); err != nil {
		fmt.Println("No se pudo verificar:", err)
	} else if summary := expediente.Real.Verificacion.Resumen(); summary != "" {
		fmt.Println(summary)
	}
	if written {
		summary, err := importar.RunConOpciones(root, importar.Opciones{Hoy: now.Format(time.DateOnly)})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(summary)
	} else {
		regenerate(root)
	}
	fmt.Printf("Expediente %s: %s.\n", expediente.Carpeta(), expediente.Estado)
}
