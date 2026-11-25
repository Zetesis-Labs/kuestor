---
status: accepted
fecha: 2026-10-22
---

# Los secretos no se persisten en claro y las escrituras ante Hacienda las acciona el titular

Pasar de un archivo local a un servicio tienta a guardar contraseñas y a automatizar envíos. Mantenemos las reglas del archivo como reglas del producto: la contraseña del certificado no se guarda nunca, el titular la teclea en cada operación y el servidor la usa en memoria y la descarta; el certificado `.p12` de cada obligado, la clave de la API de Holded y cualquier otro secreto por obligado se guardan en la tabla `secreto`, cifrados con una clave que vive fuera de la base de datos (variable de entorno o KMS), además del cifrado PKCS12 que el propio `.p12` ya trae; y toda escritura en el LROE o presentación ante la sede la prepara y valida el sistema, pero el «enviar» real lo pulsa un usuario con rol titular. Las cuentas y extractos bancarios quedan fuera del producto, como quedaron fuera del archivo.

La primera regla queda sustituida por el ADR 0017: el titular puede guardar la contraseña del certificado, cifrada con la misma clave que el `.p12`. El resto sigue vigente.

## Consecuencias

- La sincronización diaria sin intervención solo puede hacer lo que no necesite la contraseña del certificado (Holded, originales ya descargados); el LROE se consulta cuando el titular teclea. Sustituido por el ADR 0017: con la contraseña guardada, también consulta el LROE.
- Cada envío real registra usuario, momento y respuesta íntegra del servicio.
- No hay cola de envíos automáticos ni reintentos sin el titular.
