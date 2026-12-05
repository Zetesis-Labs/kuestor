# Asistencia y revisión fiscal

Archivo fiscal de una persona autónoma en Bizkaia. Distingue preparar declaraciones nuevas de corregir ejercicios anteriores.

## Lenguaje

**Perfil fiscal:** hechos reutilizables de la persona y su actividad, con fecha y procedencia. No contiene como hechos los resultados de propuestas pendientes.

**Vigencia de un hecho del perfil:** intervalo documentado durante el cual se afirma un dato del perfil. Su comienzo y, si consta, su fin son distintos de la fecha en que se comprobó y registró la fuente. Una vigencia desconocida no se deduce de la fecha de comprobación.

**Estado fiscal:** última situación acreditada de declaraciones y saldos, con sus límites. No equivale a ausencia de otras operaciones o actuaciones.

**Expediente de preparación:** trabajo sobre un impuesto y un período concreto, desde recopilación hasta presentación documentada.

**Expediente cerrado:** decisión del titular que da por bueno un expediente ya presentado, con una nota que explica por qué. Mientras el resultado según el libro sea el mismo que al cerrarlo, sus diferencias con el libro no piden decisión; si cambia, el cierre queda desfasado y hay que confirmarlo otra vez. Confirma que la declaración se presentó: el expediente deja de pedir justificante y la declaración de un 390 cerrado acredita el saldo a compensar del ejercicio siguiente, aunque el cierre esté desfasado. Un ejercicio se cierra cerrando sus expedientes. _Evitar_: ejercicio cerrado, aceptar en bloque.

**Versión de preparación:** cifras aceptadas por el titular para un obligado, modelo, ejercicio y período, junto a sus fuentes, cálculo y limitaciones en ese momento. Una modificación posterior del libro o la llegada de documentos no cambia esa versión.

**Documento preparado:** borrador vinculado a una versión de preparación. Su existencia no acredita la presentación.

**Contraste de presentación:** comparación de la identidad, período, registro y cifras observados en la declaración y el justificante con la versión aceptada. Las ausencias y discrepancias quedan pendientes y no equivalen a cero ni a conformidad.

**Estado de pago:** constancia separada de si un pago está pendiente, pagado o no procede. No acredita por sí misma la presentación y no requiere cuentas ni extractos bancarios.

**Corrección histórica:** propuesta o trámite que cambia una declaración ya presentada. Sus efectos se mantienen separados hasta conocer la presentación y, cuando proceda, resolución.

**Fuente:** documento, registro o manifestación identificable que respalda un dato. Una confirmación del titular no se convierte por su registro en certificado administrativo.

**Borrador:** documento preparado o descargado que no acredita presentación. _Evitar_: declaración presentada.

**Presentación verificada:** envío respaldado por justificante y documento con período, registro y resultado comprobados. La lectura no implica validación criptográfica.

**Conciliación de un envío:** comparación de lo solicitado en un envío sin respuesta con una consulta posterior del LROE. Conserva la evidencia por registro y no sustituye el acuse ausente.

**Confirmado por consulta:** la última conciliación encuentra todas las anotaciones tal como se solicitaron. Acredita el estado consultado del libro, no qué envío lo produjo ni una presentación con justificante.

**Saldo declarado:** importe consignado en una presentación identificada. Puede estar sujeto a comprobación o modificación posterior.

**Saldo reconocido:** importe expresamente determinado por un acto administrativo identificado. _Evitar_: usar este término para una resta reconstruida.

**Cálculo propuesto:** resultado condicionado por datos y criterios declarados que todavía no constituye saldo reconocido.

**Afectación:** vinculación del bien o gasto con la actividad. Es distinta de su clasificación, documentación y porcentaje fiscal de deducción.

**Registro de origen:** apunte tal como aparece en una exportación o consulta del LROE, incluidos sus signos y estado.

**Lote del LROE:** selección explícita de anotaciones de un mismo ejercicio y subcapítulo para una misma operación. Su resultado se conoce por anotación; aceptar parte del lote no significa aceptar el resto.

**Traslado entre ejercicios del LROE:** anulación de una factura recibida en su libro de origen y alta de la misma identidad en el libro del año de recepción correcto. Está incompleto mientras no consten ambas actuaciones. No modifica por sí mismo declaraciones presentadas.

**Ejercicio de emisión:** año de la fecha de emisión del documento. No equivale necesariamente al ejercicio de imputación del ingreso, gasto o deducción.

**Cobertura documental:** conjunto de registros y documentos disponibles para un período. Su presencia no demuestra que todas las operaciones y rentas estén recogidas.

**Regla recurrente:** gasto sin factura que debe constar en el LROE cada mes sin que nadie lo facture, como la cuota de autónomos. Produce anotaciones esperadas; no anota nada por sí misma.

**Anotación esperada:** la que una regla recurrente prevé para un mes, identificada como en el LROE (fecha, epígrafe, concepto y línea). Frente al libro cuadra, falta, está anulada o difiere en importe.

**Ajuste:** lo que el titular decide cambiar de una factura recibida ya anotada en el LROE: concepto y gasto en el IRPF, bien afecto o de inversión, IVA deducible, epígrafe o el IVA que quedó sin anotar. Está pendiente mientras la última consulta del LROE no lo recoge y aplicado cuando sí; se envía en un expediente de modificación. _Evitar_: corrección, que es cambiar una declaración presentada.

**Tratamiento:** decisión del titular sobre un elemento de la cola de trabajo —corregir, pendiente o aceptada— con nota e historial. Vale mientras no cambie el fondo del elemento: las cifras que afirma un aviso, o el estado y el IVA de una anotación. Si el fondo cambia, el tratamiento queda desfasado y hay que confirmarlo otra vez; reescribir la explicación de un aviso o completar los campos del IRPF de una factura no lo desfasan. _Evitar_: llamarlo corrección, que se hace en el LROE.

**Comparación pendiente:** casilla que el libro calcula y cuyo importe declarado no se conoce. No es una diferencia ni pide decisión: deja incompleta la comparación del expediente. _Evitar_: casilla distinta, discrepancia.

**Diferencia de desglose:** diferencia entre lo declarado y el libro en casillas informativas, que no forman parte del resultado de la liquidación. Se revisa en el expediente y no pide decisión. _Evitar_: casilla distinta, discrepancia.

**Fecha del IVA:** la que decide el periodo del IVA de una anotación: la de recepción de un gasto con factura, o la de la operación si es posterior; en lo demás, la de la anotación. También decide el libro del año en que va el gasto. _Evitar_: imputar un gasto por su fecha de expedición.

**Clasificación del 349:** decisión revisada que determina el tipo de operación intracomunitaria, identifica al operador y confirma el mes de devengo con su fuente. La clave 09 del LROE no distingue adquisición de bienes de adquisición de servicios. La clasificación queda desfasada si cambia la anotación de origen.

**Operación adicional del 349:** hecho documentado que debe incluirse en la declaración y que no está recogido en las operaciones clasificadas del libro. Conserva su fuente y no debe duplicar un hecho ya incluido.

**Rectificación del 349:** cambio documentado de una operación declarada en un período anterior. Conserva los datos y la base anteriores junto a los datos y la nueva base. La base rectificada es el importe corregido, no la diferencia entre ambos.

**Devengo del 349:** mes en que la operación debe declararse, acreditado con la factura, transporte o contrato. No se deduce automáticamente de la fecha del IVA usada para deducir el gasto en el LROE. La exportación del 349 es un borrador, no una presentación verificada.

**Expediente de envío:** carpeta de `originales/lroe/envios/` con la petición XML validada, su ficha y un fichero fechado por cada hecho posterior: cada envío a pruebas o al real con la respuesta del servicio, su verificación y la retirada. Nada de la carpeta se modifica; su estado se deduce de los hechos. Nace preparado y queda enviado, parcial, rechazado, sin respuesta (el envío real empezó y no quedó su respuesta) o retirado; al real va una sola vez y solo tras un ensayo en pruebas correcto de la misma petición. _Evitar_: llamar envío a la sincronización, que solo consulta.

**Producto:** Kuestor, el software distribuible: código, esquema de datos y panel, sin datos de nadie dentro.

**Instancia:** los datos de un despliegue del producto: originales, decisiones del titular y derivados de uno o más obligados. Este repositorio es la primera instancia.

**Obligado:** la persona o entidad con obligaciones fiscales cuyos datos se gestionan; se identifica por NIF y territorio. Toda fila de datos pertenece a uno. _Evitar_: usuario, que es quien entra al sistema.

**Usuario:** la identidad que entra al sistema y tiene pertenencia a uno o más obligados con un rol. Solo el rol titular acciona envíos y presentaciones.

**Original:** fichero conservado tal como llegó, identificado por su huella SHA-256. Es irreemplazable; nunca se modifica ni se borra.

**Decisión del titular:** dato que una persona afirmó, marcó o configuró y que no se puede recomputar: perfil, confirmación, tratamiento, regla recurrente, catálogo manual, estado de un expediente.

**Derivado:** dato que el producto calcula a partir de originales y decisiones del titular y puede regenerar en cualquier momento. _Evitar_: tratarlo como fuente.

**Copia de seguridad:** fichero cifrado con una contraseña que lleva una instancia entera (originales, decisiones del titular, derivados, usuarios y secretos) y se restaura en cualquier instalación vacía del producto, con servidor o de escritorio. No lleva sesiones. _Evitar_: exportación, que es lo que se baja de la sede del LROE.

**Programa:** código que un agente escribe y Kuestor ejecuta para pedir datos de los obligados del usuario y calcular con ellos. Solo lee: no cambia el archivo ni presenta nada. Kuestor no guarda el programa ni su resultado, que es un cálculo del agente y no un derivado ni una fuente. _Evitar_: consulta, que es la del LROE; informe.

**Colección:** conjunto de datos de un obligado, de todos sus ejercicios y con forma estable, que un programa pide entero: ingresos, gastos, bienes, declaraciones presentadas, expedientes, vencimientos, perfil, IVA recompuesto y documentos. Es un derivado.

**Biblioteca de cálculo:** funciones que Kuestor ofrece a un programa para calcular con las mismas reglas que el producto: importes y sus redondeos, plazos y el 303 y el 390 según el libro. Lo que no cubre, como el IRPF, lo calcula el agente con su criterio y tiene que decirlo.

**Interpretación de un documento:** texto que un agente escribe sobre lo que contiene un original, ligado a su huella, con quién lo escribió y cuándo. Hay una por documento y se puede reescribir. No es una fuente ni acredita nada: sirve para encontrar y entender sin volver a leer el documento. Kuestor la guarda pero nunca la escribe. _Evitar_: resumen oficial, extracción, que es la que hace Kuestor de las casillas de una declaración.

**Manual:** instrucciones de una tarea que Kuestor ofrece a los agentes como skill por MCP: qué herramientas usar, en qué orden y qué trampas evitar. Va con cada versión del producto, igual para todos los obligados, y nunca lleva datos de ninguno. Cada rol recibe los de lo que puede hacer. _Evitar_: guía, que es la documentación para personas de `docs/`.

**Anotación hipotética:** ingreso o gasto que un programa añade al libro solo para calcular qué pasaría. No existe en el LROE ni se guarda, y lo que sale de ella es un cálculo propuesto.

**Posible intracomunitaria:** gasto con factura cuyo país o identificador del proveedor invita a revisar su tratamiento, pero que no consta como adquisición intracomunitaria en el libro. El indicio no acredita el origen del transporte, el establecimiento prestador ni una obligación de declarar. No se suma al 349 hasta resolver su calificación.

**Retención practicada:** hecho de pago en el que el obligado, como retenedor, descuenta una cantidad a cuenta del IRPF del perceptor y la ingresa en Hacienda. Se registra con perceptor, clave y subclave, fecha e importe satisfechos, retención o ingreso a cuenta y fuente. Nace al satisfacer la renta, no al recibir la factura. Es lo que declaran el 110 por trimestre y el 190 por ejercicio. _Evitar_: retención soportada, que es la que sufre el obligado en sus propias facturas emitidas.

**Retención de la factura:** tipo, subclave e importe de retención que consigna la factura de un profesional, con la comunicación firmada cuando se le aplica el tipo reducido por inicio de actividad. Es la referencia de los pagos de esa factura; cada pago es una retención practicada. _Evitar_: tomarla como la retención del trimestre, que sale de los pagos.

**Perceptor:** persona que recibe una renta sujeta a retención del obligado: un profesional que factura con retención o un trabajador por cuenta ajena. Se identifica por NIF y se clasifica por clave y subclave del 190; una misma persona con dos claves son dos apuntes. Los datos personales que el 190 exige por perceptor se capturan con su fuente; Kuestor no gestiona nóminas.

**Comprobación VIES:** respuesta fechada sobre la validez de un NIF-IVA en el momento de consulta. Un resultado negativo y una consulta no disponible son hechos distintos. No acredita la situación histórica ni determina el tratamiento fiscal de una factura.

**Revisión ROI del período:** conclusión documentada por una persona sobre la situación censal del obligado en un período, con fecha de comprobación y fuente que recoja las fechas de efecto y cambios relevantes. Se distingue de la solicitud de alta, del perfil actual y de la comprobación VIES; ninguno sustituye automáticamente a los demás.
