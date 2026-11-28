# Añadir un gasto sin factura

Para un gasto que no tiene factura y no sale de una regla recurrente, como una compra a un particular en una plataforma de segunda mano. En **Facturas y gastos → Mantener el libro → Gastos sin factura**, pulsa **Añadir gasto sin factura**.

Se anota en el subcapítulo 2.2 con fecha de operación, epígrafe, concepto, línea e importe del gasto IRPF. Un gasto sin factura no lleva IVA deducible. No admite los conceptos que exigen la referencia de un bien (621, 622, 680, 681 y 682).

Hay que adjuntar de uno a diez justificantes en PDF, PNG o JPEG: el resguardo de la compra, el cargo del pago o un recibí del vendedor con su nombre y NIF. Se guardan como originales en `originales/gastos-sin-factura/` y un mismo justificante solo acredita un gasto. La descripción dice qué se compró, a quién y cómo se pagó. Queda como título y motivo del expediente y no va a Hacienda.

La línea no se elige: Kuestor usa la primera libre de esa fecha, epígrafe y concepto según la última consulta del LROE y los expedientes vigentes. Sin una consulta guardada del ejercicio no se puede preparar; sincroniza antes.

Preparar no envía nada. Crea el expediente de alta, validado contra el esquema oficial, con los justificantes fijados en su ficha. Después se ensaya en pruebas y el titular lo envía al LROE real desde **Envíos a Hacienda**, como cualquier otro expediente. Para cambiar un gasto ya preparado, retira el expediente y prepáralo de nuevo; los justificantes quedan libres.

Cuando la anotación está en el libro, su ficha enseña los justificantes y la fila lleva la marca de documento.

Por MCP: `pedir_subida` a `originales/gastos-sin-factura/<nombre>`, `curl -T` del fichero y `lroe_preparar_gasto_sin_factura` con la ruta y el `sha256` de cada justificante.
