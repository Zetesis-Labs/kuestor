---
status: accepted
fecha: 2026-11-25
---

# El producto se llama Kuestor y se publica con licencia MIT

> La licencia la sustituye el [ADR 0021](0021-aplicacion-gplv3-y-modelos-mit.md). El nombre y lo demás siguen vigentes.

El producto nació el 22/10/2026 con el nombre Agress y como repositorio privado. El 25/11/2026 el titular decide abrirlo como software libre para que le sirva a otros autónomos, y pide otro nombre para publicarlo.

Decidimos que el producto se llama **Kuestor**: por el cuestor, el magistrado romano que llevaba las cuentas del erario, escrito con k. El nombre cambia en todo lo que el producto controla: módulo de Go (`github.com/Zetesis-Labs/kuestor`), ejecutable (`kuestor`), variables de entorno (`KUESTOR_*`), cookies de sesión, rutas de la imagen, panel y documentación.

Decidimos también que se publica con licencia **MIT**, la aplicación y los paquetes de `modelos/` por igual.

## Alternativas descartadas

- **Otros nombres propuestos:** Legajo, Tabulario, Agiri, Alcabala y Liburuzain. El titular eligió Kuestor.
- **AGPL para la aplicación y MIT para `modelos/`.** Impediría que alguien ofreciera el producto como servicio cerrado, a cambio de dos licencias en un mismo repositorio. El titular eligió MIT para todo.
- **Cortar las variables `AGRESS_*` con el cambio.** La instancia desplegada antes del cambio dejaría de arrancar al actualizar la imagen.

## Consecuencias

- `internal/plataforma/config` sigue leyendo las variables con el prefijo `AGRESS_`. Si una está definida, manda sobre la `KUESTOR_*` del mismo nombre: la imagen trae fijadas `KUESTOR_DIRECCION`, `KUESTOR_PANEL`, `KUESTOR_TRABAJO` y `KUESTOR_COOKIE_SEGURA`, y de otro modo pisarían lo que el despliegue anterior había elegido. Al arrancar, el registro nombra las variables leídas con el prefijo anterior. Es una ayuda para actualizar; la documentación solo nombra `KUESTOR_*` y el prefijo anterior se puede retirar cuando ese despliegue las haya renombrado. No alcanza a `KUESTOR_PLANTILLA_349` ni a `KUESTOR_PLANTILLA_IVA_*`, que solo se fijan en desarrollo y se leen fuera de ese paquete.
- Las cookies pasan a `kuestor_sesion` y `kuestor_oidc`: al actualizar, las sesiones abiertas dejan de valer y hay que volver a entrar.
- El cubo por defecto del almacén pasa de `agress` a `kuestor`, salvo en un despliegue que todavía use variables `AGRESS_*`, que conserva `agress` para no arrancar sobre un cubo vacío. Al renombrar sus variables tiene que fijar `KUESTOR_S3_CUBO` con el nombre que ya usaba.
- La imagen se publica con el nombre `kuestor`; quien despliega cambia la ruta de la imagen además de la etiqueta.
- Lo que vive fuera del producto conserva el nombre que tenía hasta que se cambie allí: la audiencia y el alcance del proveedor de identidad para el MCP son configuración del despliegue, y el prefijo con que una pasarela presenta las herramientas lo pone la pasarela.
- El repositorio público nace con un único commit y su `CHANGELOG.md` empieza en la 0.7.0. El historial y las versiones anteriores, con el nombre Agress, quedan en el repositorio privado donde se desarrolló el producto.
- Con MIT cualquiera puede usar, modificar y redistribuir el producto, también dentro de un servicio cerrado, conservando el aviso de licencia.
