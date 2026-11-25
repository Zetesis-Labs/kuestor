# Modelo 303 de Bizkaia

Biblioteca Go independiente para **303/2026**, contrastada con
`YB25BEZD` 1.1.1. Recibe datos explícitos; no necesita Kuestor, Java, SQLite,
PostgreSQL ni red. Importes en céntimos, porcentajes en milésimas y presencia
separada de cero. El cierre de reglas se sigue en el
[inventario del modelo](../../docs/investigacion/303-reglas-completas.md).

## Cálculo y comprobaciones

`Preparar` calcula una copia de la declaración. `Manuales` fija una casilla
con `Procedencia{Referencia, Motivo}`; las demás se calculan a partir del
valor efectivo, sin perder la procedencia. Los modos `DevengoManual` e
`InformacionManual` reproducen además los modos de bloque del original.

`Validar` comprueba estructura y catálogo. `EvaluarFiscal` separa errores y
avisos y recibe `ContextoValidacionFiscal`: los hechos censales y de
presentación se aportan explícitamente, no se inventan. `ValidarFiscal` es
un atajo con contexto vacío que devuelve solo errores; no sustituye la
comprobación integral con perfil y contexto. `EvaluarIdentidadImpresion`
reproduce los controles de NIF, nombre y actividad del documento.

`ComprobarCasillasObservadas` contrasta las relaciones aritméticas de un
documento leído sin sustituir las casillas observadas: una diferencia en una
casilla intermedia sigue afectando a sus dependientes. El llamador puede
declarar que el PDF omite ceros opcionales mediante `OmitidasComoCero`; una
fuente con lecturas en conflicto se señala en `Inciertas` y se omiten solo las
comprobaciones afectadas. El porcentaje 32 ausente no se supone 100 %. Es una
comprobación documental de referencia; en ejercicios distintos de 2026 no
acredita equivalencia de la declaración con el módulo BILA de ese año.

Los generadores comprueban que el formato sea representable, pero **no
aplican por sí solos todas las reglas fiscales**. Esta separación reproduce
BILA: exportar un fichero y aprobar la validación de la declaración son
operaciones distintas. El llamador debe evaluar las incidencias antes de
usar el documento.

El catálogo admite `1T`–`3T` y `1M`–`12M`; no existe un 303 trimestral `4T`
en esta versión. `PorcentajeProrrataImpresion` conserva el valor entero
del documento, separado del porcentaje de entrada 103.

`PrepararEstado303` recibe una declaración y `ContextoEstado303`, aplica si
se aporta la modalidad previa de la cabecera y devuelve una copia preparada,
las cifras de base 98 y cuota deducible 100 del resumen informativo y la
modalidad normal o complementaria. El idioma de entrada es `C` o `E`.
`EnsayoCalculos303Estado` contrasta 22 salidas Java, incluidos importes con
signo y las cuatro combinaciones de modalidad previa y declaración.

## Formatos y conservación

| Interfaz | Contrato |
| --- | --- |
| `LeerSede` / `GenerarSede` | TXT de importación de Sede; diseño fijado por los ejemplos oficiales de 2022. No es el fichero telemático BILA. |
| `GenerarPresentacion` / `GenerarPresentacionColectiva` | XML BFANET y ZIP BILA, con HOST y registros RIM; no realizan ningún envío. |
| `LeerPresentacion` | Lee XML o ZIP original, comprueba huella y estructura y devuelve declaraciones, campos y bytes originales. |
| `LeerSoporte` / `GenerarSoporte` | Documento BFADAT con todos sus registros y campos. |
| `SoporteDesdeDeclaracion` / `DeclaracionDesdeSoporte` | Proyección tipada; rechaza partidas no representables. El documento íntegro es el medio para conservar campos auxiliares. |
| `GenerarIntercambio` / `LeerIntercambio` | JSON versionado del estado Go completo, también de borradores incompletos: manuales, procedencia, ausencia/cero y datos propios. |

BFADAT y presentación normalizan datos como el original: el escritor Java
omite algunas partidas numéricas cero y exporta porcentajes de impresión.
No se puede recuperar de esos formatos una procedencia que nunca incluyeron.
Para guardar el editor completo se usa el intercambio propio; para archivar
un documento recibido, sus bytes originales.

`LeerPresentacion` y `DeclaracionDesdeSoporte` reconstruyen los hechos que
el propio documento acredita, de modo que `Preparar` sobre lo leído devuelve
las mismas casillas y el mismo XML: `ADevolver` (casilla 39 distinta de
cero), `CriterioCaja` (marca 186 o casillas 200/201) y
`TributacionCeroBizkaia` (porcentaje 32 igual a cero o, como ni el XML ni el
BFADAT transportan porcentajes a cero, base 31 + 45 distinta de cero con
cuota 33 a cero). Quedan fuera de esa reconstrucción `Manuales`,
`DevengoManual` e `InformacionManual`, y una tributación cero con base
31 + 45 nula no es deducible: al preparar de nuevo, el porcentaje 32 pasa a
100 % sin efecto sobre las cuotas. El porcentaje entero de impresión se
obtiene truncando el porcentaje 103 en todos los lectores, como Java
(34,567 % imprime 34).

## Documentos PDF

`GenerarDocumentoPDF`, `GenerarDocumentoColectivoPDF` y
`GenerarDocumentosPDF` producen documentos individuales, colectivos o una
composición ordenada. `DocumentoPDF.Plantilla` recibe los bytes de la
plantilla oficial, cuya huella se verifica. Las plantillas se obtienen del
JAR mediante el laboratorio; no se descargan durante la generación.

`ContextoDocumento` aporta fecha, hora, sello y metadatos del fichero. No se
consulta implícitamente el reloj para producir una salida reproducible.
`NET_IMPRESO` genera registros RIM incluidos en el ZIP; no es una modalidad
PDF imprimible. Los ejemplares de papel se generan como borrador, de acuerdo
con la restricción del módulo fijado. Las modalidades y cuentas de
pago/devolución están en el [contraste de modalidades](../../docs/investigacion/iva-modalidades.md).

## Evidencia y límites

El [laboratorio IVA](../../scripts/bila/README-iva.md) compara XML y ZIP
**completos byte a byte**, también tras leer y regenerar el original. En los
PDF compara todas las palabras, páginas y posiciones con Java; no se afirma
identidad binaria del PDF. Los casos incluyen los ejemplos públicos de Sede
adaptados explícitamente y casos sintéticos para ramas que esos ejemplos no
cubren. [Origen de los ZIP fijados](testdata/zip-bila/ORIGEN.md) y
[origen del TXT oficial](testdata/sede/ORIGEN.md).

La equivalencia se limita al modelo y ejercicio fijados. La aceptación por
Sede y la integración en Kuestor tienen cierres separados. El estado de ambos
bloques y las reglas pendientes se recoge en el
[plan IVA](../../docs/plan-paquetes-iva.md).
