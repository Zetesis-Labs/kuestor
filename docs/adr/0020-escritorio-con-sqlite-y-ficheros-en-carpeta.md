---
status: accepted
fecha: 2026-11-26
---

# El escritorio lleva SQLite y ficheros en carpeta; el servidor sigue con PostgreSQL y S3

Kuestor se instala con Docker porque el ADR 0008 pone la instancia en PostgreSQL y en un almacén S3. El 25/11/2026 el titular decide ofrecer además una aplicación de escritorio para Windows y macOS que funcione en local sin Docker (R21 del roadmap): una cáscara de Tauri arranca `kuestor servir` como proceso auxiliar y carga su dirección local, y el panel no cambia.

Decidimos que en esa modalidad la instancia vive en **SQLite** y en una **carpeta local**, y que el servidor sigue con PostgreSQL y S3. Son dos adaptadores permanentes de la base y dos del almacén de ficheros, elegidos por configuración; una instancia usa uno de cada. El resto del ADR 0008 se mantiene: el árbol de trabajo se materializa y se sincroniza igual sobre cualquiera de ellos.

El 26/11/2026 el titular confirma el alcance del escritorio.

- Windows y macOS son los destinos de distribución. La ventana puede abrir una instancia local o conectarse por HTTPS a una instancia remota. Al cerrar el modo local se para el servidor. La conversión de datos entre motores queda fuera del alcance.
- La validación de las peticiones XML usa Helium en el servidor de ambas modalidades, con los esquemas oficiales que Kuestor incluye en Go.
- El escritorio se entrega antes de hacer público el repositorio.
- La extracción de PDF local usa Poppler compilado a WebAssembly con wazero. El ejecutable que incorpora Poppler se distribuirá bajo GPLv3, con los avisos y fuentes correspondientes; el titular lo confirma el 28/11/2026. La licencia del resto del código la fija el ADR 0021.
- Cuando una instancia remota usa OIDC, la aplicación abre solo la identificación en el navegador habitual del equipo. Una vez autenticado, el titular vuelve al panel de la aplicación. Esto permite usar la YubiKey con el proveedor elegido por cada instalación. Requiere una versión del servidor compatible con el retorno al escritorio. [WebAuthn en el escritorio](../investigacion/webauthn-escritorio.md)
- El primer arranque da de alta al obligado y a su usuario desde la ventana. La entrada con contraseña se mantiene.
- La base local usa el controlador Go de Turso. El titular puede elegir cifrado AEGIS-256 al crearla. La clave aleatoria de 32 bytes se guarda en el Llavero de macOS o en el Administrador de credenciales de Windows. La carpeta de documentos y las copias requieren una decisión posterior. [Prueba de Turso y alternativas](../investigacion/sqlite-escritorio.md)

## Alternativas descartadas

- **PostgreSQL empaquetado como proceso auxiliar.** Mantendría un solo motor, a cambio de un instalador mayor y de arrancar, parar y vigilar un servidor de base de datos en cada sistema.
- **PGlite (PostgreSQL en WebAssembly).** Evitaría reescribir las consultas, pero admite una sola conexión, sus adaptaciones fuera de JavaScript son recientes y la que sirve un socket desde Rust no funciona en Windows.
- **Exigir Docker en el escritorio.** Es lo que ya hay, y deja fuera a quien no quiere montar nada.

## Consecuencias

- Las migraciones y las consultas de `internal/plataforma/bd` se mantienen en dos dialectos, y las pruebas de integración corren contra los dos motores. Hay que adaptar los tipos, las conversiones con `::`, las marcas temporales generadas por `now()` y el cerrojo consultivo de las migraciones. Los importes requieren representación exacta en los dos motores.
- Los dos adaptadores implementan el mismo contrato de consultas. El contrato conserva los tipos de datos que ya usaban `acceso`, `instancia` y `migracion`, incluidos los tipos opcionales de pgx para fechas y textos. El adaptador SQLite convierte esos valores al leer y escribir.
- `objetos.Almacen` deja de ser un tipo concreto de S3 y gana una implementación sobre carpeta.
- El servidor tiene que compilar para `windows/amd64`. La prueba de portabilidad de `modelos/internal/deflatebila` conserva el vector de compresión de BILA.
- `pdftotext`, `pdfinfo` y `xmllint` no se pueden suponer instalados en un escritorio. Medido el 25/11/2026 en Linux: una biblioteca de validación XSD en Go dio el mismo veredicto que `xmllint` en 715 casos de 715, y poppler compilado a WebAssembly y ejecutado dentro del binario dio la misma salida que el `pdftotext` nativo en 33 comparaciones de 36. Poppler es GPL: incrustarlo en el ejecutable afecta a la licencia con que se distribuye ese binario (ADR 0021).

## Pendiente

- Protección de los documentos en carpeta. La copia de una base cifrada con `VACUUM INTO` resultó legible sin clave en el experimento.
- Las copias y la recuperación en otro equipo las resuelve el ADR 0022, que también permite pasar una instalación del escritorio al servidor y al revés.
