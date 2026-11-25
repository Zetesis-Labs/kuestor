---
status: accepted
fecha: 2026-11-12
---

# Acceso por MCP con la identidad del proveedor y sin envío real

El titular opera Kuestor también desde agentes. Hasta ahora lo hacían desde la terminal del contenedor: escribían JSON de `asistencia/`, subían ficheros con `kuestor ficheros subir` y lanzaban las órdenes heredadas sobre el árbol de trabajo. Eso salta los permisos del producto, deja el árbol con dos dueños y no queda en el registro quién hizo qué. El 03/11/2026 el titular decidió que los agentes entren por MCP, autenticados con el proveedor OIDC y conectados a través de su pasarela (R20 del roadmap). El 12/11/2026 pide que todo lo que se hacía de forma agéntica se pueda hacer por MCP.

Decidimos que `kuestor servir` atiende MCP en `POST /mcp` (HTTP en streaming, sin estado de sesión), con estas reglas:

- **Identidad.** Cada petición trae un token de acceso del mismo emisor que la entrada OIDC (`KUESTOR_OIDC_EMISOR`), con la audiencia propia del MCP (`KUESTOR_MCP_AUDIENCIA`) y pedido por un cliente de la lista `KUESTOR_MCP_SOLICITANTES`. Kuestor comprueba firma, emisor, audiencia única, solicitante y caducidad, y reconoce al usuario por emisor y sujeto con la misma regla del ADR 0016: una identidad ya vinculada o, la primera vez, un usuario con el mismo correo verificado. Nunca crea usuarios. No hay claves de API ni usuarios de servicio: quien actúa es siempre una persona con su rol.
- **Permisos.** Valen los roles del producto. El rol de lectura solo ve y usa las herramientas de consulta; colaborador y titular, las de escritura que su rol ya tenía en el panel. La pasarela puede recortar más (por grupos), nunca ampliar.
- **Una sola lógica.** Cada herramienta llama a la misma ruta que usa el panel, dentro del proceso y con el estado del usuario: mismas comprobaciones de rol, mismo cerrojo por obligado, misma sincronización con la base y el almacén antes de responder y misma línea en el registro, que además dice que llegó por MCP y con qué herramienta. No se añade un segundo camino de escritura.
- **Lo que por MCP no se puede.** No hay envío real al LROE ni presentación de nada ante Hacienda (ADR 0006 y 0017): la herramienta de envío solo ensaya en el entorno de pruebas, y el servidor rechaza un envío real que llegue por MCP aunque la herramienta se saltara. Tampoco se sube ni se cambia el certificado, ni se guarda o borra su contraseña, ni se solicita el borrador oficial del IVA: son actos del titular en el panel.
- **Contraseña del certificado.** Las herramientas no la aceptan como argumento: pasaría por el modelo y por la pasarela. Las operaciones que consultan el LROE o ensayan en pruebas usan la que el titular haya guardado (ADR 0017); si no hay, la herramienta lo dice y no hace nada.
- **Ficheros.** Un modelo no puede escribir un PDF como argumento de una herramienta. Para subir, la herramienta entrega una dirección de un solo uso y de pocos minutos, ligada al usuario, al obligado y al destino, a la que el agente envía el fichero con una petición HTTP corriente; el fichero entra por el mismo camino que `POST /ficheros/subir`. Para bajar un original, lo mismo en sentido contrario. Los contenidos pequeños de texto pueden ir en el propio argumento.

Usamos el SDK oficial de Go (`github.com/modelcontextprotocol/go-sdk`, 1.8.0), el mismo que ya usa la pasarela del titular.

## Alternativas descartadas

- **Un servidor MCP aparte que llame por HTTP a Kuestor con una clave de API.** Es otro despliegue y otra credencial de larga vida, y la clave no dice qué persona actúa.
- **Aceptar el token que el cliente presenta a la pasarela.** Ese token está emitido para la pasarela; aceptarlo aquí permitiría reutilizar en Kuestor un token pensado para otro servicio. La pasarela lo canjea por uno con la audiencia de Kuestor.
- **Herramientas que escriban JSON de `asistencia/` directamente.** Es lo que se quiere dejar de hacer: salta las validaciones de cada ruta.
- **Permitir el envío real con una confirmación en el cliente.** La confirmación del cliente es una declaración del agente, no un acto del titular.

## Consecuencias

- Sin `KUESTOR_MCP_AUDIENCIA` no existe `/mcp`. Con ella hacen falta `KUESTOR_OIDC_EMISOR` y `KUESTOR_MCP_SOLICITANTES`.
- Las direcciones de un solo uso viven en la memoria del proceso: un reinicio las invalida, y el despliegue sigue siendo de una réplica.
- Una ruta nueva del panel no aparece sola por MCP: hay que declarar su herramienta, con su esquema y su permiso.
- Lo que solo existía como orden de terminal (retirar un expediente, por ejemplo) necesita su ruta antes de tener herramienta; mientras no la tenga, sigue siendo de terminal.
