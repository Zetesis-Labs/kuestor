# Modelo 390 de Bizkaia

Biblioteca Go independiente para **390/2025**, contrastada con
`YB25BEZD` 1.1.1. Recibe datos explícitos; no necesita Kuestor, Java, SQLite,
PostgreSQL ni red. Importes en céntimos, porcentajes en milésimas y presencia
separada de cero. El cierre de reglas se sigue en el
[inventario del modelo](../../docs/investigacion/390-reglas-completas.md).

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
comprobaciones afectadas. El porcentaje 88 ausente no se supone 100 %. Es una
comprobación documental de referencia; en ejercicios distintos de 2025 no
acredita equivalencia de la declaración con el módulo BILA de ese año.

Los generadores comprueban que el formato sea representable, pero **no
aplican por sí solos todas las reglas fiscales**. Esta separación reproduce
BILA: exportar un fichero y aprobar la validación de la declaración son
operaciones distintas. El llamador debe evaluar las incidencias antes de
usar el documento.

El 390 incorpora `Antecedentes []Antecedente303`: cada período conserva
resultado declarado, ingreso, devolución, saldo y procedencia.
`ResumirAntecedentes` no deduce un pago del resultado declarado ni suma los
saldos sucesivos. `AplicarAntecedentes` lleva los pagos y devoluciones
acreditados a 99/100; rechaza información desconocida o una decisión manual
previa en esas casillas. No modifica el saldo anterior 97 ni 115/116. Los
antecedentes admiten `1T`–`3T` y `1M`–`12M`: un `4T` se rechaza porque en
Bizkaia no existe (catálogo `MT_SIN4T`; el cuarto trimestre se liquida en el
propio 390), y también se rechaza mezclar 303 trimestrales y mensuales en el
mismo ejercicio. No se exige cobertura completa de períodos, porque puede
haber alta a mitad de año; un período ausente no se suma ni se inventa.

`PorcentajesCalculados` conserva el porcentaje redondeado de impresión,
separado del porcentaje de entrada con el que se calcula la cuota. Las
prorratas y los rangos de facturas se conservan como datos propios. La salida
BILA admite cinco rangos F01 por dirección y nueve prorratas en XML; el PDF
original imprime siete completas y la descripción de la octava. Se rechaza
exportar más de nueve, pues el Java pierde las adicionales. BFADAT e
intercambio propio pueden conservarlas.

`PrepararEstado390` recibe la declaración y `ContextoEstado390`, y devuelve
una copia preparada junto con el resumen: texto de facturas y operaciones
específicas, volumen, porcentaje territorial efectivo y modalidad de la
cabecera. El contexto usa idioma `C` o `E`, admite la modalidad previa de la
cabecera, los avisos de prorrata aceptados y, si se conocen por separado, los
indicadores de facturas emitidas y recibidas del resumen. Sin indicadores
explícitos usa los que `Preparar` obtiene de los rangos. Una prorrata sin marca
general ni especial se elimina de la copia, como en la clase Java. El ensayo
`EnsayoCalculos390Estado` contrasta estas ramas con 47 observaciones Java.

`CuotaPartida390(base, division, tipo)` reproduce solo el helper público de
`CalculosDeclaracionModelo390`: divide y redondea a céntimos **antes** de
multiplicar. Por ejemplo, 123,45 / 100 × 21 resulta en 25,83. Las cuotas
fiscales del modelo usan las reglas de `Preparar`; esta función no es un
estimador de cuota tributaria.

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
las mismas casillas y el mismo XML: `ADevolver` (casilla 113 distinta de
cero), `CriterioCaja` (marca 3 o casillas 130/131), `RegimenEspecialSexies`
(alguna de 53/54, 26–31 o 55/56 informada), `RegimenGrupo` (marca 80, la
misma `MrRdmGr` con la que el Java anula el resultado), `GrupoEntidades`
solo cuando la casilla 61 es distinta de cero y la 66 la incluye, y
`TributacionCeroBizkaia` (porcentaje 88 igual a cero o, como ni el XML ni
el BFADAT transportan porcentajes a cero, base 95 + 120 distinta de cero
con cuota 96 a cero). `TipoResultado` no viaja en BFADAT: la marca
concursal del texto 1 se conserva como texto y el tipo queda vacío hasta
`Preparar`. Quedan fuera de la reconstrucción `Manuales`, `DevengoManual`,
`InformacionManual` y `Antecedentes`; `GrupoEntidades` sin casilla 61 es un
dato del perfil del declarante que el documento no transporta, y una
tributación cero con base 95 + 120 nula no es deducible. El porcentaje
entero de impresión se obtiene truncando el porcentaje 195 en todos los
lectores, como Java (34,567 % imprime 34).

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
