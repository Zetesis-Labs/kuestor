---
name: modelo-349
description: El modelo 349 de operaciones intracomunitarias en Bizkaia con Kuestor. Cuándo toca y con qué periodicidad, revisar y clasificar las operaciones candidatas que salen del libro, comprobar los NIF-IVA en VIES, preparar el fichero para la sede y corregir uno presentado. Úsalo para cualquier tarea sobre el 349 o sobre compras y ventas a empresas de otros países de la Unión Europea.
metadata:
  rol: colaborador
---

# Modelo 349

El 349 declara, por operador, las operaciones con empresarios de otros países de la Unión Europea: entregas de bienes (clave E), adquisiciones de bienes (A), servicios prestados (S) y servicios recibidos (I), entre otras. Kuestor saca las candidatas del libro y guarda las decisiones; el fichero que genera es un borrador, y presentarlo es del titular.

## Cuándo toca

- Se presenta en cada periodo con operaciones que declarar. Un periodo sin ellas no lleva 349.
- **Periodicidad.** Trimestral mientras las entregas de bienes y prestaciones de servicios a declarar no pasen de 50.000 € sin IVA ni en el trimestre ni en ninguno de los cuatro anteriores; si pasan, mensual. Si se pasa al final del primer o del segundo mes del trimestre, se presenta ese mes o esos dos meses (trimestre truncado). La del obligado es su obligación `349` en `kuestor.perfil()`.
- **Plazo.** Del 1 al 25 del mes siguiente al periodo; el 4T y diciembre, del 1 al 31 de enero; julio, hasta el 25 de septiembre. Para una fecha concreta, `calc.plazo("349", año, periodo)` en «calcular». Presentarlo tarde también se sanciona: si un periodo vencido no consta presentado, díselo al titular cuanto antes.
- **ROI.** Operar con NIF-IVA exige estar dado de alta en el Registro de Operadores Intracomunitarios, que se pide antes con el 036. Haber pedido el alta no es estar dado de alta: compruébalo en VIES. Sin alta, el 349 se presenta igual.
- **Qué no da 349.** Lo comprado a un proveedor de la UE que cobró el IVA de su país (se trató como consumidor final) y lo que el titular no compró como empresario. Un proveedor con país de la Unión Europea en el libro es un indicio, no una operación declarable: la clasificación lo decide.

## Leer el periodo

«modelo349» con `ejercicio` y `periodo` da las operaciones candidatas que salen del libro, las clasificaciones confirmadas, la declaración calculada, las incidencias y avisos que bloquean, las comprobaciones VIES guardadas y las dos huellas (`huella_libro` y `huella_revision`) que hay que reenviar al guardar. Es grande: usa `campo` (`borrador.avisos`, `borrador.candidatos`, `incidencias_modelo`, `clasificaciones`).

Para ver de dónde salen las candidatas, en «calcular»: las facturas emitidas y recibidas con `cliente.pais` o `proveedor.pais` de la Unión Europea y su `claves` de régimen (por ejemplo, `09` adquisición intracomunitaria en un gasto).

## Clasificar

Cada candidata necesita una clasificación con su fuente:

- **Clave.** La `09` del LROE no distingue bienes de servicios: una suscripción, una licencia o una asesoría es un servicio recibido (I); un bien que viaja desde otro país es una adquisición (A).
- **Operador.** Su NIF-IVA con el prefijo del país, comprobado en VIES.
- **Mes de devengo.** El de una adquisición de bienes es el día 15 del mes siguiente al inicio del transporte, o la fecha de la factura si es anterior; el de un servicio, cuando se presta, y el de una suscripción o un servicio continuado, cuando es exigible cada cuota. No se deduce de `fecha_iva` del LROE, que es la de deducción: confírmalo con la factura, el transporte o el contrato. Lo que no se pueda acreditar queda pendiente, no adivinado.

«modelo349_guardar» guarda la clasificación de cada operación, los datos del modelo (`datos_modelo`: sustitutiva, referencia anterior, motivo y operaciones o rectificaciones adicionales con su fuente), el contacto y la revisión del ROI, con las dos huellas leídas, y devuelve la vista recalculada. Los datos incompletos se pueden guardar: los bloqueos solo impiden generar el fichero.

## Comprobar en VIES

«modelo349_comprobar_vies» consulta si un NIF-IVA es válido hoy, del declarante o de un operador del periodo, y guarda la respuesta fechada como evidencia. Una respuesta negativa y un servicio caído son hechos distintos, y ninguno dice cómo estaba el NIF en la fecha de la operación. Cambia `huella_revision`: vuelve a leer «modelo349» antes de guardar.

## Preparar y presentar

1. «modelo349_pedir_descarga» da una dirección de un solo uso para revisar lo guardado en `txt` (soporte, en ISO-8859-1), `json`, `349` (telemático) o `pdf` (impreso borrador, si la plantilla está instalada). Los argumentos tienen que reproducir exactamente lo guardado, con las huellas actuales: si difieren, guarda antes.
2. «expediente_detalle» del 349 y el periodo da su `huella_actual`; «expediente_preparar_version» con ella congela la declaración como versión y guarda sus ficheros. Se rechaza mientras la revisión tenga bloqueos.
3. El titular presenta en la sede. Después, el expediente se sigue como el de cualquier declaración: subir la declaración y el justificante, registrar la presentación y cerrar (manual del IVA en Bizkaia, sección «Después de presentar»).

El periodo está listo para el titular cuando no quedan bloqueos, cada operación tiene clave, operador comprobado y mes de devengo con fuente, y la versión existe.

## Corregir uno presentado

El 349 no tiene complementaria. Se corrige de dos maneras:

- **Sustitutiva** del mismo periodo, que reemplaza entera a la presentada: `sustitutiva` en `datos_modelo`, con la referencia de la anterior y el motivo. Sin ella, preparar otra versión de un periodo ya presentado se rechaza.
- **Rectificación** en la declaración de un periodo posterior, en `datos_modelo`: la base rectificada es el **nuevo total** de ese operador y clave en el periodo corregido, no la diferencia, y nunca es negativa (0 si se anula todo). Cambiar el NIF de un operador son dos registros: el antiguo con base rectificada 0 y el nuevo con base declarada anteriormente 0.

Una factura rectificativa en el libro no obliga por sí sola a una sustitutiva: lo que cambia es la declaración ya presentada, si quedó mal.
