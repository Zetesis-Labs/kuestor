---
name: iva-bizkaia
description: El IVA de un autónomo de Bizkaia en Kuestor, el 303 trimestral y el 390 anual. Cómo se liquida cada trimestre, cómo comparar el libro con lo declarado y cómo llevar una declaración desde la preparación hasta la presentación, el pago y el cierre del expediente. Úsalo para cualquier pregunta o tarea sobre el 303 o el 390.
---

# IVA en Bizkaia: 303 y 390

## Cómo se liquida

- El **303** se presenta por trimestres, pero en Bizkaia solo el 1T, el 2T y el 3T.
- El **cuarto trimestre no tiene 303**: se liquida en el **390** del año. El 390 recoge el IVA de todo el ejercicio, resta lo ingresado en los 303 (casilla 99) y lo pendiente de compensar de ejercicios anteriores (casilla 97). Su resultado es la casilla 110: lo que se ingresa, se compensa o se pide devolver por el 4T.
- Un resultado negativo se compensa en el periodo siguiente o se pide devolver. Un 390 cerrado acredita el saldo a compensar del ejercicio siguiente.
- Plazos: `calc.plazo("303", año, "1T")` y `calc.plazo("390", año, "ANUAL")` en «calcular». Pedir el plazo de un 303 del 4T falla a propósito y remite al 390.
- En un ingreso el trimestre lo decide la fecha de devengo; en un gasto, la de deducción (`fecha_iva` en las colecciones).

Kuestor no presenta nada: prepara y deja constancia de lo que el titular presenta en la sede.

## Comparar el libro con lo declarado

Con «calcular»:

- `kuestor.iva({ejercicio})` recompone el IVA desde el libro por trimestre y año, con lo declarado al lado (`cifras.*.libro`, `declarado` y `cuadra`, con dos céntimos de margen). El 4T recompone la liquidación del 390 y `anual.resultado_390` es lo declarado.
- `kuestor.declaraciones({ejercicio, modelo: "303"})` da las declaraciones presentadas con sus casillas.
- Las diferencias (`calculo_303.diferencias`, `calculo_390.diferencias`) dicen su clase: `resultado`, `desglose`, `redondeo`, `arrastre` o `sin_dato`. Una diferencia de desglose con el mismo resultado no cambia lo que se paga.

Sin «calcular», «iva_preparacion» da para un periodo la declaración calculada casilla a casilla y la simulación desde el libro con sus diferencias frente a lo declarado. «iva_borrador_oficial» da el borrador oficial ya recogido y su comparación con Kuestor; pedirlo a la sede es del titular en el panel.

## Preparar una declaración

Colaborador o titular:

1. «iva_preparacion» con `modelo` (`303` o `390`), `ejercicio` y `periodo` (`1T` a `3T`, o `ANUAL` en el 390). Trae los datos que no salen del libro (actividad, código postal, régimen, IBAN, resultado, casillas manuales), los errores y avisos, si es exportable, y la `huella` para guardar.
2. «iva_preparacion_guardar» con esa `huella` y `datos`: `codigo_postal`, `telefono`, `correo`, `actividad_tipo`, `actividad_epigrafe`, `actividad_descripcion`, `fecha_alta`, `regimen_general_revisado`, `fuente`, `resultado` (`compensar` o `devolver`), `iban`, `sin_existencias` (390) y `manuales` (`casilla`, `importe`, `referencia`, `motivo`). La huella es común a todas las preparaciones: vuelve a leer tras cada guardado.
3. «expediente_detalle» del mismo modelo y periodo da su `huella_actual`.
4. «expediente_preparar_version» con esa `huella_actual` congela las cifras como versión y genera el fichero para la sede. Si el cálculo cambió entre medias, se rechaza. El fichero se baja con «pedir_descarga_documento_expediente».

## Después de presentar

La presentación en la sede la hace el titular. Después:

1. «pedir_subida_documento_expediente» con el `version_id` y la `clase` (`declaracion`, `justificante`, `pago` o `resolucion`) da una dirección para subir el PDF con `curl -T`. El documento queda en `versiones[].documentos[]` de la ficha con su `id`.
2. «expediente_registrar_presentacion» (solo el titular) vincula la declaración y el justificante a la versión. Kuestor relee los dos PDF y contrasta identidad, periodo, registro y cifras: queda verificada si todo cuadra, o presentada con pendientes si no.
3. «expediente_registrar_pago» (solo el titular): `pendiente`, `pagado` (con importe y fecha) o `no_procede`.
4. «expedientes_decidir» (solo el titular) cierra el expediente con una nota que explique por qué. El cierre queda desfasado si el libro cambia.

## Corregir una declaración presentada

«expediente_preparar_version» con `corrige_version_id` (la versión vigente) prepara la corrección; con `requiere_resolucion` si necesita resolución de la Administración, que se registra con «expediente_registrar_resolucion» cuando llegue.
