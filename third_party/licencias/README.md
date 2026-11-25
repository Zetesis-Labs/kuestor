# Licencias de dependencias añadidas para DEFLATE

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

`modernc.org/libz` traduce zlib 1.3.2 a Go; se conserva su aviso zlib junto
al aviso BSD de la traducción. El `Dockerfile` instala este directorio en
`/usr/share/doc/kuestor/licencias/`. El aviso de `pdf417`, que ya vive en
`modelos/modelo349/internal/pdf417/LICENSE`, se copia al mismo destino.
