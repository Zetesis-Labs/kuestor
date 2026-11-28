#!/bin/sh
set -eu

ROOT=${KUESTOR_RAIZ:-/workspace}
DEST=${1:?uso: package-source.sh <directorio-destino>}
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT HUP INT TERM
mkdir -p "$DEST"
cd "$WORK"
curl -fsSLO https://poppler.freedesktop.org/poppler-22.12.0.tar.xz
curl -fsSLO https://download.savannah.gnu.org/releases/freetype/freetype-2.13.2.tar.gz
cp "$ROOT/tools/poppler-wasm/SHA256SUMS" .
sha256sum -c SHA256SUMS
mkdir -p kuestor-pdf-source/receta kuestor-pdf-source/licencias kuestor-pdf-source/codigo
cp poppler-22.12.0.tar.xz freetype-2.13.2.tar.gz SHA256SUMS kuestor-pdf-source/
cp "$ROOT/tools/poppler-wasm/README.md" "$ROOT/tools/poppler-wasm/Dockerfile" \
  "$ROOT/tools/poppler-wasm/build.sh" "$ROOT/tools/poppler-wasm/package-source.sh" \
  "$ROOT/tools/poppler-wasm/SHA256SUMS" \
  kuestor-pdf-source/receta/
cp -R "$ROOT/tools/poppler-wasm/stubs" kuestor-pdf-source/receta/
cp "$ROOT/third_party/licencias/poppler/COPYING" \
  "$ROOT/third_party/licencias/poppler/COPYING3" \
  "$ROOT/third_party/licencias/poppler/README-XPDF" \
  kuestor-pdf-source/licencias/
cp "$ROOT/third_party/licencias/freetype/LICENSE.TXT" \
  "$ROOT/third_party/licencias/freetype/GPLv2.TXT" kuestor-pdf-source/licencias/
cp "$ROOT/third_party/licencias/go.txt" kuestor-pdf-source/licencias/go.txt
cp -R "$ROOT/third_party/licencias/wasi-libc" kuestor-pdf-source/licencias/wasi-libc
cp "$ROOT/internal/lectorpdf/lectorpdf.go" \
  "$ROOT/internal/lectorpdf/lectorpdf_test.go" \
  "$ROOT/internal/lectorpdf/lectorpdf_native.go" \
  "$ROOT/internal/lectorpdf/pdftotext.wasm" \
  "$ROOT/internal/lectorpdf/pdfinfo.wasm" kuestor-pdf-source/codigo/
cp "$ROOT/go.mod" "$ROOT/go.sum" kuestor-pdf-source/codigo/
mkdir -p kuestor-pdf-source/codigo/internal/extraccion
cp "$ROOT/internal/extraccion/bizkaia.go" \
  "$ROOT/internal/extraccion/casillas.go" \
  "$ROOT/internal/extraccion/documento.go" \
  "$ROOT/internal/extraccion/documento_test.go" \
  "$ROOT/internal/extraccion/facturas.go" \
  kuestor-pdf-source/codigo/internal/extraccion/
revision=$(git -C "$ROOT" rev-parse --verify HEAD)
printf 'Kuestor, commit %s\n' "$revision" > kuestor-pdf-source/SOURCE-TREE.txt
printf 'Código completo de esa versión, con sus ficheros de dependencias: https://github.com/Zetesis-Labs/kuestor/tree/%s\n' "$revision" \
  >> kuestor-pdf-source/SOURCE-TREE.txt
mkdir -p "$DEST"
tar -czf "$DEST/kuestor-poppler-source-22.12.0.tar.gz" kuestor-pdf-source
sha256sum "$DEST/kuestor-poppler-source-22.12.0.tar.gz"
