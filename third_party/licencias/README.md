# Avisos de licencias de terceros

La imagen de Docker copia este directorio en `/usr/share/doc/kuestor/licencias/` y el paquete de escritorio en `licencias/terceros/`, junto a las dos licencias de Kuestor y al aviso de `pdf417` (`modelos/modelo349/internal/pdf417/LICENSE`).

## Compatibilidad con la GPLv3

Revisado el 28/11/2026 sobre lo que se distribuye de verdad, no sobre lo que declaran los manifiestos:

- los 57 módulos Go que enlaza `kuestor`, tanto el servidor de la imagen como el escritorio de macOS y Windows;
- los 81 paquetes que acaban en el panel compilado;
- los 226 crates que enlaza la ventana de escritorio;
- Poppler, FreeType y la libc de WASI del lector de PDF;
- las tres fuentes.

Todas las licencias permiten distribuirlos dentro de una obra GPL-3.0-only:

- MIT, BSD-2-Clause, BSD-3-Clause, ISC, 0BSD, Zlib, Unicode-3.0, Unlicense y CC0;
- Apache-2.0, compatible con la versión 3 y no con la 2;
- MPL-2.0, en cuatro crates de Servo (`cssparser`, `selectors`, `dtoa-short` y `option-ext`), ninguno marcado «Incompatible With Secondary Licenses»;
- GPL de Poppler y FreeType, de la que el escritorio elige la versión 3;
- OFL-1.1 de las fuentes.

No hay ninguna GPLv2 sin «o posterior», EPL, SSPL, AGPL ni licencia propietaria. Las licencias de las herramientas que solo se usan para compilar (Vite, Storybook, `shadcn`, Tailwind o `lightningcss`) no cuentan, porque no viajan con el producto. La excepción es el CSS que Tailwind genera, que sí viaja y por eso figura en el aviso.

## Ficheros

| Fichero | Qué cubre | Cómo se mantiene |
| --- | --- | --- |
| `go.txt` | Módulos Go enlazados en `kuestor`: servidor `linux/amd64` y escritorio `darwin/arm64`, `darwin/amd64` y `windows/amd64` con `-tags kuestor_escritorio` | Generado |
| `panel.txt` | Paquetes del panel compilado, según los mapas de fuentes de Vite, más el CSS de Tailwind, `tw-animate-css`, el ayudante de precarga de Vite y las fuentes | Generado |
| `escritorio-rust.txt` | Crates enlazados en la ventana Tauri para macOS y Windows; no entran las macros ni sus dependencias, que solo se usan al compilar | Generado |
| `poppler/`, `freetype/` | Poppler 22.12.0 y FreeType 2.13.2, compilados a WebAssembly en el escritorio | `tools/poppler-wasm/build.sh` |
| `wasi-libc/` | La libc del WASI SDK 25 que va compilada dentro de ese Poppler: musl (MIT) y cloudlibc (BSD-2-Clause). libc++ y compiler-rt llevan la excepción LLVM, que no pide aviso en el binario | Copiados de `WebAssembly/wasi-libc` en `574b88d`, el commit de la etiqueta `wasi-sdk-25` |
| `fuentes/` | Inter, Manrope e IBM Plex Mono (SIL Open Font License 1.1) | A mano, al cambiar de versión |

Los tres ficheros generados salen de `scripts/avisos-terceros.py`:

```sh
python3 scripts/avisos-terceros.py generar go panel   # en el contenedor de pruebas
python3 scripts/avisos-terceros.py generar rust       # donde haya cargo
```

`scripts/probar-local.sh` comprueba que `go.txt` y `panel.txt` están al día. El flujo de escritorio comprueba `escritorio-rust.txt` antes de construir los instaladores. Si una dependencia cambia y no se regeneran, fallan.

El generador sigue tres reglas:

- Cuando un paquete se ofrece con varias licencias y una es MIT, se elige MIT y la lista lo indica.
- Un texto idéntico a otro ya reproducido se cita en vez de repetirse.
- Un paquete que no trae su texto de licencia aparece con su autoría y con una referencia al texto de otro paquete con la misma licencia. Si no hay ninguno, el generador falla.

## Lo que queda abierto

- **La biblioteca nativa de Turso.** El módulo `github.com/tursodatabase/turso-go-platform-libs` incrusta ya compilada la biblioteca de Turso (MIT, en `go.txt`). La usa la base local del escritorio, aunque el binario del servidor también la lleva. Ese módulo no trae los avisos de los crates Rust con los que Turso compila la biblioteca, y aquí tampoco están.

## Código fuente correspondiente

La GPLv3 obliga a quien distribuye el ejecutable a ofrecer el código que lo produce. Para cada versión:

- **Kuestor:** el repositorio en la etiqueta de esa versión.
- **Dependencias de Go, del panel y de la ventana:** las fijan `go.sum`, `panel/pnpm-lock.yaml` y `escritorio/src-tauri/Cargo.lock` de esa etiqueta. Su código está en el proxy de módulos de Go, en el registro de npm y en crates.io.
- **Poppler y FreeType, con su receta:** `kuestor-poppler-source-22.12.0.tar.gz`, adjunto a cada versión.
- **Turso:** `tursodatabase/turso` en la etiqueta `v0.8.4`.
- **wasi-libc:** `WebAssembly/wasi-sdk` en la etiqueta `wasi-sdk-25`.
