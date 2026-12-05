---
name: factura-recibida
description: Anotar en el LROE de Bizkaia una factura recibida con Kuestor, desde el PDF del proveedor hasta el expediente ensayado en el entorno de pruebas. Úsalo cuando haya que subir y registrar una factura de compra o de gasto, o rehacer una ya preparada que no se ha enviado.
metadata:
  rol: colaborador
---

# Factura recibida, del PDF al LROE

Kuestor no lee los campos del PDF: los pones tú a partir del documento. Nada de esto escribe en Hacienda hasta que el titular pulse el envío real en el panel.

## 1. Que no esté ya

Busca el número y el NIF del proveedor en `kuestor.gastos({ejercicio})` con «calcular», y en «facturas_recibidas», que lista los PDF subidos con su estado (`nuevo`, `borrador`, `preparado`, `enviado`…). Si ya está anotada, no la vuelvas a dar de alta: para cambiarla mira el manual de correcciones del LROE.

## 2. Subir el PDF

1. «pedir_subida» con `destino` `originales/facturas-recibidas/<nombre>.pdf` (solo PDF, hasta 64 MB).
2. Envía el fichero a la dirección que devuelve, en menos de 10 minutos: `curl -T factura.pdf "<direccion>"`.
3. La respuesta del PUT trae `ruta` y `sha256`: los necesitas en los pasos siguientes. Un original ya registrado no se puede sustituir.

El texto del PDF se extrae al importar, así que justo después de subirlo `kuestor.texto` da `null`. Léelo del fichero que tienes o bájalo con «pedir_descarga».

## 3. Calificar

Copia la calificación de otra factura del mismo proveedor: «lroe_facturas_anotadas» del ejercicio, con `campo` `facturas` y `contiene` el NIF, o las `lineas` de sus gastos en `kuestor.gastos()`. Los códigos oficiales están en «facturas_recibidas» › `opciones` y en `kuestor.catalogo("Concepto")`.

Los datos de `factura`:

- `ejercicio` es el año de `fecha_recepcion`. `fecha_operacion`, solo si es distinta de `fecha_expedicion`.
- `tipo_factura`: `F1` completa, `F2` simplificada, `F5` importación con DUA…
- `clave` de régimen: `01` general; `09` adquisición intracomunitaria, que exige emisor con NIF-IVA (`emisor_tipo_id` `02` y `emisor_pais`); `12` arrendamiento de local; `13` importación sin DUA.
- Emisor español con `emisor_nif`; extranjero con `emisor_id`, `emisor_tipo_id` y `emisor_pais`. Nunca los dos.
- Una línea por base y tipo de IVA, con los campos como texto y los importes con punto y dos decimales: `Epigrafe`, `BienAfectoIRPFYOIVA` (`I` bien de inversión, `R` bien afecto que no es de inversión, `N` ninguno), `Concepto` (obligatorio con `N`), `ReferenciaBien` (obligatoria con `I` o `R`), `BaseImponible`, `TipoImpositivo` (`21.00`, `10.00`…), `CuotaIVASoportada`, `CuotaIVADeducible`, `ImporteGastoIRPF`.
- `importe_total` es la suma de bases y cuotas soportadas de todas las líneas.
- Una rectificativa lleva `rectificativa` con `codigo` (`R1` a `R5`), `tipo` (`I` por diferencias, `S` por sustitución) y las facturas que rectifica.

Lo que no sepas por el documento, pregúntalo o déjalo en `nota`; no lo inventes. Un bien de inversión necesita además su alta en el capítulo 3: mira el manual de correcciones del LROE.

## 4. Guardar y preparar

1. «factura_recibida_guardar» con `ruta`, `sha256`, `ejercicio`, `factura` y `revision` vacía la primera vez. Puede estar incompleta. Devuelve la `revision` nueva, que va en la llamada siguiente.
2. «factura_recibida_preparar» con los mismos datos y la última `revision`. Valida la factura entera con las reglas de Batuz y el esquema oficial y devuelve en `expediente` la carpeta del expediente de alta. Si algo no vale, dice qué: corrige, guarda y vuelve a preparar.

## 5. Ensayar

«lroe_ensayar_envio» (solo el titular) con esa carpeta envía el expediente al entorno de pruebas de Batuz y lo verifica. Si el expediente trae semillas, se ensayan antes y en orden. Si ya tiene `ensayo_valido` (en «lroe_envio»), no lo repitas.

## 6. Lo que hace el titular

El envío real lo pulsa el titular en el panel, en el expediente ensayado. Después, «lroe_sincronizar» trae el libro con la factura ya anotada.

## Rehacer una factura preparada

Mientras no haya ido al LROE real, «lroe_retirar» deja su expediente fuera de uso (con el motivo) y puedes volver a guardar y preparar. Un envío real no se retira: se corrige con una modificación o una anulación.
