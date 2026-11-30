---
status: accepted
fecha: 2026-11-30
---

# MCP con entrada OAuth propia en el servidor y un puente local en el escritorio

El ADR 0018 abrió el MCP solo a quien tiene un proveedor OIDC y una pasarela que canjea tokens, como el titular con Keycloak y Mi Cursus. Quien instala Kuestor en su servidor sin Keycloak, o usa la aplicación de escritorio, no puede conectar un agente. El 30/11/2026 el titular pide que el MCP funcione en los tres casos sin claves de API y sin montar piezas aparte.

Decidimos que Kuestor haga de servidor de autorización OAuth de su propio MCP, reutilizando la entrada y las sesiones que ya tiene, y que el escritorio ofrezca el MCP por entrada y salida estándar:

- **Una sesión de agente es una sesión.** El token de acceso que recibe un agente es el valor de una sesión de la tabla `sesion`, con la columna `agente` (el nombre del cliente) rellena. La base guarda solo su huella, caduca tras 30 días sin usarse y se retira desde Conexiones › Agentes. Su clave en la base lleva el prefijo `agente:`, así que no sirve como cookie del panel, ni en esta versión ni en una anterior, y una sesión del panel no sirve como token: el agente solo entra por `/mcp`, con los frenos del ADR 0018.
- **Entrada OAuth en el servidor.** Con `KUESTOR_URL_PUBLICA` (y fuera del escritorio) Kuestor publica los metadatos de recurso protegido (RFC 9728) y de servidor de autorización (RFC 8414), admite el registro dinámico de clientes (RFC 7591) y el flujo de código con PKCE S256, sin renovación. Para autorizar, la persona entra en el panel como siempre (contraseña o el proveedor OIDC configurado) y decide en una pantalla que dice qué cliente pide actuar como ella y a qué dirección volverá. El código vive en memoria un minuto y se usa una vez.
- **El registro no guarda nada.** El identificador del cliente lleva su nombre y sus direcciones de vuelta firmados con una clave derivada de `KUESTOR_CLAVE_SECRETOS`, como ya viaja firmada la entrada del escritorio en su cookie. Un registro que no termina no ocupa nada y nadie puede llenar la base desde fuera.
- **La pasarela sigue.** Si además hay `KUESTOR_MCP_AUDIENCIA`, `/mcp` acepta también los tokens del proveedor canjeados por la pasarela, con las reglas del ADR 0018. Los dos se distinguen por su forma: el del proveedor es un JWT.
- **Escritorio: un puente local.** El servidor de la ventana solo escucha en `127.0.0.1` y los clientes de Claude conectan los MCP remotos desde la nube, así que no hay OAuth en el escritorio. En Conexiones, la persona activa los agentes de este equipo: se abre una sesión de agente «Este equipo», que se renueva en cada arranque y se retira desde la misma lista, y su token queda en `mcp-local.json` dentro de la carpeta de datos (0600) junto al puerto del arranque en curso. `kuestor mcp -datos <carpeta>`, lanzado por el cliente MCP, pasa la entrada y la salida estándar a ese `/mcp` con ese token. Con la ventana cerrada, contesta que hay que abrir Kuestor.

## Alternativas descartadas

- **Claves de API creadas en el panel.** Más sencillas, pero contradicen el ADR 0018 y Claude, en la web y en su aplicación, solo admite OAuth o nada.
- **Una biblioteca completa de servidor OAuth (fosite, zitadel).** Resuelve mucho más de lo que hace falta: tokens JWT, renovación, introspección, revocación por RFC. Aquí basta el código con PKCE sobre las sesiones de siempre.
- **Guardar los clientes registrados en una tabla.** El registro es público: haría falta un tope y una limpieza, y la tabla tendría que decidir su sitio en la copia. El identificador firmado lo evita.
- **OAuth también en el escritorio, en el puerto local.** Claude no llega a `127.0.0.1` y el puerto cambia en cada arranque.

## Consecuencias

- Con `KUESTOR_URL_PUBLICA` existe `/mcp` aunque no haya proveedor OIDC; `KUESTOR_MCP_AUDIENCIA` pasa a ser opcional, para la pasarela.
- Cambiar `KUESTOR_CLAVE_SECRETOS` o restaurar en otra instalación invalida los clientes registrados: hay que volver a añadir el conector en el cliente.
- Cambiar la contraseña de un usuario cierra también las sesiones de sus agentes.
- Los códigos de autorización viven en la memoria del proceso: un reinicio a mitad de una autorización obliga a repetirla. El despliegue sigue siendo de una réplica.
- Una versión anterior que arranque sobre la base nueva no reconoce las sesiones de agente: sus agentes dejan de entrar hasta volver a esta.
