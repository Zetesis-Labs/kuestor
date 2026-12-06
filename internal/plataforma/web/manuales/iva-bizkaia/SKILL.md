---
name: iva-bizkaia
description: El IVA de un autónomo de Bizkaia en Kuestor, el 303 trimestral y el 390 anual. Cómo se liquida cada periodo, cuándo se compensa o se devuelve, cómo comparar el libro con lo declarado, cómo llevar una declaración de la preparación al cierre y cómo corregir una ya presentada. Úsalo para cualquier pregunta o tarea sobre el 303, el 390, un saldo a favor o una complementaria.
---

# IVA en Bizkaia: 303 y 390

Kuestor prepara las cifras y deja constancia de lo presentado. Presentar en la sede, pagar y pedir el borrador oficial son del titular.

## Cómo se liquida

Para quien liquida por trimestres, que es el caso de un autónomo (volumen de operaciones del año anterior de hasta 6.010.121,04 €):

- El **303** se presenta en el 1T, el 2T y el 3T, del 1 al 25 del mes siguiente al trimestre.
- El **cuarto trimestre no tiene 303**: se liquida en el **390** del año, del 1 al 31 de enero. El 390 recoge el IVA del ejercicio entero y resta lo ingresado en los 303 (casilla 99), las devoluciones obtenidas o pedidas en el año (casilla 100) y lo pendiente de compensar de ejercicios anteriores (casilla 97). Su resultado, la casilla 110, es lo que se ingresa, se compensa o se pide devolver por el 4T.
- **Saldo a favor.** En un 303 se compensa en los periodos siguientes. Pedir la devolución en un 303 solo cabe a quien está inscrito en el Registro de devolución mensual (RDM); para los demás, la devolución del saldo a 31 de diciembre se pide en el 390. Un 390 cerrado acredita el saldo a compensar del ejercicio siguiente.
- **Plazos.** Un plazo que acaba en sábado, domingo o festivo pasa al siguiente día hábil: pide la fecha con `calc.plazo("303", año, "1T")` y `calc.plazo("390", año, "ANUAL")` en «calcular». Pedir el plazo del 303 del 4T falla a propósito y remite al 390.
- **Qué trimestre.** El de un ingreso lo decide su fecha de devengo; el de un gasto, la de deducción (`fecha_iva`): la recepción de la factura, o la operación si es posterior. Una rectificativa emitida va al trimestre de su propia fecha de expedición, no al de la factura que rectifica.

Lo que se sale de ese caso lo resuelve el titular: dile qué has visto y no fuerces el cálculo. Son la liquidación mensual (303 de enero a noviembre, y diciembre en el 390), el RDM (que presenta además el 303 de diciembre), la prorrata (con operaciones exentas que no dan derecho a deducir: Kuestor no la calcula y la opción es del titular), el régimen simplificado y el recargo de equivalencia. Cuando el libro trae operaciones que el cálculo no sabe llevar a su casilla, la preparación y `kuestor.iva()` lo marcan como incompleto con un aviso: trasládalo tal cual.

## Comparar el libro con lo declarado

Con «calcular»:

- `kuestor.iva({ejercicio})` recompone el IVA desde el libro por trimestre y año, con lo declarado al lado (`cifras.*.libro`, `declarado` y `cuadra`, con dos céntimos de margen). El 4T recompone la liquidación del 390 y `anual.resultado_390` es lo declarado.
- `kuestor.declaraciones({ejercicio, modelo: "303"})` da las declaraciones presentadas con sus casillas.
- Cada diferencia (`calculo_303.diferencias`, `calculo_390.diferencias`) lleva su clase: `difiere` (cambia lo que se declara), `redondeo`, `arrastre` (viene de un saldo de otro periodo), `desglose` (casillas informativas, con el mismo resultado: no cambia lo que se paga) o `sin_dato` (no se conoce lo declarado: la comparación está incompleta, no es una diferencia).

Sin «calcular», «iva_preparacion» da para un periodo la declaración calculada casilla a casilla y la simulación desde el libro con sus diferencias frente a lo declarado. «iva_borrador_oficial» da el borrador oficial que el titular ya recogió en la sede y su comparación con Kuestor; su `periodo` es `1T`, `2T`, `3T` o `AN` (el 390). Hacienda lo calcula con las anotaciones del LROE hasta el día anterior a pedirlo, y se puede pedir cualquier día del plazo salvo el último: si el libro tiene correcciones pendientes, que vayan al LROE antes.

## Preparar una declaración

Colaborador o titular:

1. «iva_preparacion» con `modelo` (`303` o `390`), `ejercicio` y `periodo` (`1T` a `3T`, o `ANUAL` en el 390). Trae los datos que no salen del libro (actividad, código postal, régimen, IBAN, resultado, casillas manuales), los errores y avisos, `exportable` y la `huella` para guardar.
2. «iva_preparacion_guardar» con esa `huella` y `datos` completo: lo que no reenvíes se borra, así que parte de lo leído y cambia solo lo necesario. Los campos son `codigo_postal`, `telefono`, `correo`, `actividad_tipo`, `actividad_epigrafe`, `actividad_descripcion`, `fecha_alta`, `regimen_general_revisado`, `fuente`, `resultado` (`compensar` o `devolver`; en un 303, `devolver` solo con RDM), `iban`, `sin_existencias` (390) y `manuales` (`casilla`, `importe`, `referencia`, `motivo`). La huella es común a todas las preparaciones: vuelve a leer tras cada guardado.
3. «expediente_detalle» del mismo modelo y periodo da su `huella_actual`.
4. «expediente_preparar_version» con esa `huella_actual` congela las cifras como versión. Si `exportable` era `true`, genera además el fichero para la sede, que se baja con «pedir_descarga_documento_expediente»; si no, la versión guarda solo las cifras y el titular las teclea en la sede o parte del borrador oficial. Si el cálculo cambió entre medias, se rechaza: vuelve al paso 3.

La preparación está hecha cuando la versión existe, sin errores, y le has dicho al titular el resultado, si sale a ingresar, a compensar o a devolver, y los avisos que quedan abiertos.

## Después de presentar

La presentación en la sede la hace el titular. Después:

1. «pedir_subida_documento_expediente» con el `version_id` y la `clase` (`declaracion`, `justificante`, `pago` o `resolucion`) da una dirección para subir el PDF con `curl -T` (hasta 20 MB). El documento queda en `versiones[].documentos[]` de la ficha con su `id`.
2. «expediente_registrar_presentacion» (solo el titular) vincula la declaración y el justificante a la versión. Kuestor relee los dos PDF y contrasta identidad, periodo, registro y cifras: queda `verificado` si todo cuadra, o `presentado_pendiente` con lo que falta.
3. «expediente_registrar_pago» (solo el titular): `pendiente`, `pagado` (con importe y fecha) o `no_procede`.
4. «expedientes_decidir» (solo el titular) cierra el expediente con una nota que explique por qué. El cierre queda desfasado si el libro cambia.

## Corregir una declaración presentada

El camino lo decide hacia dónde se mueve el resultado:

- **Sale más a ingresar, o menos a compensar o a devolver:** autoliquidación complementaria del mismo periodo. «expediente_preparar_version» con `corrige_version_id` (la versión vigente) la prepara.
- **Sale menos a ingresar, o más a compensar o a devolver:** una complementaria no cabe. El titular pide la rectificación de la autoliquidación por escrito en la sede y Hacienda resuelve. Prepárala con `corrige_version_id` y `requiere_resolucion`, y cuando llegue la resolución, «expediente_registrar_resolucion». Si lo que falta es IVA deducible, la norma también deja deducirlo en una declaración posterior dentro de los cuatro años (artículo 99.Tres de la Norma Foral del IVA), pero en el LROE la factura va siempre con su fecha de recepción real: esa vía la decide el titular.

Si la complementaria se presenta pasado el plazo y sin requerimiento, en Bizkaia lleva un recargo del 5 % de lo que se ingresa (del 0,5 % dentro de los tres días hábiles siguientes al fin del plazo), sin intereses si se ingresa en los seis meses siguientes, y una multa fija de 400 € (Norma Foral General Tributaria, artículos 26, 27 y 203). Dile al titular que existen y que cuanto antes se presente, mejor; el importe lo fija Hacienda.

Antes de preparar una corrección, mira si el titular ya decidió sobre esa diferencia: un expediente cerrado con su nota o un elemento `aceptada` en la cola son su decisión. Vuelve a planteársela solo si el resultado según el libro cambió desde entonces.
