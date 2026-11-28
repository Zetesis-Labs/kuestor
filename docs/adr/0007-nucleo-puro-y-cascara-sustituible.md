---
status: accepted
fecha: 2026-10-22
---

# El núcleo sigue siendo funciones puras; solo cambia la cáscara

Toda regla del archivo (emparejar, conciliar, recomponer el 303 y el 390, comparar anotaciones esperadas, escribir y leer XML del LROE) vive en `internal/nucleo` como funciones puras sobre structs con su test al lado. Al pasar a PostgreSQL y S3 decidimos no tocar ese núcleo: lo que se sustituye es la cáscara que hoy lee y escribe JSON en disco (`archivos`, `estructurar`, `importar`, `servidor`), que pasa a leer de repositorios sobre la base de datos y del almacén de objetos y a escribir en ellos. El panel sigue consumiendo JSON por HTTP con la misma forma, de modo que la paridad con `datos/` es la prueba de aceptación de la migración.

## Consecuencias

- Las tablas se diseñan para alimentar los structs que el núcleo ya consume, no al revés.
- Ningún SQL dentro de `internal/nucleo`.
- El migrador de la primera instancia es una cáscara más: lee este repositorio y escribe en la base y en el almacén de objetos.
