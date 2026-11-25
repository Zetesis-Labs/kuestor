# Consultar el resultado de un envío sin respuesta

En **Facturas y gastos → Seguimiento → Envíos a Hacienda**, un expediente cuyo envío perdió la respuesta muestra **Sin respuesta**. El titular puede pulsar **Consultar resultado** e introducir la contraseña del certificado. Esta acción consulta el subcapítulo y ejercicio del expediente; no repite su presentación.

- **Confirmado por consulta:** todas las anotaciones coinciden con la petición original. El acuse sigue ausente; la consulta no demuestra qué envío produjo ese estado.
- **Sin respuesta, con diferencias:** faltan anotaciones, difieren sus datos o no tienen el estado esperado. La ficha muestra cada diferencia. No se considera que un registro ausente haya sido rechazado o anulado.
- **Consulta fallida:** se muestra el error y no se registra una confirmación nueva. Puede repetirse la consulta cuando el servicio esté disponible.

La ficha conserva el historial con enlaces a las páginas XML. Es posible consultar de nuevo aunque una consulta anterior coincidiera. La última comparación determina el estado actual del expediente; el historial no se borra. El reenvío del mismo expediente permanece bloqueado, también después de reiniciar Kuestor. Si hay diferencias, deben revisarse antes de preparar cualquier actuación adicional.

Se soportan altas, modificaciones y anulaciones del 2.1, altas/modificaciones/anulaciones del 2.2 y altas del 3.1. Una anulación del 2.1 o del 2.2 se confirma solo si la consulta devuelve el registro como anulado. Esta acción actualiza la evidencia del expediente; la sincronización general del libro sigue disponible por separado.

El control comprueba obligado, ejercicio, subcapítulo, entorno, paginación, identidades duplicadas y huellas de petición y consultas. Un expediente antiguo sin huellas suficientes no se confirma automáticamente. La contraseña se usa en la petición y no se conserva; lectores y colaboradores pueden ver la evidencia, pero la consulta que resuelve el expediente está reservada al titular.

`POST /archivo/lroe/conciliar` recibe `carpeta` y `contrasena`. Devuelve estado, resumen y la última conciliación. El expediente conserva `conciliaciones` y `conciliacion`; la respuesta original y su eventual ausencia permanecen intactas. [Decisión de dominio](adr/0011-conciliar-sin-inventar-un-acuse.md).
