# Poppler WASI para escritorio

`internal/lectorpdf` selecciona dos implementaciones mediante la etiqueta Go `kuestor_escritorio`:

- Sin etiqueta, el servidor invoca `pdftotext` y `pdfinfo` del sistema. Docker sigue instalando `poppler-utils`; el servidor Linux conserva esta ruta.
- Con `-tags kuestor_escritorio`, el binario embebe Poppler 22.12.0 compilado a WASI y lo ejecuta con wazero. El titular eligió distribuir el ejecutable combinado bajo GPL; esta build selecciona GPL-3.0-only para que las licencias de Poppler y Apache-2.0 de wazero sean compatibles. Desde el ADR 0021 la aplicación entera se publica con esa misma licencia y solo `modelos/` sigue en MIT.

## Reconstrucción de WASM

Construir y ejecutar el contenedor desde la raíz del repo, en Linux arm64 o una VM Linux arm64:

```sh
docker build -t kuestor-poppler-wasm:22.12.0 tools/poppler-wasm
docker run --rm -v "$PWD:/workspace" -w /workspace kuestor-poppler-wasm:22.12.0
```

La receta fija Poppler 22.12.0 y FreeType 2.13.2 con SHA-256 de sus archivos oficiales, wasi-sdk 25.0 por URL de release y la imagen base Debian por digest. `internal/lectorpdf/SHA256SUMS` comprueba las salidas; dos compilaciones consecutivas en el mismo entorno produjeron los mismos hashes. El script copia los textos upstream de licencia en `third_party/licencias/`.

El sidecar de escritorio debe compilarse con `-tags kuestor_escritorio`; sin esa etiqueta Go no enlaza wazero ni los módulos WASM. Pruebas:

```sh
go test ./internal/lectorpdf ./internal/extraccion
go test -tags kuestor_escritorio ./internal/lectorpdf ./internal/extraccion
```

Ambas rutas prueban texto maquetado, cajas `-bbox`, `pdfinfo`, rutas relativas y el límite de salida.

## Fuente para distribuir

Para preparar junto al bundle un archivo con el código completo de Poppler y FreeType, los avisos, módulos WASM, headers de compatibilidad y receta:

```sh
docker run --rm --entrypoint /bin/sh \
  -v "$PWD:/workspace" -w /workspace kuestor-poppler-wasm:22.12.0 \
  tools/poppler-wasm/package-source.sh /workspace/dist
```

El archivo resultante `dist/kuestor-poppler-source-22.12.0.tar.gz` contiene las fuentes upstream completas de Poppler y FreeType, la receta, módulos WASM y el código de integración de PDF. Incluye `SOURCE-TREE.txt` con la referencia Git de Kuestor. Cada versión publicada lo adjunta junto a los instaladores de escritorio (`.github/workflows/escritorio.yaml`); el código completo de Kuestor de esa versión es el del repositorio en su etiqueta.

## Límites de la compilación WASI

Los headers de compatibilidad sirven solo para esta compilación secuencial. Las operaciones de mutex de Poppler son no-op, las consultas de usuario que no ofrece WASI no devuelven entrada y un `longjmp` no soportado aborta el módulo; wazero devuelve ese fallo como error de PDF. No activar hilos WASI ni reutilizar este build como port general de Poppler.

Cada ejecución monta solo lectura el directorio del PDF, crea una instancia WASI temporal y limita stdout a 8 MiB para texto o 32 MiB para cajas; stderr tiene un límite de 8 KiB. No carga ejecutables ni bibliotecas del host.

## Licencias

Poppler combina código original Xpdf con cambios del proyecto: el `README-XPDF` de Poppler 22.12 permite elegir GPL v2-only, GPL v3-only o GPL v2/3 para el código original; las modificaciones de `pdftotext.cc` declaran GPL v2 o posterior. FreeType permite FTL o GPL v2 o posterior. Esta build selecciona GPLv3 para los componentes que lo permiten. wazero v1.12.0 tiene licencia Apache-2.0; la [Apache Software Foundation confirma la compatibilidad de Apache-2.0 con proyectos GPLv3](https://www.apache.org/licenses/GPL-compatibility.html). Por eso la distribución combinada se marca GPL-3.0-only; no se marca GPL-2.0-or-later.

Los avisos están en `third_party/licencias/poppler/`, `third_party/licencias/freetype/`, `third_party/licencias/wasi-libc/` (la libc del WASI SDK 25 que va compilada dentro: musl y cloudlibc) y, para wazero, en `third_party/licencias/go.txt`. El bundle debe entregar esos avisos y el archivo de fuentes anterior junto al binario. Cada versión publicada adjunta ese archivo de fuentes junto a sus instaladores.
