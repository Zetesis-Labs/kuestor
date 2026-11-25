#!/usr/bin/env bash
# Instancia de demostración: levanta Kuestor sobre una base y un cubo recién creados, da de alta a una
# autónoma inventada, le sube un libro de dos ejercicios generado en panel/demo/libro.ts y recorre el panel
# con un navegador guardando lo que responde el servidor en panel/src/historias/instancia/. De ahí salen los
# datos de las historias de Storybook: nada se escribe a mano y ningún dato es de una persona real.
#
# Se lanza desde el anfitrión con el devcontainer en marcha (KUESTOR_TEST_CONTENEDOR para otro contenedor).
# KUESTOR_DEMO_CAPTURAS=<carpeta> guarda además una imagen de cada pantalla.
set -euo pipefail

if [[ "${1:-}" != "--contenedor" ]]; then
  exec docker exec -e KUESTOR_DEMO_CAPTURAS="${KUESTOR_DEMO_CAPTURAS:-}" "${KUESTOR_TEST_CONTENEDOR:-kuestor_devcontainer-app-1}" bash -lc 'cd /workspace && bash scripts/instancia-demo.sh --contenedor'
fi
cd "$(dirname "${BASH_SOURCE[0]}")/.."

bd_base="${KUESTOR_TEST_BD_URL:-postgres://kuestor:kuestor@postgres:5432/kuestor_test?sslmode=disable}"
sello=$(date +%Y%m%d%H%M%S)
base_datos="demo_$sello"
bd_demo=$(python3 -c 'import sys,urllib.parse as u; p=u.urlparse(sys.argv[1]); print(u.urlunparse(p._replace(path="/"+sys.argv[2])))' "$bd_base" "$base_datos")
puerto="${KUESTOR_DEMO_PUERTO:-5187}"
trabajo=$(mktemp -d)
chmod 700 "$trabajo"
correo="ane@demo.test"
servidor_pid=''

limpiar() {
  codigo=$?
  if [[ -n "$servidor_pid" ]]; then
    kill -TERM "$servidor_pid" 2>/dev/null || true
    wait "$servidor_pid" 2>/dev/null || true
  fi
  psql "$bd_base" -qc "drop database if exists $base_datos with (force)" >/dev/null 2>&1 || true
  if [[ $codigo -ne 0 && -f "$trabajo/servidor.log" ]]; then tail -40 "$trabajo/servidor.log"; fi
  rm -rf "$trabajo"
  exit "$codigo"
}
trap limpiar EXIT

for programa in go pnpm psql curl python3 openssl; do
  command -v "$programa" >/dev/null || { echo "Falta requisito: $programa" >&2; exit 1; }
done

echo '== Panel y binario'
(cd panel && pnpm build > "$trabajo/panel.log" 2>&1) || { cat "$trabajo/panel.log"; exit 1; }
go build -o "$trabajo/kuestor" ./cmd/kuestor

echo "== Base $base_datos y alta de la obligada inventada"
psql "$bd_base" -qc "create database $base_datos" >/dev/null
export KUESTOR_BD_URL="$bd_demo"
export KUESTOR_S3_ENDPOINT="${KUESTOR_TEST_S3_ENDPOINT:-http://rustfs:9000}"
export KUESTOR_S3_REGION="${KUESTOR_S3_REGION:-us-east-1}"
export KUESTOR_S3_CLAVE="${KUESTOR_TEST_S3_CLAVE:-kuestor}"
export KUESTOR_S3_SECRETO="${KUESTOR_TEST_S3_SECRETO:-kuestor-secreto}"
export KUESTOR_S3_CUBO="demo-$sello"
export KUESTOR_CLAVE_SECRETOS=$(openssl rand -base64 32)
export KUESTOR_TRABAJO="$trabajo/arbol"
export KUESTOR_DIRECCION="127.0.0.1:$puerto"
export KUESTOR_PANEL="$PWD/panel/dist"
export KUESTOR_COOKIE_SEGURA=0
openssl rand -base64 24 > "$trabajo/contrasena"
"$trabajo/kuestor" obligados crear -nif 00000000T -nombre Ane -apellido1 Etxebarria -apellido2 Ejemplo > "$trabajo/cli.log"
"$trabajo/kuestor" usuarios crear -correo "$correo" -nombre Ane -fichero-contrasena "$trabajo/contrasena" -obligado 00000000T -rol titular >> "$trabajo/cli.log"

echo "== Servidor en el puerto $puerto"
"$trabajo/kuestor" servir > "$trabajo/servidor.log" 2>&1 &
servidor_pid=$!
for _ in $(seq 1 60); do
  curl -fsS --max-time 2 "http://127.0.0.1:$puerto/salud" >/dev/null 2>&1 && break
  kill -0 "$servidor_pid" 2>/dev/null || { echo 'El servidor no arrancó' >&2; exit 1; }
  sleep 1
done
curl -fsS "http://127.0.0.1:$puerto/salud" >/dev/null

echo '== Captura con el navegador'
(cd panel && KUESTOR_DEMO_URL="http://127.0.0.1:$puerto" KUESTOR_DEMO_CORREO="$correo" \
  KUESTOR_DEMO_CONTRASENA_FICHERO="$trabajo/contrasena" pnpm exec playwright test --config playwright.demo.config.ts)
echo "Instancia capturada en panel/src/historias/instancia ($(find panel/src/historias/instancia -type f | wc -l) respuestas)"
