# Devcontainer de kuestor

Servicios (proyecto compose `kuestor_devcontainer`): `app` (Go 1.26, Node 22, pnpm, sqlc, goose, xmllint, pdftotext, cliente de PostgreSQL), `postgres` (17) y `rustfs` (1.0.3).

## Primer arranque

1. `cp .devcontainer/.env.ejemplo .devcontainer/.env` y rellena `KUESTOR_CLAVE_SECRETOS` con `openssl rand -base64 32`. El `.env` no se commitea.
2. `docker compose -f .devcontainer/compose.yaml up -d --build`.
3. `docker compose -f .devcontainer/compose.yaml exec app bash -l` (el `-l` carga el PATH de Go).

## Puertos del anfitrión

| Puerto | Servicio |
| --- | --- |
| 5180 | panel y API |
| 5434 | PostgreSQL |
| 9400 | RustFS (API S3) |
| 9401 | RustFS (consola) |

## Notas

- RustFS no necesita más configuración que las variables del compose. Sin credenciales, `curl http://rustfs:9000` devuelve un XML `AccessDenied`: es la respuesta normal de S3.
- El cubo `kuestor` no existe de partida; lo crea la aplicación con `AsegurarCubo`.
- Los datos viven en los volúmenes `kuestor_postgres` y `kuestor_rustfs`; `docker compose down -v` los borra.
- La [suite local sin servicio fiscal](../docs/testing.md) usa otro proyecto compose, `kuestor_pruebas`, con base `kuestor_test` y RustFS aislados. El contrato y el navegador contra el sandbox oficial se ejecutan manualmente con el devcontainer habitual y un `.env` privado de la raíz (permisos `0600`); no se envían credenciales a CI.
