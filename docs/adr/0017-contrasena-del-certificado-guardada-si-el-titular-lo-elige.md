---
status: accepted
fecha: 2026-11-03
---

# La contraseña del certificado se guarda cifrada si el titular lo elige

El ADR 0006 prohibió guardar la contraseña del certificado: el titular la teclea en cada operación y el servidor la descarta. Eso impide dos cosas que el titular quiere: consultar el LROE sin intervención (la sincronización diaria) y operar Kuestor desde un agente por MCP, autenticado con el OIDC y conectado a través de una pasarela, que no tiene a quién pedírsela.

Decidimos que el titular puede guardar la contraseña del certificado de su obligado. Se guarda en la tabla `secreto`, cifrada con `KUESTOR_CLAVE_SECRETOS`, la misma clave que ya cifra el `.p12`, que vive fuera de la base (en la primera instancia llega del gestor de secretos del cluster). Es opcional y por obligado: solo un usuario con rol titular la guarda, la sustituye o la borra, y el servidor comprueba que abre el `.p12` antes de guardarla. Con una contraseña guardada, las operaciones que hoy la piden la toman de la base; sin ella, se sigue pidiendo en cada operación. La contraseña sale de la base solo para usarse en memoria: no se materializa en `.secretos/` del árbol junto al `.p12` como los demás secretos, la API no la devuelve y el registro no la recoge.

El resto del ADR 0006 sigue vigente: el envío real al LROE y cualquier presentación los acciona un usuario con rol titular, aunque ya no teclee la contraseña. Por MCP no hay envío real. Cada operación que usa la contraseña guardada deja en el registro quién o qué proceso la usó, para qué operación y cuándo.

## Alternativas descartadas

- **Seguir sin guardarla.** Deja fuera la sincronización diaria del LROE y cualquier agente que opere por MCP.
- **Cifrarla con una clave derivada de la contraseña del usuario.** No sirve para un proceso desatendido, y quien entra con el OIDC no tiene contraseña en Kuestor.
- **Guardarla directamente en un gestor de secretos externo por obligado.** Añade una dependencia que un despliegue del producto puede no tener; la clave del servidor ya es el mecanismo de los demás secretos.

## Consecuencias

- La protección del `.p12` pasa a depender de `KUESTOR_CLAVE_SECRETOS` y del acceso a la base: quien tenga las dos, incluida una copia de la base junto con la copia de la clave, puede firmar como el obligado. La clave y las copias de la base se custodian por separado.
- Rotar `KUESTOR_CLAVE_SECRETOS` obliga a recifrar todos los secretos, también la contraseña.
- Si cambian el certificado o su contraseña, la guardada deja de abrirlo: el servidor la da por inválida y vuelve a pedirla.
- La sincronización diaria puede consultar el LROE. Sigue sin haber cola de envíos automáticos ni reintentos sin el titular.
