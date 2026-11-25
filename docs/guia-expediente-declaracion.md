# Expediente de declaración 303, 390 y 349

En **Impuestos → Expedientes**, abre la fila del modelo y período. Para un **349 mensual** que todavía no figure en la agenda, elige el período en **Impuestos → Intracomunitarias · 349**, guarda los cambios y pulsa **Abrir expediente de este período**. La ficha reúne el cálculo actual, las versiones preparadas, los documentos, los intentos de contraste y las decisiones posteriores. El estado del catálogo antiguo y el cierre manual se muestran aparte: ninguno verifica por sí solo una presentación.

## Preparar una versión

1. Revisa las cifras, las advertencias y las fuentes del cálculo actual. Si falta el cálculo, la ficha indica el problema. Una versión incompleta conserva esa advertencia; no debe interpretarse como liquidación completa.
2. Pulsa **Guardar versión preparada**. Kuestor guarda las cifras aceptadas, el cálculo usado y las rutas con huellas SHA-256 de las fuentes de IVA, LROE y ajustes disponibles. Esas rutas identifican las fuentes en el momento de preparar; el cálculo queda embebido en la versión. No se crea una copia independiente e inmutable de cada fichero derivado citado como fuente.
3. Consulta la versión en el historial. Si el libro cambia después, la ficha indica que el cálculo actual difiere, sin reescribir las cifras preparadas.

Para el **349**, al preparar una versión completa se conservan automáticamente el **TXT**, el fichero telemático **.349**, el **JSON de intercambio** y el **borrador PDF** si la plantilla oficial está disponible. Las rectificaciones conservan y contrastan también su número y base. La importación/guardado por el canal oficial de BILA/Sede sigue pendiente de ensayo. Para **303/390**, puedes aportar un PDF preparado desde la misma ficha. Ambos son documentos de preparación; ninguno acredita una presentación.

La versión, los PDF, el TXT y los hechos posteriores se conservan bajo `originales/declaraciones/`, con una carpeta por modelo, ejercicio, período y versión. Cada original se registra por huella en PostgreSQL y en el almacén S3 de la instancia. La rematerialización desde ambos recupera los mismos bytes; no se sustituyen ni se dan de baja originales ya registrados.

## Documentar y contrastar una presentación

1. Aporta el PDF de la declaración y el justificante. Si el justificante contiene la declaración como anexo, basta subir **un solo PDF** como justificante y dejar marcada la opción **El justificante incluye la declaración en el mismo PDF**.
2. El titular selecciona los documentos y pulsa **Comprobar documentos**. Puede repetir la comprobación con PDF ya aportados; cada intento queda en el historial. Preparar o subir documentos no registra una presentación verificada.
3. Revisa el resultado. Kuestor exige NIF del obligado, modelo, ejercicio, período, registro, fecha de presentación en el justificante y cifras de la declaración acordes con la versión preparada. Exige que ambos documentos permitan leer el mismo registro; un justificante puede omitir modelo, ejercicio o período si queda vinculado por ese registro y por el NIF, pero no puede contradecirlos. Un dato ausente, contradictorio o distinto deja el contraste **pendiente** y muestra los motivos. Una extracción ilegible también queda pendiente; no se usa OCR ni se inventa el dato desde el nombre del fichero o el catálogo.

Una nueva comprobación pendiente no borra una presentación verificada anterior. El historial conserva los documentos y resultados de cada intento. La lectura del PDF comprueba datos explícitos; no es una validación criptográfica de la sede ni un envío fiscal. Kuestor **no presenta** 303, 390 o 349 ante Hacienda.

## Confirmar la presentación y cerrar

Si ya presentaste una declaración, puedes cerrar su expediente con una nota aunque Kuestor todavía lo muestre como preparado o pendiente. El cierre recoge tu confirmación; no envía nada a Hacienda ni sustituye el contraste documental.

Para cerrar varios, pulsa **Cerrar expedientes**, marca los que hayas presentado y escribe la nota común. La selección empieza vacía. Se aplica el mismo criterio que al cerrarlos uno a uno; los expedientes con cierre vigente quedan fuera. Si cambia el resultado del libro, el cierre queda desfasado y puedes confirmarlo de nuevo, individualmente o en bloque.

## Pago y corrección histórica

El titular registra el pago por separado como **pendiente**, **pagado** o **no procede**. Si marca pagado, consigna importe y fecha; puede añadir referencia y PDF. Ese registro no cambia el resultado del contraste de la presentación. Kuestor no conecta con el banco ni ejecuta pagos.

Cuando ya existe una versión vigente, **Preparar corrección histórica** crea otra versión vinculada a ella. El titular puede indicar que la vigencia exige resolución y aportar después el PDF de la resolución para registrar si fue aceptada o rechazada. La versión anterior sigue vigente hasta que la corrección tenga presentación verificada y, si se exigió, resolución aceptada. Una corrección rechazada no adquiere vigencia. El historial conserva las dos versiones; cambiar el libro o cerrar manualmente el expediente no altera estos hechos.

El rol de **lectura** consulta la ficha. El **colaborador** prepara versiones y aporta PDF. Solo el **titular** registra comprobaciones de presentación, pago, resolución y cierre o reapertura manual.
