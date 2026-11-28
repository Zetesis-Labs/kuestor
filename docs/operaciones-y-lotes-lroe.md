# Operaciones y lotes del LROE (R02)

Todo se prepara desde **Facturas y gastos** y se ensaya y ejecuta desde **Seguimiento → Envíos a Hacienda**. Preparar conserva peticiones revisables; no llama a Hacienda. Los envíos reales los acciona el titular con el certificado.

## Qué admite el panel

| Anotación | Actuación |
| --- | --- |
| Factura recibida 2.1 | Ajustar fechas dentro del ejercicio, clasificación, deducibilidad y demás campos admitidos por el editor. |
| Factura recibida 2.1 | Corregir explícitamente base, tipo, cuota soportada y total, con motivo y validación de importes. |
| Factura recibida 2.1 | Anular una anotación vigente, conservando su factura y la evidencia anterior. |
| Factura recibida 2.1 | Trasladar la recepción a otro ejercicio mediante AN0 de origen y A00 de destino. |
| Gasto sin factura 2.2 | Modificar el importe IRPF sin alterar identidad ni campos opcionales, o anular la anotación. |
| Lote 2.1 / 2.2 | Seleccionar ajustes o anulaciones 2.1 y modificaciones o anulaciones 2.2. Cada lote comparte ejercicio, subcapítulo y operación. |

La identidad fiscal (emisor, número/serie y expedición en 2.1; fecha, epígrafe, concepto y línea en 2.2) no se edita en una modificación. El apartado de corrección de importes exige marcar la intención expresamente; las fechas y la deducibilidad conservan su propia validación.

## Preparar y revisar

1. Sincronizar el libro y abrir el ejercicio.
2. Revisar la factura o gasto y guardar los ajustes pertinentes. Para un lote, seleccionar únicamente las filas deseadas; los importes del 2.2 se revisan por fila.
3. Revisar selección, importes y motivo antes de preparar. Una fila inválida o cuya huella haya cambiado impide preparar el lote completo.
4. En Envíos, ensayar la semilla y la actuación en el sandbox y consultar sus resultados. La semilla nunca puede enviarse al LROE real.
5. El envío real exige ensayo correcto y verificación coincidente; vuelve a comprobar el registro de origen antes de enviarlo.

## Resultado parcial

Cada registro conserva su estado, código y descripción. **Revisar rechazados** vuelve al editor con únicamente los rechazos explícitos seleccionados. Se revisan contra el libro actual y se prepara un expediente nuevo; no se reenvía el original. Aceptados y resultados inciertos quedan fuera. Un registro sin resultado inequívoco exige consulta y revisión. Los expedientes pendientes que se solapan deben resolverse o retirarse antes de otra actuación. Una anotación aceptada, incluso con errores, puede corregirse si una consulta posterior acredita su estado actual; esa consulta no habilita repetir un envío sin respuesta.

## Traslado de ejercicio

El formulario muestra año de origen, recepción nueva y año de destino. Prepara tres expedientes: semilla de pruebas, anulación del origen y alta del destino. Primero se ensayan; en real se anula el origen y se verifica su estado antes de habilitar el destino. Si falla la segunda etapa, se conserva el alta pendiente con su vínculo. Si no hay respuesta, se usa **Consultar resultado** en ese expediente. No se vuelve a anular el origen ni se repite un envío incierto.

Una corrección del libro no sustituye una corrección de una declaración presentada. BILA y sus documentos de presentación pertenecen a otro bloque del roadmap.

## Evidencia de pruebas

Los tests cubren selección excluyente, importes por registro, origen desfasado, conservación de opcionales, preparación interrumpida, bloqueo de solapes, resultado parcial y resultado incierto. Las pruebas HTTP y PostgreSQL/S3 verifican permisos, ausencia de envíos al preparar y recuperación sin caché. Playwright recorre corrección de importes, selección/revisión, anulación 2.2, traslado y vuelta a rechazados en una instancia aislada. Los contratos remotos usan identidades sintéticas en el sandbox oficial; véase [investigación R02](investigacion/r02-cierre-operaciones.md).
