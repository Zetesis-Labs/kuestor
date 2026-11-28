package copia

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/secretos"
)

const contrasenaPrueba = "una frase larga de prueba"

var momento = time.Date(2026, 11, 28, 21, 30, 0, 0, time.UTC)

func TestMain(m *testing.M) {
	factorTrabajo = 10
	os.Exit(m.Run())
}

func claveDePrueba(semilla byte) []byte { return bytes.Repeat([]byte{semilla}, 32) }

func escritorioDePrueba(t *testing.T, semilla byte) Instalacion {
	t.Helper()
	ctx := context.Background()
	carpeta := t.TempDir()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(carpeta, "kuestor.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Cerrar)
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(filepath.Join(carpeta, "objetos"))
	if err != nil {
		t.Fatal(err)
	}
	return Instalacion{BD: base, Objetos: almacen, ClaveSecretos: claveDePrueba(semilla)}
}

func servidorDePrueba(t *testing.T, semilla byte) Instalacion {
	t.Helper()
	url := os.Getenv("KUESTOR_TEST_BD_URL")
	if url == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	esquema := "copia_" + strings.ReplaceAll(uuid.NewString()[:13], "-", "")
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "create schema "+esquema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "drop schema "+esquema+" cascade"); err != nil {
			t.Errorf("borrar el esquema de prueba %s: %v", esquema, err)
		}
		admin.Close(context.Background())
	})
	separador := "?"
	if strings.Contains(url, "?") {
		separador = "&"
	}
	base, err := bd.Abrir(ctx, url+separador+"search_path="+esquema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Cerrar)
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return Instalacion{BD: base, Objetos: almacen, ClaveSecretos: claveDePrueba(semilla)}
}

func sembrar(t *testing.T, inst Instalacion) {
	t.Helper()
	ctx := context.Background()
	q := inst.BD.Consultas
	usuario, err := q.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: bd.NuevoID(), Correo: "titular@example.com", Nombre: "Titular",
		HashContrasena: pgtype.Text{String: "$argon2id$v=19$m=65536,t=1,p=4$c2FsdA$aGFzaA", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	invitado, err := q.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: bd.NuevoID(), Correo: "lectura@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CrearIdentidad(ctx, consultas.CrearIdentidadParams{ID: bd.NuevoID(), UsuarioID: usuario.ID, Proveedor: "https://id.example.com",
		Sujeto: "sujeto-1"}); err != nil {
		t.Fatal(err)
	}
	obligado, err := q.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "00000000T", Nombre: "Obligada",
		Apellido1: "Primera", Regimen: "general"})
	if err != nil {
		t.Fatal(err)
	}
	otro, err := q.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "12345678Z", Nombre: "Otro"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []consultas.CrearPertenenciaParams{{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "titular"},
		{UsuarioID: usuario.ID, ObligadoID: otro.ID, Rol: "titular"}, {UsuarioID: invitado.ID, ObligadoID: obligado.ID, Rol: "lectura"}} {
		if _, err := q.CrearPertenencia(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	for clase, claro := range map[string]string{"certificado_p12": "\x30\x82binario\x00", "certificado_contrasena": "secreta"} {
		nonce, cifrado, err := secretos.Cifrar(inst.ClaveSecretos, []byte(claro))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := q.GuardarSecreto(ctx, consultas.GuardarSecretoParams{ObligadoID: obligado.ID, Clase: clase, Nonce: nonce, Cifrado: cifrado,
			Metadatos: []byte(`{"subido":"2026-11-28","origen":"panel"}`)}); err != nil {
			t.Fatal(err)
		}
	}
	documentos := map[string]string{"originales/factura.pdf": "%PDF-1.7 factura", "datos/indice.json": `{"ejercicios":[2026]}`,
		"datos/copia-del-indice.json": `{"ejercicios":[2026]}`}
	for ruta, contenido := range documentos {
		suma := sha256.Sum256([]byte(contenido))
		huella := hex.EncodeToString(suma[:])
		clave := obligado.ID.String() + "/" + huella
		if err := inst.Objetos.Guardar(ctx, clave, strings.NewReader(contenido), int64(len(contenido)), "application/octet-stream"); err != nil {
			t.Fatal(err)
		}
		clase := "derivado"
		if strings.HasPrefix(ruta, "originales/") {
			clase = "original"
		}
		if _, err := q.GuardarFichero(ctx, consultas.GuardarFicheroParams{ID: bd.NuevoID(), ObligadoID: obligado.ID, Ruta: ruta, Clase: clase,
			Sha256: huella, Bytes: int64(len(contenido)), Tipo: "application/json", ClaveObjeto: clave}); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.InsertarTratamiento(ctx, consultas.InsertarTratamientoParams{ObligadoID: obligado.ID, Objeto: "factura", Clave: "F-1", Huella: "h1",
		Estado: "revisado", Nota: "con «nota»", ActualizadoEl: pgtype.Date{Time: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), Valid: true},
		Historial: []byte(`[{"estado":"revisado","el":"2026-03-01"}]`)}); err != nil {
		t.Fatal(err)
	}
	if err := q.InsertarTratamiento(ctx, consultas.InsertarTratamientoParams{ObligadoID: obligado.ID, Objeto: "factura", Clave: "F-2", Estado: "pendiente",
		Historial: []byte(`[]`)}); err != nil {
		t.Fatal(err)
	}
	importe, err := bd.Numero("-1234.56")
	if err != nil {
		t.Fatal(err)
	}
	if err := q.InsertarRegla(ctx, consultas.InsertarReglaParams{ObligadoID: obligado.ID, ID: "cuota", Descripcion: "Cuota", Subcapitulo: "2.2",
		Importe: importe, Periodicidad: "mensual", Dia: "ultimo", PrimerMes: "2026-01", Excepciones: []byte(`{}`), Fuentes: []byte(`["a.pdf"]`)}); err != nil {
		t.Fatal(err)
	}
	if err := q.InsertarConfirmacion(ctx, consultas.InsertarConfirmacionParams{ObligadoID: obligado.ID,
		Fecha: pgtype.Date{Time: time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC), Valid: true}, ID: "303-1T", Hecho: "presentado", Origen: "panel"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CrearSesion(ctx, consultas.CrearSesionParams{ID: "sesion", UsuarioID: usuario.ID,
		CaducaEl: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}}); err != nil {
		t.Fatal(err)
	}
}

func volcado(t *testing.T, inst Instalacion) contenido {
	t.Helper()
	ctx := context.Background()
	var c contenido
	if err := inst.BD.EnLectura(ctx, func(q consultas.Queries) error {
		var err error
		c, err = leer(ctx, q, inst.ClaveSecretos)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	normalizar := func(crudo json.RawMessage) json.RawMessage {
		var valor any
		if err := json.Unmarshal(crudo, &valor); err != nil {
			t.Fatalf("JSON ilegible %s: %v", crudo, err)
		}
		limpio, _ := json.Marshal(valor)
		return limpio
	}
	for i := range c.secretos {
		c.secretos[i].Metadatos = normalizar(c.secretos[i].Metadatos)
	}
	for i := range c.tratamientos {
		c.tratamientos[i].Historial = normalizar(c.tratamientos[i].Historial)
	}
	for i := range c.reglas {
		c.reglas[i].Excepciones = normalizar(c.reglas[i].Excepciones)
		c.reglas[i].Fuentes = normalizar(c.reglas[i].Fuentes)
	}
	return c
}

func comparar(t *testing.T, origen, destino Instalacion) {
	t.Helper()
	antes, despues := volcado(t, origen), volcado(t, destino)
	if !reflect.DeepEqual(antes, despues) {
		t.Fatalf("la instalación restaurada no es igual a la de origen:\nantes:   %+v\ndespués: %+v", antes, despues)
	}
	for _, f := range despues.ficheros {
		lector, err := destino.Objetos.Abrir(context.Background(), f.ClaveObjeto)
		if err != nil {
			t.Fatalf("falta %s en el almacén restaurado: %v", f.Ruta, err)
		}
		datos, _ := io.ReadAll(lector)
		lector.Close()
		suma := sha256.Sum256(datos)
		if hex.EncodeToString(suma[:]) != f.SHA256 {
			t.Fatalf("%s restaurado con otro contenido", f.Ruta)
		}
	}
}

func copiar(t *testing.T, inst Instalacion) []byte {
	t.Helper()
	var copia bytes.Buffer
	if _, err := Crear(context.Background(), inst, &copia, contrasenaPrueba, OrigenEscritorio, momento); err != nil {
		t.Fatal(err)
	}
	return copia.Bytes()
}

func TestUnaCopiaDelEscritorioSeRestauraEnOtroEquipoConOtraClave(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	var copia bytes.Buffer
	manifiesto, err := Crear(context.Background(), origen, &copia, contrasenaPrueba, OrigenEscritorio, momento)
	if err != nil {
		t.Fatal(err)
	}
	if manifiesto.Formato != Formato || manifiesto.Objetos != 2 || manifiesto.Tablas["fichero"] != 3 || manifiesto.Tablas["usuario"] != 2 {
		t.Fatalf("manifiesto inesperado: %+v", manifiesto)
	}
	if bytes.Contains(copia.Bytes(), []byte("00000000T")) || bytes.Contains(copia.Bytes(), []byte("secreta")) {
		t.Fatal("la copia deja ver datos sin la contraseña")
	}

	destino := escritorioDePrueba(t, 2)
	restaurado, err := Restaurar(context.Background(), destino, bytes.NewReader(copia.Bytes()), contrasenaPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restaurado, manifiesto) {
		t.Fatalf("el manifiesto leído %+v no es el escrito %+v", restaurado, manifiesto)
	}
	comparar(t, origen, destino)
	obligada, err := destino.BD.Consultas.ObligadoPorNIF(context.Background(), consultas.ObligadoPorNIFParams{Territorio: "bizkaia", Nif: "00000000T"})
	if err != nil {
		t.Fatal(err)
	}
	secreto, err := destino.BD.Consultas.SecretoPorClase(context.Background(), consultas.SecretoPorClaseParams{ObligadoID: obligada.ID,
		Clase: "certificado_contrasena"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := secretos.Descifrar(origen.ClaveSecretos, secreto.Nonce, secreto.Cifrado); err == nil {
		t.Fatal("el secreto restaurado sigue cifrado con la clave de origen")
	}
	if sesion, err := destino.BD.Consultas.SesionPorID(context.Background(), "sesion"); err == nil {
		t.Fatalf("la copia se llevó una sesión: %+v", sesion)
	}
}

func TestUnaCopiaPasaDelEscritorioAlServidorYVuelve(t *testing.T) {
	escritorio := escritorioDePrueba(t, 1)
	sembrar(t, escritorio)
	servidor := servidorDePrueba(t, 3)
	if _, err := Restaurar(context.Background(), servidor, bytes.NewReader(copiar(t, escritorio)), contrasenaPrueba); err != nil {
		t.Fatal(err)
	}
	comparar(t, escritorio, servidor)

	deVuelta := escritorioDePrueba(t, 4)
	if _, err := Restaurar(context.Background(), deVuelta, bytes.NewReader(copiar(t, servidor)), contrasenaPrueba); err != nil {
		t.Fatal(err)
	}
	comparar(t, escritorio, deVuelta)
}

func TestUnaCopiaDelServidorSeRestauraEnOtroServidor(t *testing.T) {
	origen := servidorDePrueba(t, 5)
	sembrar(t, origen)
	destino := servidorDePrueba(t, 6)
	if _, err := Restaurar(context.Background(), destino, bytes.NewReader(copiar(t, origen)), contrasenaPrueba); err != nil {
		t.Fatal(err)
	}
	comparar(t, origen, destino)
}

func TestSinLaContrasenaNoSeRestauraNada(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	destino := escritorioDePrueba(t, 2)
	_, err := Restaurar(context.Background(), destino, bytes.NewReader(copiar(t, origen)), "otra frase distinta")
	if !errors.Is(err, ErrContrasena) {
		t.Fatalf("esperaba ErrContrasena, llegó %v", err)
	}
	if err := Vacia(context.Background(), destino.BD.Consultas); err != nil {
		t.Fatal(err)
	}
	if _, err := Restaurar(context.Background(), destino, strings.NewReader("no es una copia"), contrasenaPrueba); !errors.Is(err, ErrNoEsCopia) {
		t.Fatalf("esperaba ErrNoEsCopia, llegó %v", err)
	}
}

func TestUnaCopiaSoloEntraEnUnaInstalacionVacia(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	copia := copiar(t, origen)
	destino := escritorioDePrueba(t, 2)
	if _, err := destino.BD.Consultas.CrearObligado(context.Background(), consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia",
		Nif: "B00000000", Nombre: "Ya estaba"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Restaurar(context.Background(), destino, bytes.NewReader(copia), contrasenaPrueba); !errors.Is(err, ErrDestinoConDatos) {
		t.Fatalf("esperaba ErrDestinoConDatos, llegó %v", err)
	}
	if obligados, _ := destino.BD.Consultas.ListarObligados(context.Background()); len(obligados) != 1 {
		t.Fatalf("la restauración rechazada tocó la base: %d obligados", len(obligados))
	}
}

func TestLaContrasenaDeUnaCopiaNuevaTieneUnMinimo(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	if _, err := Crear(context.Background(), origen, io.Discard, "corta", OrigenEscritorio, momento); err == nil {
		t.Fatal("aceptó una contraseña de cinco caracteres")
	}
}

func TestUnDocumentoQueNoCoincideConSuHuellaImpideLaCopia(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	ficheros := volcado(t, origen).ficheros
	if err := origen.Objetos.Guardar(context.Background(), ficheros[0].ClaveObjeto, strings.NewReader("alterado"), 8, ""); err != nil {
		t.Fatal(err)
	}
	_, err := Crear(context.Background(), origen, io.Discard, contrasenaPrueba, OrigenEscritorio, momento)
	if err == nil || !strings.Contains(err.Error(), "no coincide con lo registrado") {
		t.Fatalf("esperaba el fallo del documento alterado, llegó %v", err)
	}
}

type entrada struct {
	nombre string
	datos  []byte
	enlace bool
}

func abrirCopia(t *testing.T, copia []byte) []entrada {
	t.Helper()
	identidad, _ := age.NewScryptIdentity(contrasenaPrueba)
	claro, err := age.Decrypt(bytes.NewReader(copia), identidad)
	if err != nil {
		t.Fatal(err)
	}
	descomprimido, err := gzip.NewReader(claro)
	if err != nil {
		t.Fatal(err)
	}
	archivo := tar.NewReader(descomprimido)
	var entradas []entrada
	for {
		cabecera, err := archivo.Next()
		if errors.Is(err, io.EOF) {
			return entradas
		}
		if err != nil {
			t.Fatal(err)
		}
		datos, _ := io.ReadAll(archivo)
		entradas = append(entradas, entrada{nombre: cabecera.Name, datos: datos})
	}
}

func cerrarCopia(t *testing.T, entradas []entrada) []byte {
	t.Helper()
	var copia bytes.Buffer
	receptor, _ := age.NewScryptRecipient(contrasenaPrueba)
	receptor.SetWorkFactor(10)
	cifrado, _ := age.Encrypt(&copia, receptor)
	comprimido := gzip.NewWriter(cifrado)
	archivo := tar.NewWriter(comprimido)
	for _, e := range entradas {
		if e.enlace {
			if err := archivo.WriteHeader(&tar.Header{Name: e.nombre, Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", ModTime: momento}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := escribirEntrada(archivo, e.nombre, e.datos, momento); err != nil {
			t.Fatal(err)
		}
	}
	for _, cerrar := range []func() error{archivo.Close, comprimido.Close, cifrado.Close} {
		if err := cerrar(); err != nil {
			t.Fatal(err)
		}
	}
	return copia.Bytes()
}

func TestUnaCopiaAlteradaNoDejaNadaEnLaBase(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	entradas := abrirCopia(t, copiar(t, origen))
	casos := map[string]func([]entrada) []entrada{
		"documento cambiado": func(e []entrada) []entrada {
			e[len(e)-1].datos = bytes.Repeat([]byte("x"), len(e[len(e)-1].datos))
			return e
		},
		"documento que falta": func(e []entrada) []entrada { return e[:len(e)-1] },
		"tabla que falta": func(e []entrada) []entrada {
			var sin []entrada
			for _, x := range e {
				if x.nombre != "tablas/confirmacion.jsonl" {
					sin = append(sin, x)
				}
			}
			return sin
		},
		"campo desconocido": func(e []entrada) []entrada {
			for i := range e {
				if e[i].nombre == "tablas/obligado.jsonl" {
					e[i].datos = bytes.Replace(e[i].datos, []byte(`"regimen"`), []byte(`"otro":1,"regimen"`), 1)
				}
			}
			return e
		},
		"fila de más": func(e []entrada) []entrada {
			for i := range e {
				if e[i].nombre == "tablas/confirmacion.jsonl" {
					e[i].datos = append(e[i].datos, e[i].datos...)
				}
			}
			return e
		},
		"entrada que no es un fichero": func(e []entrada) []entrada {
			return append(e[:2], append([]entrada{{nombre: "tablas/enlace", datos: nil, enlace: true}}, e[2:]...)...)
		},
		"clave que sale de la carpeta": func(e []entrada) []entrada {
			for i := range e {
				if e[i].nombre == "tablas/fichero.jsonl" {
					e[i].datos = bytes.ReplaceAll(e[i].datos, []byte(`"clave_objeto":"`), []byte(`"clave_objeto":"../`))
				}
			}
			return e
		},
	}
	for nombre, alterar := range casos {
		t.Run(nombre, func(t *testing.T) {
			copiaEntradas := make([]entrada, len(entradas))
			for i, e := range entradas {
				copiaEntradas[i] = entrada{nombre: e.nombre, datos: bytes.Clone(e.datos)}
			}
			destino := escritorioDePrueba(t, 2)
			_, err := Restaurar(context.Background(), destino, bytes.NewReader(cerrarCopia(t, alterar(copiaEntradas))), contrasenaPrueba)
			if !errors.Is(err, ErrNoEsCopia) {
				t.Fatalf("esperaba ErrNoEsCopia, llegó %v", err)
			}
			if err := Vacia(context.Background(), destino.BD.Consultas); err != nil {
				t.Fatalf("la copia alterada dejó filas: %v", err)
			}
		})
	}
}

func TestUnaCopiaDeUnFormatoPosteriorPideActualizar(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	entradas := abrirCopia(t, copiar(t, origen))
	entradas[0].datos = bytes.Replace(entradas[0].datos, []byte(fmt.Sprintf(`"formato": %d`, Formato)), []byte(fmt.Sprintf(`"formato": %d`, Formato+1)), 1)
	_, err := Restaurar(context.Background(), escritorioDePrueba(t, 2), bytes.NewReader(cerrarCopia(t, entradas)), contrasenaPrueba)
	if err == nil || !strings.Contains(err.Error(), "actualiza Kuestor") {
		t.Fatalf("esperaba que pidiera actualizar, llegó %v", err)
	}
}

func TestLaCopiaLlevaTodasLasTablasYColumnasDelEsquema(t *testing.T) {
	servidor := servidorDePrueba(t, 1)
	filas, err := servidor.BD.Pool.Query(context.Background(), `select table_name, column_name from information_schema.columns
		where table_schema = current_schema() and table_name not in ('goose_db_version', 'sesion') order by table_name, ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	enEsquema := map[string][]string{}
	for filas.Next() {
		var tabla, columna string
		if err := filas.Scan(&tabla, &columna); err != nil {
			t.Fatal(err)
		}
		if tabla == "secreto" && (columna == "nonce" || columna == "cifrado") {
			columna = "valor"
		}
		if !slices.Contains(enEsquema[tabla], columna) {
			enEsquema[tabla] = append(enEsquema[tabla], columna)
		}
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	filasDeCopia := map[string]any{"usuario": usuario{}, "identidad": identidad{}, "obligado": obligado{}, "pertenencia": pertenencia{},
		"secreto": secreto{}, "fichero": fichero{}, "tratamiento": tratamiento{}, "regla_recurrente": regla{}, "confirmacion": confirmacion{}}
	enCopia := map[string][]string{}
	for _, t := range tablas {
		tipo := reflect.TypeOf(filasDeCopia[t.nombre])
		for i := range tipo.NumField() {
			enCopia[t.nombre] = append(enCopia[t.nombre], strings.Split(tipo.Field(i).Tag.Get("json"), ",")[0])
		}
	}
	if !reflect.DeepEqual(enEsquema, enCopia) {
		t.Fatalf("el esquema y la copia no llevan lo mismo: añade la tabla o la columna a copia/formato.go, a la copia y a la restauración, y sube Formato.\nesquema: %v\ncopia:   %v", enEsquema, enCopia)
	}
}

func TestUnFalloAlEscribirLasFilasNoDejaNadaYSePuedeReintentar(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	buena := copiar(t, origen)
	entradas := abrirCopia(t, buena)
	for i := range entradas {
		if entradas[i].nombre == "tablas/pertenencia.jsonl" {
			primera := volcado(t, origen).pertenencias[0].ObligadoID
			entradas[i].datos = bytes.Replace(entradas[i].datos, []byte(primera), []byte(uuid.NewString()), 1)
		}
	}
	destino := escritorioDePrueba(t, 2)
	if _, err := Restaurar(context.Background(), destino, bytes.NewReader(cerrarCopia(t, entradas)), contrasenaPrueba); err == nil {
		t.Fatal("restauró una pertenencia a un obligado que no existe")
	}
	if err := Vacia(context.Background(), destino.BD.Consultas); err != nil {
		t.Fatalf("el fallo a mitad de las filas dejó datos: %v", err)
	}
	if _, err := Restaurar(context.Background(), destino, bytes.NewReader(buena), contrasenaPrueba); err != nil {
		t.Fatalf("después del fallo, la copia buena no entra: %v", err)
	}
	comparar(t, origen, destino)
}

type almacenQueSeLlena struct {
	Almacen
	llenar func()
}

func (a *almacenQueSeLlena) Guardar(ctx context.Context, clave string, r io.Reader, bytes int64, tipo string) error {
	if a.llenar != nil {
		a.llenar()
		a.llenar = nil
	}
	return a.Almacen.Guardar(ctx, clave, r, bytes, tipo)
}

func TestSiElDestinoSeLlenaDuranteLaRestauracionNoSeEscribeNada(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	destino := escritorioDePrueba(t, 2)
	destino.Objetos = &almacenQueSeLlena{Almacen: destino.Objetos, llenar: func() {
		if _, err := destino.BD.Consultas.CrearObligado(context.Background(), consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia",
			Nif: "B00000000", Nombre: "Entró mientras tanto"}); err != nil {
			t.Error(err)
		}
	}}
	if _, err := Restaurar(context.Background(), destino, bytes.NewReader(copiar(t, origen)), contrasenaPrueba); !errors.Is(err, ErrDestinoConDatos) {
		t.Fatalf("esperaba ErrDestinoConDatos, llegó %v", err)
	}
	if obligados, _ := destino.BD.Consultas.ListarObligados(context.Background()); len(obligados) != 1 || obligados[0].Nif != "B00000000" {
		t.Fatalf("la restauración pisó lo que entró mientras tanto: %+v", obligados)
	}
}

func TestUnSecretoQueNoSeDescifraImpideLaCopia(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	origen.ClaveSecretos = claveDePrueba(9)
	var copia bytes.Buffer
	_, err := Crear(context.Background(), origen, &copia, contrasenaPrueba, OrigenEscritorio, momento)
	if err == nil || !strings.Contains(err.Error(), "secreto") {
		t.Fatalf("esperaba el fallo del secreto, llegó %v", err)
	}
	if copia.Len() != 0 {
		t.Fatalf("la copia fallida escribió %d bytes", copia.Len())
	}
}

func TestUnaCopiaCortadaNoSeRestauraNunca(t *testing.T) {
	origen := escritorioDePrueba(t, 1)
	sembrar(t, origen)
	copia := copiar(t, origen)
	destino := escritorioDePrueba(t, 2)
	for _, largo := range []int{0, 20, len(copia) / 3, len(copia) / 2, len(copia) - 17, len(copia) - 1} {
		if _, err := Restaurar(context.Background(), destino, bytes.NewReader(copia[:largo]), contrasenaPrueba); err == nil {
			t.Fatalf("restauró la copia cortada en %d de %d bytes", largo, len(copia))
		}
		if err := Vacia(context.Background(), destino.BD.Consultas); err != nil {
			t.Fatalf("la copia cortada en %d bytes dejó datos: %v", largo, err)
		}
	}
}

func TestCrearFicheroNoPisaLaCopiaAnteriorSiFallaYDejaPermisosPrivados(t *testing.T) {
	carpeta := t.TempDir()
	ruta := filepath.Join(carpeta, "kuestor.age")
	if err := os.WriteFile(ruta, []byte("anterior"), 0o600); err != nil {
		t.Fatal(err)
	}
	rota := escritorioDePrueba(t, 1)
	sembrar(t, rota)
	rota.ClaveSecretos = claveDePrueba(9)
	if _, err := CrearFichero(context.Background(), rota, ruta, contrasenaPrueba, OrigenEscritorio, momento); err == nil {
		t.Fatal("la copia de una instalación con un secreto ilegible salió bien")
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != "anterior" {
		t.Fatalf("la copia fallida pisó la anterior: %q", datos)
	}
	if temporales, _ := filepath.Glob(filepath.Join(carpeta, PrefijoTemporal+"*")); len(temporales) != 0 {
		t.Fatalf("quedaron temporales: %v", temporales)
	}

	buena := escritorioDePrueba(t, 2)
	sembrar(t, buena)
	if _, err := CrearFichero(context.Background(), buena, ruta, contrasenaPrueba, OrigenEscritorio, momento); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(ruta)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos de la copia: %v %v", info.Mode(), err)
	}
	abierta, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer abierta.Close()
	if _, err := Comprobar(abierta, contrasenaPrueba); err != nil {
		t.Fatalf("la copia escrita no se abre: %v", err)
	}
}
