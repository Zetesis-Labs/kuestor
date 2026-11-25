# Modificar el importe de un gasto sin factura

En **Facturas y gastos → Mantener el libro → Gastos sin factura**, abre una anotación vigente del 2.2 de la última consulta. Revisa fecha, epígrafe, concepto, línea e importe. Introduce el nuevo **importe del gasto en IRPF** y el motivo del cambio. Preparar no envía nada a Hacienda.

La fecha, el epígrafe, el concepto y la línea forman la identidad del registro y no se editan en este flujo. Kuestor copia todos los campos del registro consultado, incluidos los opcionales, y cambia únicamente el importe. No se calcula IVA para este gasto sin factura.

La preparación crea una semilla exclusiva de pruebas y una modificación M00, con enlaces a sus expedientes. Ensaya primero la semilla y después la modificación en el sandbox. La modificación debe quedar verificada por consulta para habilitar el envío real del titular. Antes del envío real se vuelve a consultar el origen: si cambió, Kuestor bloquea el envío.

Un conflicto de revisión conserva el importe y el motivo escritos para revisarlos con la información actualizada. El mismo expediente no se vuelve a enviar al real. Si se pierde el acuse, usa [Consultar resultado](conciliacion-lroe.md).

Los originales y justificantes se conservan. La modificación actualiza el libro cuando se consulta e importa; las declaraciones presentadas mantienen sus cifras históricas. También se puede anular una anotación o seleccionar varias para modificar o anular en un lote: [operaciones y lotes](operaciones-y-lotes-lroe.md).

Para anotar un gasto sin factura que no sale de una regla recurrente, como una compra a un particular: [añadir un gasto sin factura](gastos-sin-factura-puntuales.md).
