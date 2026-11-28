# Modificación de fechas del LROE-140, subcapítulo 2.1

Consulta de fuentes oficiales: 25/10/2026. Nota general, sin datos de ningún obligado.

La **FAQ 271 de Batuz** permite modificar las anotaciones de facturas recibidas mediante software preparado o desde la aplicación LROE. Excluye de modificación la serie, el número, la fecha de expedición y el emisor; para cambiar esos identificadores indica anulación y nueva anotación. **[Inferencia]** Las fechas de operación y recepción son corregibles manteniendo esa identificación. La FAQ no condiciona la modificación a que la anotación tenga errores. [Fuente oficial, FAQ 271](https://www.batuz.eus/es/preguntas-frecuentes?actualPage=2&kat=03&pageQuantity=10&subkat=0303).

La **FAQ 265** define recepción como el día en que el destinatario recibe la factura o justificante: puede coincidir con expedición, pero no precederla, y no equivale a contabilización. **[Inferencia]** La fecha de envío al LROE no demuestra cuándo se recibió la factura y no debe sustituirla automáticamente. La **FAQ 238** sitúa la factura recibida en el libro del año de recepción. [Fuente oficial, FAQ 265 y 238](https://www.batuz.eus/es/preguntas-frecuentes?actualPage=2&kat=03&pageQuantity=10&subkat=0303).

## Límites

La consulta documental no determina las fechas verdaderas de una factura ni rectifica autoliquidaciones. La implementación posterior comprobó el XML y una modificación de fechas sobre una anotación `Correcto` en el sandbox oficial: cambio de trimestre, consulta posterior y conservación de identidad e importes. Véase la [evidencia de pruebas](../testing.md#corrección-de-fechas-en-facturas-recibidas). El traslado de recepción entre ejercicios no está implementado. Antes de una modificación real sigue siendo necesario disponer de evidencia de las fechas. No se han modificado datos fiscales de producción.
