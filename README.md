# Kuestor

Fuente de verdad de las presentaciones fiscales de un obligado tributario: qué toca, qué está preparado, qué se presentó y con qué justificante. Software libre de Zetesis Labs: la aplicación con licencia [GPLv3](LICENSE) y los paquetes de `modelos/` con licencia [MIT](modelos/LICENSE); escrito en Go con un panel en React.

## Para quién

Para una persona autónoma de Bizkaia que lleva su Libro Registro de Operaciones Económicas (LROE, modelo 140) en Batuz y quiere tener en un sitio propio su libro, sus declaraciones y sus justificantes, sin depender del panel de un programa de facturación. Cada instalación guarda los datos de quien la usa; el repositorio no lleva datos de nadie.

## Cómo se ve

![Inicio: qué toca ahora y el IVA del ejercicio trimestre a trimestre](docs/capturas/inicio.png)

![Revisiones: lo que pide una decisión, con su tratamiento](docs/capturas/revisiones.png)

![Envíos a Hacienda: cada expediente, ensayado en pruebas antes de ir al LROE real](docs/capturas/envios.png)

Las capturas son de una instancia inventada. El panel entero se puede [recorrer en el navegador](https://zetesis-labs.github.io/kuestor/), pantalla a pantalla, sin instalar nada, y probar contra una Hacienda simulada sin certificado ni datos propios: [historias del panel y demostración](docs/historias.md).

## Qué hace

- **Agenda:** el calendario de obligaciones y vencimientos de Bizkaia según el perfil del obligado, y qué toca hoy.
- **Libro:** consulta el LROE con tu certificado y conserva lo recibido. Da de alta, corrige y anula facturas recibidas, gastos sin factura y bienes de inversión, uno a uno o por lotes. Cada envío se ensaya antes en el entorno de pruebas de Batuz y se comprueba después contra el libro.
- **IVA:** recompone el 303 y el 390 casilla a casilla desde el libro, señala lo que no puede calcular y prepara los documentos.
- **Intracomunitarias:** prepara y exporta el 349, con comprobación de los NIF en VIES.
- **Expedientes:** por cada declaración, lo preparado, lo presentado, su justificante y las decisiones tomadas, sin reescribir lo anterior.
- **Acceso:** usuarios con rol de titular, colaborador o lectura; entrada opcional con un proveedor OIDC, y acceso para agentes por MCP sin envío real.

## Qué no hace

- No emite facturas ni TicketBAI: eso sigue en un software garante.
- No presenta declaraciones: Bizkaia no ofrece un servicio web para ello y las presenta el titular en la sede. Kuestor prepara, conserva y contrasta.
- No lleva el IRPF ni cuentas bancarias, y solo conoce el territorio de Bizkaia.
- No es asesoramiento fiscal. Lo que se envía al LROE es una escritura real ante Hacienda y la decide y la pulsa el titular.

## Instalar

Con Docker, en una máquina propia:

```sh
cp .env.ejemplo .env      # y rellena las tres claves
docker compose up -d
```

Después se da de alta el obligado y su usuario y se entra en http://127.0.0.1:5180. Los pasos completos, las copias de seguridad y la actualización están en [docs/instalacion.md](docs/instalacion.md). Para Kubernetes, [docs/despliegue.md](docs/despliegue.md).

La imagen se publica en `ghcr.io/zetesis-labs/kuestor` con cada versión.

### Aplicación de escritorio

La aplicación de escritorio permite crear una instancia en este equipo, sin Docker, o entrar en un servidor Kuestor por HTTPS. En modo local se puede cifrar la base al crearla. Cada [versión](https://github.com/Zetesis-Labs/kuestor/releases) trae los instaladores de macOS (Apple Silicon e Intel) y de Windows x64, junto a las fuentes de Poppler que incorporan. No están firmados:

- macOS los bloquea la primera vez: Ajustes del Sistema › Privacidad y seguridad › «Abrir igualmente», o `xattr -dr com.apple.quarantine /Applications/Kuestor.app`.
- Windows avisa con SmartScreen: «Más información» › «Ejecutar de todas formas». Necesita además el [Visual C++ Redistributable x64](https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist).

Solo el paquete de Apple Silicon se ha probado de principio a fin en un equipo real. [Aplicación de escritorio y empaquetado](docs/escritorio.md).

## Estado

Versión 0.x, con una instancia real en uso desde octubre de 2026. El [roadmap](docs/roadmap.md) dice qué está cerrado, con qué pruebas, y qué queda: entre otras cosas, la integración del 110 y el 190 en el panel, la aceptación del borrador oficial de IVA contra el servicio real y el IRPF.

## Documentación

- Decisiones de arquitectura: `docs/adr/`. Modelo de datos: `docs/modelo-de-datos.md`. Vocabulario: `CONTEXT.md`. Guía para agentes y personas: `CLAUDE.md`.
- Configuración fiscal: [perfil, obligaciones, vigencias y calendarios](docs/perfil-obligaciones-calendario.md).
- Facturas recibidas: [entrada desde PDF, revisión y alta en el LROE](docs/facturas-recibidas.md).
- Gastos sin factura: [modificar el importe del 2.2 desde la anotación existente](docs/modificacion-gastos-sin-factura.md).
- Operaciones del libro: [correcciones, traslados entre ejercicios, anulaciones y lotes](docs/operaciones-y-lotes-lroe.md).
- Anulación de anotaciones: [facturas recibidas 2.1 con ensayo y comprobación posterior](docs/anulacion-facturas-recibidas.md).
- Envíos sin respuesta: [consultar y conciliar el resultado sin reenviar](docs/conciliacion-lroe.md).
- IVA: [alcance del cálculo 303/390](docs/investigacion/r05-matriz-iva.md) y [solicitud, recogida y comparación del borrador oficial](docs/borradores-iva.md).
- Intracomunitarias: [preparación y exportación del modelo 349 de Bizkaia](docs/modelo349.md), con diez claves, rectificaciones, sustitutivas y documentos conservados en el expediente para 2026.
- Agentes: [acceso por MCP](docs/mcp.md).
- Interfaz: [dónde encontrar cada función y próximos hitos](docs/plan-interfaz.md).
- Historias del panel: [Storybook con una instancia inventada y cómo se regenera](docs/historias.md).

El producto se desarrolló en un repositorio privado antes de publicarse. Los PR que los documentos citan por número son de ese repositorio y no existen en este.

## Bibliotecas de modelos

`modelos/` contiene un paquete de Go por modelo, independiente del resto de Kuestor: [303/2026](modelos/modelo303/README.md), [390/2025](modelos/modelo390/README.md), [349/2026](modelos/modelo349/README.md) y [110](modelos/modelo110/README.md). Calculan, validan y generan los ficheros y documentos de cada modelo, y se contrastan con los módulos oficiales de BILA. [Capacidades y trabajo pendiente](docs/plan-paquetes-iva.md). Las bibliotecas de IVA todavía no sustituyen el motor del producto. Todo lo que hay bajo `modelos/` se publica con licencia [MIT](modelos/LICENSE), para que pueda usarse en cualquier programa.

## Desarrollo

Todo corre en el devcontainer (`.devcontainer/`): abre el repositorio en él, o `docker compose -f .devcontainer/compose.yaml up -d` y entra en el servicio `app`. Dentro: `go build ./... && cd panel && pnpm install && pnpm build`, y `go run ./cmd/kuestor servir`. El panel queda en http://127.0.0.1:5180.

- Pruebas: [suite local sin servicio fiscal y contrato manual con el sandbox de Bizkaia](docs/testing.md).
- Cómo contribuir: [CONTRIBUTING.md](CONTRIBUTING.md). Fallos de seguridad: [SECURITY.md](SECURITY.md).
- Cargar una instancia existente: `go run ./cmd/kuestor migrar -raiz <archivo> -config ~/.config/archivo-fiscal -correo <correo> -fichero-contrasena ~/.config/kuestor/contrasena-inicial.txt`.

## Material de terceros

Kuestor no tiene relación con la Diputación Foral de Bizkaia ni cuenta con su aval. El repositorio incluye esquemas XSD del LROE, ejemplos publicados por Bizkaia, dos plantillas de impresos y la disposición de los documentos extraída de los módulos de BILA; son obra de la Diputación, no los cubren las licencias de este repositorio y su origen y su huella constan junto a cada uno, en un `ORIGEN.md` o en el propio fichero. Las licencias de las dependencias que lo exigen están en `third_party/licencias/`.
