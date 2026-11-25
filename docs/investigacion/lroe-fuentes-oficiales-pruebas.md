# Fuentes oficiales para probar el LROE-140 de extremo a extremo

Investigación del **24/10/2026**. Se consultaron fuentes de la Diputación Foral de Bizkaia (DFB) y se listaron tres paquetes oficiales descargados. No se enviaron peticiones fiscales, se usaron certificados ni se validó XML. Esta nota documenta fuentes y límites; el escenario de producto se define aparte.

## Resultado principal

**Hay entorno de pruebas y material oficial reutilizable, pero no he localizado un dataset oficial integral** de una misma persona y período con operaciones de ingreso, gasto 2.1 y 2.2, correcciones, consultas, respuestas y resultados fiscales esperados. Es un límite de la búsqueda, no una afirmación de inexistencia.

La [colección «Ejemplos por actividades»](https://dfb.microsoftcrmportals.com/es-ES/ogasuna/batuz/informacionporactividades/) ofrece el itinerario didáctico más próximo. La [guía «Profesional con IVA»](https://dfb.microsoftcrmportals.com/es-ES/ARTICULO/?CODE=KA-01699) enlaza ejemplos separados de facturas emitidas, bienes, gastos, modificación, consulta e IVA. Son artículos de cumplimentación, capturas y vídeos, no un único libro descargable con mensajes XML y resultados finales. El [manual LROE-140, pp. 37–79](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf) reúne 16 ejercicios prácticos separados. Cualquier composición entre ellos tendrá fechas, identificadores y relaciones **propios**, que no deben atribuirse a la DFB.

El «juego de datos de pruebas» de la [guía del entorno v1.0.9, §4](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_entorno_pruebas_empresas_desarrolladoras_v1_0_9.pdf) aporta **identidades ficticias** para 140 y 240 a una empresa desarrolladora que las solicita por correo. El documento no promete facturas, movimientos ni resultados esperados. No se ha solicitado ese juego.

## Contrato y entorno de pruebas

Batuz comprende TicketBAI, LROE y asistencia al contribuyente. El fichero TicketBAI firmado se incorpora a ingresos con factura **1.1**; no es el formato del gasto **2.1 con factura** ni del **2.2 sin factura y periodificaciones**. El modelo **140** cubre personas físicas y entidades sin personalidad jurídica con actividad; el **240** tiene estructuras propias para personas jurídicas y establecimientos permanentes. [Especificaciones de envío masivo v1.0.10, §§1 y 4](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf); [entorno v1.0.9, §5](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_entorno_pruebas_empresas_desarrolladoras_v1_0_9.pdf).

| Operación | Pruebas | Producción, solo como referencia |
| --- | --- | --- |
| Alta, modificación, anulación | `POST https://pruesarrerak.bizkaia.eus/N3B4000M/aurkezpena` | `POST https://sarrerak.bizkaia.eus/N3B4000M/aurkezpena` |
| Consulta | `POST https://pruesarrerak.bizkaia.eus/N3B4001M/kontsulta` | `POST https://sarrerak.bizkaia.eus/N3B4001M/kontsulta` |

Fuentes: [entorno v1.0.9, §3.1](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_entorno_pruebas_empresas_desarrolladoras_v1_0_9.pdf) y [especificaciones v1.0.10, §6.1](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf). El entorno admite pruebas repetidas sin trascendencia tributaria. Permite identificación ficticia o real; esta última sigue implicando datos reales. Publica certificados de prueba para persona física, representante, sello de entidad y dispositivo. El presentador se autentica por certificado HTTPS; puede actuar por cuenta propia o en representación. El certificado de dispositivo exige condiciones de registro y el sello de autónomo no figura entre los certificados ofrecidos para pruebas. [Entorno v1.0.9, §§2–4](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_entorno_pruebas_empresas_desarrolladoras_v1_0_9.pdf); [especificaciones v1.0.10, §5.1.1](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

La petición lleva XML conforme a XSD comprimido con GZIP y cabecera JSON `eus-bizkaia-n3-data` para concepto, apartado, interesado, modelo y ejercicio. Un fichero corresponde a un solo obligado, subcapítulo y operación. La respuesta distingue estado global **Correcto**, **Parcialmente correcto** o **Incorrecto** y, cuando procede, estados por anotación. **Aceptado con errores** queda registrado pero requiere corrección para tratamientos posteriores; **Incorrecto** no se registra. Un fallo de formato o identificación de cabecera rechaza todo el envío. El acuse real, y no la petición o el HTTP aislado, debe proporcionar el resultado observado. [Especificaciones v1.0.10, §§5–6](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

## Artefactos oficiales y qué se pudo comprobar

El [índice de documentación técnica](https://www.batuz.eus/es/documentacion-tecnica) presenta las versiones y fechas siguientes:

| Fuente | Fecha indicada | Alcance útil y comprobación |
| --- | --- | --- |
| [Especificaciones v1.0.10](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf) | 12/08/2026 | Transporte, operaciones, estados y anexo de ejemplos **1.1**. PDF leído. |
| [Validaciones y errores v1.0.13](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_validaciones_errores_v1_0_13.pdf) | 12/08/2026 | Reglas comunes y por operación. Secciones de alta/modificación 2.1 y 2.2 en pp. 33 y 42; anulación en pp. 101–102; consulta en pp. 115–116. PDF leído; ninguna validación se ensayó en servicio. |
| [Versionado de esquemas v1.0.4](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_esquema_versionado_v1_0_4.pdf) | 12/08/2026 | Cambios por subcapítulo, incluidos 2.1 y 2.2. PDF leído. La versión de este documento no sustituye a la de cada XSD. |
| [XSD, 7z](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z) | 12/08/2026 | **Listado inspeccionado**: 2.1 y 2.2 tienen petición alta/modificación `V1_0_2`, respuesta `V1_0_1` y petición/respuesta de anulación y consulta `V1_0_0`. Para 3.1, petición alta/modificación `V1_0_1`; la respuesta es común al capítulo 3. No se inspeccionó contenido ni se validó contra los esquemas. |
| [Estructuras, 7z](https://www.batuz.eus/fitxategiak/batuz/lroe/estructuras.7z) | 16/09/2026 | **Listado inspeccionado**: PDF y hojas XLSX de estructuras/operaciones, incluidas 2.1 y 2.2; no hay un corpus de facturas en su inventario. Contenido interno sin revisar. |
| [Ejemplos, 7z](https://www.batuz.eus/fitxategiak/batuz/lroe/ejemplos.7z) | 31/03/2026 | **Listado inspeccionado**: 42 ficheros, todos relativos a 1.1/TicketBAI de PF-140 o PJ-240. Contiene peticiones de alta, anulación y consulta, respuestas correcta/parcial/incorrecta y consultas con/sin resultados. No contiene ejemplo 2.1 ni 2.2. No se validó el XML interno. |
| [Entorno de pruebas v1.0.9](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_entorno_pruebas_empresas_desarrolladoras_v1_0_9.pdf) y [certificados v1.0.3](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_ziurtagiriak_kit_certificados_v1_0_3.7z) | 12/08/2026 y 06/02/2025 | Guía PDF leída; paquete de certificados no inspeccionado ni usado. Ninguna clave debe incorporarse al repositorio. |

El listado de los tres paquetes se obtuvo con `tar -tf` sobre copias descargadas. **Listar nombres no demuestra** que los XML cumplan sus XSD, que los XLSX estén actualizados frente al servicio ni que una secuencia obtenga las respuestas de ejemplo. El portal también anuncia un cambio de cadena TLS para el **24/11/2026** que afectará a LROE; comprobar confianza del cliente antes de pruebas posteriores. [Aviso oficial](https://www.batuz.eus/es/documentacion-tecnica).

Comprobación adicional local: los **20 XSD** de `internal/nucleo/lroe/esquemas/` coinciden byte por byte con los ficheros homónimos del paquete oficial descargado. Esto acredita igualdad de esas copias, no cobertura de todos los capítulos ni conformidad de las peticiones generadas. El paquete completo contiene 197 archivos; el de estructuras, 68.

Huellas SHA-256 de las descargas, para reproducir el inventario aunque el portal sustituya los paquetes:

| Paquete | SHA-256 |
| --- | --- |
| `ejemplos.7z` | `11b89ea9a31cabc11418cfc76fbd11ccc601b0225c4a4b91e80c91f0dcec4cae` |
| `lroe_esquemas_xsd.7z` | `94e5305ebdf4bf7b1076ba85aff40d4a661b27093b02c74c1de727bed3798e21` |
| `estructuras.7z` | `d9f61fd9461c39777c3fe3da0a1dddbeefd3fc82fb1a7f3d49ff548ed8b92bca` |

## Uso legítimo de ejemplos y límites de aceptación

Para reglas funcionales de gasto, el [manual 140, caso 7](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf) aporta compra con factura en régimen general; el **caso 9** muestra una cuota de autónomos sin factura. El **caso 11** enlaza alta de bien 3.1 y factura recibida 2.1. Son piezas independientes y de 2022. La guía por actividades añade [alta genérica de gasto](https://dfb.microsoftcrmportals.com/es-ES/ARTICULO/?CODE=KA-01693) y [compra de local](https://dfb.microsoftcrmportals.com/es-ES/Articulo/?Code=KA-01765), también como ejemplos funcionales, sin XML de servicio. Sus importes y supuestos no deben fusionarse automáticamente con los del manual.

Los XSD permiten **construir** fixtures 2.1/2.2 para alta, modificación, anulación y consulta. El catálogo de validaciones puede orientar casos negativos. Los ejemplos XML oficiales reutilizables directamente cubren **1.1**, así que la petición/respuesta de gastos y la composición del libro serían propias. La consulta al sandbox con identidad de prueba permitiría observar acuses y estado posterior, pero no se hizo. Tampoco se verificó un resultado IRPF/IVA integral: los borradores e informes se calculan sobre un libro concreto y constituyen otro contrato, descrito en la [documentación técnica](https://www.batuz.eus/es/documentacion-tecnica) y la [FAQ oficial](https://www.batuz.eus/es/preguntas-frecuentes?actualPage=5&kat=02&pageQuantity=10&subkat=0201).
