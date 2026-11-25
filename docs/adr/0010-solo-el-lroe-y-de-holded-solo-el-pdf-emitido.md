---
status: accepted
fecha: 2026-10-23
---

# Kuestor sincroniza solo con el LROE; de Holded solo baja el PDF de las facturas emitidas

Hasta el 23/10/2026 la importación bajaba de Holded las compras, los ingresos, el cuadro de cuentas, los contactos y el libro diario, y los comparaba con el LROE. Holded, además, anotaba las compras en el LROE. Ese día el titular desactiva ese envío: el 2.1 lo lleva Kuestor. Holded sigue emitiendo las facturas con TicketBAI (ADR 0005), y esas facturas llegan solas al subcapítulo 1.1. La consulta del 1.1 trae el cliente, la serie y el número, la fecha y la hora, la descripción, los importes, el desglose del IVA y la firma TicketBAI. No trae las líneas de la factura ni el PDF: Hacienda no recibe el PDF.

Decidimos que el LROE es la única fuente de datos que se sincroniza. De Holded solo se baja, en solo lectura, el PDF de cada factura y abono emitidos. Cada PDF se guarda como original en `originales/holded/adjuntos/ingreso/`, con su fila en `inventarios/adjuntos-holded.json` (id de Holded, número y cliente). Las facturas recibidas entran por Kuestor: su PDF se sube como original y su alta en el LROE se prepara desde el panel, con un expediente que acciona el titular.

## Alternativas descartadas

- Cortar Holded del todo y subir cada mes el PDF del correo enviado al cliente. Hay que conservar copia de las facturas emitidas, y depender de acordarse cada mes es frágil.
- Rehacer el PDF con los datos del LROE. Sin las líneas no es la factura que se emitió.

## Consecuencias

- La importación ya no baja compras, ingresos, cuadro, contactos ni diario. La última bajada, la del 22/10/2026, queda como original. Las vistas que salen de ella (diario, mayor, contactos y la conciliación con Holded) no reciben datos nuevos.
- Lo anotado en el LROE después de esa bajada no tiene registro de Holded con que compararse. La conciliación debe limitarse a lo anterior para que la cola no se llene de «solo en el LROE».
- La sincronización sin intervención del ADR 0006 se reduce a los PDF. Refrescar los datos es consultar el LROE con la contraseña del certificado.
- Las compras ya no tienen buzón en Holded. Kuestor necesita su propia entrada de facturas recibidas.
- Cada PDF emitido se enlaza con su anotación del 1.1 por serie y número.
- Si el titular deja Holded, antes de cerrar la cuenta se hace una última bajada de los PDF.
- `holdedapi.Sincronizar` y los lectores de esos originales se retiran cuando se retiren las vistas que los usan.
- El mismo 23/10/2026 el titular decide retirar también esas vistas y todo el código de Holded salvo la bajada del PDF. Antes, cada factura PDF se enlaza con su anotación del LROE, porque hasta entonces solo se abría desde el registro de Holded.
- Hecho el 23/10/2026: fuera la conciliación con Holded, sus vistas (diario, mayor, contactos, cuadro y registros), su lectura de exportaciones y su API salvo la bajada del PDF de las emitidas. Una importación solo lleva exportaciones del LROE; las de Holded de importaciones anteriores siguen en el inventario y en las fuentes como exportaciones anteriores. Lo extraído de ellas en `extracciones/holded/` queda en el árbol sin que nada lo lea.
