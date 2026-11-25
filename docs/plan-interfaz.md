# R17 · Hitos de claridad de interfaz

Plan de trabajo del 25/10/2026. UI-01–UI-04 integrados juntos en el PR #12. El titular da por terminada la fase de interfaz por ahora; UI-05 queda aplazado, sin afirmar que toda su aceptación se haya ejecutado. Los criterios siguientes se conservan para cuando se retome: encontrar las tareas sin conocer fiscalidad y consultar los datos actuales sin que la comparación con lo comunicado domine todas las pantallas. La capacidad de inspeccionar cifras, discrepancias, documentos y procedencia se conserva. El orden de trabajo vigente está en el [roadmap](roadmap.md).

## Límites de esta fase

La emisión y TicketBAI siguen en Holded. IRPF es un hito independiente aplazado; BILA mantiene su situación pendiente. Este plan reorganiza la experiencia de las capacidades existentes. No cambia los cálculos fiscales, elimina comprobaciones ni implica adoptar event sourcing en toda la aplicación.

«Actual en Kuestor» debe indicar la procedencia y distinguir los cambios pendientes de comunicar. «Anotado en el LROE» y «Presentado en una declaración» son hechos distintos: cada comparación debe identificar su referencia y fecha. Se evita llamar «real» a una propuesta local o a una lectura no comprobada.

## UI-01 · Encontrar cada cosa

**Entrega:** navegación estable por tareas: Inicio, Facturas y gastos, Impuestos, Revisiones, Documentos y acceso directo a Configuración. Los nombres fiscales aparecen junto a una explicación reconocible: «IVA · Modelo 303», «Corregir factura registrada». El perfil deja de requerir tres niveles de pestañas. Se mantienen el buscador y las rutas antiguas mediante enlaces compatibles.

**Cierre:** desde cualquier pantalla se puede localizar una factura, un impuesto y el perfil sin conocer capítulos del LROE; volver conserva ejercicio, período y filtros pertinentes. El menú y los controles de conexión no desplazan el contenido principal fuera de la primera pantalla móvil.

### Navegación entregada

| Entrada | Dónde encontrar las funciones |
| --- | --- |
| Inicio | Agenda y resumen del ejercicio |
| Facturas y gastos | Consultar: anotaciones del libro, resumen por mes, clientes y proveedores. Mantener el libro: añadir o corregir facturas, gastos sin factura y bienes. Seguimiento: envíos a Hacienda. |
| Impuestos | IVA (303/390), intracomunitarias (349) y expedientes |
| Revisiones | Pendientes de revisar y cambios al actualizar |
| Documentos | Declaraciones y justificantes, archivo de documentos, datos y fuentes, subida de documentos |
| Configuración | Perfil, obligaciones y calendarios; conexiones y actualización; antecedentes fiscales |

El menú conserva el buscador y el ejercicio. En móvil se despliega con «Menú» y se cierra al navegar o con Escape. «Actualizar datos» abre las conexiones. Las funciones de sincronización, certificado e importación mantienen sus comprobaciones y permisos.

Los enlaces de `declaraciones/situacion/perfil` redirigen a `configuracion/perfil`; los demás de `situacion` a `configuracion/antecedentes`; `declaraciones/documentos` a `archivo/declaraciones`, conservando ejercicio y elemento. El resto de identificadores de ruta no cambia. El historial del navegador conserva cambios de página, sección y ejercicio; el período o elemento concreto sigue en la ruta, incluido el período elegido del 349. El período consultado del borrador oficial de IVA también se conserva por ejercicio durante la navegación. Los filtros de búsqueda del libro, declaraciones/justificantes y archivo de documentos se conservan al navegar durante la sesión del obligado. No son preferencias permanentes: recargar la aplicación o cambiar de obligado los reinicia.

UI-01 reorganiza los accesos; UI-02 completa la jerarquía y las revisiones. UI-03 y UI-04 reúnen las fichas de factura e impuesto.

## UI-02 · Consultar los datos sin ruido constante

**Entrega:** jerarquía común: datos actuales y su procedencia, estado de comunicación/presentación y siguiente acción. La comparación completa se abre expresamente; los avisos relevantes tienen un resumen visible. Las revisiones se presentan por asunto, agrupando solo diferencias cuya relación esté acreditada y conservando el detalle individual. Se distingue impacto en el resultado, diferencias de otros datos e impacto todavía desconocido.

El inicio deja de repetir contadores de los mismos problemas en varias tarjetas. Un resultado negativo no se pinta como error por su signo. «Resultado igual; dos casillas distintas» sustituye afirmaciones generales contradictorias. Revisar una diferencia registra una decisión y no convierte los datos en iguales. Los bloqueos y cálculos incompletos permanecen visibles; una fuente ausente o una consulta fallida nunca se presentan como cero incidencias.

**Cierre:** ante un resultado coincidente y dos casillas diferentes, el usuario puede explicar qué coincide, qué falta revisar y dónde ver los importes, sin recibir dos mensajes contradictorios. Al abrir la revisión puede consultar todas las diferencias y sus fuentes. El caso con resultado distinto y el caso con datos insuficientes mantienen su importancia visible.

### Criterio entregado

El resumen del IVA distingue resultado igual, resultado distinto y comparación pendiente. Los importes negativos son neutros. El cálculo incompleto conserva su aviso visible; la ausencia de un importe en el PDF no convierte por sí sola el cálculo en incompleto. La comparación de casillas, sus operaciones y fuentes se despliega expresamente. La liquidación anual del 390 muestra y enlaza cifras anuales, separadas del desglose trimestral.

El contador principal de Revisiones muestra asuntos agrupados; el número de comprobaciones individuales y los años incluidos permanecen visibles. Solo se agrupan casillas con una familia explícita que el motor identifica en las tablas del modelo: compras, gastos o inversión. Modelo, ejercicio, período, código, familia e impacto deben coincidir. Sin esa relación, cada elemento permanece independiente. Compartir familia no afirma una causa única y cada casilla conserva su tratamiento.

El contraste añade `impacto` y, cuando está acreditado, `grupo_comparacion`. Una casilla informativa discrepante tiene prioridad de revisión, no gravedad alta por defecto. Una casilla con importe calculado no nulo y sin importe extraído tiene clase `sin_dato`, declarado y diferencia numérica `null`, y el mensaje «comparación pendiente». Un cero explícito sí es comparable. Los ceros calculados sin importe extraído no crean avisos nuevos masivos ni prueban conformidad de la fuente. La ausencia de declaración o resultado sigue visible.

Los códigos, claves y huellas de las revisiones se conservan. Cambiar la presentación o el impacto no acepta revisiones, ni convierte una decisión previa en igualdad de cifras. Los cálculos y las clasificaciones fiscales permanecen; se corrige el criterio de contraste y de gravedad. [Diagnóstico y límites](comparacion-y-revisiones.md).

**Actualización del 25/10/2026 ([ADR 0013](adr/0013-decisiones-por-expediente.md)).** Las comparaciones pendientes y las diferencias de desglose ya no entran en Revisiones: cada declaración las resume en un aviso y se consultan en la comparación del IVA y en el expediente. Las decisiones sobre una declaración se toman cerrando su expediente; mientras el resultado según el libro no cambie, los avisos de su cálculo no piden decisión. El inicio y el libro leen de la revisión del servidor cuántas comprobaciones quedan por periodo, en lugar de deducirlo en el panel. La agrupación por familia sigue disponible para los avisos que la traigan.

**Dos capas en cada pantalla (25/10/2026).** Al abrir, cada pantalla responde qué toca y si está bien, en una frase y con el nombre llano de cada declaración («IVA del primer trimestre de 2026»); el código del modelo va al lado. Lo que ya se dio por bueno o se cerró no se pinta en rojo. Los filtros, la comparación casilla a casilla, los registros, los criterios y las acciones en bloque quedan en una segunda capa («Detalle», «Ver todo», «Ver cifras y detalle») que el navegador recuerda. Inicio, Revisiones, IVA y Expedientes siguen este criterio; las pantallas nuevas también.

## UI-03 · Una ficha para cada factura o gasto

**Entrega:** una ficha reúne documento, datos actuales, tratamiento fiscal explicado, estado en LROE y actuaciones disponibles. Conserva acceso al historial, versiones comunicadas y expediente de envío. La acción depende del estado: completar, preparar alta, corregir o revisar resultado. Los gastos sin factura y los bienes mantienen sus capacidades específicas con entradas reconocibles.

**Cierre:** buscar una factura, consultar el PDF, entender el IVA deducible, guardar un ajuste y llegar a su envío se completa con contexto continuo. Se distingue guardado local, preparado, enviado y comprobado. El envío real sigue siendo una acción explícita del titular.

### Ficha de factura entregada

Libro, búsqueda y operaciones del IVA abren la misma ficha con el ejercicio del libro, incluso cuando la expedición pertenece a otro año. PDF, datos de origen, tratamiento fiscal y ajuste conviven sin perder la edición al alternar pestañas. La edición exige una coincidencia unívoca en la consulta del 2.1; un fallo de recarga retira los datos obsoletos del editor. El historial se consulta expresamente y distingue resultados por factura, ensayos, retiradas, errores y falta de respuesta. Las entradas de alta, gastos sin factura y bienes conservan sus recorridos específicos. [Guía de fichas](fichas-facturas-impuestos.md).

## UI-04 · Una ficha para cada impuesto y período

**Entrega:** «IVA · julio–septiembre 2026 (Modelo 303)» reúne Resumen, Cálculo, Lo presentado e Historial. El resumen explica importe, estado y próximo paso; el cálculo conserva tabla completa, desglose y acceso a operaciones; lo presentado conserva cifras y documentos de cada versión. La estructura se adapta al 390 y 349 sin inventar equivalencias entre sus datos.

**Cierre:** el usuario encuentra el resultado actual, explica de qué operaciones procede, consulta lo presentado y su justificante, y reconoce si quedan actuaciones pendientes desde el mismo espacio. Cambiar el libro no altera visualmente una versión presentada ni mezcla sus cifras con las actuales.

### Ficha de impuesto entregada

La ruta existente de expedientes reúne Resumen, Cálculo, Lo presentado e Historial. El cálculo conserva el contexto de 303 trimestral, 390 anual o 349; los demás modelos indican los límites de las capacidades disponibles. Los apartados se cargan al consultarlos y mantienen formularios y versión seleccionada al volver. La versión vigente no se sustituye visualmente por una corrección pendiente más reciente. Documentos legados y versiones preparadas en Kuestor mantienen su procedencia separada. [Guía de fichas](fichas-facturas-impuestos.md).

## UI-05 · Aceptación de los recorridos

**Entrega:** comprobar los recorridos anteriores con datos sintéticos representativos, primero en escritorio y también a ancho móvil y con teclado. Revisar etiquetas, foco, tablas, paneles de detalle, errores, borradores y navegación de vuelta. Las explicaciones esenciales son visibles; los términos especializados tienen ayuda contextual breve. Se prueban las regresiones de comportamiento que el cambio de interfaz introduzca, sin añadir pruebas repetitivas.

**Cierre:** completar cinco tareas sin instrucciones externas: localizar y corregir una factura; entender el resultado del IVA; investigar una diferencia; encontrar una presentación y su justificante; cambiar una obligación. En cada una debe quedar claro qué se modificó localmente y qué se comunicó. Sin campos tapados, controles inaccesibles ni pérdida de datos al navegar.

## Orden y puntos de comprobación

UI-01 → UI-02 → UI-03 → UI-04 → UI-05. Cada hito se revisa con un recorrido observable antes de extender el patrón al siguiente; la comprobación de escritorio, móvil y teclado acompaña también a cada entrega. UI-01 y UI-02 aportan primero orientación y menos ruido. La aceptación del titular determina si la propuesta resulta comprensible; las pruebas automáticas no sustituyen esa observación.

La exploración previa observó navegación con ocho subpestañas en Libro, perfil anidado, etiquetas técnicas, importes negativos en rojo y mensajes que mezclan igualdad del resultado con igualdad de casillas. Las capturas inspeccionadas procedían de fixtures aisladas, no de la instancia personal. UI-01–UI-04 están implementados en el mismo PR #12; UI-05 mantiene la aceptación global pendiente.
