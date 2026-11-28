#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" != "--contenedor" && "${1:-}" != "--sandbox" ]]; then
  exec docker exec -e KUESTOR_E2E_FILTRO="${KUESTOR_E2E_FILTRO:-}" "${KUESTOR_TEST_CONTENEDOR:-kuestor_devcontainer-app-1}" bash -lc 'cd /workspace && bash scripts/probar-vertical.sh --contenedor'
fi
cd /workspace
if [[ "${1:-}" == "--contenedor" ]]; then
  bash scripts/probar-local.sh --contenedor
  exec python3 scripts/entorno-lroe.py bash scripts/probar-vertical.sh --sandbox
fi
if [[ "${KUESTOR_TEST_LROE_REMOTO:-}" != 1 ]]; then
  echo 'La vertical necesita el entorno oficial de pruebas configurado' >&2
  exit 1
fi
unset HOLDED_API_KEY
export KUESTOR_TEST_BD_URL="${KUESTOR_TEST_BD_URL:-postgres://kuestor:kuestor@postgres:5432/kuestor_test?sslmode=disable}"
export KUESTOR_TEST_S3_ENDPOINT="${KUESTOR_TEST_S3_ENDPOINT:-http://rustfs:9000}"
export KUESTOR_TEST_S3_CLAVE="${KUESTOR_TEST_S3_CLAVE:-kuestor}"
export KUESTOR_TEST_S3_SECRETO="${KUESTOR_TEST_S3_SECRETO:-kuestor-secreto}"
export KUESTOR_E2E_URL=http://127.0.0.1:5181
(cd panel && node --input-type=module -e 'import { chromium } from "@playwright/test"; const browser = await chromium.launch(); await browser.close();')
if curl -fsS --max-time 2 "$KUESTOR_E2E_URL/__sandbox/contexto" >/dev/null 2>&1; then
  echo 'El puerto 5181 ya tiene una instancia de pruebas' >&2
  exit 1
fi
mkdir -p "$KUESTOR_TEST_LROE_ARTEFACTOS"
registro=$(mktemp -d "$KUESTOR_TEST_LROE_ARTEFACTOS/navegador-XXXXXX")
export KUESTOR_TEST_LROE_ARTEFACTOS="$registro"
export XDG_CONFIG_HOME="$registro/config"
mkdir -p "$XDG_CONFIG_HOME"
servidor_pid=''
limpiar() {
  codigo=$?
  if [[ -n "$servidor_pid" ]]; then
    kill -TERM "$servidor_pid" 2>/dev/null || true
    if ! wait "$servidor_pid"; then
      cat "$registro/servidor.log"
      codigo=1
    fi
  fi
  echo "Evidencias del sandbox oficial: $registro"
  exit "$codigo"
}
trap limpiar EXIT

go build -o "$registro/kuestor-sandbox" ./cmd/kuestor-sandbox
"$registro/kuestor-sandbox" > "$registro/servidor.log" 2>&1 &
servidor_pid=$!
listo=0
for intento in {1..120}; do
  if curl -fsS --max-time 2 "$KUESTOR_E2E_URL/__sandbox/contexto" >/dev/null 2>&1; then listo=1; break; fi
  if ! kill -0 "$servidor_pid" 2>/dev/null; then cat "$registro/servidor.log"; exit 1; fi
  sleep 1
done
if [[ "$listo" != 1 ]]; then cat "$registro/servidor.log"; echo 'El servidor no arrancó' >&2; exit 1; fi
filtro=()
if [[ -n "${KUESTOR_E2E_FILTRO:-}" ]]; then filtro=(--grep "$KUESTOR_E2E_FILTRO"); fi
(cd panel && pnpm exec playwright test "${filtro[@]}")
echo 'PASS navegador contra el sandbox oficial de Bizkaia'
