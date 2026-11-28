---
status: accepted
fecha: 2026-10-25
---

# Trasladar una factura exige dos expedientes vinculados

El contrato oficial exige que el año de recepción coincida con el ejercicio de la cabecera. El sandbox rechaza M00 entre ejercicios con B4_2000108 y permite la misma identidad de factura en dos libros distintos. Por tanto una modificación aislada no traslada una factura. [Fuentes y ensayo](../investigacion/r02-cierre-operaciones.md).

Preparamos una semilla exclusiva de pruebas, una anulación AN0 del origen y un alta A00 del destino. Los dos expedientes de actuación se enlazan en sus fichas inmutables. El titular ejecuta primero AN0 y después A00; el alta real exige un origen anulado, acreditado por envío verificado o conciliación y por una consulta nueva. Antes de anular también se consulta que el destino esté libre y se comprueba que su alta está preparada e íntegra.

Se descarta A00 antes de AN0 porque produciría una duplicación temporal entre libros. El orden elegido puede dejar un intervalo sin anotación activa si falla el alta: la interfaz mantiene ambos expedientes y el destino pendiente. Un resultado incierto exige consulta, nunca repetición automática. La recuperación de una preparación interrumpida reutiliza las mismas rutas y peticiones; no reescribe hechos fiscales ni crea un segundo origen.

Los ajustes de importes o fechas dentro del mismo ejercicio siguen siendo M00. Los traslados conservan el documento y no cambian las declaraciones ya presentadas.
