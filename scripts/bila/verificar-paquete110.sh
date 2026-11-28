#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ] || { [ "$#" -eq 2 ] && [ "$2" != --vigente ]; }; then
  echo "Uso: $0 /ruta/externa/bila-lab [--vigente]" >&2
  exit 2
fi
guiones="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cache="$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).expanduser().resolve())' "$1")"
argumentos_java=(--modelo-ret 110)
if [ "${2:-}" = --vigente ]; then
  bash "$guiones/ejecutar.sh" "$cache" --vigente110
  argumentos_java+=(--vigente)
else
  bash "$guiones/ejecutar.sh" "$cache" --preparar
fi
contenedor="${KUESTOR_BILA_CONTENEDOR:-kuestor_devcontainer-app-1}"
repo="${KUESTOR_BILA_REPO_CONTENEDOR:-}"
if [ -z "$repo" ]; then
  repo="$(python3 - "$guiones" "$contenedor" <<'PYRUTA'
import json, subprocess, sys
from pathlib import Path
r=Path(sys.argv[1]).resolve().parents[1]
for m in sorted(json.loads(subprocess.check_output(['docker','inspect',sys.argv[2],'--format','{{json .Mounts}}'],text=True)),key=lambda x:len(x['Source']),reverse=True):
 p=Path(m['Source']).resolve()
 if m['Type']=='bind' and r.is_relative_to(p):
  print(Path(m['Destination'])/r.relative_to(p));break
else: raise SystemExit('El checkout no está montado en el contenedor')
PYRUTA
)"
fi
resultado="$(mktemp -d "$cache/paquete110.XXXXXX")"
trabajo="$(docker exec "$contenedor" mktemp -d /tmp/contraste110.XXXXXX)"
limpiar() {
  codigo=$?
  trap - EXIT
  if ! docker exec -u 0 "$contenedor" rm -rf -- "$trabajo"; then codigo=1; fi
  exit "$codigo"
}
trap limpiar EXIT
imagen="$(docker image inspect "${KUESTOR_BILA_IMAGEN:-kuestor-bila-lab:inicial}" --format '{{.Id}}')"
printf 'Resultados: %s\nImagen: %s\n' "$resultado" "$imagen"
cp "$guiones/runtime-manifest.json" "$resultado/runtime-manifest.json"
if [ -f "$cache/vigente.json" ]; then cp "$cache/vigente.json" "$resultado/vigente.json"; fi
printf '%s\n' "$imagen" > "$resultado/imagen.txt"
python3 "$guiones/casos-110.py" "$resultado"
java() {
  docker run --rm --platform linux/amd64 --network none \
    --mount "type=bind,source=$cache/originales,target=/originales,readonly" \
    --mount "type=bind,source=$guiones,target=/ensayos,readonly" \
    --mount "type=bind,source=$resultado,target=/resultados" \
    "$imagen" python3 /ensayos/laboratorio.py "${argumentos_java[@]}" "$@"
}
fallos=()
while IFS= read -r caso; do
  echo "CASO 110/$caso: programa de ayuda y módulo de impresión originales"
  if ! java --ensayo Ensayo110 --salida "/resultados/$caso" || ! java --ensayo EnsayoPDF110 --salida "/resultados/$caso"; then
    fallos+=("$caso: generación Java")
    continue
  fi
  for fichero in BFADAT.txt BFAPAR.txt BFAERR.txt incidencias.txt errores-pantalla.txt; do
    if [ ! -f "$resultado/$caso/$fichero" ]; then fallos+=("$caso: falta $fichero"); fi
  done
done < "$resultado/casos.txt"
golden="$guiones/../../modelos/modelo110/testdata/laboratorio"
if [ -d "$golden" ]; then
  while IFS= read -r caso; do
    for fichero in BFADAT.txt BFAPDF.txt incidencias.txt errores-pantalla.txt aviso-accion.txt; do
      if [ -f "$golden/$caso/$fichero" ] && ! cmp -s "$golden/$caso/$fichero" "$resultado/$caso/$fichero"; then
        fallos+=("$caso: $fichero distinto del testdata")
      fi
    done
  done < "$resultado/casos.txt"
fi
python3 -I - "$cache/originales/YT19110D.jar" "$resultado/YTM11019.PDF" <<'PYPLANTILLA'
import sys, zipfile
with zipfile.ZipFile(sys.argv[1]) as jar:
    plantilla = jar.read("net/bizkaia/yt19110d/impresion/plantillas/YTM11019.PDF")
open(sys.argv[2], "wb").write(plantilla)
PYPLANTILLA
docker cp "$resultado/." "$contenedor:$trabajo"
docker exec -u 0 "$contenedor" chown -R "$(docker exec "$contenedor" id -u):$(docker exec "$contenedor" id -g)" "$trabajo"
while IFS= read -r caso; do
  echo "CASO 110/$caso: contraste Go/Java"
  if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/formatos110 "$trabajo/$caso"; then
    fallos+=("$caso: BFADAT/host/RIM/XML/ZIP Go/Java")
  fi
done < "$resultado/casos.txt"
if ! docker exec -w "$repo" "$contenedor" go vet -tags laboratorio ./modelos/modelo110/ ./modelos/internal/impresioniva/ \
  || ! docker exec -w "$repo" -e KUESTOR_LAB110_RESULTADOS="$trabajo" "$contenedor" go test -tags laboratorio -count=1 ./modelos/modelo110/ ./modelos/internal/impresioniva/; then
  fallos+=("suite Go del 110 con los PDF del laboratorio")
fi
if [ "${#fallos[@]}" -ne 0 ]; then
  printf 'FALLOS (%d):\n' "${#fallos[@]}" >&2
  printf ' - %s\n' "${fallos[@]}" >&2
  exit 1
fi
casos="$(wc -l < "$resultado/casos.txt" | tr -d ' ')"
echo "PASS paquete 110: $casos casos sintéticos con BFADAT, BFAPAR, BFAERR, PDF y salida telemática originales, contrastados con el paquete Go; resultados en $resultado"
