# Anular una anotación de factura recibida

En **Facturas y gastos → Mantener el libro → Corregir facturas**, abre una factura vigente y pulsa **Preparar anulación**. Revisa la identidad de la factura e indica el motivo. La acción prepara los expedientes; todavía no presenta nada.

La preparación conserva el motivo y la huella de la anotación revisada. Si la factura ha cambiado desde que la abriste, Kuestor rechaza esa revisión: actualiza la información y comprueba de nuevo qué quieres anular.

Se crean dos expedientes enlazados desde el resultado:

1. Una semilla que copia la factura para el entorno de pruebas. Solo puede enviarse al sandbox.
2. La anulación de esa anotación. Ensáyala en pruebas después de la semilla y comprueba el resultado. El envío real sigue reservado al titular, con su certificado.

Antes del envío real Kuestor consulta que la factura siga tal como estaba al preparar. Tras la aceptación consulta e importa el estado. La verificación exige encontrar la misma identidad en **Anulado**; que no aparezca no basta. Si el envío pierde la respuesta, puede recuperarse mediante [Consultar resultado](conciliacion-lroe.md), sin reenviarlo.

Anular la anotación del LROE no cancela la factura emitida por el proveedor, no borra el PDF original y no rectifica declaraciones ya presentadas. La factura anulada deja de contribuir a los cálculos derivados del libro; las declaraciones históricas conservan sus cifras.

La ficha mantiene la petición, el motivo, el acuse, las consultas y el historial. Las preparaciones se pueden revisar y retirar mediante el flujo existente; un expediente presentado no se vuelve a enviar. Esta entrega admite una factura por preparación.

[Contrato y fuentes oficiales](investigacion/anulacion-facturas-recibidas.md).
