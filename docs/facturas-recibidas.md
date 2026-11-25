# Entrada de facturas recibidas

En **Facturas y gastos → Mantener el libro → Añadir facturas**, Kuestor permite incorporar un PDF, revisar sus datos y preparar su alta en el subcapítulo 2.1. No extrae automáticamente los campos del PDF: el formulario se completa y revisa manualmente junto al documento.

## Recorrido

1. Seleccionar el ejercicio del libro y subir el PDF. Queda conservado como original y se puede abrir antes de preparar nada.
2. Identificar al proveedor, la factura y sus fechas. Si el emisor usa un identificador extranjero, indicar su tipo y país cuando corresponda.
3. Completar el desglose por líneas: actividad, concepto y afectación; base, tipo de IVA y cuota soportada; cuota deducible e importe de gasto en IRPF por separado. Se admiten varias líneas y los datos de rectificativas que soporta el escritor del 2.1.
4. Guardar el borrador, incluso incompleto. Se puede salir y retomarlo después. Guardar no escribe en Hacienda.
5. Revisar el PDF y los datos, marcar la confirmación y preparar el alta. Kuestor valida importes, fechas y campos con las reglas existentes y el XSD del 2.1. Comprueba duplicados por identidad de factura y por documento; no utiliza solo el nombre del PDF.
6. Abrir el expediente de envío. Desde allí se ensaya en el sandbox con la contraseña del certificado. El envío real sigue reservado al titular y requiere un ensayo correcto y verificado de la misma petición.
7. Tras la consulta e importación del libro, el PDF se enlaza a la anotación con el mismo emisor, serie, número y fecha. El expediente también conserva el vínculo y los datos preparados.

Los colaboradores pueden subir, revisar y preparar; el rol de lectura solo puede consultar. La contraseña del certificado no forma parte del borrador ni del expediente.

## Integridad y recuperación

- Una pestaña con una revisión antigua no sobrescribe una revisión guardada posteriormente.
- Una factura preparada conserva una copia inmutable de sus datos y la huella de su PDF. Repetir la misma preparación recupera su expediente; no crea una segunda alta.
- Para cambiar una preparación hay que retirar primero su expediente cuando su estado lo permita. Los envíos reales conservan las restricciones existentes.
- Una copia del mismo PDF no habilita otra alta. Si se guardan dos copias, la primera revisión tiene prioridad.
- Los originales, borradores y expedientes se conservan en PostgreSQL/S3. La caché de trabajo no es el lugar donde incorporar documentos.
- Una factura que ya conste en el libro o en otro expediente de alta activo bloquea la preparación. Esta comprobación usa los datos disponibles; mantener el libro sincronizado sigue siendo necesario.

El alta en el LROE no amplía los supuestos que calcula el 303/390 ni convierte un borrador de declaración en una presentación. El alcance del cálculo de esos modelos se documenta por separado en el [roadmap](roadmap.md).

## Corregir fechas de una factura ya anotada

En **Facturas y gastos → Mantener el libro → Corregir facturas**, abrir la factura y cambiar su fecha de recepción o de operación. El formulario muestra el período del IVA anterior y el propuesto, y exige una nota con el motivo y la fuente de las fechas corregidas. La recepción se refiere a la factura o justificante, no al día en que se registró en el LROE. La fecha de operación puede quedar vacía cuando no sea distinta de la expedición.

Guardar conserva los ajustes de importes y clasificación que ya hubiera. Volver a las fechas anotadas deshace la propuesta pendiente de fechas; **Quitar ajuste** elimina la propuesta completa. Preparar genera la semilla de pruebas y la modificación, que se ensaya y verifica por consulta antes de habilitar el envío real del titular. Cambiar fechas no modifica las declaraciones presentadas ni los documentos originales.

Este flujo admite cambios dentro del mismo ejercicio de recepción. Rechaza fechas inexistentes, recepción anterior a expedición y traslados de recepción a otro ejercicio; estos últimos requieren un flujo distinto, todavía no disponible. Una operación posterior a la recepción se conserva y puede determinar el período del IVA. [Criterio y fuentes oficiales](investigacion/modificacion-fechas-lroe.md).

`POST /archivo/lroe/ajustes/<ejercicio>` admite `fecha_recepcion` en formato `AAAA-MM-DD` y `fecha_operacion` en el mismo formato. Omitirlas conserva la propuesta previa; una operación vacía explícita retira ese campo opcional. Para deshacer una propuesta de fechas, se envían las fechas anotadas. Una petición sin líneas ni fechas retira el ajuste completo.

## Interfaces y conservación

`POST /ficheros/subir` incorpora el PDF en `originales/facturas-recibidas/`. `GET /archivo/lroe/recibidas` devuelve documentos, revisiones, expedientes y opciones de los campos de línea. `POST` sobre esa misma ruta admite `accion: guardar` o `accion: preparar`, junto con ruta, SHA-256, revisión, ejercicio y factura.

Las revisiones editables viven en `asistencia/facturas-recibidas.json`. La ficha inmutable del expediente conserva `documento` (ruta y SHA-256) y `factura_recibida` (datos preparados). Las rutas de envío, ensayo y consulta existentes continúan siendo las responsables de comunicarse con Hacienda.
