---
status: accepted
fecha: 2026-10-22
---

# Kuestor es un producto distribuible; este repositorio es la primera instancia

El 22/10/2026 el titular decide que Kuestor deja de ser un archivo personal con código dentro y pasa a ser un software distribuible, con base de datos, que sirve de fuente de verdad de las presentaciones fiscales de quien lo use. Este repositorio no puede ser ese producto: tiene 221 MB de originales con el NIF del titular en los nombres de fichero, datos de prueba con ese mismo NIF y un catálogo de documentos escrito en el código (`internal/extraccion/catalogo.go`). Decidimos que el código del producto vive en un repositorio propio (supuesto: `~/Developer/kuestor`, nombre por confirmar) y que este repositorio queda como los datos de la primera instancia: sus `originales/` y `asistencia/` son lo que el producto importa, y `datos/` es la referencia de paridad del migrador. La mudanza del código es un paso explícito del roadmap: se lleva el núcleo (`internal/nucleo`) y la cáscara con su historia, se anonimizan los datos de prueba y lo que hoy es conocimiento de la instancia (catálogo, rutas, NIF) sale del código y entra en la base de datos.

## Consecuencias

- Hasta que exista el repositorio del producto, el desarrollo sigue aquí; nada nuevo debe añadir datos del titular al código.
- El entorno de desarrollo y ejecución del producto es, por ahora, un devcontainer con la base de datos y el almacén de objetos; se monta junto con el primer vertical (el migrador), no como esqueleto vacío.
- La rama `historico-2023-2025` no se migra: el producto empieza con lo que hay en `main`.
