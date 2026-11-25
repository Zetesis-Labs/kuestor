# Plan de fundación del producto (noche del 22/10/2026)

**Estado a las 03:00 del 22/10/2026: ejecutado.** Lo que sigue son los contratos con los que se trabajó; las desviaciones respecto a ellos están en `SESSION.md` y en el ADR 0008 (el árbol de trabajo se rematerializa por versión; `kuestor ficheros subir` para meter ficheros; los puertos del devcontainer solo escuchan en 127.0.0.1).

Objetivo: a las 06:00 el producto arranca en el devcontainer, `kuestor migrar` carga la instancia de referencia (el archivo fiscal de referencia del primer titular, fuera de este repositorio y solo lectura) en PostgreSQL y RustFS, el titular entra con correo y contraseña y el panel muestra lo mismo que hoy, byte a byte. Decisiones de fondo en `docs/adr/`; tablas objetivo en `docs/modelo-de-datos.md`. Este documento fija los contratos entre bloques para trabajar en paralelo.

## Arquitectura de esta fase (estrangulador)

La cáscara actual (`internal/estructurar`, `importar`, `extraccion`, `verificar`, `servidor`, `lroeapi`) trabaja sobre un **árbol de ficheros** con raíz (`-raiz`). No se reescribe esta noche. El producto la envuelve:

1. **La instancia vive en PostgreSQL y RustFS.** Cada fichero de la instancia es una fila `fichero` (obligado, ruta relativa, clase, sha256) y un objeto en el almacén con clave `<obligado_id>/<sha256>`.
2. **Árbol de trabajo por obligado** en `$KUESTOR_TRABAJO/<obligado_id>/`: se **materializa** desde la base y el almacén (solo lo que falta o cambió de huella) y la cáscara actual corre sobre él sin saberlo.
3. **Tras cada escritura** (POST del panel, importación, sincronización del LROE, envío) se **sincroniza** el árbol hacia la base y el almacén: ficheros nuevos o cambiados suben, los desaparecidos se dan de baja, y las decisiones del titular (`asistencia/tratamientos.json`, `recurrentes.json`, `historial/*.json`) se proyectan a sus tablas.
4. **Acceso**: usuarios con correo y contraseña (argon2id), sesión en tabla con cookie; `identidad` vincula la entrada con un proveedor OIDC opcional a un usuario existente (ADR 0016). Toda ruta `/archivo/*` exige sesión y obligado activo; la raíz de la cáscara es el árbol de ese obligado.
5. **Secretos** (`certificado.p12`, `titular.json` del certificado, clave de la API de Holded) en la tabla `secreto` cifrados con AES-256-GCM y clave de entorno; se materializan en `$KUESTOR_TRABAJO/<obligado_id>/.secretos/` con permisos 0600 para que la cáscara los use. La contraseña del certificado nunca se guarda (el ADR 0017, del 03/11/2026, permite al titular guardarla cifrada sin materializarla).

Clases de fichero por carpeta de la instancia: `originales/`, `facturas-compra/`, `facturas-venta/` → `original`; `extracciones/`, `inventarios/` → `intermedio`; `asistencia/` → `decision`; `datos/` → `derivado`; `analisis/` → `analisis`. Se excluyen `.git`, `panel/`, `cmd/`, `internal/`, `scripts/`, `docs/`, `tmp/`, `output/`, `node_modules/`, `go.mod`, `go.sum`, `*.md` de la raíz y `.DS_Store`.

## Paquetes nuevos (`internal/plataforma/`)

| Paquete | Dueño | Contrato |
| --- | --- | --- |
| `config` | integrador | `Cargar() (Config, error)` desde variables `KUESTOR_*` (abajo) |
| `bd` | bloque B | `Abrir(ctx, url string) (*BD, error)`; `type BD struct { Pool *pgxpool.Pool; Consultas *consultas.Queries }`; `(*BD).Migrar(ctx) error` aplica las migraciones embebidas con goose; `(*BD).Cerrar()`. Código generado por sqlc en `bd/consultas` |
| `objetos` | bloque C | `Abrir(ctx, Opciones{Endpoint, Region, Cubo, Clave, Secreto string; EstiloRuta bool}) (*Almacen, error)`; `AsegurarCubo(ctx) error`; `Guardar(ctx, clave string, r io.Reader, bytes int64, tipo string) error`; `Abrir(ctx, clave string) (io.ReadCloser, error)`; `Existe(ctx, clave string) (bool, error)` |
| `secretos` | integrador | `Cifrar(clave []byte, claro []byte) (nonce, cifrado []byte, err)`, `Descifrar(...)` |
| `acceso` | integrador | usuarios, contraseñas, sesiones, cookie, middleware |
| `instancia` | integrador | `Materializar`, `Sincronizar`, proyección de decisiones |
| `web` | integrador | servidor HTTP del producto: rutas `/acceso/*`, envoltura de `servidor.Handler` por obligado, panel estático |

`cmd/kuestor`: órdenes `servir`, `migrar`, `usuarios crear`, más las de la cáscara actual sobre `-raiz`.

## Esquema (migración 0001, goose, PostgreSQL 17)

Identificadores `uuid` generados en Go (UUID v7, `github.com/google/uuid`). Momentos `timestamptz`. Importes `numeric(14,2)`.

```sql
create table usuario (
  id uuid primary key,
  correo text not null unique,
  nombre text not null default '',
  hash_contrasena text,
  creado_el timestamptz not null default now()
);
create table identidad (
  id uuid primary key,
  usuario_id uuid not null references usuario(id),
  proveedor text not null,
  sujeto text not null,
  creado_el timestamptz not null default now(),
  unique (proveedor, sujeto)
);
create table obligado (
  id uuid primary key,
  territorio text not null default 'bizkaia',
  nif text not null,
  nombre text not null,
  apellido1 text not null default '',
  apellido2 text not null default '',
  regimen text not null default '',
  creado_el timestamptz not null default now(),
  unique (territorio, nif)
);
create table pertenencia (
  usuario_id uuid not null references usuario(id),
  obligado_id uuid not null references obligado(id),
  rol text not null check (rol in ('titular', 'colaborador', 'lectura')),
  desde timestamptz not null default now(),
  primary key (usuario_id, obligado_id)
);
create table sesion (
  id text primary key,                 -- sha256 hex del token de la cookie
  usuario_id uuid not null references usuario(id),
  obligado_activo uuid references obligado(id),
  creada_el timestamptz not null default now(),
  caduca_el timestamptz not null,
  ultima_vez timestamptz not null default now()
);
create table secreto (
  obligado_id uuid not null references obligado(id),
  clase text not null,                 -- certificado_p12 | certificado_titular | holded_api_key
  nonce bytea not null,
  cifrado bytea not null,
  metadatos jsonb not null default '{}',
  actualizado_el timestamptz not null default now(),
  primary key (obligado_id, clase)
);
create table fichero (
  id uuid primary key,
  obligado_id uuid not null references obligado(id),
  ruta text not null,
  clase text not null check (clase in ('original', 'intermedio', 'decision', 'derivado', 'analisis')),
  sha256 text not null,
  bytes bigint not null,
  tipo text not null default '',
  clave_objeto text not null,
  actualizado_el timestamptz not null default now(),
  unique (obligado_id, ruta)
);
create index fichero_huella on fichero (obligado_id, sha256);
create table tratamiento (
  obligado_id uuid not null references obligado(id),
  objeto text not null,
  clave text not null,
  huella text not null default '',
  estado text not null,
  nota text not null default '',
  actualizado_el date,
  historial jsonb not null default '[]',
  primary key (obligado_id, objeto, clave)
);
create table regla_recurrente (
  obligado_id uuid not null references obligado(id),
  id text not null,
  descripcion text not null default '',
  subcapitulo text not null,
  epigrafe text not null default '',
  concepto text not null default '',
  importe numeric(14,2) not null,
  periodicidad text not null,
  dia text not null default 'ultimo',
  primer_mes text not null,
  ultimo_mes text,
  excepciones jsonb not null default '{}',
  fuentes jsonb not null default '[]',
  primary key (obligado_id, id)
);
create table confirmacion (
  obligado_id uuid not null references obligado(id),
  fecha date not null,
  id text not null,
  hecho text not null,
  origen text not null default '',
  primary key (obligado_id, fecha, id)
);
```

## Consultas sqlc (nombres exactos)

usuario: `CrearUsuario`, `UsuarioPorCorreo`, `UsuarioPorID`, `ListarUsuarios`, `CambiarContrasena`.
identidad: `CrearIdentidad`, `IdentidadPorSujeto`.
obligado: `CrearObligado`, `ObligadoPorNIF` (territorio, nif), `ObligadoPorID`, `ObligadosDeUsuario` (join con pertenencia; devuelve también `rol`), `ListarObligados`.
pertenencia: `CrearPertenencia` (upsert de rol), `RolEnObligado`.
sesion: `CrearSesion`, `SesionPorID`, `TocarSesion` (ultima_vez), `FijarObligadoActivo`, `BorrarSesion`, `BorrarSesionesCaducadas`.
secreto: `GuardarSecreto` (upsert), `SecretoPorClase`, `ClasesDeSecreto`.
fichero: `GuardarFichero` (upsert por obligado y ruta: sha256, bytes, tipo, clave_objeto, clase, actualizado_el), `FicherosDeObligado`, `FicheroPorRuta`, `BorrarFichero`.
tratamiento: `BorrarTratamientosDeObligado`, `InsertarTratamiento`, `ListarTratamientos`.
regla_recurrente: `BorrarReglasDeObligado`, `InsertarRegla`, `ListarReglas`.
confirmacion: `BorrarConfirmacionesDeObligado`, `InsertarConfirmacion`, `ListarConfirmaciones`.

sqlc con `sql_package: pgx/v5`, `emit_json_tags: false`, override `uuid` → `github.com/google/uuid.UUID` (y nullable → `uuid.NullUUID`), `numeric` → `github.com/jackc/pgx/v5/pgtype.Numeric`, `jsonb` → `[]byte`.

## Variables de entorno

| Variable | Uso | Valor en devcontainer |
| --- | --- | --- |
| `KUESTOR_BD_URL` | PostgreSQL | `postgres://kuestor:kuestor@postgres:5432/kuestor?sslmode=disable` |
| `KUESTOR_S3_ENDPOINT` | RustFS | `http://rustfs:9000` |
| `KUESTOR_S3_REGION` | región | `us-east-1` |
| `KUESTOR_S3_CUBO` | cubo | `kuestor` |
| `KUESTOR_S3_CLAVE` / `KUESTOR_S3_SECRETO` | credenciales | `kuestor` / `kuestor-secreto` |
| `KUESTOR_CLAVE_SECRETOS` | 32 bytes en base64 para AES-GCM | generada en `.devcontainer/.env` (no se commitea) |
| `KUESTOR_TRABAJO` | árboles por obligado | `/workspace/.trabajo` |
| `KUESTOR_DIRECCION` | escucha HTTP | `0.0.0.0:5180` |
| `KUESTOR_PANEL` | carpeta `dist` del panel | `/workspace/panel/dist` |
| `KUESTOR_COOKIE_SEGURA` | `Secure` en la cookie | `0` |

## Contrato HTTP de acceso (para el panel)

Todas las respuestas JSON. Los POST exigen la cabecera `X-Archivo-Panel: 1` como el resto del panel.

- `GET /acceso/sesion` → 200 `{"usuario":{"id","correo","nombre"},"obligados":[{"id","nif","nombre","rol"}],"obligado_activo":"<id>"}`; 401 sin sesión.
- `POST /acceso/entrar` cuerpo `{"correo","contrasena"}` → 200 igual que `sesion`; 401 con texto en castellano si no cuadra.
- `POST /acceso/salir` → 204.
- `POST /acceso/obligado` cuerpo `{"obligado_id"}` → 200 igual que `sesion`; 403 si el usuario no pertenece.
- Cualquier `/archivo/*` sin sesión → 401; con sesión y sin obligado activo → 409 con texto.

Panel: al arrancar pide `sesion`; si 401 muestra la pantalla de entrada (correo, contraseña, botón «Entrar», error en castellano). Con sesión, la cabecera muestra el nombre o correo, el selector de obligado cuando hay más de uno y «Salir». Si cualquier petición de datos devuelve 401, vuelve a la pantalla de entrada. Las peticiones son del mismo origen: la cookie va sola.

## Devcontainer

`.devcontainer/devcontainer.json` + `.devcontainer/compose.yaml` + `.devcontainer/Dockerfile`:

- `app`: `golang:1.26-bookworm` con Node 22 y pnpm (corepack), `libxml2-utils` (xmllint), `poppler-utils` (pdftotext), `sqlc` y `goose` instalados con `go install` a versiones fijas; monta el repo en `/workspace`; expone 5180; variables de arriba; `sleep infinity`.
- `postgres`: `postgres:17`, usuario/clave/base `kuestor`, volumen con nombre, puerto 5434 en el anfitrión.
- `rustfs`: imagen `rustfs/rustfs` fijada a una versión concreta, `RUSTFS_ACCESS_KEY=kuestor`, `RUSTFS_SECRET_KEY=kuestor-secreto`, `RUSTFS_VOLUMES=/data`, volumen con nombre, puertos 9000 y 9001 en 9400 y 9401 del anfitrión.

Nombre del proyecto compose: `kuestor_devcontainer` (para no chocar con otros devcontainers de la máquina). Comprobar con `docker compose ps` que los tres están sanos.
