---
name: gasto-sin-factura
description: Anotar en el LROE de Bizkaia gastos sin factura (subcapítulo 2.2) con Kuestor, tanto los recurrentes que faltan (cuotas de autónomos, comisiones) como una compra puntual a un particular con su justificante. Úsalo cuando falte una cuota o un gasto sin factura en el libro, o haya que dar de alta uno nuevo.
metadata:
  rol: colaborador
---

# Gastos sin factura (2.2)

Un gasto sin factura no lleva IVA deducible: solo el importe del gasto en el IRPF. Nada de esto escribe en Hacienda hasta que el titular pulse el envío real en el panel.

## Los recurrentes que faltan

Las reglas de `asistencia/recurrentes.json` dicen qué gastos se repiten (por ejemplo, la cuota mensual de autónomos).

1. «lroe_pendientes» da los que esas reglas esperan a fecha de hoy y que en el LROE faltan, están anulados o tienen otro importe.
2. «lroe_preparar_pendientes» prepara de una vez el alta de los que faltan y la modificación de los anulados o con otro importe. Deja fuera lo aceptado en la cola de revisión.
3. Ensaya la carpeta que devuelve con «lroe_ensayar_envio» (solo el titular), con sus semillas antes y en orden.

Para ver qué cuotas hay en el libro, con «calcular»:

```js
const gastos = (await kuestor.gastos({ ejercicio: 2026 })).filter(g => g.clase === "sin_factura" && g.computa);
return gastos.map(g => ({ fecha: g.fecha, conceptos: g.lineas.map(l => l.concepto), total: calc.euros(g.total) }));
```

Las reglas se cambian editando `asistencia/recurrentes.json` con «subir_texto»; léelo antes con `kuestor.leer({ruta: "asistencia/recurrentes.json"})` y conserva lo que no cambias.

## Un gasto puntual

Una compra a un particular, una tasa o cualquier gasto que no sale de una regla:

1. Sube cada justificante (el resguardo de la compra, el cargo del pago o un recibí) con «pedir_subida» a `originales/gastos-sin-factura/<nombre>` (PDF, PNG o JPEG) y `curl -T`. Guarda la `ruta` y el `sha256` de cada uno. Un justificante acredita un solo gasto.
2. «lroe_preparar_gasto_sin_factura» con:
   - `ejercicio`: el año de la fecha de operación;
   - `descripcion`: qué se compró, a quién y cómo se pagó (queda como título del expediente; no va a Hacienda);
   - `gasto`: `fecha_operacion`, `epigrafe` (el mismo que en el resto del libro), `concepto` (de `kuestor.catalogo("Concepto")`) e `importe`;
   - `justificantes`: la ruta y el `sha256` de cada uno.

   Sin `linea`, Kuestor usa la primera libre de esa fecha, epígrafe y concepto según la última consulta del LROE: sincroniza antes con «lroe_sincronizar» si no la hay.
3. Ensaya la carpeta con «lroe_ensayar_envio» (solo el titular).

## Lo que hace el titular

El envío real lo pulsa el titular en el panel. Después, «lroe_sincronizar» trae el libro actualizado.

Para cambiar el importe de un gasto sin factura ya anotado o anularlo, mira el manual de correcciones del LROE.
