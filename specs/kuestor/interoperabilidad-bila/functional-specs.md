# Kuestor: modelos propios contrastados con BILA y Sede

Estado: alcance acordado y descubrimiento iniciado, 25/10/2026; separación de paquetes e integración confirmada el 26/10/2026. Paquete independiente 349/2026 completado y contrastado en PR #27; integración local 349 ampliada en el mismo PR; aceptación externa y demás modelos pendientes. Plan de entregas y aceptación: [R07](../../../docs/plan-bila.md).

## Resumen

La primera entrega es una biblioteca Go independiente por modelo; cada una prepara, valida, lee y genera sus propios datos/documentos sin depender de Kuestor. El 349 debe cubrir la funcionalidad completa de la versión/ejercicio elegidos, no solo A/I. La integración en el producto descrita a continuación es posterior y no forma parte del criterio de cierre de la biblioteca. [Decisión y límites](../../../docs/adr/0015-paquetes-de-modelos-independientes-de-kuestor.md), [contrato 349](../../../docs/plan-paquete349.md).

El titular prepara en Kuestor las declaraciones del alcance vigente de 349, 303, 390 y 110/190 para profesionales, obtiene la entrada que admite el canal oficial y revisa su resultado sin volver a transcribir todas las cifras. Kuestor incorpora directamente las capacidades de cálculo, validación y generación de los módulos acordados, contrastadas con BILA/Sede por modelo y ejercicio; no se limita a documentar cómo usar BILA. Parte del escritor 349, el cálculo IVA y los expedientes existentes.

La vía concreta y el tipo de documento de cada modelo se fijan tras comprobar el contrato oficial. El titular solicita expresamente ingeniería inversa de los módulos BILA del 303 y 390 también cuando exista documentación de importación en Sede, para descubrir capacidades útiles de cálculo, validación, datos y documentos. Encontrar un formato interno no equivale a poder presentarlo.

## Actores y roles

- Aplicación consumidora de la biblioteca: entrega los datos del modelo y recibe declaración, incidencias y artefactos; no necesita arrancar Kuestor.
- Titular: revisa datos y alcance, confirma la preparación, realiza los pasos oficiales y conserva su evidencia.
- Colaborador: prepara datos y documentos dentro de los permisos actuales. No adquiere autorización para presentar o confirmar por el titular.
- Lector: consulta las versiones, documentos y resultados permitidos; no modifica datos.
- BILA/Sede: herramientas externas de referencia, validación, importación y presentación según el modelo. Sus resultados se distinguen de las decisiones de Kuestor.

## Objetivos y trabajos del usuario

1. Saber si puede preparar un modelo/período con los datos y régimen admitidos.
2. Revisar qué se exportará y completar datos obligatorios que no procedan del libro.
3. Obtener un fichero/documento utilizable en el canal comprobado, con identidad y período correctos.
4. Entender un rechazo: dato afectado, origen y acción posible; conservar el intento.
5. Volver al expediente y encontrar lo preparado, lo validado y lo presentado, sin confundirlos.
6. Conocer qué capacidades de BILA para 303/390 faltan en Kuestor y decidir cuáles aportan valor a su actividad.

## Puntos de entrada y salida

- Interfaz pública independiente de cada modelo: entrada normalizada, preparación/cálculo, validación, lectura y generación de artefactos. Los siguientes puntos pertenecen a su integración posterior en Kuestor.

- Fichas actuales de 349 y expedientes 303/390; reutilizar la preparación de versiones.
- Retenciones de facturas recibidas de profesionales y expedientes 110/190, pendientes de implementar; los datos ausentes en el libro deben aportarse con fuente.
- Descarga del fichero o documento vinculado a la versión revisada.
- Paso externo por BILA/Sede, con instrucciones específicas del modelo y ejercicio.
- Incorporación de documentos y evidencias en el expediente existente. El laboratorio de desarrollo no se convierte en una pantalla adicional para el titular.

## Recorridos

1. **Preparar:** elegir modelo/ejercicio/período → revisar datos, límites y bloqueos → completar campos necesarios → guardar versión → generar su fichero/documento. Si falta un dato obligatorio o el caso queda fuera del alcance, explicar el bloqueo sin omitir operaciones.
2. **Contrastar:** tomar una versión preparada → importar en el canal comprobado → comprobar identidad, período y cifras → conservar resultado y versión del formato. Si hay discrepancias, volver al dato/cálculo/formato responsable; una nueva preparación conserva la anterior.
3. **Presentar y documentar:** titular revisa el formulario oficial y presenta → obtiene declaración y justificante → aporta ambos a R09. Una importación correcta no registra por sí misma presentación ni pago.
4. **Registrar pago y retención de un profesional:** (desarrollado en la [especificación de retenciones y 110](../retenciones-110/functional-specs.md)) abrir la factura recibida → reutilizar identidad e importes disponibles → confirmar fecha e importe pagado y retención practicada → completar la clasificación y datos del profesional ausentes → guardar con su fuente. Se admiten pagos parciales sin confundir pago neto, percepción íntegra y retención. Los mismos hechos alimentan el trimestre del 110 y el detalle anual del 190; no se vuelven a introducir en cada declaración.
5. **Repetir o actualizar:** recuperar la misma versión para obtener el artefacto conservado; si cambian datos o formato, generar otra preparación identificada. Nunca reemplazar el original anterior.

## Reglas y restricciones funcionales

- Compatibilidad declarada por modelo, ejercicio y versión de formato. Un caso aceptado no autoriza todas las operaciones del modelo.
- Preparar con los datos aceptados en una versión; evitar mezclar la exportación con un libro cambiado después.
- Ausencias, ceros, signos, monedas y redondeos tienen significado explícito; no rellenar campos desconocidos con cero para superar validaciones.
- Diferenciar «preparado», evidencia de importación en BILA, evidencia de importación en Sede y presentación documentada. La forma concreta de mostrar la evidencia se integra en el expediente, sin otra cola de alertas paralela.
- Exportar o abrir una pantalla no hace envíos fiscales. La confirmación de presentación y su contraste documental conservan las reglas actuales.
- El generador no fabrica justificantes oficiales. Si Kuestor emite un PDF previo, se identifica como preparación y se contrasta su contenido y disposición con la referencia que corresponda.
- Los modelos 110/190 comparten los hechos revisados de retención a profesionales y permiten contrastar el detalle anual con los períodos. Una factura emitida con retención no se convierte en una retención practicada a un proveedor. No se completan datos desconocidos ni se deduce la fecha de pago de la fecha de factura.
- Las pruebas locales usan datos sintéticos; un ensayo autenticado no inserta operaciones ficticias ni sobrescribe borradores reales existentes.

## Conceptos de datos

- **Contrato de exportación:** modelo/ejercicio, formato, canal y operaciones admitidas, con fuente y versión.
- **Preparación:** versión ya existente de las cifras y fuentes revisadas.
- **Artefacto preparado:** fichero o documento conservado que pertenece a esa versión.
- **Evidencia de interoperabilidad:** herramienta y versión, caso, fecha, entrada y resultado observado. Prueba un alcance concreto, no certifica toda la aplicación.

## Representación en la interfaz

En la factura recibida de un profesional: acción para registrar pago y retención, con datos disponibles precargados para confirmar. La clasificación y los datos del proveedor se reutilizan cuando sigan siendo aplicables; un cambio posterior no reescribe los hechos históricos. No requiere nóminas, conexión bancaria ni nuevas colas de alertas.

En el expediente: resumen de cifras y alcance → acción de preparar/descargar → instrucciones breves para el canal → documentos y resultado del contraste. Los formatos, posiciones y reglas técnicas quedan en el detalle consultable. Cuando un modelo todavía carezca de aceptación externa, no se etiqueta su salida como validada.

## Límites y decisiones de alcance

El paquete 349 incluye todas las claves, rectificaciones, modalidades y salidas aplicables del módulo original en la versión/ejercicio fijados. El adaptador de Kuestor incorpora diez claves, rectificaciones y sustitutivas con captura y documentos individuales por obligado; la matriz de capacidades y funciones de biblioteca no expuestas está en `docs/modelo349.md`. Los paquetes 303/390 buscan equivalencia con sus módulos de referencia para la versión/ejercicio elegidos; la integración actual de Kuestor conserva su matriz fiscal hasta que se amplíe por separado. Los nuevos datos necesarios se identificarán en el contrato del paquete. Se incluyen 110/190 exclusivamente para retenciones practicadas en facturas recibidas de profesionales. No se incluyen nóminas, empleados, infraestructura laboral, modelo 130, cálculo de renta personal, otros modelos de retenciones, emisión/TicketBAI, réplica de la plataforma BILA (interfaz Java, instalador y almacenamiento) ni presentación automática. El antiguo 140 anual de BILA queda fuera; esto no afecta al LROE vigente.

## Preguntas y supuestos abiertos

- **Decisión confirmada:** la funcionalidad acordada de los módulos se implementa en Kuestor; BILA sirve de referencia de contraste. Los pasos de importación/presentación dependen del canal comprobado.
- **Ejercicio inicial pendiente de inventario:** priorizar 2026 si existen formatos y módulos aplicables; 2025 puede servir como referencia de laboratorio, sin atribuirle compatibilidad 2026.
- **Contrato pendiente por modelo:** diseños vigentes, campos adicionales, formato de PDF y canales realmente disponibles.
- **Aceptación externa pendiente:** identificar un entorno de pruebas aplicable o el recorrido real controlado que permita comprobar importación sin presentar.
- **Decisión confirmada:** no se exige instalar BILA en el servidor para preparar las declaraciones de Kuestor.
