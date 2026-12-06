---
name: factura-recibida
description: Anotar en el LROE de Bizkaia una factura recibida con Kuestor, desde el PDF del proveedor hasta el expediente ensayado en el entorno de pruebas. Úsalo cuando haya que subir y registrar una factura de compra o de gasto, o rehacer una ya preparada que no se ha enviado.
metadata:
  rol: colaborador
---

# Factura recibida, del PDF al LROE

Kuestor no lee los campos del PDF: los pones tú a partir del documento, y el criterio fiscal de cada uno está en el manual `calificar-gastos`. Nada de esto escribe en Hacienda hasta que el titular pulse el envío real en el panel.

Terminas cuando el expediente de alta está preparado (y ensayado, si eres titular) y le has dicho al titular cómo la calificaste, con qué fuente y qué queda por confirmar.

## 1. Que no esté ya

Busca el número y el NIF del proveedor en `kuestor.gastos({ejercicio})` con «calcular», y en «facturas_recibidas», que lista los PDF subidos con su estado (`nuevo`, `borrador`, `preparado`, `enviado`…). Si ya está anotada, para cambiarla sigue el manual de correcciones del LROE. Una rectificativa comparte número con la factura que rectifica y es otra anotación.

## 2. Subir el PDF

1. «pedir_subida» con `destino` `originales/facturas-recibidas/<nombre>.pdf` (solo PDF, hasta 64 MB).
2. Envía el fichero a la dirección que devuelve, en menos de 10 minutos: `curl -T factura.pdf "<direccion>"`.
3. La respuesta del PUT trae `ruta` y `sha256`: los necesitas en los pasos siguientes. Un original ya registrado no se puede sustituir.
4. «importar» extrae su texto y lo deja en `kuestor.texto({ruta})` para ti y para otros agentes. Si lo has leído a fondo, deja lo que dice con «interpretar_documento».

## 3. Calificar

Sigue el manual `calificar-gastos`: precedente del mismo proveedor, fechas, tipo de factura, clave, proveedor extranjero, bienes, IVA deducible y concepto. Los códigos oficiales están en «facturas_recibidas» › `opciones` y en `kuestor.catalogo("Concepto")` y demás listas; la descripción de «factura_recibida_guardar» lista todos los campos.

Cómo se escriben en `factura`:

- `ejercicio` es el año de `fecha_recepcion`. `fecha_operacion`, solo si es distinta de `fecha_expedicion`.
- Emisor español con `emisor_nif`; extranjero con `emisor_id`, `emisor_tipo_id` y `emisor_pais`. Nunca los dos.
- Una línea por base y tipo de IVA, con todos los campos como texto y los importes con punto y dos decimales. Cada línea lleva siempre `Epigrafe`, `InversionSujetoPasivo` (`S` o `N`) y `BaseImponible`; según la calificación, `BienAfectoIRPFYOIVA`, `Concepto` o `ReferenciaBien`, `TipoImpositivo` (`21.00`, `10.00`…), `CuotaIVASoportada`, `CuotaIVADeducible` e `ImporteGastoIRPF`. `OperacionEnRecargoDeEquivalenciaORegimenSimplificado` solo si el titular está en uno de esos regímenes.
- `importe_total` es la suma de bases y cuotas soportadas de todas las líneas, también cuando la cuota es autoliquidada.
- Una rectificativa lleva `serie` y `rectificativa` con `codigo` (`R1` a `R5`), `tipo` (`I` o `S`) y las facturas que rectifica; con `S`, también `base_rectificada` y `cuota_rectificada`.

Lo que no sepas por el documento, pregúntalo o déjalo en `nota`.

## 4. Guardar y preparar

1. «factura_recibida_guardar» con `ruta`, `sha256`, `ejercicio`, `factura` y `revision` vacía la primera vez. Puede estar incompleta. Devuelve la `revision` nueva, que va en la llamada siguiente.
2. «factura_recibida_preparar» con los mismos datos y la última `revision`. Valida la factura entera con las reglas de Batuz y el esquema oficial y devuelve en `expediente` la carpeta del expediente de alta. Si algo no vale, dice qué: corrige, guarda y vuelve a preparar. Un bien afecto (`I` o `R`) necesita antes su alta en el 3.1.

## 5. Ensayar

«lroe_ensayar_envio» (solo el titular) con esa carpeta envía el expediente al entorno de pruebas de Batuz y lo verifica. Si el expediente trae semillas, se ensayan antes y en orden. Si ya tiene `ensayo_valido` (en «lroe_envio»), no lo repitas: Batuz contestaría «Registro duplicado».

## 6. Lo que hace el titular

El envío real lo pulsa el titular en el panel, en el expediente ensayado, dentro del plazo de anotación del trimestre. Después, «lroe_sincronizar» trae el libro con la factura ya anotada.

## Rehacer una factura preparada

Mientras no haya ido al LROE real, «lroe_retirar» deja su expediente fuera de uso (con el motivo) y puedes volver a guardar y preparar. Lo que ya fue al real se corrige con una modificación o una anulación (manual de correcciones del LROE).
