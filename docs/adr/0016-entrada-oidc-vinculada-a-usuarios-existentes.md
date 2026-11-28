---
status: accepted
fecha: 2026-10-29
---

# Entrada con un proveedor OIDC vinculada a usuarios que ya existen

El ADR 0004 dejó la tabla `identidad` para una identidad externa futura. La primera instancia vive detrás del SSO interno del titular (un realm de Keycloak) junto a otras aplicaciones, y el titular quiere entrar en todas con la misma cuenta y decidir en un solo sitio quién puede entrar en cada una.

Decidimos que el producto acepta, además de la contraseña, un proveedor OIDC configurado por variables de entorno (`KUESTOR_OIDC_*`). El panel ofrece «Entrar con <proveedor>» y el servidor hace el flujo de código con PKCE: comprueba el estado y el nonce, verifica el token de identidad contra el emisor y abre la misma sesión de siempre. El token del proveedor no se guarda.

La identidad se reconoce por el emisor y el sujeto (`identidad.proveedor` y `identidad.sujeto`). La primera vez se vincula al usuario que tenga el mismo correo, solo si el proveedor lo da por verificado; después basta el sujeto, aunque el correo cambie. El proveedor **nunca crea usuarios**: el alta y la pertenencia a obligados siguen siendo `kuestor usuarios crear` y sus roles. Quién puede llegar a autenticarse lo decide el proveedor; qué puede hacer dentro, el producto.

## Alternativas descartadas

- **Crear el usuario en la primera entrada.** Daría acceso a cualquiera que el proveedor autentique, y un usuario sin pertenencia no sirve para nada; la pertenencia y el rol los tiene que decidir alguien.
- **Vincular por correo aunque no esté verificado.** Bastaría con poner el correo de otra persona en una cuenta del proveedor para entrar como ella.
- **Sustituir la contraseña.** Un despliegue sin proveedor tiene que seguir funcionando, y si el proveedor cae el titular no puede quedarse fuera.

## Consecuencias

- Sin `KUESTOR_OIDC_EMISOR` el producto funciona como antes y el panel no muestra el botón.
- Si el proveedor no responde, `kuestor servir` arranca igual: la configuración del proveedor se descubre en la primera entrada y se reintenta en la siguiente.
- Salir cierra la sesión del producto, no la del proveedor: la siguiente entrada con el proveedor puede no pedir credenciales.
- Revocar el acceso en el proveedor impide entrar de nuevo, pero no corta una sesión ya abierta; para eso está `kuestor usuarios borrar` o cambiar la contraseña, que borra sus sesiones.
