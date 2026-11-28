# Bienes afectos y de inversión en el LROE

En **Libro → Bienes** se revisan las anotaciones de la última consulta y se preparan actuaciones del capítulo 3:

- **3.1 Alta del bien:** identificación, afectación, título, datos del bien y datos de amortización conocidos.
- **3.2 Mejora:** referencia propia y vínculo con un alta correcta del 3.1.
- **3.3 Baja:** fecha, motivo y, cuando corresponde, justificante, ganancia o pérdida y regularización del IVA.
- **3.4 Regularización anual:** prorrata inicial, definitiva y ajuste de la deducción del ejercicio.

Cada subcapítulo permite preparar alta, modificación y anulación. La anulación elimina una anotación incorrecta; la baja registra el fin de utilización o transmisión de un bien. Son operaciones diferentes.

## Recorrido

1. Sincronizar el LROE. Una consulta antigua que todavía no tenga 3.3/3.4 debe actualizarse.
2. Elegir el subcapítulo y una anotación existente o **Nueva alta**. Los campos ausentes en Hacienda permanecen vacíos. Consultar las facturas vinculadas y contrastar los datos con su documentación.
3. Indicar los cambios y el motivo documental, revisar la petición y preparar el expediente. Preparar no envía nada.
4. En **Envíos**, ensayar en el sandbox oficial. Cuando hacen falta bienes previos, se preparan semillas ordenadas exclusivas de pruebas. Si una referencia ya existe en el sandbox, comprobar su estado antes de intentar otra alta.
5. Revisar el resultado por anotación y su verificación. Solo el titular puede accionar un envío real, con la misma petición ensayada. El producto vuelve a consultar el origen y sus dependencias antes de enviarlo.
6. Sincronizar y comprobar el libro. Un envío sin respuesta se concilia mediante consulta; no se reenvía a ciegas.

Si cambia la anotación desde la revisión, hay que revisarla otra vez. Las peticiones, los motivos y los hechos posteriores se conservan como originales; las nuevas actuaciones no sobrescriben los anteriores.

## Dependencias y límites

No se prepara una mejora o baja de un bien sin alta correcta en el 3.1 del mismo ejercicio. Para continuar un bien de un año anterior, primero se incorpora explícitamente su alta en el ejercicio destino con la misma referencia, fecha de origen y datos anuales revisados, incluida la amortización acumulada cuando corresponda. Kuestor no copia automáticamente una cifra acumulada de otro año. La regularización anual requiere la marca de bien de inversión a efectos del IVA. Una baja de un bien con mejoras asociadas debe resolver primero esa relación. La anulación de altas o mejoras comprueba las relaciones conocidas con gastos, mejoras, bajas y regularizaciones del mismo ejercicio. Un alta y una regularización de un ejercicio posterior no impiden por sí solas anular la anotación de un ejercicio anterior. Las validaciones oficiales siguen siendo la autoridad para otras relaciones, como agrupaciones no gestionadas por Kuestor.

La adquisición sigue siendo una factura del 2.1: dar de alta el bien no añade otro gasto. La transmisión no sustituye a su factura emitida. El formulario conserva los campos de renta declarados y los datos de amortización; no calcula por sí solo una amortización o una ganancia fiscal ni genera una declaración de IRPF. Ese desarrollo sigue en R11.

## Efectos en IVA

Se incorporan los importes de regularización anotados correctamente, con su signo:

- El 303 lleva a la casilla 28 la regularización de una baja en el período de su fecha de operación y la anual del 3.4 en el último trimestre. La casilla 30 incluye ese ajuste.
- El 390 recoge las regularizaciones en su casilla 65 y su total de deducciones.
- Las anotaciones anuladas o aceptadas con errores no alimentan el cálculo.

El 3.4 no tiene fecha de operación en su contrato oficial. Kuestor conserva la ausencia de esa fecha y usa diciembre del ejercicio únicamente como período de imputación. Las declaraciones ya presentadas no se modifican.

Fuentes y alcance de los ejemplos: [investigación de los contratos oficiales](investigacion/r04-bienes-ciclo.md). Los datos de ensayo son sintéticos; no se presentan como un expediente completo publicado por Hacienda.
