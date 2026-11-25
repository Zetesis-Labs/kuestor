# Modalidades y pago de los módulos IVA

Referencia: YB25BEZD 1.1.1, SHA-256
`18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`.
El laboratorio usa identidades y cuenta de ejemplo; no firma ni envía declaraciones.

## Cuenta, resultado y forma de pago

`DeclaracionModeloNegocioImp.generarDatosDeclaracion` añade RA3 cuando existe
cuenta y `sacarPiePagina` encuentra ingreso o devolución: casillas 40/39 del
303 y 114/113 del 390. La cuenta se conserva en la entrada aunque el exportador
no la utilice para una declaración sin ingreso ni devolución.

`DatosPresentacion` separa país, control IBAN, entidad, sucursal, control CCC y
número de cuenta. El adaptador del módulo usa los seis grupos de RA3; no lee
el país y el módulo de impresión antepone ES. `validarIban` llama a
`ValidacionesGenericas.comprobarIBANparaES`: exige 24 caracteres, país ES,
controles CCC e IBAN válidos, entidad distinta de 0000 y cuenta distinta de
0000000000. No se ha encontrado un campo BIC en DatosPresentacion, RA3 ni en
los campos HOST/XML de estos dos modelos. Esto describe el artefacto fijado,
no las posibilidades generales de una transferencia bancaria.

`calcularXmlFP` del módulo original deriva la forma de pago de las cifras y
la presencia de RA3:

| Entrada | XML FP | Resultado |
| --- | --- | --- |
| Ingreso sin cuenta | 1 | Carta de pago |
| Ingreso o devolución con cuenta | 2 | Cuenta de RA3 |
| Devolución sin cuenta | 3 (rama interna) | La validación previa devuelve 412.GRV y no genera ZIP |
| Compensación, cero o sin actividad | 3 | Sin orden de cobro |

La comprobación del resultado de ingreso usa 43/117, después de los importes
anteriores, mientras que la inclusión de RA3 usa 40/114. Ambas decisiones se
mantienen separadas. Los casos de domiciliación de ambos modelos ya producen
ZIP originales válidos; el contraste Go está en desarrollo.

`DatosPresentacion.aplazamiento` y `.deuda` pertenecen a la plataforma. El
constructor empleado por `generarDatosPresentacion` del módulo no los lee.
Queda por contrastar explícitamente que variar esos valores no altera BFADAT.
No se ha atribuido a esos setters una modalidad que el módulo no exporta.

## Fraccionamiento concursal

`DeclaracionModelo.mrFracc` representa el período fraccionado por concurso,
no un calendario de pagos. Se exporta como partida 185 del 303 y 1 del 390.
`validarFracConcursal303` y las reglas anuales exigen FRAC_DESDE y FRAC_HASTA.
El exportador obtiene esas fechas de `fecIni` y `fecFin` cuando la condición
concursal y la fecha del auto corresponden al período. Marcar solamente X
produce 469.GRV y el error final 125.GRV en ambos modelos.

## Documentos

La tabla oficial MI_DEFIMP_DOCUMENTOS contiene NET_IMPRESO, NET_INS_IND,
NET_INS_COL, PAPEL_IMPRESO_ADM, PAPEL_IMPRESO_INT y HOJA_PDF. Su aplicabilidad
por modelo y página procede de MI_DEFIMP_DOC_PAG; la mera presencia de un tipo
no implica que todos los modelos lo impriman.

NET_IMPRESO alimenta el RIM incluido en BFANET; su plantilla está marcada como
no imprimible. El PDF telemático individual usa NET_INS_IND y el colectivo
NET_INS_COL. `EnsayoPDFIVA` captura los valores públicos de cada invocación de
`imprimeDocumento` en `valores-NN-TIPO.json`, sin forzar RIM ni alterar la
selección de documentos. Las listas se conservan con prefijo `listas.N`.

Las marcas `telematico`, `sin-borrador`, `interesado` y `hojas-internas` permiten
recorrer presentación telemática, papel, borrador y ejemplares del interesado.
La impresión en papel sin borrador se rechaza en los ejercicios fijados:
303 devuelve `570.GRV EJERCICIO Reg: 1` y 390 `570.GRV Reg: 1`, ambos seguidos
de `125.GRV`. La existencia de plantillas históricas no convierte el papel en
una salida admitida para 303/2026 o 390/2025. El borrador se contrasta por separado: 303 combina las páginas de
PAPEL_IMPRESO_INT; 390 antepone HOJA_PDF. La llamada HOJA_PDF del 303
no tiene páginas definidas. Las páginas no vitales se omiten como en Java.

## Contraste reproducible

`verificar-paquetes-iva.sh` ejecuta 22 presentaciones del 303 y 21 del 390:
XML y ZIP completos, lectura pública y regeneración idénticas, y carátulas PDF.
Se añaden borradores castellano/euskera y rechazos de cuenta, identidad y papel.
Los documentos se comparan con `pdftotext -bbox`: mismas páginas, palabras y
posiciones, con tolerancia de 0,02 puntos. El reloj, sello y nombre del fichero
proceden del contexto original; ningún dato fiscal esperado se inyecta en Go.

La matriz incluye cuenta de ingreso, devolución, cuenta sin resultado que la
utilice, colectivo mixto, concurso, contacto, prorrata y ejemplos oficiales
adaptados. Los campos de plataforma `aplazamiento` y `deuda` no alteran el
exportador IVA original y no se presentan como modalidades de pago admitidas.

El concurso válido conserva las fechas `01/01/2026–15/01/2026` en el 303 y
`01/01/2025–15/06/2025` en el 390. HOST transforma la partida de texto X en
valor 1 (185 y 1 respectivamente); XML y RIM mantienen la marca y las fechas.
Los tests públicos de `GenerarPresentacion` incluyen ZIP originales de ambos.

## Límite de filas de prorrata

Java admite y persiste 8, 9 y 10 filas T01 sin avisos. Su XML conserva las
primeras nueve; la décima se pierde en el exportador. El impreso muestra siete
filas completas y la descripción de la octava. Las presentaciones Go conservan
hasta nueve filas y rechazan superar ese límite para evitar pérdida silenciosa.
La representación de intercambio puede conservar todas las filas recibidas.

## Identidad y defecto original conocido

La impresión rechaza NIF vacío (095), NIF con control erróneo (010), nombre
vacío (095), nombre físico incompleto (012/013), epígrafe no numérico (028),
sección fuera de 1–4 (132), actividad profesional de persona jurídica (571)
y NIF duplicado en un lote (110). Los casos sintéticos recorren ambos modelos.

En el 390 con NIF vacío, Java emite 095.GRV y 125.GRV y después lanza
`NullPointerException` en `ModuloImpresionModelo.mapearProrratas`. El laboratorio
conserva y contrasta la clase, el primer marco de la excepción y los códigos
previos; cualquier excepción diferente falla. La API Go devuelve el rechazo
095 y evita reproducir el fallo interno del programa original.

## Inspección visual de los PDF

El 26/10/2026 se renderizaron con Poppler y se inspeccionaron lado a lado
las dos páginas del borrador 303 y las tres del 390 (hoja PDF y ejemplar del
interesado), Java a la izquierda y Go a la derecha. Se revisaron cabeceras,
cuadrícula, alineación de importes, marcas de borrador, textos de pie y orden
de páginas. No se observó desplazamiento, recorte o pérdida de campos frente
al original. La marca diagonal atraviesa casillas en ambos originales: se
reproduce, no se interpreta como un defecto de la generación Go.

| Documento inspeccionado | SHA-256 |
| --- | --- |
| 303 Java | `5492a8619f497dca66f485b06cb36b0d38abf215ca6dc7b3813eee9cbcf6a8b4` |
| 303 Go | `a012ac1eb4e73ceb1665436b652f157e32665d3603a5840f88437e3aa21fdd87` |
| 390 Java | `b37c5ac4cfe0f835204601b8d954ebf8a1d0a61022e806e3864d2b275c0e6dab` |
| 390 Go | `8dae9f02aa4cc36ef914a4f63d1ae4efd7ea3b858dfb06ec935c5f293c8d2c46` |

Las imágenes son evidencia local del laboratorio (`revision-visual-iva`), no
fixtures fiscales del producto. Se reproducen con `pdftoppm -scale-to 1400
-png <documento.pdf> <prefijo>` sobre las salidas Java/Go de los casos de
borrador. Esta inspección complementa la comparación automática de todas las
palabras y sus coordenadas; no afirma identidad de bytes entre los PDF.
