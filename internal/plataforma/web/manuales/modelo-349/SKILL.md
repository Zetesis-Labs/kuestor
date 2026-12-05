---
name: modelo-349
description: El modelo 349 de operaciones intracomunitarias en Kuestor. Revisar las operaciones candidatas que salen del libro, clasificarlas, comprobar los NIF-IVA en VIES y bajar el fichero para la sede. Úsalo para cualquier tarea sobre el 349 o sobre compras y ventas a otros países de la Unión Europea.
metadata:
  rol: colaborador
---

# Modelo 349

El 349 declara las operaciones intracomunitarias de un periodo. Kuestor saca las candidatas del libro y guarda las decisiones; el fichero que genera es un borrador, no una presentación.

## Leer el periodo

«modelo349» con `ejercicio` y `periodo` da las operaciones candidatas que salen del libro, las clasificaciones confirmadas, la declaración calculada, las incidencias y avisos que bloquean, las comprobaciones VIES guardadas y las dos huellas (`huella_libro` y `huella_revision`) que hay que reenviar al guardar. Es grande: usa `campo` (`borrador.avisos`, `borrador.candidatos`, `incidencias_modelo`, `clasificaciones`).

Para ver de dónde salen las candidatas, en «calcular»: las facturas emitidas y recibidas con `cliente.pais` o `proveedor.pais` de la Unión Europea y su `claves` de régimen (por ejemplo, `09` adquisición intracomunitaria en un gasto).

## Decidir y guardar

«modelo349_guardar» guarda la clasificación de cada operación, los datos del modelo, el contacto y la revisión del ROI, con las dos huellas leídas, y devuelve la vista recalculada. Los datos incompletos se pueden guardar: los bloqueos solo impiden generar el fichero.

## Comprobar en VIES

«modelo349_comprobar_vies» consulta si un NIF-IVA es válido hoy, del declarante o de un operador del periodo, y guarda la respuesta fechada como evidencia. Cambia `huella_revision`: vuelve a leer «modelo349» antes de guardar.

## Bajar el fichero

«modelo349_pedir_descarga» da una dirección de un solo uso para bajar lo guardado en `txt` (soporte, en ISO-8859-1), `json`, `349` (telemático) o `pdf` (impreso borrador, si la plantilla está instalada). Los argumentos tienen que reproducir exactamente lo guardado, con las huellas actuales: si difieren, guarda antes.

## Lo que hace el titular

La presentación en la sede es del titular. Después, el expediente del 349 se sigue como el de cualquier declaración: subir la declaración y el justificante, registrar la presentación y cerrar (mira el manual del IVA en Bizkaia, sección «Después de presentar»).
