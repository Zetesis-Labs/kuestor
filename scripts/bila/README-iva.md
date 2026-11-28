# Laboratorio original 303/390

`EnsayoFormatosIVA` crea las bases efímeras de la plataforma y del módulo,
persiste una declaración común y su entidad específica mediante
`PersistenceService.create`, y llama al exportador original
`DeclaracionModeloNegocioImp.generarFicheroDatos`. El 390 también necesita su
entidad de facturas, aunque esté vacía. El exportador recupera las entidades
específicas de la base; no se fabrican los registros BFADAT.

La entrada es `entrada.properties`, UTF-8, en el directorio de salida. Las claves
son setters públicos precedidos de `comun.`, `especifica.`, `iva.`, `declarante.`,
`cabecera.`, `presentacion.`, `actividad.`, `facturas.`, `telefono.`, `correo.`
o `prorrata1.` a `prorrata9.`. Se admiten cadenas,
booleanos estrictos, enteros y `BigDecimalBila`; los importes conservan al menos
dos decimales porque el exportador original elimina el separador decimal al
formar las partidas monetarias. Las propiedades desconocidas y los tipos no
admitidos fallan. `tipos-publicos.tsv` inventaría los setters disponibles.
`entrada2.properties`, si existe, añade una segunda declaración persistida.
Estos nombres internos pertenecen al laboratorio, no al contrato Go.

`EnsayoPDFIVA` recibe ese BFADAT y llama al módulo original de impresión. Captura
RIM por documento, BFANET, ZIP y PDF. Las marcas `telematico`, `sin-borrador` y
`euskera` controlan el recorrido. El BFAPAR debe guardarse antes de construir
el módulo: las definiciones HOST se cargan según su modelo y FicheroInternet.
El ZIP tiene una entrada `bila-iva_zip.tmp` cuyo contenido debe ser exactamente
BFANET. Se comprueba también que el módulo no devuelve errores y que el PDF
existe. No se llama a presentación, firma ni transporte.

Cada ejecución correcta guarda un JSON de metadatos: versión del JAR, su hash,
Java original 8u66, intervalo UTC y tamaños/huellas de los artefactos. Fechas,
horas y ruta de salida aparecen en documentos originales: el contraste Go debe
recibirlos explícitamente desde esa evidencia; no debe ignorar diferencias.
El manifiesto de casos y los JSON de metadatos delimitan la cobertura realmente
ejecutada. No acreditan aceptación en Sede ni equivalencia completa del modelo.

Desde el anfitrión, con el devcontainer en marcha:

```bash
bash scripts/bila/verificar-paquetes-iva.sh /ruta/externa/lab303 303 --vigente
bash scripts/bila/verificar-paquetes-iva.sh /ruta/externa/lab390 390 --vigente
```

Cada directorio de caché conserva el catálogo y módulo de su modelo. El guion
materializa casos de `casos-iva.py`, ejecuta Java aislado de red, y contrasta con
`go run ./scripts/bila/formatosiva <directorio-caso> <modelo>` dentro del
contenedor. Este helper compara BFANET y ZIP completos, incluidos HOST y RIM embebidos,
y falla ante cualquier diferencia. BFADAT queda como evidencia del exportador Java. Los jobs de CI son independientes para 303 y 390,
consultan el catálogo vigente y registran hashes sin publicar artefactos.
Ambos jobs ejecutan `EnsayoIVACalculos` contra el JAR descargado y comparan
su CSV completo con `testdata/iva-calculos-java.csv`; después ejecutan los tests
Go que consumen ese mismo CSV. Un cambio de cálculo original hace fallar el job.

## Hash histórico de la plataforma

`EnsayoIVAHash` ejecuta `FileUtils.updateHashV2` sobre cadenas ASCII de distintas
longitudes, con el prefijo oficial de 64 caracteres. El resultado independiente
queda en `testdata/hash-java.csv`. La implementación original no es equivalente
a un MD5 estándar para todas las longitudes: `md5final` calcula el relleno del
segundo bloque usando el contador total en una de sus ramas, en vez del resto
módulo 64. El caso 303 de este laboratorio expuso la diferencia con un cuerpo de
20.668 caracteres (resto 60). El contraste completo exige reproducir ese
comportamiento observado; sustituirlo por MD5 estándar produce un HASH distinto
con el resto del XML idéntico. Esta compatibilidad es específica del artefacto
Java fijado, no una recomendación criptográfica para otros usos.

El exportador de datos original conserva `C` en R01 incluso cuando se establece
el locale `EU`: compara `Locale.getLanguage()` con `"EU"` en mayúsculas, mientras
Java normaliza el código a `eu`. El recorrido de impresión recibe por separado
el idioma `E` y genera correctamente su RIM/BFANET en euskera. El laboratorio
conserva esta diferencia de las dos interfaces originales; no cambia BFADAT
para fingir que ambas recibieron el mismo valor.

## Ejemplos publicados adaptados

La matriz incluye los TXT oficiales de Sede conservados en `modelos/modelo303/testdata/sede/`
y `modelos/modelo390/testdata/sede/`. `casos-iva.py --sede` traduce sus partidas
a setters mediante el esquema original, sustituye ejercicio e identidad y conserva
las cifras, flags, actividad, F01 y T01. `adaptacion-sede.json` registra el hash
del origen y los cambios explícitos. El 390 conserva también `porProrrEnt`, origen
persistido del porcentaje de prorrata impreso.

El 303 publicado omite los totales derivados 23 y 30. Sin preparar, el módulo
original devuelve exactamente 230.GRV, 236.GRV y 125.GRV; la matriz exige ese
rechazo mediante `errores-esperados.txt`. El segundo recorrido activa `preparar`:
Java encadena sus clases públicas de cálculo y Go llama a `Preparar`. Se calculan
sumas y resultados, sin recalcular cuotas individuales a partir de bases ni
modificar las cifras del fichero fuente. `calculos-1.tsv` registra los importes antes y después de cada getter público
modificado por la preparación. Ambos recorridos se mantienen separados.
El 390 adaptado produce directamente un ZIP original válido con facturas y prorrata.

La matriz incluye dos entradas contradictorias de prorrata: `porcentaje=34.567`
y `porProrrEnt=35` exporta 195 como 35; con sólo el primer campo, 195 desaparece.
El negocio original reconstruye `porcentaje` desde `porProrrEnt` al recuperar la
entidad persistida (`DeclaracionModeloNegocioImp`, rama 390). Los casos contrastan
BFANET/ZIP resultantes, incluido `POR_PRORR` y el registro HOST 195.

El contraste vigente amplía la matriz a 22 presentaciones 303 y 21 del 390,
con pagos, devolución, concurso y colectivos mixtos. Cada ZIP original también
se lee mediante `LeerPresentacion` y se vuelve a generar byte a byte. El modo
`formatosiva <carpeta> <modelo> --pdf` genera carátulas y borradores sobre las
plantillas oficiales extraídas por el laboratorio. `comparar-pdf-iva.py` contrasta
páginas, palabras y coordenadas sin ignorar campos dinámicos.

El verificador ejecuta en cada corrida `EnsayoValidaciones303/390` y compara
sus CSV completos; ambos modelos añaden `EnsayoCalculos303Bordes` o
`EnsayoCalculos390Bordes`, además del oráculo compartido de 114 cálculos. Los CSV de 303 viven en
`modelos/modelo303/testdata`; el de validaciones 390 en `scripts/bila/testdata`.
Detalles y límites originales: `docs/investigacion/iva-modalidades.md`.
