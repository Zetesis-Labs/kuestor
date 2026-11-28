---
status: accepted
fecha: 2026-10-22
---

# La primera versión del producto envuelve la cáscara de ficheros en vez de reescribirla

La cáscara heredada del archivo (`estructurar`, `importar`, `extraccion`, `verificar`, `servidor`, `lroeapi`) trabaja sobre un árbol de ficheros con raíz y reproduce `datos/` byte a byte. Reescribirla contra tablas relacionales la noche de la fundación habría costado la paridad y todas las funciones del panel. Decidimos el patrón estrangulador: la instancia vive en PostgreSQL (`fichero`, con ruta, clase y huella) y en el almacén de objetos (clave `<obligado>/<sha256>`); el producto **materializa** el árbol de cada obligado en `$KUESTOR_TRABAJO/<obligado>/` la primera vez que se usa y **sincroniza** el árbol hacia la base y el almacén después de cada escritura del panel, proyectando además las decisiones del titular (tratamientos, reglas recurrentes, confirmaciones) a sus tablas. La cáscara corre sobre ese árbol sin saberlo.

## Consecuencias

- Los derivados y los intermedios siguen siendo ficheros; las tablas de derivados de `docs/modelo-de-datos.md` se irán construyendo función a función, y cada una desplaza a su fichero cuando el panel deje de necesitarlo.
- Un solo proceso servidor es dueño del árbol de un obligado; las escrituras del panel se serializan por obligado. Antes de cada petición el servidor compara la versión del árbol registrado (número de ficheros y última actualización) con la que materializó y, si cambió (por `kuestor ficheros subir`, por otra instancia del servidor o por una migración), vuelve a materializar. Lo que se deje a mano en el árbol de trabajo sin registrar se pierde en la siguiente materialización: el camino para meter un fichero es `kuestor ficheros subir`.
- `kuestor migrar` carga una instancia nueva; sobre un obligado que ya tiene ficheros se niega salvo con `-forzar`, porque sobrescribiría lo que el producto haya cambiado desde la carga.
- La prueba de aceptación es doble: cada ruta se sirve byte a byte igual que desde el archivo de referencia, y `kuestor estructurar -check` sobre el árbol materializado regenera `datos/` sin diferencias.
- El árbol de trabajo es una caché: se puede borrar y se vuelve a materializar; la copia de seguridad son la base y el almacén.
