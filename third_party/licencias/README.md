# Avisos de licencias de terceros

Los archivos de este directorio son copias literales de los textos incluidos
en los módulos Go fijados en `go.mod`, obtenidos del caché oficial de módulos
de Go durante la implementación del ZIP 349. La ruta de cada carpeta indica
el módulo y la versión exacta.

| Módulo | Versión | Textos conservados |
| --- | --- | --- |
| `modernc.org/libz` | `v0.21.2` | `LICENSE`, `LICENSE-ZLIB` |
| `modernc.org/libc` | `v1.79.0` | `LICENSE`, `LICENSE-3RD-PARTY.md` |
| `modernc.org/mathutil` | `v1.7.1` | `LICENSE` |
| `modernc.org/memory` | `v1.12.1` | `LICENSE`, `LICENSE-GO`, `LICENSE-LOGO`, `LICENSE-MMAP-GO` |
| `github.com/dustin/go-humanize` | `v1.1.0` | `LICENSE` |
| `github.com/mattn/go-isatty` | `v0.0.24` | `LICENSE` |
| `github.com/ncruces/go-strftime` | `v1.1.0` | `LICENSE` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | `LICENSE` |
| `github.com/tetratelabs/wazero` | `v1.12.0` | `LICENSE` (Apache-2.0; enlazado solo en la build de escritorio) |

`modernc.org/libz` traduce zlib 1.3.2 a Go; se conserva su aviso zlib junto
al aviso BSD de la traducción. El `Dockerfile` instala este directorio en
`/usr/share/doc/kuestor/licencias/`. El aviso de `pdf417`, que ya vive en
`modelos/modelo349/internal/pdf417/LICENSE`, se copia al mismo destino.

## Poppler para la aplicación de escritorio

| Componente | Versión | Archivos de aviso | Uso |
| --- | --- | --- | --- |
| Poppler | 22.12.0 | `poppler/COPYING`, `poppler/COPYING3`, `poppler/README-XPDF` | El código Xpdf permite GPLv2-only, GPLv3-only o GPLv2/3; las modificaciones Poppler son GPLv2-or-later. El binario de escritorio elige GPLv3. |
| FreeType | 2.13.2 | `freetype/LICENSE.TXT`, `freetype/GPLv2.TXT` | Dependencia estática de Poppler WASM; se usa la opción GPLv2-or-later y se distribuye bajo GPLv3. |
| wazero | 1.12.0 | `github.com/tetratelabs/wazero/v1.12.0/LICENSE` | Apache-2.0, enlazado solo con `kuestor_escritorio`; ASF documenta compatibilidad con GPLv3. |

Las fuentes del panel se empaquetan en sus ficheros compilados, en la imagen y en el escritorio:

| Fuente | Paquete | Versión | Aviso |
| --- | --- | --- | --- |
| Inter | `@fontsource-variable/inter` | 5.3.0 | `fuentes/inter/LICENSE` (SIL Open Font License 1.1) |
| Manrope | `@fontsource-variable/manrope` | 5.3.0 | `fuentes/manrope/LICENSE` (SIL Open Font License 1.1) |
| IBM Plex Mono | `@fontsource/ibm-plex-mono` | 5.3.0 | `fuentes/ibm-plex-mono/LICENSE` (SIL Open Font License 1.1) |

La receta reproducible y el generador de fuentes para adjuntar a cada versión
están en `tools/poppler-wasm/`. El ejecutable de escritorio se distribuye bajo
GPLv3, como el resto de la aplicación (ADR 0021). Cada versión publicada adjunta
a sus instaladores `kuestor-poppler-source-22.12.0.tar.gz`; el código completo de
Kuestor de esa versión es el del repositorio en su etiqueta. Docker y el
servidor Linux siguen ejecutando los binarios de Poppler instalados por la
imagen.
