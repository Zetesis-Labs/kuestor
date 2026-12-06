---
name: calificar-gastos
description: Criterio fiscal de Bizkaia para calificar un gasto en el LROE con Kuestor. Qué IVA se deduce, cómo se anotan las compras a proveedores de la Unión Europea, de fuera y las importaciones, qué es bien afecto o de inversión, qué concepto lleva, qué va al 2.1 y qué al 2.2, qué fecha decide el libro y el trimestre, y cómo se anota una rectificativa recibida. Úsalo antes de anotar, ajustar o revisar una factura recibida o un gasto.
---

# Calificar un gasto

Calificar es decidir, línea a línea, cómo va un gasto al LROE: tipo de factura, clave de régimen, si hay inversión del sujeto pasivo, bien afecto o concepto, cuota soportada y deducible, y gasto en el IRPF. Kuestor rechaza lo que Batuz rechazaría, pero no sabe si un IVA es deducible: eso es criterio fiscal, y este manual lo resume para Bizkaia (Norma Foral del IVA 7/1994, validaciones del LROE y manual del modelo 140 de Batuz).

Una calificación está hecha cuando cada valor tiene su fuente: el documento, una anotación anterior del mismo proveedor o la respuesta del titular. Lo que el documento no resuelve lo decide el titular: hazle la pregunta concreta (sección 10) y deja su respuesta en la `nota`. Lo que propongas por criterio tuyo, dilo como tal.

## 1. Parte del precedente

Busca cómo se calificó lo último del mismo proveedor: «lroe_facturas_anotadas» del ejercicio con `campo` `facturas` y `contiene` el NIF, o las `lineas` de sus gastos en `kuestor.gastos()`. Un precedente es un punto de partida, no una fuente: si la factura nueva es de otra cosa, de otro importe o de otro tipo, vuelve a calificarla con este manual.

## 2. ¿2.1 o 2.2?

- **2.1, gastos con factura:** todo lo que tiene factura, factura simplificada o justificante con derecho a deducir, aunque no lleve IVA (una operación exenta o no sujeta va con su base y sin cuota). También el seguro o la comisión bancaria cuando el banco o la aseguradora emiten factura.
- **2.2, gastos sin factura:** lo que no tiene factura. La cuota de autónomos (`64201`) y la de los empleados (`64202`), los sueldos (`640`), los tributos y tasas (`631`), las comisiones cargadas en el extracto (`626`) y las primas con recibo (`625`). No lleva IVA, y su importe nunca es 0: una devolución, como la de una regularización de la cuota de autónomos, va en negativo con el mismo concepto y en el libro del año en que se cobra.
- Un bien afecto va al 2.1 con su factura y al 3.1 con su alta (sección 6); no se repite en el 2.2.
- Las multas y sanciones no son gasto de la actividad: no se anotan.

## 3. Fechas: qué libro y qué trimestre

- `fecha_recepcion` es el día en que el titular tiene la factura en su poder: decide el libro (su año es el `ejercicio`) y desde cuándo se deduce. Nunca es anterior a la expedición. Necesita una evidencia (el correo, la descarga del portal del proveedor); si no la hay, pregunta.
- `fecha_operacion`, cuando no coincide con la expedición. Decide el año del gasto en el IRPF: una factura de diciembre recibida en enero va al libro del año nuevo y cuenta para el IRPF del año de la operación. Ponla siempre que la conozcas.
- El IVA deducible va al trimestre de la recepción, o al de la operación si es posterior.
- **Plazo para anotar:** como máximo el 25 de abril, el 25 de julio, el 25 de octubre y el 31 de enero para las operaciones de cada trimestre, y siempre antes de liquidar el IVA del periodo; quien está en el Registro de devolución mensual tiene cuatro días. Lo que llega tarde se anota igual, y el retraso es sancionable: díselo al titular.

## 4. Tipo de factura y clave de régimen

- `F1` factura completa, con el NIF del titular. `F2` simplificada o ticket: **su IVA nunca es deducible** (`CuotaIVADeducible` 0). Antes de anotar un ticket con IVA, pregunta si el titular puede pedir factura completa: si llega antes de anotar el ticket, va como `F1`; si el ticket ya estaba anotado, la completa va como `F3` e identifica el ticket que sustituye.
- `F4` asiento resumen: facturas de un mismo proveedor recibidas el mismo día, de hasta 500 € cada una y 6.000 € en total, sin IVA. `F5` importación con DUA y `LC` su liquidación complementaria. `F6` otros justificantes, como una escritura sin factura.
- Claves de régimen: `01` general; `09` adquisición intracomunitaria de bienes o de servicios; `12` arrendamiento de local de negocio; `13` factura de una importación sin DUA. Las demás, en `kuestor.catalogo("OperacionTrascendenciaTributariaFacturaRecibida")`.
- Importes en euros, con punto y dos decimales. Una factura en otra moneda se convierte con el tipo de cambio vendedor del Banco de España vigente el día del devengo (artículo 79.Once de la Norma Foral del IVA), y la `nota` dice el cambio y su fuente; lo cargado en la tarjeta no es ese cambio.
- Una cuota se redondea al céntimo con las mitades hacia arriba: `calc.cuota(base, tipo)` en «calcular» da la de Hacienda.
- La retención de IRPF que figure en la factura de un profesional no se anota en el 2.1: el total es base más cuota.

## 5. Proveedores extranjeros e importaciones

| Caso | Cómo se anota |
| --- | --- |
| Empresa de otro país de la Unión Europea con NIF-IVA, factura sin IVA (bienes o servicios) | Clave `09`, `emisor_tipo_id` `02` y en `emisor_id` el NIF-IVA con su prefijo; `InversionSujetoPasivo` `N`. El titular autoliquida el IVA: `CuotaIVASoportada` es la base por el tipo español, `CuotaIVADeducible` la misma cuota si se deduce entera, y el total, base más cuota. En el 303 va a la vez a devengado (17 y 18) y a deducible (26). Además entra en el 349. |
| Empresa de fuera de la Unión Europea que presta un servicio (software, suscripciones, publicidad), factura sin IVA | `F1`, clave `01`, `InversionSujetoPasivo` `S`, emisor con `emisor_tipo_id` `04` (su identificación fiscal; `06` si no hay) y `emisor_pais`. Cuotas autoliquidadas como en la fila anterior. En el 303 va a 19 y 20 y a la 24. |
| Bienes importados | El DUA es el documento: `F5`, clave `01`, `InversionSujetoPasivo` `N`, el propio titular como emisor, la base de la casilla 47 del DUA y su IVA como cuota. Del transitario se anota solo su servicio; el IVA que adelanta como suplido va en el DUA. La factura del proveedor no hace falta; si se anota, va como `F6`, clave `13` y deducible 0. |
| Proveedor extranjero que cobró el IVA de su país (compra como consumidor final) | Ese IVA no es español y no se deduce en el 303: la base es el total pagado, las cuotas van a 0 y el gasto es el total. Antes, pregunta si el titular puede pedir una factura a su NIF-IVA: entonces es la primera fila (o la segunda) y lo cobrado de más se lo devuelve el proveedor. |

Una línea con `InversionSujetoPasivo` `S` nunca va con `F5` ni con `LC`, ni con las claves `02`, `03`, `05`, `08` o `13`. El NIF-IVA de un proveedor de la Unión Europea se comprueba en VIES desde el manual del 349.

## 6. Bienes: `I`, `R` o `N`

`BienAfectoIRPFYOIVA` dice si la línea es un bien que se usa en la actividad más de un ejercicio:

- `N`: gasto corriente. Lleva `Concepto` y su `ImporteGastoIRPF`.
- `R`: bien afecto que no es de inversión del IVA (un ordenador, un móvil, un mueble). Lleva `ReferenciaBien` y su alta en el 3.1, sin `Concepto` ni `ImporteGastoIRPF`: en el IRPF se amortiza.
- `I`: bien de inversión del IVA, el que además vale 3.005,06 € o más. Lleva `ReferenciaBien` y su alta en el 3.1 con la marca de inversión. Su IVA se regulariza durante cuatro años (nueve en inmuebles) si cambia la prorrata.

Todo bien afecto, `I` o `R`, necesita su alta en el 3.1 antes que la factura que lo cita: «lroe_preparar_bien» (manual de correcciones del LROE). Si algo barato es bien afecto o gasto lo decide el titular, no el importe.

`ReferenciaBien` también es obligatoria con `N` en los conceptos `621` (arrendamientos), `622` (reparaciones) y `680` a `682` (amortizaciones): el local o el vehículo alquilado se da de alta en el 3.1 con título alquiler. Está prohibida con `600` a `602`, `606` a `609`, `640`, `641`, `64201`, `64202`, `643`, `644` y `649`.

## 7. Qué IVA se deduce

Se deduce el IVA de lo que se usa en la actividad directa y exclusivamente, con factura completa y registrado en el libro. `CuotaIVADeducible` nunca pasa de `CuotaIVASoportada`, y lo que no se deduce es más gasto en el IRPF.

| Gasto | IVA deducible |
| --- | --- |
| Lo usado solo en la actividad, con `F1` | Entero |
| Ticket (`F2`) | 0 |
| Turismo, moto, y su combustible, peajes, aparcamiento y reparaciones | 50 % por presunción, con el vehículo dado de alta en el 3.1 (sin alta, 0); 100 % en vehículos mixtos de mercancías, transporte de viajeros, agentes comerciales y pocos más. Pregunta el uso |
| Comidas, regalos y atenciones a clientes o proveedores; cestas de Navidad | 0 |
| Viaje y hotel del titular por la actividad | Entero si es gasto de la actividad en el IRPF |
| Comida del titular sin cliente ni viaje | Sin regla expresa en Bizkaia: no lo des por deducible; pregunta, y sin respuesta, 0 con su nota |
| Lo usado también en lo privado (móvil, internet, luz de casa) | No inventes un porcentaje: pregunta, y sin respuesta, 0 con su nota |
| IVA de otro país | 0 (sección 5) |
| Con operaciones exentas que no dan derecho a deducir (sanidad, enseñanza, seguros, alquiler de vivienda) | Prorrata: la cuota por el porcentaje provisional del año. Kuestor no la calcula; el titular da el porcentaje |

## 8. Concepto y gasto en el IRPF

`Concepto` sale de `kuestor.catalogo("Concepto")`, que sigue las cuentas del Plan General de Contabilidad. Lo habitual en un autónomo, con el mismo criterio para todo el libro:

| Gasto | Concepto |
| --- | --- |
| Software, suscripciones, nube y alojamiento | `629` (o `621` si es el alquiler de una licencia) |
| Asesoría, abogado y otros profesionales | `623` |
| Electricidad, agua, teléfono e internet | `628` |
| Combustible y material de oficina que se consume | `602` |
| Peajes, viajes y formación del titular | `629` |
| Comidas, regalos y atenciones a clientes; publicidad | `627` |
| Alquiler del local y reparaciones | `621` y `622`, con `ReferenciaBien` |
| Seguros, servicios bancarios, tributos | `625`, `626`, `631` |
| Cuota de autónomos | `64201` |

El precedente del mismo proveedor manda sobre esta tabla, salvo que esté mal: cambiar el criterio de un gasto que se repite es una decisión del titular.

Kuestor no liquida el IRPF: `ImporteGastoIRPF` anota lo que el titular da por gasto de la actividad, normalmente la base más el IVA que no se deduce. Las atenciones a clientes, los regalos y los vehículos tienen en el IRPF de Bizkaia porcentajes y topes propios: pregunta la cifra al titular y no la calcules por tu cuenta. Una línea sin `Concepto` no lleva `ImporteGastoIRPF`.

## 9. Rectificativas recibidas

- `codigo`: `R1` error fundado en derecho o artículo 80 Uno, Dos y Seis (descuentos, devoluciones, operaciones que quedan sin efecto), `R2` concurso, `R3` créditos incobrables, `R4` el resto y `R5` la de una factura simplificada.
- `tipo` `I` (por diferencias): solo la diferencia, en negativo si baja. `tipo` `S` (por sustitución): los importes nuevos, y en `base_rectificada` y `cuota_rectificada` los de la factura sustituida.
- Lleva siempre `serie` e identifica las facturas que rectifica con su número y fecha de expedición.
- Es una anotación nueva: la factura original sigue en el libro. Su `fecha_recepcion` es el día en que llegó la rectificativa, y ahí se deduce lo que sube.
- Si baja un IVA que ya se dedujo en un periodo presentado, esa deducción hay que rectificarla: avisa al titular (manual del IVA en Bizkaia, «Corregir una declaración presentada»).

## 10. Qué preguntar al titular

Junta las dudas en un solo mensaje y pregunta solo lo que el documento no dice:

- Cuándo recibió la factura y dónde consta.
- Qué es y si lo usa solo en la actividad; si también en lo privado.
- En una comida o un regalo: para quién, el motivo y si es cliente, personal o él mismo.
- En un vehículo: qué vehículo es, si está dado de alta como bien y qué uso tiene.
- En un ticket o una factura con IVA extranjero: si puede pedir factura completa a su nombre o a su NIF-IVA.
- En una importación: el DUA.
- Si tiene operaciones exentas y aplica prorrata.
