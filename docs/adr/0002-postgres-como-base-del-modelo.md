---
status: accepted
fecha: 2026-10-22
---

# PostgreSQL como base de datos del producto

El archivo guarda hoy 283 JSON derivados y el titular quiere un producto con base de datos, multiusuario y servido desde un contenedor. Decidimos PostgreSQL. SQLite habría bastado para un binario de escritorio de un solo usuario, pero el rumbo es un servicio con varios obligados y varias personas, con un almacén de objetos al lado, y ahí SQLite obliga a rehacerlo después. Los datos se modelan en tablas con identidad propia (anotación del LROE, registro de Holded, documento, expediente); JSONB solo para los bloques que el archivo ya trata como opacos (`campos_origen`, casillas, avisos). Los importes van en `NUMERIC`, nunca en coma flotante, para conservar céntimos y signos como exige la regla de datos del repositorio.

## Opciones descartadas

- **SQLite**: natural para un binario local, insuficiente para servicio multiusuario con escrituras concurrentes.
- **JSON en disco como hasta ahora**: no da identidad, transacciones ni acceso por varios usuarios; sigue valiendo como formato de salida del servidor para el panel.
