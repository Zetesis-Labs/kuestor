---
status: accepted
fecha: 2026-11-28
---

# La copia de seguridad es una copia lógica cifrada que sirve igual para el servidor y el escritorio

El ADR 0020 dejó pendientes las copias del escritorio y la recuperación de la clave en otro equipo: la base local puede ir cifrada, sus claves viven en el llavero del sistema y una copia de la base con `VACUUM INTO` resultó legible sin clave. El servidor tenía `pg_dump` y la copia del almacén, que dependen de PostgreSQL y de S3 y además necesitan la misma `KUESTOR_CLAVE_SECRETOS` para restaurarse. El 28/11/2026 el titular pide que la copia sea la misma en las dos modalidades, sin importar si debajo hay PostgreSQL o SQLite, y que vaya protegida con una contraseña elegida por quien la hace.

Decidimos que la copia de seguridad de Kuestor es una **copia lógica de toda la instalación**:

- **Contenido.** Las filas de todas las tablas, leídas con el contrato de consultas común de los dos motores, y cada documento del almacén una vez por clave. Las sesiones no se copian. Las filas se leen en una foto fija de la base (en PostgreSQL, una transacción de solo lectura con lectura repetible).
- **Secretos.** Se copian descifrados con la clave de la instalación de origen. Al restaurar se cifran con la clave del destino: `KUESTOR_CLAVE_SECRETOS` en el servidor y la del llavero en el escritorio. Así una copia no depende de la clave del equipo donde se hizo.
- **Fichero.** Un tar comprimido con gzip, con `copia.json` (formato, versión de origen y recuentos), `tablas/<tabla>.jsonl` y `objetos/<clave>`, todo cifrado con una contraseña mediante [age](https://age-encryption.org) con scrypt (`filippo.io/age`). Se puede abrir sin Kuestor con `age -d copia.age | tar xz`.
- **Contraseña.** Siempre hay contraseña, de al menos 10 caracteres. No hay copia sin cifrar, porque lleva el certificado y todos los datos fiscales.
- **Restaurar.** Solo en una instalación vacía, sin usuarios ni obligados. Primero se suben los documentos al almacén y se comprueba la huella de cada uno; después se escriben todas las filas en una sola transacción, conservando identificadores y fechas. Si algo falla, la base queda vacía; en el servidor, los documentos ya subidos se quedan en el almacén sin ningún fichero que los use.
- **Formato.** `copia.json` lleva un número de formato. Una versión de Kuestor restaura las copias de su formato o de uno anterior y rechaza las de uno posterior. Una tabla o una columna nueva sube el formato.

Una copia del servidor se restaura en el escritorio y una del escritorio en el servidor. Esto deja sin efecto la frase del ADR 0020 que dejaba fuera del alcance la conversión de datos entre motores.

## Cómo se usa

- **Servidor.** `kuestor copia crear -destino <fichero>` y `kuestor copia restaurar -origen <fichero>`, con la contraseña pedida en la terminal o leída de un fichero. Desde el panel (Configuración › Conexiones) descarga la copia quien es titular de todos los obligados de la instalación, porque la copia los lleva todos, con todos los usuarios y sus contraseñas cifradas. La contraseña se queda un minuto en la memoria del proceso y la descarga solo vale una vez, para quien la pidió. `pg_dump` y las copias del almacén siguen siendo las copias automáticas de un despliegue.
- **Escritorio.** En la primera pantalla: «Hacer copia ahora», «Copia automática» y «Restaurar una copia», con la instancia cerrada. La copia automática se hace al cerrar la ventana, como mucho una vez al día, en una carpeta que elige el titular y fuera de la carpeta de datos. Se conservan las cinco últimas. Su contraseña queda en el llavero del sistema. Si falla, la siguiente vez la primera pantalla lo dice. Restaurar sobre una instalación que ya existe la aparta a una carpeta hermana `….anterior-<momento>`, sin borrar nada, y si la restauración falla la devuelve a su sitio.

## Alternativas descartadas

- **Copiar los ficheros del escritorio tal cual** (la base, `objetos/` y las referencias del llavero). Es lo más sencillo, pero no sirve para el servidor, y la copia de una base cifrada no se abre en otro equipo sin exportar también la clave del llavero.
- **Un volcado nativo de cada motor** (`pg_dump`, `VACUUM INTO`). Ata la copia al motor y a la clave de secretos del origen, y no permite pasar del escritorio al servidor.
- **Copia sin cifrar a elección del titular.** El titular la admitía. Se descarta porque la copia lleva el certificado y su contraseña, si está guardada; con una sola forma de hacerla hay menos casos que mantener.
- **Cifrado propio con la misma AES-GCM de los secretos.** age está auditado, aguanta ficheros grandes por tramos, detecta un fichero cortado y se abre con una herramienta de línea de órdenes conocida.

## Consecuencias

- El contrato de consultas gana las lecturas que faltaban (identidades, pertenencias y secretos de un obligado) y las escrituras que conservan identificadores y fechas (`Restaurar*`), en los dos dialectos.
- Hay pruebas que hacen la copia en SQLite, la restauran en PostgreSQL, la vuelven a copiar y la restauran otra vez en SQLite, y comparan las tres instalaciones fila a fila.
- Quien entra en una copia restaurada usa el correo y la contraseña que tenía en el origen. Un usuario que solo entraba con el proveedor OIDC del servidor necesita una contraseña para entrar en el escritorio.
- Un documento del almacén que no coincide con su huella hace fallar la copia. Es preferible a una copia incompleta que parezca buena. Si la descarga desde el panel falla a medias, se corta la conexión para que el navegador no dé por bueno el fichero.
- Las dependencias nuevas son `filippo.io/age` (BSD-3-Clause) y `tauri-plugin-dialog` (MIT o Apache-2.0), con sus avisos en `third_party/licencias/`.
