# Ejemplos de programas

Programas completos para preguntas de asesor. Cambia el ejercicio y el filtro a lo que te pidan.

## Libro frente a lo declarado, por trimestre

```js
const iva = await kuestor.iva({ ejercicio: 2025 });
const cifra = c => ({ libro: calc.euros(c.libro), declarado: c.declarado === null ? null : calc.euros(c.declarado), cuadra: c.cuadra });
return {
  trimestres: iva.trimestres.map(t => ({
    trimestre: t.trimestre,
    estado: t.estado,
    cuota_devengada: cifra(t.cifras.cuota_devengada),
    iva_deducible: cifra(t.cifras.iva_deducible),
  })),
  resultado_390: iva.anual.resultado_390 === null ? null : calc.euros(iva.anual.resultado_390),
};
```

El 4T no tiene 303 propio en Bizkaia: lo declarado del cuarto trimestre está dentro del 390.

## Clientes por peso en la facturación

```js
const ingresos = (await kuestor.ingresos({ ejercicio: 2026 })).filter(i => i.computa);
const total = ingresos.reduce((s, i) => s + i.base, 0);
const porNif = Object.groupBy(ingresos, i => i.cliente?.nif ?? "sin NIF");
return Object.entries(porNif)
  .map(([nif, lista]) => {
    const base = lista.reduce((s, i) => s + i.base, 0);
    return {
      nif,
      nombres: [...new Set(lista.map(i => i.cliente?.nombre))],
      facturas: lista.length,
      base: calc.euros(base),
      porcentaje: calc.redondear(base * 10000, total) / 100,
      retenciones: calc.euros(lista.reduce((s, i) => s + i.retencion, 0)),
    };
  })
  .sort((a, b) => b.porcentaje - a.porcentaje);
```

## Gastos sin documento

```js
const gastos = (await kuestor.gastos({ ejercicio: 2026 })).filter(g => g.computa && g.documentos.length === 0);
return gastos.map(g => ({
  fecha: g.fecha,
  clase: g.clase,
  proveedor: g.proveedor?.nombre ?? null,
  conceptos: g.lineas.map(l => l.concepto),
  total: calc.euros(g.total),
}));
```

## Facturas recibidas cuyo PDF no dice el total del libro

```js
const documentos = new Map((await kuestor.documentos()).map(d => [d.ruta, d]));
const gastos = (await kuestor.gastos({ ejercicio: 2026 })).filter(g => g.computa && g.clase === "factura");
const revisar = [];
for (const g of gastos) {
  const euros = calc.euros(g.total);
  const formas = [euros, euros.replace(".", ",")];
  for (const ruta of g.documentos.filter(r => r.toLowerCase().endsWith(".pdf"))) {
    const texto = await kuestor.texto({ ruta });
    if (texto === null) {
      revisar.push({ ruta, numero: g.numero, motivo: documentos.get(ruta)?.texto ?? "sin texto" });
    } else if (!formas.some(f => texto.includes(f))) {
      revisar.push({ ruta, numero: g.numero, libro: euros, motivo: "el texto no contiene el total" });
    }
  }
}
return revisar;
```

Es una pista, no una prueba: un total con separador de miles (`1.234,56`) no aparece tal cual. Lee el PDF de cada una antes de decir que difiere.

## Qué pasaría con una compra más

```js
const ejercicio = 2026;
const antes = await kuestor.iva({ ejercicio });
const despues = await kuestor.simular({
  ejercicio,
  anotaciones: [{ tipo: "gasto", fecha: "2026-12-20", base: 150000, tipo_iva: "21", concepto: "629", nif: "B00000000", nombre: "Proveedor" }],
});
const casilla = (iva, numero) => iva.anual.calculo_390?.casillas.find(c => c.casilla === numero)?.importe ?? null;
const deducible4T = iva => iva.trimestres.find(t => t.trimestre === "4T").cifras.iva_deducible.libro;
const euros = c => (c === null ? null : calc.euros(c));
return {
  iva_deducible_4t: { antes: calc.euros(deducible4T(antes)), despues: calc.euros(deducible4T(despues)) },
  resultado_390: { antes: euros(casilla(antes, "110")), despues: euros(casilla(despues, "110")) },
};
```

Si la compra es un bien de inversión, pon `bien_afecto` y `epigrafe` con los códigos de `kuestor.catalogo("BienAfectoIRPFYOIVA")` y del resto del libro. La simulación no toca nada ni guarda nada.

## Compras a proveedores extranjeros por país

```js
const gastos = (await kuestor.gastos({ ejercicio: 2026 })).filter(g => g.computa && g.proveedor?.pais);
return Object.entries(Object.groupBy(gastos, g => g.proveedor.pais)).map(([pais, lista]) => ({
  pais,
  facturas: lista.length,
  base: calc.euros(lista.reduce((s, g) => s + g.base, 0)),
  iva_deducible: calc.euros(lista.flatMap(g => g.lineas).reduce((s, l) => s + l.cuota_deducible, 0)),
  claves: [...new Set(lista.flatMap(g => g.claves))],
}));
```

## Varios obligados

```js
const resumen = [];
for (const o of await kuestor.obligados()) {
  const abiertos = (await kuestor.expedientes({ obligado: o.nif })).filter(e => !e.presentado && e.decision !== "cerrado");
  resumen.push({ nif: o.nif, nombre: o.nombre, rol: o.rol, abiertos: abiertos.length });
}
return resumen;
```
