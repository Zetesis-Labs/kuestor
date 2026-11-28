# Contribuir a Kuestor

Gracias por el interés. Kuestor maneja datos fiscales y escribe en el libro de un contribuyente ante Hacienda, así que se cuida más la corrección que la velocidad.

## Antes de escribir código

- Abre un issue contando el caso: qué intentabas hacer, con qué modelo o capítulo del libro y qué pasó. Para una función nueva, cuéntala antes de implementarla; el alcance fiscal está acotado a propósito ([roadmap](docs/roadmap.md)).
- **Nunca pegues datos reales** en un issue, un PR o una prueba: ni NIF, ni facturas, ni respuestas de Batuz sin anonimizar. Usa las identidades sintéticas de las pruebas (`00000000T`, `12345678Z`) o los ejemplos que publica Bizkaia.
- Un fallo de seguridad no va en un issue: sigue [SECURITY.md](SECURITY.md).

## Entorno

Todo corre en el devcontainer ([.devcontainer/README.md](.devcontainer/README.md)); no hace falta instalar Go ni Node en tu máquina. Dentro:

```sh
go build ./...
go test ./cmd/... ./internal/... ./modelos/...
cd panel && pnpm install && pnpm test && pnpm lint && pnpm build
```

La suite completa, con PostgreSQL, RustFS y navegador, es `bash scripts/probar-local.sh` ([docs/testing.md](docs/testing.md)). No necesita certificado ni llama a ningún servicio fiscal.

Para trabajar en la interfaz sin servidor ni datos, `cd panel && pnpm historias` abre el panel sobre una instancia inventada ([docs/historias.md](docs/historias.md)). Una pantalla nueva lleva su historia.

## Reglas del código

Las detalla [CLAUDE.md](CLAUDE.md), que sirve igual para personas y para agentes. Las que más se incumplen:

- Castellano en nombres, mensajes y documentación.
- Ningún dato de un obligado concreto en el código ni en las pruebas.
- Importes en `NUMERIC` o en céntimos, nunca en coma flotante.
- `internal/nucleo` son funciones puras con su test al lado, sin SQL ni red.
- Las migraciones solo añaden; el código generado por sqlc no se edita a mano.
- Sin comentarios salvo los de paquete y los de funciones exportadas.
- Una decisión difícil de deshacer se registra como ADR en `docs/adr/`.
- Una dependencia nueva tiene que tener una licencia compatible con la GPLv3 (o con la MIT, si entra en `modelos/`). Al cambiar dependencias se regeneran los avisos de `third_party/licencias/` con `scripts/avisos-terceros.py`; si no, la suite falla ([third_party/licencias/README.md](third_party/licencias/README.md)).

## Commits y PR

- Commits convencionales (`feat:`, `fix:`, `docs:`, `test:`…): de ellos salen la versión y el changelog. El título del PR también.
- Un PR por cambio cerrado, con sus pruebas. Un cambio fiscal cita su fuente oficial.
- Las pruebas de un PR abierto desde un fork no se ejecutan solas: las lanza quien mantiene el repositorio después de revisarlo.

Al contribuir aceptas que tu aportación se publique con la licencia de la parte que tocas: [MIT](modelos/LICENSE) en `modelos/` y [GPLv3](LICENSE) en el resto.
