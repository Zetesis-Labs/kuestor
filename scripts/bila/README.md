# Laboratorio público de BILA

El objetivo es implementar en Go las capacidades acordadas de los modelos Java,
con BILA como referencia de contraste. El paquete público `modelos/modelo349` contiene el 349/2026;
su integración en Kuestor y los otros modelos se entregan por separado.

## Inventario

`manifest.json` fija el catálogo oficial consultado el 25/10/2026 y cuatro
módulos para 110, 190, 303, 349 y 390. Contiene URL, tamaño y SHA-256 de cada
artefacto, además de las versiones y MD5 publicados para los JAR. No contiene
datos de ningún obligado. Los binarios y recursos extraídos permanecen fuera
del repositorio.

```sh
python3 scripts/bila/inventario.py descargar --directorio ~/.cache/kuestor/bila-lab/originales
python3 scripts/bila/inventario.py verificar --directorio ~/.cache/kuestor/bila-lab/originales
python3 scripts/bila/inventario.py inventariar --directorio ~/.cache/kuestor/bila-lab/originales --ejercicio 2026
```

Requiere Python 3.9 o posterior. `descargar` comprueba tamaño y huellas antes de
mover cada descarga a su nombre final. Si ya existe un archivo distinto, falla
sin reemplazarlo. `verificar` comprueba los archivos y las filas del SQLite;
`inventariar` imprime versiones, indicadores y ausencias por ejercicio.
Una actualización en la misma URL falla por hash: requiere revisar el nuevo
artefacto y actualizar explícitamente el manifiesto.

En este catálogo, 110, 303 y 349 tienen filas para 2025 y 2026; 190 y 390 solo
para 2025. Un JAR presente no acredita soporte de otro ejercicio. El tamaño
catalogado difiere de los bytes descargados para 349, IVA y 190; se conserva
el dato publicado y se verifican los bytes reales con SHA-256 y MD5.
Los indicadores no prueban que un recorrido esté operativo ni aceptado en Sede.

## Ejecución aislada

Desde la raíz del repositorio, con Docker en marcha:

```sh
bash scripts/bila/ejecutar.sh ~/.cache/kuestor/bila-lab
```

El guion descarga y verifica los originales antes de construir el contenedor.
Imprime el ID de la imagen construida y ejecuta ese mismo ID en `linux/amd64`
con `--network none`. Los originales y guiones se montan en solo lectura; las
extracciones, configuración mínima y clases compiladas viven en un directorio
temporal que se elimina al terminar. No se usa la instalación personal de BILA
ni un archivo fiscal. Java 17 compila el ensayo con `--release 8`; las clases
oficiales se ejecutan con el Java 8 del paquete oficial y Xvfb.

`runtime-manifest.json` fija cinco artefactos oficiales: plataforma, bibliotecas
base y parche, runtime y ZIP histórico del instalador. De este último solo se
extraen `commons-net-3.3.jar`, `log4j-1.2.17.jar` y `sqlite-jdbc-3.8.6.jar`, ausentes
de los paquetes LIBS. No se ejecuta el instalador ni su plataforma antigua.
El MD5 de N4BILA, LIBS 1.0.1 y el runtime coincide con el catálogo; el de LIBS
1.0.0 se calcula de la descarga y no se atribuye al catálogo. La versión interna
del Java oficial es `1.8.0_66`, aunque el nombre del paquete dice `1.8.25`.

Los JAR están fijados por hash. La imagen base y los paquetes Debian pueden
cambiar al reconstruir: el ID impreso permite identificar el entorno utilizado,
pero no se promete una reconstrucción idéntica de la imagen a partir del
Dockerfile. Conservar la salida del ensayo junto con ese ID para cada contraste.

## Primer resultado comprobado

Ensayo del 25/10/2026, imagen
`sha256:0c57dbda4b75b90f3d392ffeb2e297ba7e62d0cd62b0b5f3fd7c778fa5bdec8f`,
`javac 17.0.21` y Java oficial `1.8.0_66`:

| Caso sintético ejecutado en las clases originales | Resultado |
| --- | --- |
| Cuota de 1000 al 21 % | 210,00 |
| Cuota de 123,45 al 21 % | 25,92 |
| Resultado 303 con cuota Bizkaia 210 y demás entradas cero | 210,00 |
| Mismo resultado con casilla 44 igual a 5 | 205,00 |
| Clasificación del resultado positivo 303 | A ingresar 205,00 |
| Resultado 390 igual a −20, sin solicitar devolución | A compensar 20,00 |

`EnsayoIVA.java` invoca APIs de las clases oficiales, sin copiar su código ni
sustituir sus cálculos. El caso de casilla 44 caracteriza el módulo: no amplía
Kuestor al régimen de hidrocarburos. Todavía no compara estos resultados con Go.
No acredita importación, validación integral, persistencia, impresión, interfaz
ni presentación. El laboratorio BILA-01 completo sigue pendiente; estos casos
solo acreditan la ejecución parcial del motor.

También se comprobaron en el devcontainer los inventarios 2025/2026, rechazo de
hash incorrecto, conservación de un archivo existente distinto, rechazo de
symlinks y de caché dentro del repositorio. No se ensayaron envíos fiscales.

## Contraste completo del paquete 349

```sh
bash scripts/bila/verificar-paquete349.sh ~/.cache/kuestor/bila-lab
```

Requiere Docker y el devcontainer de Kuestor. Genera los casos desde la API
pública Go y ejecuta el parser, reglas y módulo de impresión Java original:

- Diez claves, identificadores, nombres, períodos y rectificaciones: regenera
  los CSV del oráculo y exige igualdad con los fixtures versionados.
- Presentación individual y colectiva, castellano/euskera y sustitutiva con
  rectificación: compara RIM, BFANET y el **ZIP `.349` completo byte a byte**, incluidas las fachadas Go
  `GenerarPresentacion` y `GenerarPresentacionColectiva`.
- Borradores de tres y cinco páginas y carátulas: genera PDF con la plantilla
  externa, verifica paginación con Poppler y conserva los documentos para
  inspección. Papel final 2026: exige el rechazo original `908.GRV`.
- PDF417 histórico: ZXing decodifica los códigos Java y Go y comprueba el mismo
  HOST/control y metadatos macro. No es el canal de presentación vigente.

Cada ejecución conserva entradas, salidas y plantilla en un nuevo directorio
externo `paquete349.XXXXXX`. `oracle-manifest.json` fija también el JAR de ZXing
usado como lector independiente. Ni los JAR, ni la plantilla ni las capturas
PDF se redistribuyen. La suite normal Go no necesita estos recursos.

La igualdad se exige también para **cada byte del ZIP completo**, sin ignorar
cabeceras, fechas, nombres ni compresión. Go recibe los mismos metadatos externos
de fecha, hora y sello que el ensayo Java. Las muestras Java se conservan en
`modelos/modelo349/testdata/zip-bila`; la suite normal las compara usando la API
pública. Los ejemplos publicados por Bizkaia se adaptan con identidades y fechas
sintéticas, según [su procedencia](../../docs/investigacion/r08-ejemplos349.md).

El PDF tiene un motor de renderizado distinto y no se compara byte a byte; su
contraste comprueba datos y documentos. En PDF417 se compara el contenido
reconstruido, no los píxeles del código.

Para el diagnóstico del laboratorio, `laboratorio.py --trazar-excepciones`
activa una traza JDI de excepciones en la JVM aislada. Es opcional y genera
mucho detalle; no se usa como criterio de aceptación.

[Contrato del paquete](../../docs/plan-paquete349.md),
[reglas](../../docs/investigacion/bila-349-reglas-go.md) y
[documentos](../../docs/investigacion/bila-349-documentos-go.md).
El guardado/reapertura de la plataforma BILA-01 y la aceptación por Sede
siguen siendo recorridos separados. No se envía ninguna declaración.

## Exportador anterior de Kuestor: ensayo inicial

Requiere también el devcontainer de Kuestor en marcha. El guion genera el TXT
con el código Go del repositorio dentro del contenedor, imprime su SHA-256 y
lo monta en solo lectura para el parser/validador original Java:

```sh
bash scripts/bila/ejecutar.sh ~/.cache/kuestor/bila-lab 349
```

Por defecto usa `kuestor_devcontainer-app-1` y deduce la ruta del checkout
actual a partir de sus montajes, incluidos los worktrees. No cae silenciosamente
en el checkout principal. Para otro montaje se pueden configurar
`KUESTOR_BILA_CONTENEDOR` y `KUESTOR_BILA_REPO_CONTENEDOR`:

```sh
KUESTOR_BILA_REPO_CONTENEDOR=/workspace/.worktrees/plan-bila \
  bash scripts/bila/ejecutar.sh ~/.cache/kuestor/bila-lab 349
```

El 26/10/2026 pasó el caso A/I de febrero de 2026: una declaración, dos
operaciones, bases 150,00 y 20,02 euros, con identidad y contacto preservados.
También pasó el negativo de NIF-IVA y cinco vectores de control francés
contrastados con Go. Se corrigió en Go la comprobación de clave numérica
francesa que faltaba. [Evidencia y límites](../../docs/investigacion/bila-349-contraste-go.md).

Se ejecuta la validación del importador, no el guardado de declaraciones.
No acredita interfaz, persistencia, PDF, Sede, VIES ni presentación. Este exportador anterior
conserva el alcance A/I. El paquete independiente amplía identificadores y
reglas; sustituir el adaptador de Kuestor pertenece a R08.

## GitHub Actions: BILA · 349/2026

El workflow [`bila.yaml`](../../.github/workflows/bila.yaml) tiene un job dedicado
exclusivamente al modelo 349, separado de la suite general. Se ejecuta cada día
a las 04:17 UTC, manualmente y en PR internos o cambios en `main` que afecten al
paquete, laboratorio o dependencias. Los siguientes modelos tendrán su job al
implementar sus bibliotecas y contrastes.

```sh
bash scripts/bila/verificar-paquete349.sh /ruta/externa/nueva --vigente
```

Este modo descarga el catálogo oficial y el JAR que corresponde al 349/2026 en
ese momento. Conserva versión, MD5 publicado en el catálogo, SHA-256 real y fecha de captura.
No sustituye manifiestos ni fixtures versionados, no reutiliza un JAR antiguo si
falla la descarga y no ejecuta pruebas de otros modelos. La plataforma y el JRE
de referencia mantienen sus versiones fijadas. Un cambio de identificador del
paquete o de contrato produce un fallo que requiere revisar la compatibilidad.

El job usa el runner propio `herschel-runners`, un contenedor Go temporal y Java aislado
sin red. Los PR de forks no se ejecutan en ese runner. Recorre la matriz de
`casos-presentacion349.json` y exige igualdad del ZIP completo para cada caso.
Si un caso falla, continúa los demás y el job termina en rojo. Los resultados
por caso, versiones y huellas Go/Java se conservan en los logs
del job, incluidas las diferencias. No se usa `upload-artifact` ni se depende
de su cuota de almacenamiento. Los ficheros completos se conservan en las
ejecuciones locales del laboratorio; en CI son temporales y se eliminan al
terminar. La evidencia queda sujeta a la retención de logs configurada en GitHub.
No hay firma ni envío fiscal. Los resultados PDF se comprueban por su contenido
y paginación; la comparación bit a bit se aplica al fichero de declaración `.349`.

### Relojes de impresión colectivos

Cada REG de impresión del 349 conserva la fecha y hora del sujeto al que
corresponde: primero el presentador y después los declarantes. El original
puede atravesar un segundo durante el lote. `formatos349` obtiene únicamente
esos metadatos de cada REG y llama a
`GenerarPresentacionColectivaConContextos`; no reutiliza el RIM original en la
comparación de la interfaz pública. El primer contexto fija el reloj del
fichero y del ZIP. La interfaz anterior con contexto único sigue disponible.

El caso `colectivo-reloj` introduce una espera de 1,1 segundos entre documentos
Java mediante el marcador `espera-entre-documentos`. El contraste exige
relojes diferentes, genera todos los registros desde las declaraciones y
compara el XML y el ZIP completos sin normalizar fechas, horas ni huellas.
La regresión unitaria usa horas deterministas 04:50:32 y 04:50:33, comprueba
su orden y el ZIP, rechaza cardinalidad/contextos inválidos y conserva los
bytes de la interfaz anterior cuando todos los contextos son iguales.

## Laboratorio del 110/111 (retenciones)

```sh
bash scripts/bila/verificar-paquete110.sh ~/.cache/kuestor/bila-lab
bash scripts/bila/verificar-paquete110.sh /ruta/externa/nueva --vigente
```

Requiere Docker y el devcontainer (o el contenedor Go de CI): tras los ensayos Java,
`go run ./scripts/bila/formatos110 <caso>` reconstruye la declaración desde `entrada.properties`,
lee `BFAPAR.txt` y el `BFADAT.txt` original, y exige que `modelos/modelo110` reproduzca
byte a byte el BFADAT, el registro host, los RIM, el XML y el ZIP (con la fecha y hora de
creación, el sello y la hora de impresión tomados de los artefactos Java); después corre
`go test -tags laboratorio` del paquete 110 y del motor de impresión con
`KUESTOR_LAB110_RESULTADOS` apuntando a esos resultados (más la plantilla
`YTM11019.PDF` extraída del JAR). Los tests de esa etiqueta contrastan los PDF y
fallan si les falta algo; la suite normal no los compila, porque
`scripts/probar-local.sh` no admite pruebas omitidas. El modo `--vigente` quiere
un directorio nuevo y descarga catálogo y JAR como el de IVA; el 26/10/2026
produjo los mismos ficheros deterministas que los manifiestos fijados. `casos-110.py` materializa
los casos sintéticos (identidad `12345678Z` / ANA PRUEBA GOMEZ, importes
inventados) y por cada uno `Ensayo110` ejecuta el programa de ayuda original
del paquete `YT19110D` 1.1.3: construye la declaración con setters públicos
desde `entrada.properties` (prefijos `cabecera.`, `declarante.`, `yt.`,
`declaracion.` y `presentacion.`), pasa `validarAccionDeclaracion`,
`calculosPantalla`, `validarDeclaracion`, la persistencia de la plataforma y
`generarFicheroDatos`, y conserva `BFADAT.txt` y el `BFAPAR.txt` auténtico de
`MetodosComunes.generarFicheroParametros` (copiado como `BFAPAR-programa.txt`
antes de que el módulo lo lea). `EnsayoPDF110` lee ese `BFAPAR.txt`,
lanza el módulo de impresión original en el mismo proceso con el `Logger` de
`obtenerLogMI` (así `BFAERR.txt` es el fichero real del módulo) y captura
`BFANET.txt`, el ZIP `.110`/`.111`, `BFAPDF.txt` (registro host `PDF110`),
`BFAEAN.txt` (códigos de barras), los PDF, los RIM y los valores calculados de
cada documento (`valores-*.json`). Recalcula además el `HASH` del XML con
`FileUtils.updateHash`/`updateHashV2` en UTF-8 e ISO-8859-1 (`hash-xml.tsv`).

Las marcas `telematico`, `sin-borrador`, `euskera`, `interesado` y
`administracion` controlan el recorrido (el 110 no tiene hojas internas); `errores-pantalla-esperados.txt`,
`aviso-accion-esperado.txt` y `errores-esperados.txt` fijan los rechazos del
programa de ayuda y del módulo. Lo determinista de cada caso (`BFADAT.txt`,
incidencias, errores de pantalla y avisos) se compara con
`modelos/modelo110/testdata/laboratorio/`; `BFANET`, ZIP, PDF y `BFAEAN` llevan fecha, hora, sello
y aleatorios y se conservan como muestra junto a los JSON de metadatos. No se
firma ni se envía nada. Evidencia e incógnitas resueltas:
[`docs/investigacion/bila-110-laboratorio.md`](../../docs/investigacion/bila-110-laboratorio.md).

## Vigilancia del catálogo

La sección `contrastados` de `manifest.json` es la fuente única de lo que
está contrastado: una fila por modelo y ejercicio con el paquete y la versión
del JAR con los que se hizo el contraste (hoy 110/2026 `YT19110D` 1.1.3,
190/2025 `YW25190D` 1.0.1, 303/2026 y 390/2025 `YB25BEZD` 1.1.1 y 349/2026
`YB20349D` 1.1.5). El MD5 contrastado de cada paquete se toma de
`catalogo.paquetes` del mismo manifiesto.

`catalogo.py` descarga el catálogo oficial a un directorio temporal fuera del
repositorio, lo abre en solo lectura y comprueba, para cada fila contrastada,
que el ejercicio sigue asignado al mismo `PAQUETE` y `PAQUETE_FUENTE`, que la
versión publicada y su MD5 son los contrastados (un MD5 distinto con la misma
versión también cuenta) y que no ha aparecido en `MODELO` un ejercicio
posterior para ese modelo, con el paquete que sea. Imprime una línea por
modelo y, con `--informe`, escribe el mismo informe en Markdown. Sale con 0 si
todo coincide, 1 si hay algún cambio y 2 si el catálogo no se pudo leer. No
descarga ningún JAR ni modifica el manifiesto.

Para ejecutarlo a mano sobre la copia local, sin red:

```sh
python3 scripts/bila/catalogo.py --catalogo ~/.cache/kuestor/bila-lab/originales/InstalacionModelos.sqlite
```

El workflow [`bila-catalogo.yaml`](../../.github/workflows/bila-catalogo.yaml)
(«Catálogo BILA») lo ejecuta el día 1 de cada mes a las 06:00 UTC, a mano y en
PR internos o cambios en `main` de `catalogo.py`, `manifest.json`,
`test_catalogo.py` o el propio workflow; en esos eventos corre también la
comprobación real contra el catálogo vigente. Pasa primero los tests sin red
(`test_catalogo.py`) y deja el informe en el resumen del job siempre.

Cuando falla fuera de un PR, avisa por dos vías independientes (que falle
una no impide la otra):

- Envía una alerta `BilaCatalogoCambiado` (`severity: warning`,
  `namespace: kuestor`, `job_name` con el primer cambio detectado) al
  Alertmanager central del cluster pizarro, `http://10.0.120.131:9093`
  (`ALERTMANAGER_URL` en el job), al que el runner llega por BGP desde cortes.
  Su ruta la reenvía a Telegram y se ve en Grafana; la alerta recuerda una vez
  al día durante siete días y después se resuelve sola. El cuerpo lo genera
  `catalogo.py --alerta <informe> --imprimir-json` y lo manda `curl`.
- Busca un issue abierto con la etiqueta `bila-catalogo`: si no existe lo crea
  («Catálogo BILA: cambio detectado el <fecha>») con el informe como cuerpo
  y, si existe, añade un comentario con el informe. Ese issue es el registro
  en el repositorio. GitHub también envía correo al autor del workflow cuando
  falla una ejecución programada, si tiene activadas las notificaciones de
  Actions.

Qué hacer cuando falla: leer el informe, descargar el JAR nuevo a un
directorio externo (`vigente.py` para los modelos que admite), revisar sus
cambios, contrastarlo con el laboratorio del modelo afectado y, solo
entonces, actualizar `contrastados`
(y `artefactos` y `catalogo` si cambia el paquete fijado). El job vuelve a
verde cuando el manifiesto describe el catálogo vigente; no se actualiza nada
automáticamente.

## Segmentación del texto PDF de IVA

`verificar-paquetes-iva.sh` compara el texto y las cajas de cada página con
`pdftotext -bbox`, con tolerancia de 0,02 puntos. Poppler 22.12.0 en amd64
separa a veces `ezteko` del sello diagonal de borrador de Go en `e` y `zteko`;
en arm64 extrae la palabra entera. El comparador reúne fragmentos solo cuando
el texto concatenado coincide con la palabra Java, sus cajas se tocan sin
hueco y la caja unión coincide dentro de la misma tolerancia. Después exige
todas las palabras y cajas; un carácter distinto, una caja desplazada o una
palabra añadida o perdida sigue fallando. El verificador ejecuta la regresión
`test_comparar_pdf_iva.py` en CI para 303 y 390.
