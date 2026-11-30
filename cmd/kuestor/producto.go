package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/config"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/migracion"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/web"
	"github.com/Zetesis-Labs/kuestor/internal/version"
)

type plataforma struct {
	config    config.Config
	bd        *bd.BD
	instancia *instancia.Servicio
	acceso    *acceso.Servicio
}

func abrirPlataforma(ctx context.Context) *plataforma {
	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal(err)
	}
	return abrirConfigurada(ctx, cfg)
}

func abrirConfigurada(ctx context.Context, cfg config.Config) *plataforma {
	p, err := abrirConError(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

func abrirConError(ctx context.Context, cfg config.Config) (*plataforma, error) {
	if len(cfg.Anteriores) > 0 {
		log.Printf("configuración con el prefijo anterior (%s): renombra esas variables a KUESTOR_*; cubo del almacén: %s", strings.Join(cfg.Anteriores, ", "), cfg.S3Cubo)
	}
	var base *bd.BD
	var err error
	if cfg.SQLite != "" {
		base, err = bd.AbrirSQLite(ctx, cfg.SQLite, cfg.ClaveSQLite)
	} else {
		base, err = bd.Abrir(ctx, cfg.BDURL)
	}
	if err != nil {
		return nil, fmt.Errorf("base de datos: %w", err)
	}
	if err := base.Migrar(ctx); err != nil {
		base.Cerrar()
		return nil, fmt.Errorf("migraciones: %w", err)
	}
	almacen, err := abrirAlmacen(ctx, cfg)
	if err != nil {
		base.Cerrar()
		return nil, fmt.Errorf("almacén de objetos: %w", err)
	}
	if err := almacen.AsegurarCubo(ctx); err != nil {
		base.Cerrar()
		return nil, fmt.Errorf("almacén %s: %w", almacen.Cubo(), err)
	}
	servicio := &acceso.Servicio{BD: base, CookieSegura: cfg.CookieSegura}
	if cfg.OIDCEmisor != "" {
		servicio.OIDC = &acceso.OIDC{Emisor: cfg.OIDCEmisor, Cliente: cfg.OIDCCliente, Secreto: cfg.OIDCSecreto, Nombre: cfg.OIDCNombre,
			Vuelta: cfg.URLPublica + acceso.RutaVueltaOIDC, HTTP: &http.Client{Timeout: 15 * time.Second}}
	}
	if cfg.URLPublica != "" {
		servicio.OAuth = &acceso.OAuth{Emisor: cfg.URLPublica, Clave: acceso.ClaveDeClientes(cfg.ClaveSecretos)}
	}
	if cfg.MCPAudiencia != "" {
		servicio.Portador = &acceso.Portador{Emisor: cfg.OIDCEmisor, Audiencia: cfg.MCPAudiencia, Solicitantes: cfg.MCPSolicitantes,
			HTTP: &http.Client{Timeout: 15 * time.Second}}
	}
	return &plataforma{config: cfg, bd: base,
		instancia: &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: cfg.ClaveSecretos},
		acceso:    servicio}, nil
}

func abrirAlmacen(ctx context.Context, cfg config.Config) (objetos.Almacen, error) {
	if cfg.ObjetosCarpeta != "" {
		return objetos.AbrirCarpeta(cfg.ObjetosCarpeta)
	}
	return objetos.Abrir(ctx, objetos.Opciones{Endpoint: cfg.S3Endpoint, Region: cfg.S3Region, Cubo: cfg.S3Cubo,
		Clave: cfg.S3Clave, Secreto: cfg.S3Secreto, EstiloRuta: cfg.S3Endpoint != ""})
}

func servirProducto(args []string) {
	flags := flag.NewFlagSet("servir", flag.ExitOnError)
	local := flags.Bool("escritorio", false, "servidor local controlado por la ventana de Kuestor")
	cifrar := flags.Bool("cifrar-base", false, "cifrar la base al crear la instancia de escritorio")
	flags.Parse(args)
	if *cifrar && !*local {
		log.Fatal("-cifrar-base requiere -escritorio")
	}
	salida := 0
	defer func() {
		if salida != 0 {
			os.Exit(salida)
		}
	}()
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	var p *plataforma
	if *local {
		cfg, bloqueo, err := escritorio.Abrir(os.Getenv("KUESTOR_DATOS_ESCRITORIO"), os.Getenv("KUESTOR_PANEL"), *cifrar)
		if err != nil {
			log.Fatal(err)
		}
		defer bloqueo.Close()
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			parar()
		}()
		p = abrirConfigurada(ctx, cfg)
	} else {
		p = abrirPlataforma(ctx)
	}
	defer p.bd.Cerrar()
	if err := os.MkdirAll(p.config.Trabajo, 0o700); err != nil {
		log.Fatal(err)
	}
	if borradas, err := p.acceso.Limpiar(ctx); err != nil {
		log.Printf("sesiones caducadas: %v", err)
	} else if borradas > 0 {
		log.Printf("%d sesiones caducadas borradas", borradas)
	}
	if p.acceso.OIDC != nil {
		log.Printf("entrada también con %s (%s)", p.acceso.OIDC.Nombre, p.acceso.OIDC.Emisor)
	}
	if p.acceso.OAuth != nil {
		log.Printf("MCP en %s con entrada OAuth propia", p.acceso.OAuth.Recurso())
	} else if !*local {
		log.Printf("sin KUESTOR_URL_PUBLICA no hay MCP")
	}
	if p.acceso.Portador != nil {
		log.Printf("el MCP acepta también tokens de %s con audiencia %s", p.acceso.Portador.Emisor, p.acceso.Portador.Audiencia)
	}
	servidor := &web.Servidor{Acceso: p.acceso, Instancia: p.instancia, Trabajo: p.config.Trabajo, Panel: p.config.Panel,
		URLPublica: p.config.URLPublica, Escritorio: *local, Version: version.Kuestor}
	escucha, err := net.Listen("tcp", p.config.Direccion)
	if err != nil {
		log.Fatal(err)
	}
	defer escucha.Close()
	direccion := escucha.Addr().String()
	var handler http.Handler
	if *local {
		usuarios, err := p.bd.Consultas.ListarUsuarios(ctx)
		if err != nil {
			log.Fatal(err)
		}
		url := "http://" + direccion + "/"
		servidor.URLPublica = "http://" + direccion
		servidor.Datos = os.Getenv("KUESTOR_DATOS_ESCRITORIO")
		servidor.PuertoLocal = escucha.Addr().(*net.TCPAddr).Port
		if servidor.Ejecutable, err = os.Executable(); err != nil {
			log.Fatal(err)
		}
		if err := servidor.RenovarAgenteLocal(ctx); err != nil {
			log.Printf("agentes de este equipo: %v", err)
		}
		if len(usuarios) == 0 {
			token, _, err := acceso.NuevoToken()
			if err != nil {
				log.Fatal(err)
			}
			servidor.TokenAltaLocal = token
			url += "#alta-local=" + token
		}
		raiz := servidor.Handler()
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != direccion {
				http.Error(w, "Dirección local incorrecta", http.StatusForbidden)
				return
			}
			raiz.ServeHTTP(w, r)
		})
		if _, err := fmt.Fprintln(os.Stdout, url); err != nil {
			log.Fatal(err)
		}
	} else {
		handler = servidor.Handler()
	}
	log.Printf("Kuestor en http://%s (panel en %s, árboles en %s)", direccion, p.config.Panel, p.config.Trabajo)
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	fallo := make(chan error, 1)
	go func() { fallo <- server.Serve(escucha) }()
	precalentado := make(chan struct{})
	go func() {
		defer close(precalentado)
		servidor.Precalentar(ctx)
	}()
	select {
	case err := <-fallo:
		log.Print(err)
		p.bd.Cerrar()
		os.Exit(1)
	case <-ctx.Done():
		log.Printf("parando: se atienden las peticiones en curso hasta %s", apagadoMaximo)
		if err := apagar(server, precalentado, apagadoMaximo); err != nil {
			log.Printf("apagado incompleto: %v", err)
			salida = 1
		}
	}
}

// apagadoMaximo es lo que se espera a una petición en curso (una sincronización con la base y el almacén incluida)
// antes de cerrar; el terminationGracePeriodSeconds del despliegue debe ser mayor.
const apagadoMaximo = 30 * time.Second

func apagar(server *http.Server, precalentado <-chan struct{}, plazo time.Duration) error {
	ctx, cancelar := context.WithTimeout(context.Background(), plazo)
	defer cancelar()
	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("quedaron peticiones sin terminar en %s: %w", plazo, err)
	}
	select {
	case <-precalentado:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("agotado el plazo de %s para cerrar el árbol de trabajo", plazo)
	}
}

func migrarCommand(args []string) {
	flags := flag.NewFlagSet("migrar", flag.ExitOnError)
	root := flags.String("raiz", "", "raíz del archivo a cargar (se lee, no se modifica)")
	configDir := flags.String("config", "", "carpeta con holded-api-key y lroe/{certificado.p12,titular.json}")
	correo := flags.String("correo", "", "correo del usuario titular")
	nombre := flags.String("nombre", "", "nombre del usuario titular")
	passwordFile := flags.String("fichero-contrasena", "", "dónde dejar la contraseña inicial si el usuario se crea (0600)")
	nif := flags.String("nif", "", "NIF del obligado si no hay lroe/titular.json")
	obligado := flags.String("nombre-obligado", "", "nombre del obligado")
	apellido1 := flags.String("apellido1", "", "primer apellido del obligado")
	apellido2 := flags.String("apellido2", "", "segundo apellido del obligado")
	force := flags.Bool("forzar", false, "volver a cargar aunque el obligado ya tenga ficheros (sobrescribe lo que el producto haya cambiado)")
	flags.Parse(args)
	if *root == "" {
		log.Fatal("indica -raiz")
	}
	absolute, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(absolute, "datos", "fuentes.json")); err != nil {
		log.Fatalf("%s no es la raíz del archivo: falta datos/fuentes.json", absolute)
	}
	ctx := context.Background()
	p := abrirPlataforma(ctx)
	defer p.bd.Cerrar()
	started := time.Now()
	result, err := migracion.Migrar(ctx, p.instancia, p.acceso, migracion.Opciones{Raiz: absolute, Config: *configDir, Correo: *correo,
		Nombre: *nombre, FicheroContrasena: *passwordFile, Forzar: *force, NIF: *nif, NombreObligado: *obligado, Apellido1: *apellido1, Apellido2: *apellido2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	fmt.Printf("%d bytes subidos en %s.\n", result.Sincronizacion.Bytes, time.Since(started).Round(time.Second))
	if result.UsuarioNuevo {
		fmt.Printf("Contraseña inicial de %s en %s.\n", *correo, *passwordFile)
	}
}

func obligadosCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Uso: kuestor obligados crear -nif <NIF> -nombre <nombre> [-apellido1 <apellido>] [-apellido2 <apellido>] [-territorio bizkaia] [-correo <usuario titular>]\n      kuestor obligados completar -nif <NIF> [-territorio bizkaia]\n      kuestor obligados listar")
		os.Exit(2)
	}
	ctx := context.Background()
	switch args[0] {
	case "crear":
		flags := flag.NewFlagSet("obligados crear", flag.ExitOnError)
		nif := flags.String("nif", "", "NIF del obligado")
		nombre := flags.String("nombre", "", "nombre o razón social")
		apellido1 := flags.String("apellido1", "", "primer apellido")
		apellido2 := flags.String("apellido2", "", "segundo apellido")
		territorio := flags.String("territorio", "bizkaia", "territorio foral")
		correo := flags.String("correo", "", "correo de un usuario existente al que dar el rol de titular")
		flags.Parse(args[1:])
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		obligado, err := p.instancia.CrearObligado(ctx, instancia.Alta{Territorio: *territorio, NIF: *nif, Nombre: *nombre, Apellido1: *apellido1, Apellido2: *apellido2})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Obligado %s creado (%s) con su árbol mínimo.\n", obligado.Nif, obligado.ID)
		if *correo != "" {
			user, err := p.bd.Consultas.UsuarioPorCorreo(ctx, strings.ToLower(strings.TrimSpace(*correo)))
			if err != nil {
				log.Fatalf("usuario %s: %v", *correo, err)
			}
			if _, err := p.bd.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%s es titular de %s.\n", *correo, obligado.Nif)
		}
	case "completar":
		flags := flag.NewFlagSet("obligados completar", flag.ExitOnError)
		nif := flags.String("nif", "", "NIF del obligado")
		territorio := flags.String("territorio", "bizkaia", "territorio foral")
		flags.Parse(args[1:])
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		obligado, err := p.bd.Consultas.ObligadoPorNIF(ctx, consultas.ObligadoPorNIFParams{Territorio: *territorio, Nif: strings.ToUpper(strings.TrimSpace(*nif))})
		if err != nil {
			log.Fatalf("obligado %s: %v", *nif, err)
		}
		anadidos, err := p.instancia.CompletarMinimo(ctx, obligado.ID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d ficheros mínimos añadidos a %s.\n", anadidos, obligado.Nif)
	case "listar":
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		lista, err := p.bd.Consultas.ListarObligados(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, o := range lista {
			fmt.Printf("%s\t%s\t%s\t%s\n", o.Territorio, o.Nif, strings.TrimSpace(strings.Join([]string{o.Nombre, o.Apellido1, o.Apellido2}, " ")), o.ID)
		}
	default:
		log.Fatalf("orden desconocida: obligados %s", args[0])
	}
}

func contrasenaPara(readFile, _ string) (string, error) {
	if readFile != "" {
		data, err := os.ReadFile(readFile)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(data), "\r\n"), nil
	}
	return acceso.ContrasenaAleatoria()
}

func ficherosCommand(args []string) {
	if len(args) < 1 || args[0] != "subir" {
		fmt.Fprintln(os.Stderr, "Uso: kuestor ficheros subir -obligado <nif> -destino <ruta relativa en la instancia> <fichero local>")
		os.Exit(2)
	}
	flags := flag.NewFlagSet("ficheros subir", flag.ExitOnError)
	nif := flags.String("obligado", "", "NIF del obligado")
	destino := flags.String("destino", "", "ruta relativa dentro de la instancia, por ejemplo asistencia/obligaciones.json")
	flags.Parse(args[1:])
	if *nif == "" || *destino == "" || flags.NArg() != 1 {
		log.Fatal("indica -obligado, -destino y el fichero local")
	}
	ctx := context.Background()
	p := abrirPlataforma(ctx)
	defer p.bd.Cerrar()
	obligado, err := p.bd.Consultas.ObligadoPorNIF(ctx, consultas.ObligadoPorNIFParams{Territorio: "bizkaia", Nif: *nif})
	if err != nil {
		log.Fatalf("obligado %s: %v", *nif, err)
	}
	entry, err := p.instancia.Subir(ctx, obligado.ID, flags.Arg(0), *destino)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (%s, %d bytes, %s) guardado en la instancia de %s.\n", entry.Ruta, entry.Clase, entry.Bytes, entry.SHA256[:12], *nif)
}

func usuariosCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Uso: kuestor usuarios crear -correo <correo> [-nombre <nombre>] -fichero-contrasena <ruta> | -leer-contrasena <ruta> [-obligado <nif> -rol titular]\n      kuestor usuarios contrasena -correo <correo> -fichero-contrasena <ruta> | -leer-contrasena <ruta>\n      kuestor usuarios borrar -correo <correo>")
		os.Exit(2)
	}
	ctx := context.Background()
	switch args[0] {
	case "crear":
		flags := flag.NewFlagSet("usuarios crear", flag.ExitOnError)
		correo := flags.String("correo", "", "correo")
		nombre := flags.String("nombre", "", "nombre")
		passwordFile := flags.String("fichero-contrasena", "", "dónde dejar la contraseña generada (0600)")
		readFile := flags.String("leer-contrasena", "", "fichero del que tomar la contraseña en vez de generarla")
		nif := flags.String("obligado", "", "NIF del obligado al que dar acceso")
		rol := flags.String("rol", "titular", "titular, colaborador o lectura")
		flags.Parse(args[1:])
		if *correo == "" || (*passwordFile == "" && *readFile == "") {
			log.Fatal("indica -correo y -fichero-contrasena o -leer-contrasena")
		}
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		var obligado consultas.Obligado
		if *nif != "" {
			var err error
			if obligado, err = p.bd.Consultas.ObligadoPorNIF(ctx, consultas.ObligadoPorNIFParams{Territorio: "bizkaia", Nif: *nif}); err != nil {
				log.Fatalf("obligado %s: %v", *nif, err)
			}
			if *rol != "titular" && *rol != "colaborador" && *rol != "lectura" {
				log.Fatalf("rol %q: titular, colaborador o lectura", *rol)
			}
		}
		password, err := contrasenaPara(*readFile, "")
		if err != nil {
			log.Fatal(err)
		}
		user, err := p.acceso.CrearUsuario(ctx, *correo, *nombre, password)
		if err != nil {
			log.Fatal(err)
		}
		if *nif != "" {
			if _, err := p.bd.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: *rol}); err != nil {
				log.Fatal(err)
			}
		}
		if *readFile == "" {
			if err := os.WriteFile(*passwordFile, []byte(password+"\n"), 0o600); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Contraseña generada en %s.\n", *passwordFile)
		}
		fmt.Printf("Usuario %s creado.\n", user.Correo)
	case "borrar":
		flags := flag.NewFlagSet("usuarios borrar", flag.ExitOnError)
		correo := flags.String("correo", "", "correo del usuario a borrar")
		flags.Parse(args[1:])
		if *correo == "" {
			log.Fatal("indica -correo")
		}
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		user, err := p.bd.Consultas.UsuarioPorCorreo(ctx, strings.ToLower(strings.TrimSpace(*correo)))
		if err != nil {
			log.Fatal(err)
		}
		if err := p.bd.EnTransaccion(ctx, func(q consultas.Queries) error {
			for _, step := range []func(context.Context, uuid.UUID) error{q.BorrarSesionesDeUsuario, q.BorrarPertenenciasDeUsuario, q.BorrarIdentidadesDeUsuario, q.BorrarUsuario} {
				if err := step(ctx, user.ID); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Usuario %s borrado con sus sesiones y pertenencias.\n", user.Correo)
	case "contrasena":
		flags := flag.NewFlagSet("usuarios contrasena", flag.ExitOnError)
		correo := flags.String("correo", "", "correo")
		passwordFile := flags.String("fichero-contrasena", "", "dónde dejar la contraseña nueva (0600)")
		readFile := flags.String("leer-contrasena", "", "fichero del que tomar la contraseña en vez de generarla")
		flags.Parse(args[1:])
		if *correo == "" || (*passwordFile == "" && *readFile == "") {
			log.Fatal("indica -correo y -fichero-contrasena o -leer-contrasena")
		}
		p := abrirPlataforma(ctx)
		defer p.bd.Cerrar()
		user, err := p.bd.Consultas.UsuarioPorCorreo(ctx, strings.ToLower(strings.TrimSpace(*correo)))
		if err != nil {
			log.Fatal(err)
		}
		password, err := contrasenaPara(*readFile, "")
		if err != nil {
			log.Fatal(err)
		}
		if err := p.acceso.CambiarContrasena(ctx, user.ID, password); err != nil {
			log.Fatal(err)
		}
		if *readFile == "" {
			if err := os.WriteFile(*passwordFile, []byte(password+"\n"), 0o600); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Contraseña generada en %s.\n", *passwordFile)
		}
		fmt.Printf("Contraseña de %s cambiada; sus sesiones anteriores quedan cerradas.\n", user.Correo)
	default:
		log.Fatalf("orden desconocida: usuarios %s", args[0])
	}
}
