#!/usr/bin/env bash
# Instancia de demostración para las historias del panel: arranca cmd/kuestor-demo (el producto real sobre una
# Hacienda simulada en memoria, con una autónoma inventada y dos ejercicios de libro, envíos y declaraciones) y
# recorre el panel con un navegador guardando lo que responde el servidor en panel/src/historias/instancia/.
# Nada se escribe a mano, ningún dato es de una persona real y no se abre red hacia Hacienda.
#
# Se lanza desde el anfitrión con el devcontainer en marcha (KUESTOR_TEST_CONTENEDOR para otro contenedor).
# KUESTOR_DEMO_CAPTURAS=<carpeta> guarda además una imagen de cada pantalla; KUESTOR_DEMO_BINARIO=<ruta> usa un
# binario ya compilado.
set -euo pipefail

if [[ "${1:-}" != "--contenedor" ]]; then
  exec docker exec -e KUESTOR_DEMO_CAPTURAS="${KUESTOR_DEMO_CAPTURAS:-}" -e KUESTOR_DEMO_BINARIO="${KUESTOR_DEMO_BINARIO:-}" "${KUESTOR_TEST_CONTENEDOR:-kuestor_devcontainer-app-1}" bash -lc 'cd /workspace && bash scripts/instancia-demo.sh --contenedor'
fi
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export KUESTOR_TEST_BD_URL="${KUESTOR_TEST_BD_URL:-postgres://kuestor:kuestor@postgres:5432/kuestor_test?sslmode=disable}"
export KUESTOR_TEST_S3_ENDPOINT="${KUESTOR_TEST_S3_ENDPOINT:-http://rustfs:9000}"
export KUESTOR_TEST_S3_CLAVE="${KUESTOR_TEST_S3_CLAVE:-kuestor}"
export KUESTOR_TEST_S3_SECRETO="${KUESTOR_TEST_S3_SECRETO:-kuestor-secreto}"
puerto="${KUESTOR_DEMO_PUERTO:-5187}"
trabajo=$(mktemp -d)
servidor_pid=''

limpiar() {
  codigo=$?
  if [[ -n "$servidor_pid" ]]; then
    kill -TERM "$servidor_pid" 2>/dev/null || true
    wait "$servidor_pid" 2>/dev/null || true
  fi
  if [[ $codigo -ne 0 && -f "$trabajo/servidor.log" ]]; then tail -40 "$trabajo/servidor.log"; fi
  rm -rf "$trabajo"
  exit "$codigo"
}
trap limpiar EXIT

for programa in go pnpm curl; do
  command -v "$programa" >/dev/null || { echo "Falta requisito: $programa" >&2; exit 1; }
done

echo '== Panel y servidor de demostración'
(cd panel && pnpm build > "$trabajo/panel.log" 2>&1) || { cat "$trabajo/panel.log"; exit 1; }
binario="${KUESTOR_DEMO_BINARIO:-}"
if [[ -z "$binario" ]]; then
  binario="$trabajo/kuestor-demo"
  go build -o "$binario" ./cmd/kuestor-demo
fi

echo "== Instancia en el puerto $puerto"
"$binario" -panel "$PWD/panel/dist" -direccion "127.0.0.1:$puerto" > "$trabajo/servidor.log" 2>&1 &
servidor_pid=$!
for _ in $(seq 1 180); do
  curl -fsS --max-time 2 "http://127.0.0.1:$puerto/salud" >/dev/null 2>&1 && break
  kill -0 "$servidor_pid" 2>/dev/null || { echo 'El servidor de demostración no arrancó' >&2; exit 1; }
  sleep 1
done
curl -fsS "http://127.0.0.1:$puerto/salud" >/dev/null

echo '== Captura con el navegador'
(cd panel && KUESTOR_DEMO_URL="http://127.0.0.1:$puerto" pnpm exec playwright test --config playwright.demo.config.ts)
echo "Instancia capturada en panel/src/historias/instancia ($(find panel/src/historias/instancia -type f | wc -l) respuestas)"
