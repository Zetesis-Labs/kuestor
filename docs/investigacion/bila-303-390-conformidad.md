# 303/390: fuentes y criterio de conformidad de los paquetes Go

Consulta de fuentes: 26/10/2026. Esta nota comenzó antes de crear `modelos/modelo303` y `modelos/modelo390` según el [ADR 0015](../adr/0015-paquetes-de-modelos-independientes-de-kuestor.md). Los paquetes existen y tienen contraste local con Java para los casos fijados en sus manifiestos. Esa paridad de salida no acredita todas las reglas del módulo, importación aceptada en Sede ni una presentación. Los binarios descargados se conservan fuera del repositorio; los fixtures versionados contienen ejemplos públicos o identidades sintéticas, nunca datos de un obligado real.

## Referencia oficial fijada hoy

Descargué de nuevo el [catálogo SQLite de BILA](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/InstalacionModelos.sqlite) el 26/10/2026: 491.520 bytes, SHA-256 `2f98f6cc3eb054c586be424e3286e54f67fd7e2ade2384f05a12730dd9fe5868`, idéntico al [manifiesto del laboratorio](../../scripts/bila/manifest.json). Consulté sus tablas `MODELO` y `PAQUETE`, no deduje los ejercicios de la presencia del JAR. La [página oficial de BILA](https://www.bizkaia.eus/es/bila) confirma que la plataforma descarga modelos por ejercicio; su lista de familias no sustituye ese catálogo.

| Modelo y ejercicio fiscal | Ejercicio de presentación | Períodos del catálogo | Módulo oficial | Estado de referencia |
| --- | --- | --- | --- | --- |
| 303/2026 | 2026 | `MT_SIN4T`: mensual y trimestral sin 4T | `YB25BEZD` 1.1.1 | Referencia fijada para el paquete 303 parcial y sus pruebas Java. |
| 303/2025 | 2025 | `MT_SIN4T` | `YB25BEZD` 1.1.1 | Disponible; ejercicio distinto que requiere matriz propia si se declara compatible. |
| 390/2025 | 2026 | `A`: anual | `YB25BEZD` 1.1.1 | Referencia fijada para el paquete 390 parcial y sus pruebas Java. |
| 390/2026 | — | — | Sin fila en el catálogo descargado | Pendiente de publicación; no declarar soporte BILA de 390/2026. |

El registro `PAQUETE` fecha `YB25BEZD` **1.1.1** el 26/02/2026 y publica MD5 `e61f18b9ae6ad71bb2618de8a70f89d6`. La [descarga oficial del JAR](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar) volvió a dar ese MD5 y SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6` (4.236.352 bytes). Su historial incluye 390/2025 y 303/2026 en 1.1.0, y la nueva casilla 44 del 303 desde febrero de 2026 en 1.1.1. Fijar versión, ejercicio y huella en cada corpus; consultar el catálogo vivo antes de un contraste de regresión.

## Dos contratos de salida que no se deben confundir

| Recorrido | Fuente primaria y hecho comprobado | Límite para la biblioteca |
| --- | --- | --- |
| **Importar datos en Sede** | Los [manuales 303](https://gidak.bizkaia.eus/content/imagenes/iva/MANUALM303AYUDAAPLICACIONIVA1.pdf) y [390](https://gidak.bizkaia.eus/content/imagenes/iva/MANUALM390AYUDAAPLICACIONIVA.pdf), apartado 4, describen «Utilidades → importar fichero»: reemplaza lo cumplimentado, deja editar y recalcula antes de presentar. Sus diseños son [XLSX 303 v1](https://www.batuz.eus/fitxategiak/batuz/normativa/formato%20de%20importacion%20del%20fichero%20del%20modelo%20303%20en%20la%20aplicacion%20de%20iva%20en%20sede%20v1.xlsx) y [XLSX 390 v1](https://www.batuz.eus/fitxategiak/batuz/normativa/formato_importacion_fichero_modelo_390_en_sede_v1.xlsx). Descargados hoy: SHA-256 `d9ab119af416c88eb060fa1ccad436a0a1046e2da904f9148758e6e73e4c1405` y `e78b9d3374b56b21cfc6076797b9dea5df0547c85e8477bba237a354b98b5c8d`, iguales a [la inspección anterior](bila-contratos-iva.md). | Son TXT de registros `R01/R05/R06/P00`, con `F01/T01` adicionales en 390. Pueden ser una salida de integración, pero su producción o aceptación no demuestra paridad con la salida telemática de Java. Los diseños v1 y ejemplos son de 2022; no queda verificada su aceptación para 303/2026 o 390/2025. |
| **Generar presentación con BILA** | El catálogo marca `PERMITE_TELEMATICA=1` y `PERMITE_COLECTIVA=1` para los ejercicios de la tabla; marca `IMPORTABLE_FORMATO_OFICIAL=0` para 303/390. La [inspección del JAR y SQLite](bila-modulos-349-iva.md) encontró formatos internos, cálculos, validadores y plantillas. El [manual de BILA](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/Instalador/MANUAL%20DE%20AYUDA%20Aplicacion%20BiLA.pdf) distingue fichero telemático, impresos e intercambio entre instalaciones. El [laboratorio IVA](../../scripts/bila/README-iva.md) ya ejecutó el recorrido y conservó ZIP individuales y colectivos. | Los tests de paquete comparan ZIP y XML completos con los artefactos Java de sus casos fijados. `IMPORTABLE_FORMATO_OFICIAL=0` se refiere a BILA y no niega la importación en Sede. El TXT de Sede no es el formato interno ni el fichero telemático final. La igualdad local de bytes no acredita aceptación oficial. |

La [Orden Foral 362/2023, art. 2](https://www.bizkaia.eus/fitxategiak/05/Ogasuna/guregida/dokumentuak/artxiboak/BOB%20del%2022%20de%20septiembre%20de%202023.%20Modelo%20303.pdf) trata la generación del fichero telemático final con los programas de Hacienda y el formulario web. La [Orden Foral 65/2026](https://www.bizkaia.eus/lehendakaritza/Bao_bob/2026/02/17/I-179_cas.pdf) incorpora la casilla 44 del 303 desde febrero o el segundo trimestre de 2026; el XLSX v1 de importación inspeccionado no la contiene. Por tanto, ese XLSX no basta como especificación de cobertura completa para 303/2026. El [catálogo Batuz](https://www.batuz.eus/es/documentacion-tecnica) publica reglas de borrador 303 v1.0.4 y 390 v1.0.3, útiles como oráculo fiscal independiente del comportamiento Java, no como especificación de su archivo telemático.

## Estado contrastado de las bibliotecas

Los paquetes Go [`modelo303`](../../modelos/modelo303/README.md) y
[`modelo390`](../../modelos/modelo390/README.md) reciben declaraciones y
metadatos explícitos, calculan parte de las casillas, validan el catálogo,
producen RIM y ZIP telemático y leen/escriben el TXT de Sede. No dependen de
BILA, Java ni de `internal/` del producto. Sus
[`casos.json` 303](../../modelos/modelo303/testdata/zip-bila/casos.json) y
[`casos.json` 390](../../modelos/modelo390/testdata/zip-bila/casos.json)
enumeran la cobertura vigente sin que este texto fije un contador que pueda
quedar obsoleto. Cada caso enlaza entrada Java, metadatos y huellas del ZIP y
XML originales; los tests públicos `GenerarPresentacion` y
`GenerarPresentacionColectiva` exigen igualdad byte a byte de ambos artefactos.
Los casos adicionales de contacto y actividad, F01/T01, prorrata y adaptación
de los TXT públicos están identificados en los
[`ORIGEN.md` 303](../../modelos/modelo303/testdata/zip-bila/ORIGEN.md) y
[`ORIGEN.md` 390](../../modelos/modelo390/testdata/zip-bila/ORIGEN.md).

El 303 público de 2022 necesitó calcular totales ausentes con las clases Java
antes de obtener un ZIP: `adaptacion-sede.json` enumera cada partida derivada y
conserva las cifras originales. El 390 público de 2022 dio un ZIP al adaptar
ejercicio e identidad y persistir F01/T01. Esos ZIP son resultados del
laboratorio, no ficheros publicados por Sede. Los TXT originales se conservan
en `testdata/sede/` con su atribución y hash; `LeerSede`/`GenerarSede` los
reproducen por bytes dentro del diseño v1. La aceptación de ese diseño para
los ejercicios actuales sigue sin ensayarse.

`Preparar` y `ValidarFiscal` siguen parciales frente a las 63 clases de
cálculo del 303 y 92 del 390 inventariadas en el
[plan](../plan-paquetes-iva.md). `GenerarPresentacion` reproduce la exportación
de BILA y no ejecuta `ValidarFiscal`: el llamador debe hacerlo antes de un
uso fiscal. Se generan registros RIM, no el PDF renderizado por Java. Ningún
caso local acredita el envío, la aceptación o el justificante de Sede.

## Matriz de ejemplos reutilizables

| Material oficial | Qué se puede reutilizar sin datos reales | Contraste que permite | Qué no prueba |
| --- | --- | --- | --- |
| `Modelo303.txt` incrustado en el [XLSX 303 v1](https://www.batuz.eus/fitxategiak/batuz/normativa/formato%20de%20importacion%20del%20fichero%20del%20modelo%20303%20en%20la%20aplicacion%20de%20iva%20en%20sede%20v1.xlsx), hoja «Fichero Ejemplo» | Ejemplo 2022; SHA-256 `cd74ae4aab735453a5725fb05fbd6e3bebd5b101eedc576d0caa063602ab47d3`; 1.259 bytes, 37 registros CRLF: 1 `R01`, 1 `R05`, 1 `R06`, 35 `P00`. La adaptación ejecutable sustituye identidad y ejercicio y calcula con Java los totales que faltan, con cambios registrados. | Parser/escritor **del TXT de Sede** y posiciones/partidas del diseño; caso adaptado para comparar un ZIP sintético Java. | Reglas nuevas de 2026 fuera del caso o aceptación del TXT/ZIP en Sede. |
| `Modelo390.txt` incrustado en el [XLSX 390 v1](https://www.batuz.eus/fitxategiak/batuz/normativa/formato_importacion_fichero_modelo_390_en_sede_v1.xlsx), misma hoja | Ejemplo 2022; SHA-256 `69e7bdf617baa76dd287f7691a4ed254df7a406573bb666f870b8a0c62364829`; 3.576 bytes, 119 registros CRLF: 1 `R01`, 1 `R05`, 1 `R06`, 114 `P00`, 2 `F01`, 1 `T01`. La adaptación ejecutable sustituye identidad y ejercicio y documenta los ajustes de persistencia. | Registros anuales, facturas, prorrata y bytes fuera de ASCII en TXT; ZIP sintético Java completo del caso adaptado. | Cobertura de todas las reglas 390/2025, codificación universal o aceptación en Sede. |
| [Reglas oficiales de borrador 303 v1.0.4 y 390 v1.0.3](https://www.batuz.eus/es/documentacion-tecnica) y [casos del manual LROE 140](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf) | Cifras y efectos concretos como compra intracomunitaria con base 1.000 € y cuotas 210 €; ver [procedencia de cuatro casos](lroe-cuatro-casos-bizkaia.md). Las identidades, fechas y relaciones entre períodos de un ensayo son sintéticas. | Cálculo por casilla, deducibilidad, signos y continuidad 303 → 390; resultados publicados separados de los que produzca Java. | Declaración completa, TXT importable o ZIP de la muestra. |
| [Ejemplos del servicio de borradores IVA v1.0.0](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_iva_sw_peticion_borrador_ejemplos_v1_0_0.pdf) | Estructuras de solicitud, respuesta y error; ver [contrato investigado](r05-r06-borrador-oficial.md). | Cliente de borradores y semántica de errores en pruebas fijas. | Un oráculo numérico de liquidación completa ni un archivo BILA de ejemplo. |
| [Ensayos Java IVA del laboratorio](../../scripts/bila/README-iva.md) | El primer ensayo aisló seis cálculos; después `EnsayoFormatosIVA`, `EnsayoPDFIVA` y los manifiestos de paquete fijaron declaraciones, RIM, XML y ZIP individuales y colectivos. | Cálculos cubiertos por el corpus y paridad por bytes de los casos identificados en `casos.json`. | Validación integral, guardado/reapertura, PDF Go o aceptación en Sede. |

Los TXT oficiales extraídos se conservan en `modelos/modelo303/testdata/sede/` y `modelos/modelo390/testdata/sede/`, con la identidad tal como Bizkaia la publicó y su origen documentado; no se incorporan a datos de una instancia del producto. El 303 contiene solo ASCII; el 390 contiene bytes no ASCII, por lo que la longitud en bytes y la codificación se ensayan expresamente. Las reglas específicas y sus límites en el producto anterior constan en la [matriz R05](r05-matriz-iva.md); esa implementación parcial de Kuestor no cierra los paquetes independientes.

## Criterio de conformidad y trabajo pendiente

1. **Paridad de salida alcanzada en el corpus fijado.** El [laboratorio](../../scripts/bila/README.md) fijó el JAR, el entorno Java, las entradas, los tiempos, los sellos y las huellas. Los tests públicos de ambos paquetes comparan el XML y el ZIP completos byte a byte para cada caso individual y colectivo de sus manifiestos. La comparación incluye cabeceras, tiempos DOS, CRC, flujo DEFLATE y directorio central, además del XML. La [experiencia del 349](bila-349-zip.md) orientó la investigación; los bytes y el perfil del módulo IVA se obtuvieron de sus propias muestras.
2. **Cobertura fiscal pendiente.** Ampliar el inventario de entradas, cálculos, transformaciones y rechazos hasta cubrir las reglas del módulo para 303/2026 y 390/2025. El corpus actual ensaya varios períodos, la casilla 44, deducciones, compensación, actividad, prorrata, facturas y la salida colectiva, pero no demuestra todas las ramas fiscales ni todos los rechazos. Contrastar cifras con las reglas oficiales y Java; una regla de borrador no define necesariamente cada decisión de BILA. La exportación requiere que el llamador ejecute `ValidarFiscal` cuando se utilice para una declaración fiscal.
3. **Otras salidas y versiones pendientes.** Comparar el contenido y disposición de los PDF renderizados, y los rechazos por código, campo y mensaje. Ensayar conservación y reapertura en BILA. Repetir la regresión contra cada versión oficial nueva sin regenerar automáticamente los esperados del JAR fijado. Una modalidad adicional debe tener su propio artefacto completo y su matriz de casos.
4. **Sede pendiente.** Los tests del TXT acreditan lectura y reexportación de los ejemplos públicos del diseño v1 de 2022; no prueban que Sede acepte estos TXT para 303/2026 o 390/2025. Tampoco se ha enviado ni aceptado el ZIP. Una presentación verificada necesita documento y justificante con identidad, período, registro y cifras contrastados, conforme al [vocabulario del producto](../../CONTEXT.md).

**Alcance del cierre:** catálogo, JAR y diseños públicos revalidados por hash; paquetes Go contrastados con los ZIP Java de los casos enumerados en `casos.json`. La paridad es de esos casos y esa versión, no del motor fiscal completo ni de la aceptación por Sede. La ausencia de 390/2026 se refiere solo al catálogo consultado el 26/10/2026.
