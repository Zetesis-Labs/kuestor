#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" != "--contenedor" ]]; then
  exec docker exec "${KUESTOR_TEST_CONTENEDOR:-kuestor_devcontainer-app-1}" bash -lc 'cd /workspace && bash scripts/probar-local.sh --contenedor'
fi
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export KUESTOR_TEST_LROE_REMOTO=0
export KUESTOR_TEST_VIES=0
export KUESTOR_TEST_VIES_REAL=0
unset HOLDED_API_KEY
export KUESTOR_TEST_BD_URL="${KUESTOR_TEST_BD_URL:-postgres://kuestor:kuestor@postgres:5432/kuestor_test?sslmode=disable}"
export KUESTOR_TEST_S3_ENDPOINT="${KUESTOR_TEST_S3_ENDPOINT:-http://rustfs:9000}"
export KUESTOR_TEST_S3_CLAVE="${KUESTOR_TEST_S3_CLAVE:-kuestor}"
export KUESTOR_TEST_S3_SECRETO="${KUESTOR_TEST_S3_SECRETO:-kuestor-secreto}"

for programa in go pnpm xmllint pdftotext psql curl python3; do
  command -v "$programa" >/dev/null || { echo "Falta requisito: $programa" >&2; exit 1; }
done
psql "$KUESTOR_TEST_BD_URL" -Atc 'SELECT 1' >/dev/null
python3 -m unittest discover -s scripts -p 'test_*.py'
base_registro="${KUESTOR_TEST_REGISTROS:-/tmp}"
mkdir -p "$base_registro"
registro=$(mktemp -d "$base_registro/kuestor-suite-XXXXXX")
export XDG_CONFIG_HOME="$registro/config"
mkdir -p "$XDG_CONFIG_HOME"
trap 'echo "Registros de ejecución: $registro"' EXIT

echo 'Formato, vet y detector de carreras del núcleo'
if sin_formato=$(gofmt -l ./cmd ./internal ./modelos) && [[ -n "$sin_formato" ]]; then
  echo "Ficheros sin gofmt:" "$sin_formato" >&2
  exit 1
fi
go vet ./cmd/... ./internal/... ./modelos/...
go test -race -gcflags=all=-d=checkptr=0 -count=1 ./internal/nucleo/... ./internal/expedientedeclaracion/... > "$registro/race.log" 2>&1 || { tail -60 "$registro/race.log"; exit 1; }

echo 'Pruebas Go con PostgreSQL y S3 obligatorios'
if ! go test -json -p 1 -count=1 ./cmd/... ./internal/... ./modelos/... > "$registro/go.json" 2>&1; then
  tail -100 "$registro/go.json"
  exit 1
fi
python3 - "$registro/go.json" <<'PY'
import json,sys
omitidos=[]
for linea in open(sys.argv[1]):
 try: evento=json.loads(linea)
 except json.JSONDecodeError: continue
 if evento.get('Action')=='skip' and evento.get('Test') and not evento.get('Package','').endswith('/pruebas/remoto'):
  omitidos.append(evento.get('Package','')+' '+evento.get('Test',''))
if omitidos: raise SystemExit('Pruebas locales omitidas: '+', '.join(omitidos))
print('PASS Go; contratos remotos excluidos expresamente')
PY

go test -tags kuestor_escritorio ./internal/lectorpdf ./internal/extraccion ./cmd/kuestor
go build -o "$registro/kuestor" ./cmd/kuestor
(
 cd panel
 pnpm test > "$registro/panel.log" 2>&1 || { cat "$registro/panel.log"; exit 1; }
 pnpm lint > "$registro/lint.log" 2>&1 || { cat "$registro/lint.log"; exit 1; }
 pnpm build > "$registro/build.log" 2>&1 || { cat "$registro/build.log"; exit 1; }
)
python3 scripts/avisos-terceros.py comprobar go panel
echo 'PASS suite local: Go, PostgreSQL/S3, modelos, lint y compilación; no se ha llamado al LROE'
