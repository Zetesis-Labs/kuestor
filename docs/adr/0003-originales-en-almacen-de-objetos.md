---
status: accepted
fecha: 2026-10-22
---

# Los originales viven en un almacén de objetos S3, identificados por su huella

Los documentos originales (PDF de Hacienda y de facturas, CSV y respuestas XML del LROE, exportaciones de Holded, peticiones y respuestas de los envíos) son lo único del archivo que no se puede recomputar, y no caben en una base de datos relacional ni en un repositorio git distribuible. Decidimos guardarlos en un almacén compatible con S3 (MinIO en el devcontainer; un almacén gestionado en producción), con la huella SHA-256 como identidad del original, que ya es la que usa el repositorio, y la clave del objeto formada por el obligado y la huella, de modo que dos obligados con el mismo documento no comparten objeto. La base de datos guarda la fila `original` (huella, clave del objeto, nombre, procedencia, momento, obligado) y todo registro derivado remite a ella, como hoy remite a `datos/fuentes.json`. Nada se borra ni se sobrescribe: una huella nueva es un original nuevo.

## Consecuencias

- La regla «todo dato remite a su original» se mantiene; cambia el soporte, no el criterio.
- La copia de seguridad del producto son dos cosas: el almacén de objetos y las tablas de decisiones del titular; los derivados se regeneran.
- Los PDF se sirven al panel por el servidor, no por URL pública del almacén.
