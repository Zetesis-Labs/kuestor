# Igualdad binaria del ZIP del 349: Java y Go

Nota de investigación, 26/10/2026. En este contraste el criterio acordado es
la **igualdad byte a byte del archivo ZIP completo**. La equivalencia de
contenido descomprimido o el cumplimiento general de ZIP no satisfacen ese
criterio. Este resultado compara salidas de laboratorio; no acredita aceptación
por la Sede de Bizkaia.

## Qué representa cada diferencia

- **Fecha DOS.** ZIP codifica fecha y hora en campos DOS, con año relativo a
  1980 y resolución de dos segundos; no es una marca UTC
  ([PKWARE APPNOTE §4.4.6](https://pkware.cachefly.net/webdocs/casestudies/APPNOTE.TXT)).
  Para igualar el fichero Java se fija la fecha/hora DOS a partir de
  `FechaCreacionZIP` y `HoraCreacionZIP` del contexto, truncando los
  segundos a la precisión de DOS. Si se omiten, se usa el instante de creación
  del XML. BILA toma ambos instantes por separado: en el caso del representante
  el XML tiene 01:20:07 y el ZIP 01:20:08. No se usa la fecha actual. Esos campos forman
  parte del ZIP y cualquier diferencia en ellos rompe la igualdad binaria.
- **Flags `0x0808`.** El bit 11 (`0x0800`) marca nombre y comentario UTF-8; el
  bit 3 (`0x0008`) indica que CRC y tamaños se consignan en el descriptor de
  datos ([APPNOTE, flags generales](https://pkware.cachefly.net/webdocs/casestudies/APPNOTE.TXT)).
  El ZIP Java observado usa ambos. Go marca automáticamente UTF-8 para nombres
  y comentarios UTF-8 válidos, pero para nombre ASCII como
  `bila-349_349.tmp` no necesita ese bit; el comportamiento documentado es
  activarlo para nombres que requieren UTF-8. Para reproducir el flag Java hay
  que especificarlo en `FileHeader.Flags` al usar `CreateRaw`.
- **CRC y tamaños.** CRC-32 se calcula sobre el contenido sin comprimir: con
  payload idéntico, el CRC debe ser idéntico. La compresión puede cambiar el
  tamaño comprimido y los bytes DEFLATE; con bit 3, el descriptor contiene CRC
  y tamaños, por lo que el descriptor completo puede variar por los tamaños,
  pero no por el CRC si el contenido no cambió.
- **DEFLATE raw.** Ambos ZIP usan método 8 (DEFLATE), pero el formato no impone
  un único flujo comprimido para una entrada ([PKWARE APPNOTE](https://pkware.cachefly.net/webdocs/casestudies/APPNOTE.TXT),
  [RFC 1951](https://www.rfc-editor.org/rfc/rfc1951.html)). La salida Java del
  laboratorio se reproduce con DEFLATE raw de `modernc.org/libz` v0.21.2 y
  `CreateRaw`; no con `archive/zip.Create`, que elige su propio compresor y
  genera metadatos automáticamente. La salida Java fija observada tiene una
  entrada, flags `0x0808`, versiones necesarias `2.0`, sin extra y fecha DOS
  aportada por el contexto.

## Resultado comprobado y alcance

La implementación actual iguala byte a byte el fichero completo en el caso
`internet` (1.726 bytes). También pasa la comparación exacta contra los 17 ZIP del corpus ampliado
con casos sintéticos y oficiales adaptados de Java en la prueba de la API pública. El test lee el corpus,
reconstruye la presentación por la API pública y compara todos los bytes; los
casos y su procedencia están registrados en
[`zip_bila_test.go`](../../modelos/modelo349/zip_bila_test.go) y
[`testdata/zip-bila/casos.json`](../../modelos/modelo349/testdata/zip-bila/casos.json).

El entorno de referencia está fijado en BILA YB20349D 1.1.5, Java 8u66 y zlib
1.2.8. La traducción usada es zlib 1.3.2 (a través de `modernc.org/libz`
v0.21.2) y reproduce los casos observados. Esto acredita coincidencia para esos
inputs y ese entorno. No demuestra que reproduzca todos los posibles inputs,
opciones de compresión, configuraciones o futuras versiones de Java/zlib/BILA.

Los ejemplos publicados detectaron dos defectos que los casos pequeños no
mostraban: importes sin separadores de miles en XML/RIM y campos de operaciones
emitidos con cero en una declaración que solo contenía rectificaciones. Corregidos,
las dos salidas completas coinciden con Java: 1.778 y 1.725 bytes respectivamente.
El trimestre truncado descubrió un identificador de campo RIM incorrecto (142
en lugar de 913), y el caso del representante detectó que faltaban sus tres
campos RIM. Se corrigieron usando los registros emitidos por el módulo original.
Las cifras fiscales esperadas se comprueban también contra literales publicados,
por separado de la igualdad binaria.

La igualdad binaria requiere que coincidan todos los bytes: cabeceras local y
central, flags, fecha, versión, nombre, extras, CRC/tamaños, descriptor, flujo
DEFLATE y directorio final. En este trabajo no se sustituye por igualdad de
payload ni por interoperabilidad general. La especificación ZIP define el
formato; por sí sola no define el perfil privado del importador BILA ni acredita
aceptación por la Sede.

## Riesgos concretos

- El cambio de versión del compresor puede alterar bytes DEFLATE aun si el
  resultado se descomprime al mismo payload; por eso la garantía actual se
  limita al corpus probado y al entorno indicado.
- Una fecha derivada de otra fuente, zona o redondeo cambia los campos DOS y
  rompe la igualdad del archivo completo.
- El nombre actual es ASCII. Nombres futuros con caracteres no ASCII requieren
  reproducir explícitamente la codificación y el bit 11 de Java.
- El contraste binario local no demuestra que la Sede admita el ZIP; solo un
  ensayo autorizado contra su flujo de aceptación podría establecerlo.

## Fuentes primarias

- [PKWARE, .ZIP File Format Specification (APPNOTE 6.3.10)](https://pkware.cachefly.net/webdocs/casestudies/APPNOTE.TXT)
- [RFC 1951, DEFLATE Compressed Data Format](https://www.rfc-editor.org/rfc/rfc1951.html)
- [Oracle, Java SE 8 `ZipOutputStream`](https://docs.oracle.com/javase/8/docs/api/java/util/zip/ZipOutputStream.html)
- [Go, `archive/zip` actual](https://pkg.go.dev/archive/zip)

## Matriz de regresión

| Grupo | Casos |
| --- | ---: |
| Individual castellano y euskera | 2 |
| Colectiva de dos y de 70 declarantes | 2 |
| Sustitutivas con rectificación de importe, datos, ambas y euskera | 4 |
| Ejemplos oficiales adaptados: A/E/T, devolución y cambio de NIF | 3 |
| Diez claves, incluidas consigna y sustituto de C | 3 |
| Trimestre y trimestre truncado | 2 |
| Representante, acentos y euskera | 1 |

La colectiva de 70 declarantes produce 554.957 bytes de XML y un ZIP de 10.377
bytes idéntico al Java observado. Ejercita varios bloques y la ventana de
compresión, además de las colecciones pequeñas. El nombre, idiomas, contextos
y cifras esperadas de los 17 casos están en el corpus versionado. El job
`BILA · 349/2026` vuelve a generar la matriz con el JAR vigente; la suite normal
compara con las capturas de referencia. Son controles complementarios.
