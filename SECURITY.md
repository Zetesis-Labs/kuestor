# Seguridad

Kuestor guarda certificados digitales y datos fiscales, y escribe en el libro de un contribuyente. Un fallo de seguridad se trata con prioridad.

## Avisar de un fallo

No abras un issue público. Usa el aviso privado de GitHub: pestaña **Security** del repositorio › **Report a vulnerability**. Cuenta qué versión usas, cómo se reproduce y qué alcance le ves. No incluyas datos reales de ningún contribuyente.

Recibirás respuesta en cuanto se pueda revisar. Kuestor lo mantiene una persona en su tiempo; no hay plazos garantizados ni recompensas.

## Qué versiones se corrigen

La última versión publicada. Antes de la 1.0 no se mantienen ramas anteriores.

## Lo que conviene saber al desplegarlo

- El certificado `.p12` se guarda cifrado en la base con `KUESTOR_CLAVE_SECRETOS`; su contraseña solo se guarda si el titular lo elige ([ADR 0017](docs/adr/0017-contrasena-del-certificado-guardada-si-el-titular-lo-elige.md)). Quien tenga la base y esa clave tiene el certificado.
- El panel no está pensado para estar abierto a Internet: sírvelo en una red privada o detrás de TLS, con `KUESTOR_COOKIE_SEGURA=1` ([instalación](docs/instalacion.md)).
- El envío real al LROE exige el rol de titular, y por MCP no hay envío real ([ADR 0018](docs/adr/0018-acceso-por-mcp-con-identidad-del-proveedor.md)).
