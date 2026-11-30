# Despliegue de Kuestor

Guía del 25/10/2026 para servir el producto fuera del devcontainer: en un contenedor cualquiera o en Kubernetes. Kuestor es un único proceso que necesita PostgreSQL y un almacén S3 (ADR 0002 y 0008); el árbol de trabajo de cada obligado es caché y se vuelve a materializar.

## La imagen

`Dockerfile` en la raíz: compila el panel y el binario y deja una imagen de Debian con `poppler-utils` para leer los PDF. El binario valida los XML del LROE con Helium y los XSD oficiales embebidos. La imagen incluye el panel en `/app/panel` y el binario `kuestor` como punto de entrada. `docker build -t kuestor .` desde la raíz; `.dockerignore` deja fuera los worktrees, la caché de pnpm y el árbol de trabajo local.

El workflow `imagen.yaml` construye la imagen en cada push a `main` y en cada etiqueta `v*`, comprueba que el binario arranca y la publica en `ghcr.io/zetesis-labs/kuestor` (`main-<sha>` y `main`, o `vX.Y.Z` y `latest`). Quien despliega desde un registro propio define en el repositorio la variable `HARBOR_IMAGEN` (por ejemplo `registro.ejemplo/proyecto/kuestor`) y los secretos `HARBOR_USERNAME` y `HARBOR_PASSWORD`, y la imagen se publica también allí con las mismas etiquetas. Un push a `main` o una etiqueta tienen que publicar: el workflow falla si no hay ningún destino o si la variable está definida y faltan sus secretos, para que no haya versiones etiquetadas sin imagen. Lanzado a mano (`workflow_dispatch`) sin versión ni etiqueta, construye y comprueba aunque no pueda publicar. Antes de construir comprueba que la imagen lleva `pdftotext` y `pdfinfo`, el panel compilado, corre sin privilegios y el binario exige su configuración.

## Versiones automáticas

`release-please.yaml` mantiene un PR de versión contra `main` a partir de los
commits convencionales. `fix:` incrementa el parche, `feat:` la versión menor;
antes de 1.0, los cambios incompatibles incrementan la menor. Los cambios
`chore:`, `ci:`, `docs:` y `test:` no generan por sí solos una versión nueva.
La primera versión será `0.1.0`; `0.0.0` en el manifiesto y `VERSION.txt`
representa el estado inicial, sin una publicación anterior. El changelog inicial
recoge el historial disponible del producto.

El PR generado actualiza `VERSION.txt`, `.release-please-manifest.json` y
`CHANGELOG.md`. Se revisa y se mergea cuando sus comprobaciones pasan. Después,
Release Please crea la etiqueta `vX.Y.Z` y el release de GitHub, y llama al
workflow reutilizable `imagen.yaml` para construir esa etiqueta exacta y
publicar `vX.Y.Z` y `latest`. La etiqueta debe coincidir con
`VERSION.txt`; un fallo de construcción o publicación deja el workflow fallido.

Se usa `GITHUB_TOKEN`, con permisos de escritura de contenido y PR, sin un PAT
adicional. Como los eventos creados por ese token no deben usarse para encadenar
workflows, la imagen se invoca explícitamente y la suite del PR de versión se
solicita mediante `workflow_dispatch` sobre su rama. La configuración del
repositorio debe permitir que GitHub Actions cree pull requests. Las decisiones
y fuentes están en [la nota de Release Please](investigacion/release-please.md).

Si falla la publicación después de crear el release, se puede reejecutar el job fallido
o lanzar **Imagen de Kuestor** a mano desde `main`, indicando `version: vX.Y.Z`.
Ese camino vuelve a comprobar la versión y construye el contenido de la etiqueta,
no el último `main`. No hace falta recrear el release. Las imágenes `main-<sha7>`
y `main` siguen publicándose con cada push a `main`.

La publicación de la imagen no cambia ningún despliegue: actualizar la etiqueta
en cada instancia sigue el apartado «Actualizar».

## Configuración

Todo entra por variables de entorno; `kuestor servir` se niega a arrancar si falta alguna obligatoria. Un despliegue anterior al cambio de nombre (ADR 0019) sigue arrancando con sus variables `AGRESS_*`: mandan sobre las `KUESTOR_*` que trae la imagen y el registro las nombra al arrancar para que se renombren. Al actualizarlo, las sesiones abiertas dejan de valer, porque las cookies cambian de nombre. Mientras use `AGRESS_*` conserva el cubo por defecto `agress`; al renombrarlas, si no fijaba el cubo, tiene que fijar `KUESTOR_S3_CUBO=agress`.

| Variable | Obligatoria | Valor en la imagen | Qué es |
| --- | --- | --- | --- |
| `KUESTOR_BD_URL` | sí | | URL de PostgreSQL (`postgres://usuario:clave@host:5432/kuestor?sslmode=require`). Las migraciones goose embebidas se aplican al arrancar. |
| `KUESTOR_OBJETOS_CARPETA` | no | | Carpeta persistente para los objetos. Si se configura, sustituye a S3. Debe estar separada del árbol de trabajo y del panel. La copia de seguridad debe incluir esta carpeta junto con la base. |
| `KUESTOR_S3_ENDPOINT` | no | | Endpoint S3 compatible (RustFS, MinIO). Vacío usa AWS. |
| `KUESTOR_S3_REGION` | no | `us-east-1` | |
| `KUESTOR_S3_CUBO` | no | `kuestor` | El cubo se crea si no existe. |
| `KUESTOR_S3_CLAVE`, `KUESTOR_S3_SECRETO` | con S3 | | Credenciales del almacén. |
| `KUESTOR_CLAVE_SECRETOS` | sí | | 32 bytes en base64 (`openssl rand -base64 32`). Cifra el certificado y la clave de Holded en la base. Si se pierde, hay que volver a subirlos. |
| `KUESTOR_TRABAJO` | no | `/trabajo` | Dónde se materializa el árbol de cada obligado. Caché: puede ser un volumen vacío. |
| `KUESTOR_DIRECCION` | no | `0.0.0.0:5180` | |
| `KUESTOR_PANEL` | no | `/app/panel` | |
| `KUESTOR_COOKIE_SEGURA` | no | `1` | `1` solo sirve la cookie por HTTPS. En local sin TLS, `0`. |
| `KUESTOR_OIDC_EMISOR` | no | | Emisor de un proveedor OIDC (`https://…/realms/<realm>`). Si se da, el panel ofrece entrar con él además de con contraseña (ADR 0016). |
| `KUESTOR_OIDC_CLIENTE` | con el emisor | | Identificador del cliente en el proveedor. Basta un cliente público con PKCE. |
| `KUESTOR_OIDC_SECRETO` | no | | Solo si el proveedor registra el cliente como confidencial. |
| `KUESTOR_OIDC_NOMBRE` | no | `SSO` | Lo que dice el botón: «Entrar con <nombre>». |
| `KUESTOR_URL_PUBLICA` | con el emisor | | URL con la que se abre el panel (`https://kuestor.ejemplo`), sin ruta. La vuelta que hay que registrar en el proveedor es `<URL>/acceso/oidc/vuelta`. Con ella existe el MCP en `<URL>/mcp` con entrada OAuth propia (ADR 0023, `docs/mcp.md`). |
| `KUESTOR_MCP_AUDIENCIA` | no | | Audiencia de los tokens del proveedor que `POST /mcp` admite además de las sesiones de agente, para una pasarela que los canjea (ADR 0018, `docs/mcp.md`); necesita el emisor y la URL pública. |
| `KUESTOR_MCP_SOLICITANTES` | con la audiencia | | Clientes del proveedor que pueden pedir esos tokens (el de la pasarela que los canjea), separados por comas. |
| `TZ` | no | `Europe/Madrid` | Los plazos y «hoy» salen del reloj local; en UTC el calendario cambiaría de día a las dos de la madrugada en verano. |

## Lo que el despliegue tiene que respetar

- **Una réplica por instancia**, con estrategia `Recreate`. Un proceso es dueño del árbol de cada obligado (ADR 0008); dos réplicas se pisarían las escrituras.
- **`GET /salud`** responde sin sesión: 200 con `{"base":"ok","almacen":"ok"}` si la base y el almacén contestan, 503 si alguno no. Sirve de sonda de disponibilidad y de arranque.
- **Apagado ordenado**: con SIGTERM el servidor deja de aceptar peticiones y atiende las que están en curso, sincronización con la base y el almacén incluida, hasta 30 s. El `terminationGracePeriodSeconds` debe ser mayor (40 s). Si en ese plazo no terminan las peticiones o el cierre del árbol de trabajo, lo anota en el registro y sale con código 1.
- **Volumen de trabajo**: `KUESTOR_TRABAJO` necesita escritura y conviene que sea un volumen persistente. El árbol sigue siendo caché, pero al arrancar se salta lo que ya tiene con la misma huella y solo baja lo que haya cambiado: en la primera instancia, 1 s con el volumen lleno frente a entre 23 s y casi 8 min con uno vacío (1.808 ficheros, unos 280 MB). Con un `emptyDir` cada reinicio lo baja todo. Si el volumen se pierde, se vuelve a materializar; no necesita copia.
- **Copias de seguridad**: la base y el almacén son la fuente persistente; el árbol no. La base necesita copia fuera del cluster; `kuestor copia crear` hace además una copia portable y cifrada de las dos cosas (ver «Copias y traslados»). Los originales del almacén son irreemplazables salvo que el titular pueda volver a reunirlos de sus fuentes (sede, LROE, Holded, su propio archivo); la base guarda el sha256 de cada uno para comprobarlos. Copiar también el almacén es lo recomendable, y cada titular decide.
- **Exposición**: el producto trae su propio acceso (usuarios con argon2id, sesiones en tabla, roles titular, colaborador y lectura). Para uso personal basta exponerlo en la red privada (Tailscale) con TLS delante y `KUESTOR_COOKIE_SEGURA=1`.
- **Proveedor OIDC** (opcional, ADR 0016): el servidor tiene que alcanzar al emisor (descubrimiento, claves y canje del código). La primera entrada vincula la identidad al usuario con el mismo correo solo si el proveedor lo da por verificado; nunca crea usuarios, así que el alta sigue siendo `kuestor usuarios crear`. Quién puede autenticarse para este cliente se decide en el proveedor.
- **Secretos**: `KUESTOR_BD_URL`, las credenciales del S3 y `KUESTOR_CLAVE_SECRETOS` van en el gestor de secretos del cluster, nunca en el manifiesto. La clave de cifrado conviene guardarla también fuera.
- **Ejecutables externos**: la imagen lleva `pdftotext` y `pdfinfo`; no hace falta nada más.
- **Registro**: cada escritura bajo `/archivo/` deja una línea con el método, la ruta, el obligado, el estado y la duración, más el resumen que devuelva (importar, sincronizar o enviar al LROE) o el texto del fallo. El cuerpo de la petición no se registra nunca: puede llevar la contraseña del certificado.

## Actualizar

Cada push a `main` publica la imagen `main-<sha7>`. Una instancia se actualiza cambiando la etiqueta de la imagen en su despliegue. Con `Recreate`, el pod anterior para ordenadamente y el nuevo aplica las migraciones y materializa el árbol. `/salud` solo comprueba la base y el almacén, así que el pod recibe tráfico en cuanto arranca y las peticiones esperan a que el árbol esté listo. Con el volumen de trabajo persistente son unos segundos sin servicio; con uno vacío, lo que tarde en bajar el árbol entero.

Después de actualizar:

1. `/salud` responde 200.
2. El registro dice `árbol de <obligado> … listo en …` para cada obligado.
3. `kuestor estructurar -check -raiz $KUESTOR_TRABAJO/<obligado>`, dentro del contenedor, no encuentra diferencias.

**Migraciones.** Solo añaden: tablas, índices y columnas que admiten nulo o tienen valor por defecto. No borran ni renombran, ni cambian un tipo, ni endurecen una restricción que el código anterior pueda incumplir. Así la versión anterior sigue funcionando con el esquema nuevo, y goose la deja arrancar aunque la base tenga migraciones que ella no conoce (`TestLaVersionAnteriorArrancaSobreUnaBaseMigradaDespues`). Si un cambio no cabe en eso, va en dos versiones: la primera deja de usar lo viejo y la siguiente lo quita. Antes de desplegar una versión con migración, una copia de la base.

**Volver atrás.** Si la versión nueva falla, se vuelve a la etiqueta anterior: el árbol se vuelve a materializar y la base y el almacén solo han ganado datos. Si lo que falló fue lo que la versión nueva escribió, se restaura la base a un momento anterior al despliegue.

## Cómo nace una instancia

Sin archivo previo:

```bash
kuestor obligados crear -nif <NIF> -nombre <nombre> [-apellido1 … -apellido2 …] [-territorio bizkaia]
kuestor usuarios crear -correo <correo> -fichero-contrasena /ruta/segura -obligado <NIF> -rol titular
```

El obligado nace con su árbol mínimo (las seis decisiones vacías de `asistencia/`; si el alta falló a medias, `kuestor obligados completar -nif <NIF>` lo termina) y el panel sirve el inicio, el calendario, los expedientes y la cola desde la primera petición. Con el archivo vacío, la pantalla «Primer ejercicio» ofrece dos formas de traer el libro: con el certificado («Conectar y traer el libro» lo guarda, guarda la contraseña si se elige y consulta el LROE desde el año elegido, por defecto los cuatro anteriores; `lroe/sincronizar` admite `desde` hasta diez ejercicios atrás) o con las exportaciones de la sede («Subir e importar» las sube a `originales/lroe/` e importa; solo admite las que conservan el nombre que les da la sede, porque la importación las reconoce por él). Perfil, obligaciones y calendarios se rellenan desde Configuración. Las órdenes se ejecutan dentro del contenedor con las mismas variables de entorno (`kubectl exec`).

Desde un archivo existente: `kuestor migrar -raiz <archivo> …` como hasta ahora; `migrar` completa también lo que al archivo le falte del árbol mínimo.

## Copias y traslados

`kuestor copia crear -destino <fichero>` deja en un fichero cifrado con una contraseña toda la instalación: las filas de la base leídas en una foto fija, los documentos del almacén y los secretos descifrados con la clave de origen ([ADR 0022](adr/0022-copia-portable-entre-servidor-y-escritorio.md)). Se puede hacer con el servidor en marcha. `kuestor copia restaurar -origen <fichero>` la carga en una instalación vacía, sin usuarios ni obligados, sea de PostgreSQL y S3 o del escritorio, y cifra los secretos con la clave del destino. Después hay que reiniciar `kuestor servir`. La contraseña se pide en la terminal; sin terminal se lee de la primera línea de la entrada estándar, o de un fichero con `-leer-contrasena <ruta>`. Desde el panel (`GET /copia`, `POST /copia/preparar` y `GET /copia/bajar/<vale>`) solo descarga la copia quien es titular de todos los obligados.

Es también la forma de llevar la instancia a otro sitio, aunque cambie de motor o de clave de secretos. La otra forma sigue valiendo: `pg_dump` de la base de origen y restauración en la de destino, más copia del cubo (`mc mirror` o equivalente) con las mismas claves de objeto (`<obligado>/<sha256>`). En ese caso `KUESTOR_CLAVE_SECRETOS` tiene que ser la misma o hay que volver a subir el certificado y la clave de Holded. Arrancar después con `kuestor servir`: el árbol se materializa solo.

Desde el 25/10/2026 el ejercicio, modelo y periodo de un documento de asistencia se leen de su entrada en `asistencia/fuentes.json` (`ejercicio`, `modelo`, `periodo`); los que antes tenía el código en un mapa hay que añadirlos a ese fichero de la instancia con `kuestor ficheros subir`.

## En Kubernetes

Los manifiestos de Kubernetes de cada instancia viven en el repositorio de infraestructura de quien la despliega, no aquí. Lo que necesitan, en orden: una base de PostgreSQL con copia (CNPG), un almacén S3 (dentro o fuera del cluster), los tres secretos, un `Deployment` de una réplica con `Recreate`, un volumen persistente en `/trabajo`, sonda de disponibilidad y de arranque en `/salud`, `terminationGracePeriodSeconds: 40`, un `Service` en el 5180 y un `Ingress` con TLS en la red privada.

## Plantilla del borrador 349

La imagen incluye `/opt/kuestor/plantillas/349/YB34920.pdf`, extraída durante la construcción de YB20349D 1.1.5 con verificación SHA-256 de JAR y PDF. No descarga recursos ni ejecuta Java al generar documentos. La construcción falla si cambia el artefacto oficial: hay que contrastar la nueva versión antes de actualizar las huellas. En instalaciones manuales `KUESTOR_PLANTILLA_349` permite elegir la ruta del mismo PDF verificado. La ausencia o contenido distinto deshabilita el borrador PDF, no los otros formatos. El devcontainer instala la misma plantilla al reconstruirse.

## Plantillas de papel IVA

La imagen y el devcontainer incluyen `YBIVA25B.PDF` para 303/2026 y
`YBIVA25.PDF` para 390/2025 en `/opt/kuestor/plantillas/iva/`. Se extraen de
`YB25BEZD.jar` 1.1.1 al construir la imagen y se verifican tanto el JAR como
cada PDF por SHA-256. La generación posterior es local; no descarga recursos
ni ejecuta Java. `KUESTOR_PLANTILLA_IVA_303` y
`KUESTOR_PLANTILLA_IVA_390` permiten señalar los mismos PDF verificados en
una instalación manual. Si la plantilla falta o difiere, la petición de
documentos falla sin publicar una versión preparada parcialmente.
