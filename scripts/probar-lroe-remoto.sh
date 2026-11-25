#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" != "--contenedor" ]]; then
  exec docker exec "${KUESTOR_TEST_CONTENEDOR:-kuestor_devcontainer-app-1}" bash -lc 'cd /workspace && bash scripts/probar-lroe-remoto.sh --contenedor'
fi
cd /workspace
exec python3 scripts/entorno-lroe.py go test -count=1 -timeout=20m -v ./internal/pruebas/remoto
