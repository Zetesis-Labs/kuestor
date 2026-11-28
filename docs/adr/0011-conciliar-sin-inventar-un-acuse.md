---
status: accepted
fecha: 2026-10-25
---

# Una consulta coincidente no sustituye el acuse perdido

Un envío sin respuesta puede haber sido aceptado, y reenviarlo puede duplicar o repetir una operación. Conservamos el intento original sin respuesta y añadimos cada conciliación como un hecho inmutable con la petición identificada por su huella, las páginas consultadas, sus huellas y el resultado por registro.

Si todas las anotaciones coinciden, el expediente queda `confirmado_por_consulta`. No lo convertimos en `enviado` ni fabricamos un identificativo de presentación: otro envío podría haber producido el mismo estado del libro. Una consulta con diferencias mantiene `sin_respuesta`, aunque alguna anterior coincidiera. El reenvío permanece bloqueado en ambos casos; tampoco se interpreta un registro ausente como una anulación confirmada.

La consulta debe ser nueva, del mismo obligado, ejercicio, subcapítulo y entorno que el intento. Las páginas incompletas o ambiguas y las huellas alteradas impiden confirmar. Los hechos se conservan en PostgreSQL/S3 con el expediente existente, conforme al ADR 0009; no se sustituyen originales ni se necesita una migración.
