#!/bin/sh
set -eu

ROOT=/workspace
WORK=/tmp/poppler-wasm-build
SDK=/opt/wasi-sdk-25.0-arm64-linux
POPPLER_VERSION=22.12.0
FREETYPE_VERSION=2.13.2
export SOURCE_DATE_EPOCH=1669852800

mkdir -p "$WORK/src" "$WORK/stubs/cxx" "$ROOT/internal/lectorpdf"
cd "$WORK/src"
curl -fsSLO "https://poppler.freedesktop.org/poppler-${POPPLER_VERSION}.tar.xz"
curl -fsSLO "https://download.savannah.gnu.org/releases/freetype/freetype-${FREETYPE_VERSION}.tar.gz"
sha256sum -c "$ROOT/tools/poppler-wasm/SHA256SUMS"
tar -xJf "poppler-${POPPLER_VERSION}.tar.xz"
tar -xzf "freetype-${FREETYPE_VERSION}.tar.gz"

cp "$ROOT/tools/poppler-wasm/stubs/setjmp.h" "$WORK/stubs/"
cp "$ROOT/tools/poppler-wasm/stubs/pwd.h" "$WORK/stubs/"
cp "$ROOT/tools/poppler-wasm/stubs/cxx/mutex" "$WORK/stubs/cxx/"

cmake -G Ninja \
  -DCMAKE_TOOLCHAIN_FILE="$SDK/share/cmake/wasi-sdk.cmake" \
  -DWASI_SDK_PREFIX="$SDK" -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX="$WORK/ft-install" \
  -DFT_DISABLE_ZLIB=ON -DFT_DISABLE_BZIP2=ON -DFT_DISABLE_PNG=ON \
  -DFT_DISABLE_HARFBUZZ=ON -DFT_DISABLE_BROTLI=ON \
  -DCMAKE_C_FLAGS="-I$WORK/stubs" -S "$WORK/src/freetype-${FREETYPE_VERSION}" \
  -B "$WORK/ft-build"
ninja -C "$WORK/ft-build" install

cmake -G Ninja \
  -DCMAKE_TOOLCHAIN_FILE="$SDK/share/cmake/wasi-sdk.cmake" \
  -DWASI_SDK_PREFIX="$SDK" -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_PREFIX_PATH="$WORK/ft-install" \
  -DCMAKE_C_FLAGS="-I$WORK/stubs" \
  -DCMAKE_CXX_FLAGS="-I$WORK/stubs/cxx -I$WORK/stubs -fno-exceptions -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_MMAN" \
  -DFREETYPE_LIBRARY="$WORK/ft-install/lib/libfreetype.a" \
  -DFREETYPE_INCLUDE_DIRS="$WORK/ft-install/include/freetype2" \
  -DFONT_CONFIGURATION=generic -DENABLE_BOOST=OFF -DENABLE_UTILS=ON \
  -DENABLE_CPP=OFF -DENABLE_GLIB=OFF -DENABLE_GOBJECT_INTROSPECTION=OFF \
  -DENABLE_QT5=OFF -DENABLE_QT6=OFF -DENABLE_LIBCURL=OFF \
  -DENABLE_ZLIB=OFF -DENABLE_LIBOPENJPEG=none -DENABLE_DCTDECODER=none \
  -DENABLE_LCMS=OFF -DENABLE_LIBTIFF=OFF -DENABLE_NSS3=OFF -DENABLE_GPGME=OFF \
  -DWITH_Cairo=OFF -DWITH_JPEG=OFF -DWITH_PNG=OFF -DBUILD_SHARED_LIBS=OFF \
  -DENABLE_SPLASH=OFF -DBUILD_GTK_TESTS=OFF -DBUILD_QT5_TESTS=OFF \
  -DBUILD_QT6_TESTS=OFF -DBUILD_CPP_TESTS=OFF -DBUILD_MANUAL_TESTS=OFF \
  -DTESTDATADIR=/tmp -S "$WORK/src/poppler-${POPPLER_VERSION}" \
  -B "$WORK/poppler-build"
ninja -C "$WORK/poppler-build" pdftotext pdfinfo
cp "$WORK/poppler-build/utils/pdftotext" "$ROOT/internal/lectorpdf/pdftotext.wasm"
cp "$WORK/poppler-build/utils/pdfinfo" "$ROOT/internal/lectorpdf/pdfinfo.wasm"
mkdir -p "$ROOT/third_party/licencias/poppler" "$ROOT/third_party/licencias/freetype"
cp "$WORK/src/poppler-${POPPLER_VERSION}/COPYING" "$ROOT/third_party/licencias/poppler/COPYING"
cp "$WORK/src/poppler-${POPPLER_VERSION}/COPYING3" "$ROOT/third_party/licencias/poppler/COPYING3"
cp "$WORK/src/poppler-${POPPLER_VERSION}/README-XPDF" "$ROOT/third_party/licencias/poppler/README-XPDF"
cp "$WORK/src/freetype-${FREETYPE_VERSION}/LICENSE.TXT" "$ROOT/third_party/licencias/freetype/LICENSE.TXT"
cp "$WORK/src/freetype-${FREETYPE_VERSION}/docs/GPLv2.TXT" "$ROOT/third_party/licencias/freetype/GPLv2.TXT"
(cd "$ROOT/internal/lectorpdf" && sha256sum -c SHA256SUMS)
