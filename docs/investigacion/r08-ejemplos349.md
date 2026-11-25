# R08: ejemplos oficiales para probar la integración del 349

Consulta: 26/10/2026. Fuentes primarias de Bizkaia y Batuz. Esta nota separa los valores publicados por la Administración de los datos que habrá que inventar para una prueba ejecutable. Ningún ejemplo acredita una presentación ni la aceptación de un fichero en Sede.

## Resultado de la búsqueda

**Existen ejemplos oficiales parciales del 349, pero no se ha acreditado un fichero de ejemplo completo y descargable equivalente al `Modelo303.txt` del [diseño de importación del 303](https://www.batuz.eus/fitxategiak/batuz/normativa/formato%20de%20importacion%20del%20fichero%20del%20modelo%20303%20en%20la%20aplicacion%20de%20iva%20en%20sede%20v1.xlsx).** La [ficha oficial del 349](https://www.bizkaia.eus/ogasuna/ereduak/modelos.asp?Tem_Codigo=2093&Tem_Plid=3072937&aceptar=Buscar&familia=006&idioma=CA&textomodelo=349) enlaza instrucciones, orden foral y BILA. Las [instrucciones 349, pp. 5–6](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF) publican operaciones y resultados de dos casos de 2020, representados en hojas, sin todos los campos de cabecera/contacto ni un TXT importable. La [Orden Foral 570/2020, anexo II](https://www.bizkaia.eus/lehendakaritza/Bao_bob/2020/03/11/I-197_cas.pdf) fija el diseño de registros; no aporta por sí sola un fichero de muestra de una instancia. La búsqueda en la ficha, las instrucciones y la documentación técnica de [BILA](https://www.bizkaia.eus/es/bila) y [Batuz](https://www.batuz.eus/es/documentacion-tecnica) no descubrió tal descarga; esto es **ausencia no acreditada**, no prueba de inexistencia.

El [catálogo oficial BILA](../investigacion/bila-modulos-349-iva.md) y el [laboratorio](../../scripts/bila/README.md) permiten ejecutar el módulo 349 de 2026, pero los casos de `modelos/modelo349/testdata/` son **entradas sintéticas y salidas observadas del Java oficial**, no datos de ejemplo publicados por Bizkaia. El oráculo comprueba comportamiento del módulo fijado; no convierte esos fixtures en ejemplo administrativo, aceptación en Sede ni hechos del LROE.

## Valores esperados reutilizables

| Fuente y antigüedad | Entrada publicada | Resultado publicado o derivación delimitada | Límite para R08 |
| --- | --- | --- | --- |
| [Manual oficial LROE-140 v1.0, caso práctico 6, pp. 51–52](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf) | Compra intracomunitaria de mercaderías: base 1.000 €, cuota española 210 €, total registrado 1.210 €, cuota deducible 210 €; capítulo de gastos/facturas recibidas y clave IVA 09. | Es **bien adquirido**, por lo que, *si se acreditan operador, sujeción y devengo*, la clasificación 349 es **A** y la base es **1.000 €**, sin sumar los 210 € de IVA. La clave 09 sola no identifica A frente a I: [FAQ Batuz 219](https://www.batuz.eus/es/preguntas-frecuentes?q=intracomunitaria) e [instrucciones 349, pp. 2–3](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF). | El manual no proporciona NIF-IVA, nombre del operador ni fecha de devengo del 349 suficientes para formar una declaración. Esos valores, el período de 2026 y el declarante del test serán **sintéticos**; no atribuirlos al caso oficial. |
| [Instrucciones 349, ejemplo 1, pp. 5–6](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF) | En 2T/2020, dos lotes al proveedor `NL123456789100`: 3.455,25 € y 2.841,91 €; una entrega `PT123456789` de 3.344,55 €; operación triangular con entrega posterior de 10.609,31 €. En 3T se devuelve íntegro el primer lote. | Una fila **A** para NL por **6.297,16 €** en 2T; otras filas **E** por 3.344,55 € y **T** por 10.609,31 € para PT. Rectificación de la A de NL en 3T: período previo 2T/2020, **base rectificada 2.841,91 €** y **base anteriormente declarada 6.297,16 €**. Nunca `−3.455,25 €` como base rectificada. | Sirve de oráculo de agregación y rectificación en la biblioteca; R08 solo puede construir desde LROE las operaciones que su adaptador abarque. Cambiar el año a 2026, aportar facturas LROE o identidad del declarante produce una **adaptación sintética**, no el ejemplo literal. |
| [Instrucciones 349, ejemplo 2, p. 6](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF) | Entrega E por 10.321,02 € a `FR1234567891` en 1T/2020; después se comunica que el NIF correcto era `FR01234567891`. | En la rectificación se dan **dos registros**: NIF anterior con base nueva **0,00 €** y anterior **10.321,02 €**; NIF corregido con base nueva **10.321,02 €** y anterior **0,00 €**. | Es ejemplo de corrección de identidad **E**, no una adquisición A/I procedente del LROE. Útil para probar la API de la biblioteca y, si R08 habilita antecedentes manuales, el expediente; no es un fixture de importación LROE. |

Las instrucciones de Bizkaia indican [una fila por operador, clave y período y acumulación de rectificaciones](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF). La fecha del LROE tampoco decide sola el devengo del 349: para bienes rige la [FAQ foral sobre adquisiciones intracomunitarias](https://www.bizkaia.eus/ogasuna/faq/faq_detalle.asp?idregistro=900005404). Las cifras de la tabla son ejemplos fiscales, no un NIF validado por VIES ni una respuesta de Sede.

## Mapa de pruebas de integración R08

El límite público a ejercitar es la petición HTTP del usuario, con sesión y obligado, seguida de lectura HTTP tras recuperar la instancia. El contrato existente ofrece `GET/POST /archivo/modelos/349`, `POST /archivo/modelos/349/exportar`, `GET /archivo/expedientes` y `GET /archivo/<ruta registrada>`; la integración nueva deberá exponer por esas rutas o las que documente la versión preparada y sus documentos. Los detalles del adaptador no son el oráculo.

| Recorrido | Observación exigible | Procedencia del esperado |
| --- | --- | --- |
| Guardar y reabrir | Cargar LROE 2.1 sintético del caso 6; guardar la clasificación A, operador y devengo confirmados con fuente; cerrar/reabrir el handler y comprobar que la decisión persiste y muestra base 1.000 €, sin cuota 210 €. Cambiar el libro invalida la revisión en lugar de exportar datos obsoletos. | Cifras y tipo de bien: manual LROE; identidad, fechas y estado: fixture sintético. |
| Expediente y archivo | Preparar la versión 349 desde el panel/HTTP, conservar su TXT y borrador como **documentos preparados**, recuperar `/archivo/...` y comprobar que la versión y sus huellas se mantienen al reabrir la instancia desde PostgreSQL/S3 con caché vacía. `GET /archivo/expedientes` debe enlazar el período y mostrar la preparación, sin afirmar presentación ni justificante. | Contrato de Kuestor en [vocabulario](../../CONTEXT.md), [ADR 0013](../adr/0013-decisiones-por-expediente.md), [guía del expediente](../guia-expediente-declaracion.md); valores fiscales de los ejemplos de arriba. |
| Contraste de salida | En el caso NL del ejemplo 1, observar una sola fila A de 6.297,16 € y, si el recorrido incluye rectificaciones, los dos importes históricos 2.841,91 €/6.297,16 €. Comparar campos y totales con literales publicados, no recalcular el esperado con el mismo código. | Instrucciones 349, ejemplo 1. |
| Control de límites | Libro con clave 09 sin identidad o devengo confirmado: no se prepara un fichero aparentemente completo. Una petición con huella vieja no guarda ni produce documento. Un TXT/PDF obtenido localmente sigue siendo borrador. | [Investigación 349](modelo349-bizkaia.md) y contrato de Kuestor; fechas y estado sintéticos. |

No usar la importación no probada en BILA/Sede como aserción de integración HTTP. El ensayo externo de importación/guardado en BILA y la presentación real son puertas separadas ([plan BILA](../plan-bila.md)).

## Tres fixtures propuestos para la implementación

1. **Compra A desde LROE, 1.000 €**. Semilla basada en el caso 6: base y cuota literales; añadir NIF-IVA, nombre, fecha y período **sintéticos**. Mayor valor para el recorrido completo HTTP → guardar → reabrir → versión → fichero en archivo. Etiquetar cada campo por procedencia.
2. **Dos compras A al mismo operador NL, 3.455,25 € + 2.841,91 €**. Usar los valores y resultado 6.297,16 € del ejemplo oficial 1; simular dos anotaciones LROE y fechas de 2026 sintéticas. Verifica agrupación sin duplicar operador, monto y persistencia. Añadir rectificación 2.841,91 €/6.297,16 € solo si la interfaz R08 admite antecedentes acreditados.
3. **Servicio I y conflicto de revisión**. Operación, identidad y devengo enteramente **sintéticos**, contrastables con el oráculo Java de `modelos/modelo349/testdata/`; cambiar la anotación tras guardar y exigir revisión nueva antes de preparar. Aporta cobertura de I y del límite de integridad que los ejemplos de compra no cubren.

No se incorporan facturas reales, secretos, datos de obligados ni envíos fiscales a estos fixtures.

## Casos incorporados al PR #27

- `internal/servidor/modelo349_oficial_test.go`: agrupación y rectificación con las cifras del ejemplo 1, exportación TXT/.349, expediente y rechazo de fuente ausente o libro desfasado. Se sustituye el NIF ilustrativo neerlandés por `FR11123456782`, válido para el validador local del módulo, y se trasladan los períodos a 2026. El país, NIF, nombre, obligado, fechas, facturas y fuentes son sintéticos; no se consulta VIES ni se afirma que pertenezcan al ejemplo oficial.
- `internal/plataforma/web/modelo349_test.go`: compra de base 1.000 €, IVA 210 € y total 1.210 € del caso 6, entrega adicional con base 3.344,55 € y rectificación con las cifras anteriores. Verifica la suma sin incluir la cuota, permisos, aislamiento y recuperación de todos los documentos desde PostgreSQL/S3 con caché nueva.
- `internal/servidor/modelo349_pdf_test.go`: borrador sobre la plantilla oficial fijada, importe agregado y marca de ejemplar no válido para presentación; plantilla ausente o alterada rechazada. Su disponibilidad técnica no cambia las cifras aceptadas del expediente.
- `internal/servidor/modelo349_contraste_test.go`: PDF **sintético**, generado para recorrer carga, extracción de texto y contraste de rectificaciones. El importe correcto pasa; un céntimo distinto no acredita presentación. No es un justificante descargado de Hacienda.
- `modelo349_sustitutiva_test.go`, `modelo349_guardado_test.go` y navegador: antecedentes, cambios sin guardar, compatibilidad con decisiones anteriores, captura y recuperación. Son pruebas de contrato del producto, no ejemplos administrativos adicionales.

Las claves y modalidades restantes siguen contrastadas mediante entradas sintéticas contra Java original en el paquete independiente. El ejemplo oficial 2 de cambio de NIF se adapta con identidades sintéticas que satisfacen el validador actual; sus NIF ilustrativos originales no se emplean como identificadores verificados.

## Entradas del laboratorio para el ejemplo 1

`scripts/bila/caso349` genera dos BFADAT para contrastar exactamente las mismas entradas con el lector Java original y las funciones Go. Los importes esperados vienen de las [instrucciones 349 de Bizkaia, ejemplo 1, pp. 5–6](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF), no del resultado calculado por Kuestor ni del Java:

| Variante | Datos publicados conservados | Adaptación del laboratorio |
| --- | --- | --- |
| `-oficial-adquisiciones` | Dos compras A de **3.455,25 € + 2.841,91 €**, agrupadas en un único registro A de **6.297,16 €**; entrega E de **3.344,55 €** y operación T de **10.609,31 €**. Total de tres registros: **20.251,02 €**. | BFADAT de **2M/2026**; declarante `00000000T`, proveedor `FR11123456782` y cliente `PT234567899`, con nombres/contacto sintéticos. El soporte contiene la fila A agregada: los dos importes de origen se conocen por el ejemplo y por el generador, no como dos registros separados del modelo. |
| `-oficial-rectificacion` | Base A anteriormente declarada **6.297,16 €** y base rectificada **2.841,91 €**. La base nueva es el importe total corregido, no una diferencia negativa. | Declaración de **2M/2026** que rectifica **1M/2026**; operador sintético `FR11123456782`, el mismo del caso de agrupación. Es un soporte con un registro de rectificación y sin operaciones nuevas. |

En la publicación, los períodos son 2T y 3T de 2020, y los NIF ilustrativos son distintos. Los períodos mensuales de 2026 y las identidades sustituidas permiten ejercitar el módulo del laboratorio; **no constituyen una reproducción literal del ejemplo oficial ni un NIF confirmado por VIES**. Los céntimos esperados para la comparación deben permanecer como literales independientes: A `629716`, E `334455`, T `1060931`, total `2025102`, rectificación anterior `629716` y nueva `284191`. La compra del [caso 6 del manual LROE-140](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf) ya se comprueba en los recorridos HTTP/DB con base `100000` y cuota `21000`; añadirla al BFADAT no aportaría un contraste de formato distinto.

Los pares `BFADAT.txt`/`bila-349.349` de estas dos variantes, observados en el laboratorio aislado `paquete349.UT1YKs`, están fijados en `modelos/modelo349/testdata/zip-bila/oficial-*`. Los siete casos sintéticos anteriores proceden de `paquete349.MvxYD3`. `casos.json` conserva fecha, hora, sello e idioma capturados de cada salida Java; la prueba pública genera de nuevo el ZIP desde el BFADAT y exige igualdad **byte a byte** sin recomprimir el esperado. Los importes oficiales se comprueban aparte con literales, y los BFADAT fijados coinciden byte a byte con las dos opciones actuales de `scripts/bila/caso349`. Esta prueba caracteriza el módulo Java fijado; tampoco acredita importación en Sede ni presentación.

## Ampliación de la matriz de contraste

`-oficial-cambio-nif` adapta el [ejemplo 2 de las instrucciones, p. 6](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/349CasInst.PDF): la entrega E de **10.321,02 €** pasa del NIF anterior al corregido. El registro de baja conserva base anteriormente declarada **10.321,02 €** y base nueva **0,00 €**; el de alta conserva anteriormente declarada **0,00 €** y base nueva **10.321,02 €**. El laboratorio cambia 1T/2020 → 2T/2020 por 1T/2026 → 2T/2026 y usa `FR11123456782` → `FR16234567891` con nombre y declarante sintéticos. Ambos NIF cumplen el algoritmo local; no se afirma su validez VIES ni que pertenezcan al ejemplo oficial.

Las otras seis opciones son **enteramente sintéticas** y amplían los recorridos completos de BFADAT, XML/RIM y ZIP:

| Opción | Diferencia que ejercita |
| --- | --- |
| `-claves-bienes` | A/E/H/M/T en 2M/2026, cinco bases distinguibles. |
| `-servicios-consigna` | I/S de servicios y R/D de bienes en consigna, en 2M/2026, cuatro bases distinguibles. |
| `-clave-c-sustituto` | C con sustituto de otro NIF francés validado localmente. |
| `-periodo-trimestral` | 1T/2026 y dos claves. |
| `-periodo-bimestral` | 2B/2026, marca X de cambio de periodicidad y dos claves. |
| `-representante-acentos` | Declarante, contacto, operador y representante con ñ/acentos; salida en euskera. |
| `-colectivo-70` | Lote máximo de 70 declarantes con NIF españoles sintéticos distintos y válidos, una A por declarante. BFADAT de 99.224 bytes y XML de 554.957 bytes, muy por encima de la ventana de 32 KiB de DEFLATE. |

La matriz prueba las diez claves A/E/H/I/M/S/T/R/D/C en formatos completos mediante casos distinguibles. Las respuestas de reglas Java que ya estaban en CSV no sustituyen estas presentaciones completas. Los siete pares BFADAT/ZIP anteriores al lote de 70 proceden de `paquete349.42eowB`, y el lote de 70 del reensayo Java `volumen-reensayo`; sus BFADAT coinciden byte a byte con los flags actuales del generador. Este lote usa la serie sintética `12345678Z`…`12345747Z`: el primer intento con NIF casi nulos dio el rechazo Java `810.GRV` en el segundo declarante pese a pasar el validador local. El nuevo lote fue aceptado por el módulo Java y conserva la igualdad de XML y ZIP completos con Go. Los ZIP esperados no se derivan de Go.
