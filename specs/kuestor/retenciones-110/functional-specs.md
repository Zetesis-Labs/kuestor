# Kuestor: retenciones practicadas y modelo 110/111

Estado: especificación funcional del 03/11/2026, con las decisiones del titular de ese día. Desarrolla la parte del 110 de R12 ([roadmap](../../../docs/roadmap.md)) y el recorrido 4 de la [especificación de BILA](../interoperabilidad-bila/functional-specs.md). La biblioteca `modelos/modelo110` está terminada en su alcance ([plan](../../../docs/plan-paquete110.md)); esto es su integración en el producto. Pendiente de implementar.

## Resumen

Un obligado que paga a profesionales o a trabajadores y les practica retención tiene que presentar cada trimestre el 110 (o cada mes el 111, si es gran empresa). Kuestor lleva el registro de esas retenciones con su fuente, calcula a partir de él las filas de trabajo y de profesionales del 110, deja teclear el resto de filas, y prepara el expediente de punta a punta como el del 303: versión preparada, fichero telemático y PDF, contraste del justificante y cierre.

Dentro de esta iniciativa: retenciones de facturas recibidas de profesionales (clave G) con sus pagos, percepciones del trabajo (clave A) tecleadas, las demás filas del 110 tecleadas en el expediente, y el expediente del 110/111. Fuera: el 190, el cálculo y la importación de nóminas, la presentación colectiva y el papel, y los perceptores no residentes.

El titular de la primera instancia no es retenedor hoy: el recorrido se acepta con datos sintéticos.

## Actores y roles

- **Titular:** registra retenciones, pagos y percepciones, prepara el 110, aporta lo presentado y cierra el expediente. Es el único que cierra o reabre.
- **Colaborador:** registra y prepara dentro de sus permisos; no cierra ni confirma presentaciones.
- **Lector:** consulta el registro, las versiones y los documentos; no modifica nada.
- **Profesional (perceptor):** emite la factura y, si se le aplica el tipo reducido por inicio de actividad, la comunicación firmada. No usa Kuestor.
- **Trabajador (perceptor):** recibe las percepciones del trabajo. No usa Kuestor.
- **Quien lleva las nóminas:** fuente de las percepciones del trabajo que el titular teclea. No usa Kuestor.
- **LROE:** fuente de las facturas recibidas (subcapítulo 2.1). No dice si una factura llevaba retención ni cuándo se pagó.
- **BILA y Sede de Bizkaia:** donde el titular presenta y obtiene el justificante. Kuestor no presenta.

## Objetivos y trabajos del usuario

1. Saber qué retenciones ha practicado en cada trimestre, a quién y con qué fuente.
2. Preparar el 110 del periodo sin rehacer cuentas: las filas de trabajo y profesionales salen del registro; las demás se teclean una vez.
3. Obtener el fichero telemático y el PDF listos para presentar en BILA o Sede.
4. Dejar constancia de lo presentado, comprobarlo contra lo preparado y cerrar el expediente.
5. Enterarse si registra retenciones en un trimestre sin tener dada de alta la obligación del 110.
6. Tener cada pago con su perceptor, clave y subclave, para que el 190 los recoja cuando llegue.

## Puntos de entrada y salida

- **Ficha de una factura recibida** (Libro): bloque «Retención y pagos».
- **Libro › Retenciones:** lo registrado por trimestre; alta de percepciones del trabajo.
- **Declaraciones › 110 o 111 del periodo:** expediente con las doce filas, la forma de pago, la versión preparada, los documentos, el contraste y el cierre.
- **Inicio y calendario:** el vencimiento del 110 aparece si el perfil tiene la obligación (ya existe).
- **Cola de trabajo:** avisos de este recorrido (obligación ausente, comunicación que falta, factura anulada con retención).
- **Salidas:** fichero telemático `.110` o `.111` (XML y ZIP) y PDF, generados con la biblioteca del 110. Kuestor nunca los envía.
- **Entradas de lo presentado:** el justificante en PDF y, si el titular lo tiene, el fichero telemático presentado, que Kuestor lee y compara con la versión.

## Recorridos

1. **Registrar la retención de una factura de un profesional.** Inicio: una factura recibida del 2.1 cuyo emisor tiene NIF español. Pasos: abrir la ficha → «Retención y pagos» → el perceptor sale del emisor (NIF y nombre, editables con fuente) → clave G y subclave → tipo de la factura (15 %, 7 % u otro) → Kuestor propone la retención sobre la base y el titular la confirma o la corrige → si el tipo reducido es por inicio de actividad, adjunta la comunicación firmada → guardar. Fin: la factura tiene su retención registrada; mientras no tenga pagos no hay retención practicada y no cuenta en ningún trimestre, y la ficha lo indica. Alternativas: cambiarla o quitarla mientras ninguna versión preparada la use; si ya la usa, el cambio no altera esa versión (ver reglas). Errores: emisor sin NIF español, retención mayor que la base o tipo sin subclave coherente: no se guarda y se dice por qué.
2. **Registrar los pagos de esa factura.** Cada pago es una retención practicada. Inicio: una factura con su retención registrada. Pasos: «Añadir pago» → fecha → importe íntegro que se satisface (propuesta: lo que queda por pagar) → retención practicada en ese pago (propuesta: la parte proporcional) → documento opcional → guardar. Fin: el pago imputa su íntegro y su retención al trimestre de su fecha. Puede haber varios pagos en trimestres distintos. Errores: la suma de íntegros supera la base o la de retenciones supera la de la factura: no se guarda.
3. **Teclear una percepción del trabajo.** Es una retención practicada. Inicio: Libro › Retenciones › «Añadir percepción del trabajo». Pasos: perceptor (NIF y nombre) → clave A → fecha de pago → importe íntegro → retención → fuente (nota o documento, por ejemplo la nómina o el resumen de la gestoría) → guardar. Fin: cuenta en el trimestre de su fecha. Kuestor no calcula el tipo ni la retención.
4. **Preparar el 110 del periodo.** Inicio: el expediente del 110 (o 111) de un periodo con la obligación vigente. Pasos: Kuestor calcula las filas de trabajo y de profesionales con lo registrado en el periodo, cada cifra enlazada a sus pagos → el titular teclea las demás filas que procedan, cada una con su fuente → elige la forma de pago (IBAN para domiciliar o carta de pago) y si es complementaria → guarda la versión preparada → genera el fichero telemático y el PDF. Fin: versión preparada con sus documentos. Errores: si la biblioteca rechaza la declaración, se muestran sus incidencias con el mensaje del módulo y no se generan documentos. Si el registro cambia después, la ficha avisa de que el cálculo actual difiere de la versión, sin reescribirla.
5. **Documentar y comprobar la presentación.** Inicio: el titular ha presentado en BILA o Sede. Pasos: aporta el justificante y, si lo tiene, el fichero telemático presentado → «Comprobar documentos» → Kuestor lee el fichero, solo si lo reconoce entero, y compara NIF, modelo, ejercicio, periodo y las doce filas con la versión; del justificante, registro y fecha. Fin: resultado en el historial del expediente; cada intento se conserva.
6. **Documentar una presentación hecha fuera de Kuestor.** Inicio: un 110 presentado directamente con BILA. Pasos: aportar el fichero telemático al expediente del periodo → Kuestor lo lee y muestra sus cifras frente al registro → el titular decide si lo da por bueno. Fin: la presentación queda documentada aunque no haya versión preparada en Kuestor.
7. **Cerrar el expediente.** Como en el 303 (ADR 0013 y 0014): el titular cierra con nota, lo que confirma la presentación; si el registro cambia después, el cierre queda desfasado.
8. **Avisar de una obligación ausente.** Inicio: se guarda un pago o una percepción en un periodo sin la obligación del 110 en el perfil. Fin: un elemento en la cola («hay retenciones en el 1T de 2027 y no consta la obligación del 110»); el titular da de alta la obligación en Situación fiscal o trata el aviso con nota.

## Reglas y restricciones funcionales

- **Trimestre:** lo decide la fecha de cada pago, no la de la factura (la retención nace al satisfacer la renta).
- **Perceptor profesional:** el emisor de la factura, con NIF español. Clave G; subclave 01 (general), 02 (recaudadores municipales, mediadores de seguros y delegados comerciales) o 03 (tipo reducido por inicio de actividad). Un perceptor no residente queda fuera.
- **Tipo y subclave:** el 15 % propone la subclave 01; el 7 % pide elegir 02 o 03; la 03 exige adjuntar la comunicación firmada del profesional. Sin ella la retención se guarda, pero queda un aviso en la cola y la versión del 110 que la use se marca incompleta.
- **Íntegro de un profesional:** la base de la factura, sin IVA. La retención propuesta es la base por el tipo, redondeada al céntimo; siempre editable.
- **Pagos:** la suma de íntegros no supera la base y la de retenciones no supera la retención de la factura. Cuando la factura queda pagada del todo, sus pagos suman exactamente la base y la retención.
- **Constancia del pago:** la fecha y el importe los afirma el titular; puede adjuntar un recibo o justificante. Kuestor no lee cuentas ni extractos bancarios.
- **Trabajo:** el titular teclea íntegro y retención; Kuestor no los calcula.
- **Filas calculadas:** contribuyentes es el número de perceptores distintos (por NIF) con algún pago en el periodo; cantidades abonadas, la suma de íntegros; retenciones, la suma de retenciones.
- **Filas tecleadas:** cada fila distinta de trabajo y profesionales lleva contribuyentes, cantidades abonadas, retenciones y una fuente.
- **Periodicidad:** 110 trimestral o 111 mensual según la obligación del perfil; la biblioteca exige que el 111 sea de gran empresa.
- **Periodo sin retenciones** (artículo 106.1 del Decreto Foral 47/2014, [nota](../../../docs/investigacion/110-trimestre-sin-retenciones.md)): si en el periodo se pagaron rentas sometidas a retención pero por su cuantía la retención fue cero, el 110 se presenta igualmente, a cero; si no se pagó ninguna renta sometida a retención, no se presenta. Por eso el registro admite retenciones practicadas de importe cero, y el expediente de un periodo sin ninguna retención practicada registrada dice que no procede presentar y el titular lo cierra con una nota.
- **Versiones:** una versión preparada conserva sus cifras y fuentes aunque cambien después el registro o el libro.
- **Documentos:** solo se generan si la biblioteca acepta la declaración; nunca se envían.
- **Lectura de lo presentado:** un fichero se acepta solo si Kuestor lo reconoce entero; si no, se dice por qué y no se toma ninguna cifra de él.
- **Factura anulada o modificada en el LROE** con retención o pagos registrados: aviso en la cola; el registro no se borra solo.
- **Importes:** en céntimos exactos.
- **Permisos:** el lector no escribe; solo el titular cierra o reabre.

## Conceptos de datos

- **Perceptor** ([glosario](../../../CONTEXT.md)): persona a la que el obligado paga y retiene, con NIF y nombre y su fuente. Con dos claves son dos apuntes.
- **Retención de la factura:** lo que consigna la factura de un profesional (tipo, subclave, base y retención, y la comunicación cuando procede). Es la referencia de sus pagos; por sí sola no va a ningún 110.
- **Retención practicada** ([glosario](../../../CONTEXT.md)): cada pago a un perceptor, con fecha, íntegro satisfecho, retención y fuente; uno o varios por factura de un profesional, y cada percepción del trabajo tecleada. Fija el trimestre. No es el estado de pago de una declaración.
- **Fila tecleada del 110:** concepto, contribuyentes, cantidades abonadas, retenciones y fuente, dentro de una versión preparada.
- **Expediente del 110:** el de cualquier declaración (versión preparada, documentos, contraste, cierre), con las doce filas, los totales, la deuda, la forma de pago y la marca de complementaria.

## Representación en la interfaz

Ficha de una factura recibida, bloque nuevo:

```
┌ Retención y pagos ─────────────────────────────────────────┐
│ Perceptor  12345678Z  PRUEBA GOMEZ ANA                      │
│ Clave G · Subclave [01 general ▾]   Tipo [15 % ▾]           │
│ Base 1.000,00 €   Retención [150,00] € (propuesta 150,00)   │
│ Pagos                                                       │
│   12/01/2027   íntegro 600,00   retención  90,00   1T 2027  │
│   03/04/2027   íntegro 400,00   retención  60,00   2T 2027  │
│ Pagado del todo                    [Añadir pago] [Guardar]  │
└─────────────────────────────────────────────────────────────┘
```

Libro › Retenciones, por trimestre:

```
Retenciones · [1T 2027 ▾]                [Añadir percepción del trabajo]
Perceptor            Clave  Pagos  Íntegro    Retención  Origen
PRUEBA GOMEZ ANA     G 01   1      600,00     90,00      Factura F-12
TRABAJADOR UNO       A      3      4.500,00   675,00     Nóminas enero-marzo
Total                        4      5.100,00   765,00
```

Declaraciones › 110 · 1T 2027:

```
Fila                         Contrib.  Abonadas   Retenciones  Origen
Rendimientos del trabajo     1         4.500,00   675,00       Registro (3 pagos)
Actividades profesionales    1         600,00     90,00        Registro (1 pago)
Premios                      0         0,00       0,00         —
…                                                              [Teclear]
Total                        2         5.100,00   765,00
A ingresar                                        765,00
Forma de pago  ( ) Domiciliación IBAN [________]  (•) Carta de pago
[Guardar versión preparada] [Generar fichero y PDF] [Comprobar documentos] [Cerrar]
```

## Límites y decisiones de alcance

- El 190, el certificado 10-T y los datos del perceptor que solo pide el 190 (provincia, cónyuge, discapacidad, descendientes…) son otra iniciativa.
- Sin cálculo de nóminas ni de tipos del trabajo. La importación de percepciones llega cuando haya un fichero real de quien lleve las nóminas.
- Sin presentación colectiva ni papel (aplazados el 03/11/2026).
- Sin perceptores no residentes: su retención va a otro modelo.
- Kuestor no presenta: genera el fichero y documenta lo presentado.
- Las filas distintas de trabajo y profesionales no tienen registro por perceptor; el 190 las pedirá como hechos cuando llegue.

## Preguntas y supuestos abiertos

- **Supuesto: el íntegro de un profesional es la base sin IVA.** A contrastar con la instrucción oficial del 190 antes de implementarlo.
- **Supuesto: los permisos son los del 303.** El colaborador prepara y genera documentos; solo el titular cierra.
- **Supuesto: la retención propuesta se redondea al céntimo, la mitad hacia arriba.** Es solo una propuesta; manda lo que diga la factura.
- **Supuesto: la biblioteca acepta un 110 con cantidades abonadas y retenciones a cero.** Se comprueba con un caso de laboratorio al implementarlo, junto al de una fila con retención y cantidades a cero que ya faltaba.
- **Pregunta: ¿qué hace el aviso de una factura anulada con retención?** Propuesta: aviso en la cola con la factura y sus pagos, y el titular decide si los quita.
