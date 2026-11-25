# Preparación de declaraciones IVA

La ficha del expediente permite revisar la preparación del 303/2026 en los
períodos `1T`, `2T` y `3T`, y del 390/2025 en `ANUAL`. Estos son los
ejercicios que acredita el módulo BILA fijado. Una simulación de otro año
conserva su ejercicio y las cifras calculadas. Puede guardarse sin fichero
telemático de un año distinto y verificarse después con documentación
presentada. La falta de formato para ese año no vuelve incompleto un cálculo
que ya era completo.

## Revisar antes de guardar una versión

1. Importar o sincronizar el LROE y revisar sus avisos. Las operaciones que el
   adaptador no puede representar dejan el cálculo incompleto y bloquean la
   exportación.
2. En la preparación del expediente, confirmar el régimen general, anotar la
   fuente de esa revisión, completar la actividad principal y la fecha de alta,
   el código postal y la opción para un resultado negativo. La identidad se
   obtiene del obligado activo, no del formulario. La cuenta se indica cuando
   corresponda a la modalidad de pago o devolución: una devolución sin IBAN
   no es exportable y un IBAN con dígitos de control erróneos tampoco (los
   espacios se ignoran). En el 390, si el ejercicio tiene cuota deducible, hay
   que informar las existencias (casillas 140 y 141 como ajuste manual) o
   marcar que no hay existencias, que las deja a cero; las dos cosas a la vez
   se rechazan.
3. Registrar cada corrección de importe como casilla manual con valor,
   referencia y motivo. Se conservan también los ceros expresos. Para el 390,
   el resultado de los 303 anteriores no acredita que se hayan ingresado o
   devuelto. La casilla 99 usa pagos confirmados en versiones vigentes cuando
   están completos; si no, requiere revisión manual con fuente. La casilla
   100 exige igualmente constancia o decisión manual documentada.
4. Guardar la preparación y revisar sus errores y avisos. El guardado usa una
   huella para detectar cambios simultáneos. Si la declaración es exportable,
   al preparar la versión del expediente se conservan el `.303` o `.390`, un
   intercambio JSON y un PDF de papel marcado como borrador.

La versión guarda la declaración completa, las decisiones y las fuentes usadas
para generar esos documentos. Cambiar después el libro o la preparación no
modifica los archivos ya guardados; el expediente indica cuándo los datos
actuales difieren. Una preparación insuficiente permite guardar una versión
incompleta, sin estos tres documentos. Un ejercicio fuera del catálogo también
carece de documentos generados, pero conserva el estado completo o incompleto
de su simulación y recibe un aviso específico.

Los ficheros generados llevan como sello electrónico el valor fijo
`KUESTORBORRADOR` en vez del que imprime el módulo oficial de Bizkaia; no se ha
comprobado qué valida Sede sobre ese campo, así que la aceptación del fichero
al importarlo sigue sin acreditar.

La interfaz cubre la preparación del régimen general descrita aquí. Los
paquetes Go contienen otras modalidades, familias de casillas y formatos que
todavía no se capturan desde esta ficha. Generar un fichero local tampoco
equivale a importarlo o presentarlo en Sede. La [cobertura por capa](investigacion/integracion-iva-cobertura.md)
y la [evidencia de los paquetes](plan-paquetes-iva.md) separan esos alcances.
