---
name: correcciones-lroe
description: Corregir lo ya anotado en el LROE de Bizkaia con Kuestor. Ajustar la calificación o los importes de facturas recibidas, anular, cambiar el importe de un gasto sin factura, mover una factura a otro ejercicio, operar en lote, dar de alta o modificar bienes del capítulo 3, y seguir los expedientes de envío. Úsalo cuando algo del libro esté mal o falte un bien.
metadata:
  rol: colaborador
---

# Correcciones del LROE

Toda corrección sigue el mismo camino: leer lo anotado con su `clave` y su `huella`, preparar un expediente, ensayarlo en pruebas y dejar el envío real al titular en el panel. Nada de esto escribe en Hacienda por sí solo. El criterio de cada campo (IVA deducible, bienes, concepto, fechas) está en el manual `calificar-gastos`.

Terminas cuando el expediente está preparado (y ensayado, si eres titular) y el titular sabe qué cambia, por qué, con qué fuente y si toca alguna declaración presentada.

## Antes de empezar

- Trae el libro al día con «lroe_sincronizar»: las claves y las huellas salen de la última consulta del LROE.
- La `huella` es la de la anotación tal como la leíste. Si el LROE cambia entre medias, la preparación se rechaza: vuelve a leer.
- Cada expediente lleva un `nombre` corto (minúsculas, cifras y guiones, hasta 46 caracteres) y, donde la herramienta la pide, una `nota` con el motivo documentado. Los ajustes de «lroe_ajustar_factura» llevan su nota cada uno.
- Preparar no envía nada: crea el expediente con su petición validada contra el esquema oficial y, cuando hace falta, una semilla que solo sirve para ensayar.
- Lo que el titular ya decidió se respeta: un ajuste suyo, un elemento `aceptada` de la cola o un expediente cerrado con su nota. Vuelve a planteárselo solo si el fondo cambió.

## ¿Toca una declaración presentada?

El 303 y el 390 salen del libro, pero corregir el libro no corrige una declaración ya presentada. Antes de preparar, mira con `kuestor.expedientes()` si el trimestre de la anotación (`fecha_iva`) ya está presentado o cerrado y calcula cuánto cambia su resultado: la diferencia de cuota deducible o devengada de las líneas que corriges. Si cambia, díselo al titular con la cifra antes de seguir:

- Si baja un IVA ya deducido (menos cuota deducible, una anulación, una base menor), hay que rectificar esa deducción con una complementaria del periodo.
- Si sube lo deducible, rectificar es una opción del titular, dentro de los cuatro años.
- Mover la recepción a otro trimestre o a otro ejercicio quita la deducción de un periodo y la pone en otro; cambiar la fecha de operación de una intracomunitaria o de una inversión del sujeto pasivo mueve además su devengo.

Cómo se corrige la declaración está en el manual del IVA en Bizkaia, «Corregir una declaración presentada».

## Qué operación elegir

1. ¿Cambia el emisor, la serie, el número o la fecha de expedición? Eso es la identidad de la anotación y no se modifica: si se anotó mal, se anula y se vuelve a dar de alta.
2. ¿Cambian importes, tipos, calificación, IVA deducible, gasto en el IRPF o las fechas de operación o de recepción dentro del mismo año? Es un ajuste, la vía normal.
3. ¿La recepción real fue en otro año? El libro es el del año de recepción, así que es un traslado. Solo con evidencia de la fecha real.
4. ¿Está anotada dos veces? Se anula una. Compara la identidad entera (emisor, serie, número y fecha de expedición), no solo el número: una factura y su rectificativa comparten número y las dos valen.
5. ¿Es un gasto sin factura? Se cambia su importe o se anula; su identidad (fecha, epígrafe, concepto y línea) no se modifica.

## Facturas recibidas ya anotadas (2.1)

1. «lroe_facturas_anotadas» del ejercicio da cada factura con su `clave` (`2.1|NIF|serie|número|fecha`), su `huella`, sus líneas y el ajuste decidido. Es grande: usa `campo` `facturas` con `contiene` (emisor o número) y `limite`.
2. «lroe_ajustar_factura» guarda lo que hay que cambiar: calificación (`Concepto`, `BienAfectoIRPFYOIVA`, `ReferenciaBien`, `Epigrafe`), IVA deducible, gasto en el IRPF, fechas (con nota y fuente) o, con `correccion`, los importes. Solo guarda la decisión, y la rechaza si Batuz la rechazaría.
3. «lroe_preparar_ajustes» convierte todos los ajustes pendientes del ejercicio en dos expedientes: `semilla`, que solo sirve para ensayar, y `modificacion`. Se ensayan en ese orden. No prepara nada si alguno no vale o cita un bien sin alta en el 3.1.

## Anular, cambiar el importe o mover

- «lroe_preparar_anulacion»: anula una factura del 2.1 o un gasto sin factura del 2.2 en vigor, por duplicada o errónea, con su `subcapitulo`, `clave` y `huella`.
- «lroe_preparar_modificacion_gasto»: cambia el importe de un gasto sin factura del 2.2 sin tocar su identidad. La `clave` y la `huella` salen de «lroe_gastos_sin_factura».
- «lroe_preparar_traslado»: mueve una factura recibida al libro de otro ejercicio con la anulación en el origen y el alta en el destino, enlazadas, y `fecha_recepcion_destino`. El alta del destino queda bloqueada hasta que el origen conste anulado.
- «lroe_preparar_lote»: la misma operación sobre varias anotaciones de un ejercicio en un solo expediente (`ajustes_2_1`, `anulacion_2_1`, `modificacion_2_2` con `importe` por fila o `anulacion_2_2`), de 1 a 1000. Todo o nada.

## Bienes (capítulo 3)

«lroe_bienes» del ejercicio da los bienes con sus campos y su `huella`, las facturas que los citan, qué campos admite cada subcapítulo (`3.1` alta, `3.2` mejora, `3.3` baja, `3.4` regularización) y qué operaciones se pueden hacer.

«lroe_preparar_bien» prepara:

- un alta (`A00`) con todos los `campos` y sin clave ni huella;
- una modificación (`M00`) con solo los campos que cambian (vacío borra), la `clave` y la `huella`;
- una anulación (`AN0`) sin campos, con la `clave` y la `huella`.

Todo bien afecto, `I` o `R`, necesita su alta en el 3.1 antes que la factura que lo cita, y también el local o el vehículo alquilado cuyo arrendamiento (`621`) o reparaciones (`622`) se anotan. Desde 2027, el alta de un bien de tipo `A`, `B` o `H` lleva `SubTipoBien`.

## Expedientes de envío

- «lroe_envios»: todos los expedientes con su carpeta, operación, estado (`preparado`, `enviado`, `parcial`, `rechazado`, `sin_respuesta`, `confirmado_por_consulta`, `retirado`) y el resultado de sus ensayos y de su envío real.
- «lroe_envio»: la ficha de uno, con sus registros, ensayos, envío real, conciliaciones y, si lo hay, el motivo que bloquea el envío real.
- «lroe_ensayar_envio» (solo el titular): ensaya en el entorno de pruebas de Batuz y verifica. Primero las semillas, en orden. No repitas un expediente con `ensayo_valido`: Batuz contestaría «Registro duplicado».
- «lroe_conciliar_envio» (solo el titular): para un envío real que Batuz no contestó, consulta el LROE y deja la evidencia, sin reenviar.
- «lroe_retirar»: deja fuera de uso un expediente que no fue al real, con el motivo. Un envío real no se retira.

## Lo que hace el titular

El envío real lo pulsa el titular en el panel, sobre un expediente con un ensayo correcto y verificado. Después, «lroe_sincronizar».
