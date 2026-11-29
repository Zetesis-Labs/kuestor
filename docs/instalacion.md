# Instalar Kuestor

Guía para poner Kuestor en marcha en una máquina propia con Docker: el producto, su PostgreSQL y su almacén de objetos (RustFS), todo desde un `compose.yaml`. Sirve para un ordenador personal o un servidor doméstico. Para Kubernetes u otro orquestador, la referencia es [despliegue.md](despliegue.md).

## Qué hace falta

- Docker con Docker Compose. La imagen publicada es para `linux/amd64`: en un Mac con Apple Silicon corre emulada sin tocar nada; en una Raspberry Pi u otro equipo `arm64` sin emulación hay que construirla desde el código, como se explica al final.
- Para consultar y enviar al LROE: tu certificado digital en un fichero `.p12` con su contraseña. Kuestor arranca y se puede recorrer sin él.

## Arrancar

1. Baja `compose.yaml` y `.env.ejemplo` de la raíz del repositorio a una carpeta, o clona el repositorio.
2. Copia `.env.ejemplo` a `.env` y rellena las tres claves con los comandos que indica cada línea:

   ```sh
   cp .env.ejemplo .env
   openssl rand -hex 24      # KUESTOR_BD_CLAVE
   openssl rand -hex 24      # KUESTOR_S3_SECRETO
   openssl rand -base64 32   # KUESTOR_CLAVE_SECRETOS
   ```

   Guarda una copia de `KUESTOR_CLAVE_SECRETOS` fuera de la máquina. Con ella se cifran en la base el certificado y, si decides guardarla, su contraseña; si se pierde, hay que volver a subirlos.

3. Arranca:

   ```sh
   docker compose up -d
   curl http://127.0.0.1:5180/salud
   ```

   Cuando todo está en marcha, `/salud` responde `{"almacen":"ok","base":"ok"}`.

## Dar de alta al obligado y a su titular

El alta se hace una vez, por línea de órdenes. Primero el obligado, con su NIF, y después el usuario que entra en el panel como titular:

```sh
docker compose run --rm kuestor obligados crear -nif <NIF> -nombre <nombre> -apellido1 <apellido> -apellido2 <apellido>

printf '%s' '<contraseña>' | docker compose run --rm -T kuestor usuarios crear \
  -correo <correo> -nombre <nombre> -obligado <NIF> -leer-contrasena /dev/stdin
```

El territorio es Bizkaia. El obligado nace con su árbol mínimo, sin datos de nadie. `kuestor usuarios crear` admite también `-rol colaborador` y `-rol lectura` para dar acceso a otras personas, y `kuestor usuarios contrasena` cambia una contraseña.

## Primeros pasos en el panel

Abre http://127.0.0.1:5180 y entra con el correo y la contraseña.

1. **Primer ejercicio:** con la instalación vacía, el panel pide el libro del LROE. Con tu certificado, elige el `.p12`, escribe su contraseña y elige desde qué año traerlo (por defecto, los cuatro anteriores, los que Hacienda aún puede revisar) y pulsa «Conectar y traer el libro»: Kuestor consulta en Batuz esos ejercicios. Sin certificado, descarga de la sede las exportaciones de ingresos, gastos y bienes y súbelas sin cambiarles el nombre con «Subir e importar». La contraseña del certificado se pide en cada consulta, salvo que elijas guardarla.
2. **Configuración › Perfil:** el perfil, las obligaciones (303, 390, 349, 110…) y sus calendarios. De ahí sale la agenda del inicio. Detalle en [perfil, obligaciones y calendario](perfil-obligaciones-calendario.md). Más adelante, el certificado se cambia y el libro se sincroniza en **Configuración › Conexiones y actualización**.
3. **Facturas y gastos:** el libro ya sincronizado; desde aquí se añaden facturas recibidas, gastos sin factura y bienes.
4. **Impuestos:** el cálculo del IVA y los expedientes de cada declaración.

Todo lo que se envía al LROE pasa antes por el entorno de pruebas de Batuz, y el envío real lo pulsa siempre el titular.

## Servirlo por red

El `compose.yaml` publica el panel solo en `127.0.0.1`. Para usarlo desde otros equipos, pon delante un servidor con TLS (Caddy, Traefik, nginx) o una red privada como Tailscale, y añade `KUESTOR_COOKIE_SEGURA=1` al `.env` para que la cookie de sesión solo viaje por HTTPS. El panel maneja tu certificado y tus datos fiscales: no lo expongas a Internet sin necesidad.

## Actualizar

```sh
docker compose pull
docker compose up -d
```

Las migraciones de la base se aplican al arrancar y solo añaden, así que se puede volver a la versión anterior fijando su etiqueta en `KUESTOR_IMAGEN`. Para quedarte en una versión concreta, fija `KUESTOR_IMAGEN=ghcr.io/zetesis-labs/kuestor:vX.Y.Z` en el `.env`.

## Copias de seguridad

La copia de Kuestor lleva toda la instalación (la base, los documentos y el certificado) en un fichero cifrado con una contraseña que eliges tú, de al menos 10 caracteres. Se restaura en otra instalación con Docker o en la aplicación de escritorio, y sirve también para pasar de una a otra ([ADR 0022](adr/0022-copia-portable-entre-servidor-y-escritorio.md)).

```sh
docker compose exec kuestor kuestor copia crear -destino /trabajo/kuestor-$(date +%F).age
docker compose cp kuestor:/trabajo/kuestor-$(date +%F).age .
docker compose exec kuestor rm /trabajo/kuestor-$(date +%F).age
```

La contraseña se pide dos veces en la terminal. También la descarga desde el panel, en Configuración › Conexiones, quien es titular de todos los obligados de la instalación. Guarda la contraseña aparte: sin ella la copia no se abre y nadie puede recuperarla. Quien tenga la herramienta [age](https://age-encryption.org) puede ver su contenido sin Kuestor: `age -d kuestor-….age | tar tz`.

Para restaurarla, en una instalación recién creada y antes de dar de alta a nadie:

```sh
chmod 644 kuestor-2026-11-28.age
docker compose cp kuestor-2026-11-28.age kuestor:/trabajo/
docker compose exec kuestor kuestor copia restaurar -origen /trabajo/kuestor-2026-11-28.age
docker compose exec kuestor rm /trabajo/kuestor-2026-11-28.age
docker compose restart kuestor
```

El `chmod` es para que el usuario del contenedor pueda leer el fichero, que `docker compose cp` deja a nombre de root; el contenido sigue cifrado.

Se entra con el mismo correo y la misma contraseña que en la instalación de origen. La copia no necesita la `KUESTOR_CLAVE_SECRETOS` de origen: los secretos se vuelven a cifrar con la de la instalación nueva.

Si además quieres copias automáticas, copia con regularidad la base, el almacén y la clave de cifrado. El volumen `trabajo` es caché y se reconstruye solo.

```sh
docker compose exec -T postgres pg_dump -U kuestor -Fc kuestor > kuestor-$(date +%F).dump
docker run --rm -v kuestor_rustfs:/data -v "$PWD":/copia alpine tar czf /copia/kuestor-almacen-$(date +%F).tgz -C /data .
```

Guarda esas copias y `KUESTOR_CLAVE_SECRETOS` en otro sitio. La base registra la huella SHA-256 de cada original del almacén, así que una copia restaurada se puede comprobar.

## Construir la imagen desde el código

```sh
docker build -t kuestor:local .
echo 'KUESTOR_IMAGEN=kuestor:local' >> .env
docker compose up -d
```

En un equipo `arm64` la imagen sale para esa arquitectura; añade también `KUESTOR_PLATAFORMA=linux/arm64` al `.env`.

La construcción descarga de la web de la Diputación Foral de Bizkaia las plantillas oficiales de los impresos y comprueba su huella.

## Desarrollo

Para trabajar en el código, el repositorio trae un devcontainer con Go, Node, PostgreSQL y RustFS: [.devcontainer/README.md](../.devcontainer/README.md). Las pruebas están en [testing.md](testing.md).
