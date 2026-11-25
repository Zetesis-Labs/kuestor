# Anulación de facturas recibidas 2.1 en el LROE 140

Consulta de fuentes oficiales de Batuz, 25/10/2026. El [índice técnico](https://www.batuz.eus/es/documentacion-tecnica) publica los esquemas y las especificaciones de 12/08/2026.

## Petición e identidad

La operación de anulación es `AN0`. Su petición usa `LROEPF140GastosConFacturaAnulacionPeticion`, con `Cabecera` y `Gastos/Gasto/IDGasto`. La identidad de cada factura contiene el emisor (`NIF` o `IDOtro`), serie opcional, número y fecha de expedición. El tipo no lleva importes ni cuotas. El esquema admite hasta 10.000 gastos en un envío. Fuente: [XSD oficiales](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z), archivos `LROE_PF_140_2_1_Gastos_Confactura_AnulacionPeticion_V1_0_0.xsd` y `batuz_TiposAnulacion.xsd`; [especificaciones v1.0.10, §6.2.1](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

Los datos identificativos no se modifican en el LROE. Para corregirlos se anula la anotación y se presenta una nueva. Fuente: [FAQ oficial de Batuz, pregunta 271](https://www.batuz.eus/es/preguntas-frecuentes?actualPage=2&kat=03&pageQuantity=10&subkat=0303).

## Respuesta y estado posterior

La respuesta `LROEPF140GastosConFacturaAnulacionRespuesta` puede traer cabecera, datos de presentación y resultados por registro con `IDGasto` y `SituacionRegistro`. El estado global y el de cada registro deben comprobarse: un transporte HTTP correcto por sí solo no prueba la aceptación. La enumeración del XSD permite `Anulado` en una respuesta, pero las especificaciones describen de forma general los estados de entrada `Correcto`, `Aceptado con errores` e `Incorrecto`; el contrato no presupone que el acuse AN0 devuelva literalmente `Anulado`. Fuente: [XSD oficiales](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z), archivos de respuesta 2.1 y `batuz_Enumerados.xsd`; [especificaciones v1.0.10, §6.2.2](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

La consulta 2.1 conserva la anotación con `SituacionRegistro/EstadoRegistro = Anulado`. Por tanto, el contrato exige una consulta posterior que encuentre **esa misma identidad** una sola vez y con estado `Anulado`; una ausencia no acredita la anulación. Fuente: [XSD oficiales](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z), `LROE_PF_140_2_1_Gastos_Confactura_ConsultaRespuesta_V1_0_0.xsd` y `batuz_Enumerados.xsd`; [especificaciones v1.0.10, §6.2.3](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

El servicio rechaza, entre otros supuestos, una anotación inexistente, ya anulada, duplicada en la petición, con fecha de expedición inválida o emisor NIF inválido. Fuente: [validaciones y errores v1.0.13, §3.3](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_validaciones_errores_v1_0_13.pdf).

## Alcance del contrato automatizado

El caso genera una sola factura sintética con número único. La da de alta únicamente en el sandbox oficial, conserva su petición y su acuse, consulta la anotación, prepara AN0 desde esa consulta, la envía al sandbox, consulta `Anulado`, sincroniza e importa el libro, y exige que la factura anulada no aporte IVA deducible al 303 calculado solo con la fila del caso. Los importes iniciales (base 1.000 €, IVA 210 €, total 1.210 €) son datos sintéticos del contrato [de importes existente](../testing-remoto.md), no una liquidación oficial. La aceptación XML y el estado consultado tampoco acreditan por sí solos la corrección de una declaración.

Ejecución del 25/10/2026: `TestContratoRemotoAnulacion21` pasó en 5,00 s contra el sandbox oficial. El acuse AN0 comunicó `Correcto` global y `Correcto` para el registro; la consulta posterior encontró la única factura en `Anulado`. La importación conservó ese estado y la casilla 30 del 303 calculado solo con esta factura pasó de 210,00 € a 0,00 €. La petición y el acuse originales del alta siguieron idénticos. Evidencia privada: `tmp/lroe-oficial/lroe-ciclo-310082962/` y log `tmp/lroe-oficial/anulacion21-20261025.log`. No se llamó a producción.
