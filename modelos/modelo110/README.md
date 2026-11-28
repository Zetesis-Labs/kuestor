# Modelo 110/111 de Bizkaia

Biblioteca Go independiente para el **110/2026** (y su variante mensual 111 de
gran empresa), contrastada con el módulo oficial `YT19110D` 1.1.3. Recibe los
hechos de forma explícita; no necesita Kuestor, Java, SQLite, PostgreSQL ni red.
Importes en céntimos. El cierre por capacidad está en la
[matriz del paquete](../../docs/plan-paquete110.md); la evidencia del módulo en
el [inventario](../../docs/investigacion/bila-110-modulo.md) y el
[laboratorio](../../docs/investigacion/bila-110-laboratorio.md).

## Declaración

`Declaracion` lleva ejercicio, periodo (`1T`-`4T` para el 110, `1M`-`12M` para
el 111; `Modelo()` lo deriva del periodo como el original), el declarante con
sus datos específicos de la familia (marca de uso y gran empresa), las doce
filas (`Filas[Concepto]` con contribuyentes, cantidades abonadas y
retenciones), la marca de complementaria, aplazamiento y reconocimiento de
deuda, y la cuenta IBAN (vacía: carta de pago).

`Preparar` calcula los totales 34, 35 y 36 y la deuda 39, que es siempre
igual al total de retenciones, también en una complementaria: el módulo no
resta nada. `Cuadra` dice si unos totales declarados coinciden con el cálculo.

## Validaciones

Tres familias separadas, con los códigos, campos y textos del módulo en
castellano y euskera, porque el original no las aplica en el mismo sitio:

| Función | Reproduce | Qué comprueba |
| --- | --- | --- |
| `ValidarPantalla` | `validarObjeto` del programa de ayuda | Máximos de los campos, pantalla vacía y, solo si no hubo errores, las reglas por fila: contribuyentes sin cantidades, cantidades sin contribuyentes, retenciones sin ambos y retención mayor o igual que la cantidad abonada. |
| `ValidarAccion` | `validarAccionDeclaracion` | Gran empresa con periodo trimestral, no gran empresa con periodo mensual y declarante sin datos específicos. Los tres bloquean en el original. |
| `ValidarImpresion` | el módulo de impresión (`N4MI`) | Importes por partida (157), ejercicio del catálogo (004), periodo (006), deuda negativa (073), totales (153-156), deuda telemática sin cuenta (211), filas incompletas (095 «Partida n»), ninguna fila (214), lugar y fecha (026/028), 111 en papel (014) y aplazamiento o deuda por Internet (203); con el 125 de resumen si hay algún error grave. |

La asimetría del original se conserva: una retención igual a la cantidad
abonada bloquea en pantalla y pasa en el módulo de impresión. `Validar` añade
las comprobaciones estructurales propias de Go (periodo, ejercicio del
catálogo, identidad, cifras no negativas, IBAN). El ejercicio contrastado es
2026; el catálogo asigna el paquete a 2019-2026 y los demás ejercicios se
señalan como no contrastados.

## Formatos

| Interfaz | Contrato |
| --- | --- |
| `GenerarSoporte` / `LeerSoporte` | Fichero de datos `BFADAT` del programa de ayuda: `R01`, `R02`, `RA3` si hay cuenta, `R04`, `R05` y una línea `P00N0`/`P00IM` por partida con valor, en ISO-8859-1 con CRLF y sin salto final, en el orden concepto a concepto del original. El nombre va tal cual, con tildes. El fichero no lleva los datos específicos del declarante: `LeerSoporte` deja la marca de uso y la gran empresa a falso y el llamador las aporta antes de `ValidarAccion`. |
| `GenerarHost` | Registro host `PDF110` (4 862 posiciones con los marcadores `*@+…#` y `*&+…#` de la plataforma) con las partidas con valor ordenadas por número en `TablaPartidasOUT55`. |
| `GenerarRegistrosImpresion` | Registros RIM de la hoja `NET_IMPRESO` (`DOC`, `PAG`, `CAM`) con los literales del módulo. |
| `GenerarPresentacion` | XML con el sobre de la plataforma (`RC` con `EMAILP` y `TELEFONOP`, `R0` con origen `PL`, `RP` de 69 campos, `DATOS` con el host e `IMPRESOS` con los RIM) y el ZIP `.110`/`.111` cuya única entrada es ese XML. No realiza ningún envío. |
| `LeerPresentacion` | Lee el XML o el ZIP telemático y devuelve la declaración, la presentación y el contexto con los que `GenerarPresentacion` lo vuelve a escribir; del ZIP, también el nombre del fichero y su momento. Solo acepta el fichero si lo leído regenera el mismo XML byte a byte, así que rechaza otra versión del módulo o datos que el paquete no escribe. El nombre de la entidad bancaria y el lugar y la fecha de firma no viajan en el telemático y quedan vacíos; la marca de uso del declarante se da por puesta y la gran empresa sale del periodo, que es lo único que admite el módulo. Sin presentación colectiva. |
| `GenerarIntercambio` / `LeerIntercambio` | JSON versionado del estado completo, también sin preparar. |

`Presentacion` lleva lo que el programa de ayuda escribe en `BFAPAR` y en
`R01`/`R02`: idioma, vía telemática o papel, borrador, y lugar y fecha de
firma con el mes en texto. `Contexto` lleva lo que el módulo toma del reloj y
del azar (fecha y hora de creación, sello, hora de impresión, fecha y hora del
ZIP) para que un documento regenerado coincida con el original. En host, XML e
impresos el nombre va sin tildes y con eñe, como lo normaliza el módulo
(`SinTildes`). Si falta el día, el mes o el año de la firma, o la fecha no es
válida (el mes tiene que ir en letra, castellano o euskera), el módulo avisa con
026 o 028, deja continuar y vacía día, mes y año en host, XML, RIM y PDF, sin
`IMP_FECHA`; la localidad se conserva y el `BFADAT` guarda lo tecleado, como el
programa de ayuda.

## Documentos PDF

`GenerarDocumentoPDF` produce un documento y `GenerarDocumentosPDF` compone
varios en el orden dado, el mismo que lista el módulo y que devuelve
`TiposDocumentoPDF(presentacion)`:

| Presentación | Documentos del módulo | Páginas de `YTM11019.PDF` (castellano / euskera) |
| --- | --- | --- |
| Telemática | `NET_INS_IND`, la hoja informativa «no válida como justificante» con la ruta, el tamaño y la fecha del fichero `.110`/`.111` | 3 / 4 (110), 13 / 14 (111) |
| Papel | `PAPEL_IMPRESO_ADM`, `HOJA_PDF`, `PAPEL_IMPRESO_INT` | 9 / 10 y 1 / 2; `HOJA_PDF` no tiene páginas |
| Borrador | `HOJA_PDF`, `PAPEL_IMPRESO_INT` con la marca de agua «Ejemplar no válido para su presentación» (el módulo lo llama `bila-110_ZIRRIBORROA.pdf`) | 1 / 2 |

`NET_IMPRESO` (páginas 11 / 12 y 19 / 20) no se imprime en local: sus
registros RIM viajan en `<IMPRESOS>` del fichero telemático y es la Sede quien
imprime esa hoja sustituyendo los marcadores `($0001$…$)`.
`GenerarRegistrosImpresion` los produce. El 111 solo admite la vía telemática
(`014.GRV`), como el módulo.

`DocumentoPDF` lleva el tipo, la plantilla, la `Presentacion` (idioma,
localidad y fecha de firma; `Telematica` se deduce del tipo) y el `Contexto`
de generación: fecha y hora, sello de la hoja y, para los códigos de barras,
`NumeroJustificante`. Para la hoja informativa hacen falta además `RutaFichero`
y `TamanoFichero` en bytes (se imprime con coma de millar, `2,092`). Los
valores impresos son los que calcula el paquete para el host, el XML y los
RIM (`PDF_TIPO_ENTRADA`, `DAT_PDF`, `LEID_PDF`, `IMP_FECHA`, `PIE_PAG`…) más
el literal del ejemplar: «Ejemplar para la Entidad Colaboradora/Administración»
y su versión en euskera en el de la administración, «Ejemplar para el
Interesado» en el del interesado.

### Plantilla

La plantilla oficial es `YTM11019.PDF` (20 páginas, impares en castellano y
pares en euskera), SHA-256
`db6010293cc303e3a039e76013db3d58ccde9b5dae49e48c8e7e3caec414287a`. Está
dentro del JAR `YT19110D.jar` en
`net/bizkaia/yt19110d/impresion/plantillas/YTM11019.PDF`; no se commitea y se
pasa en `DocumentoPDF.Plantilla`. Toda generación comprueba la huella y
rechaza cualquier otro fichero.

### Qué se compara y qué no es determinista

`TestLosPDFCoincidenEnTextoYPosicionConElLaboratorio` genera el PDF de cada
caso del laboratorio que tiene PDF (nueve telemáticos, `base-papel`,
`papel-administracion` y `base-borrador`) y lo contrasta con el original con
la técnica de `scripts/bila/comparar-pdf-iva.py`: `pdftotext -bbox` de ambos y
todas las palabras, de la plantilla y de los datos, iguales en texto y en
posición con tolerancia de 0,02 pt, uniendo las palabras que `pdftotext`
segmenta distinto (la marca de agua). Los casos que el módulo rechaza
(`ret-sin-contribuyentes`, `mensual-2m-papel`) deben fallar también aquí. Los PDF originales y la plantilla se leen del directorio de resultados del
laboratorio que indica `KUESTOR_LAB110_RESULTADOS` (los casos y `YTM11019.PDF`
en su raíz). Estos tests llevan la etiqueta de compilación `laboratorio`:
`scripts/bila/verificar-paquete110.sh` extrae la plantilla del JAR del módulo,
copia los resultados al contenedor Go y ejecuta `go test -tags laboratorio`
con esa variable, y la falta de la plantilla, de `pdftotext`, de los resultados
o del PDF de un caso que el módulo acepta es un fallo; así el job
`BILA · 110/2026` no puede pasar sin contrastar los PDF. La suite normal
(`go test ./modelos/...`) no los compila y no omite nada; la rama de huella
incorrecta corre siempre.

Del laboratorio se toman como contexto, no se recalculan: la fecha y hora de
creación (`FCREAC`/`HCREAC`), la fecha y hora del registro `DOC` de los RIM
(pueden ir un segundo por detrás), el sello de la hoja (`BFA …`, aleatorio) y
el número de justificante (ocho dígitos derivados de un MD5 con un aleatorio
más su control, cuyo algoritmo no se ha identificado). No se afirma identidad
binaria del PDF: el generador ordena los objetos de forma distinta en cada
ejecución.

Los códigos de barras de los ejemplares en papel **no se reproducen**. El
módulo los dibuja como imágenes JPEG Code 128 (lo acredita `zbarimg` sobre
las imágenes extraídas) de 100 px de alto escaladas a 50 pt, situadas en el
ejemplar de la administración en (51,7; 605,75) 120×50 pt
(`CB_BMP_IDENTIFICACION`, `900167502412345678ZPRUE`, determinista: `90016`
+ `75024` + NIF + cuatro letras del nombre), (321,95; 605,75) 126×50 pt
(`CB_BMP_JUSTIFICANTE`, 24 caracteres con el número de justificante) y
(21,45; 124,5) 288×50 pt (`CB_BMP_DATOS_CONTABLES`, 55 caracteres: certificado,
deuda en céntimos, modelo, ejercicio, NIF, periodo y anagrama), y los dos
primeros en el del interesado; en borrador no los dibuja. Los textos
`CB_DESC_*` bajo los códigos van vacíos en el módulo, así que el PDF generado
no lleva nada en esos recuadros. `valores` sí calcula las tres cadenas
(`Otros.CB_BMP_*`) cuando el contexto trae `NumeroJustificante`, y el test
las contrasta con las del laboratorio.

## Contraste

`testdata/laboratorio/` conserva los catorce casos sintéticos del laboratorio
(identidad `12345678Z`, importes inventados) con sus `BFADAT`, host, RIM, XML,
códigos de barras y valores calculados por documento. Los tests reproducen
byte a byte los errores de pantalla, avisos e incidencias de cada caso, los
`BFADAT` de los catorce, y el host, los RIM y el XML de los nueve telemáticos;
los valores calculados (`Otros`, `Xmlimp`, cuenta) se contrastan clave a clave.
`scripts/bila/formatos110` repite ese contraste contra una ejecución Java nueva,
ZIP incluido, y el job `BILA · 110/2026` lo hace en CI con el JAR vigente.

Nada de esto acredita la aceptación del fichero en la Sede ni adopta el módulo
como norma fiscal.
