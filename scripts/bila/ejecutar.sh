#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ] || { [ "$#" -eq 2 ] && [ "$2" != "349" ] && [ "$2" != "--preparar" ] && [ "$2" != "--vigente" ] && [ "$2" != "--vigente303" ] && [ "$2" != "--vigente390" ] && [ "$2" != "--vigente110" ] && [ "$2" != "--vigente190" ]; }; then
  echo "Uso: $0 /ruta/externa/al/repositorio/bila-lab [349|--preparar|--vigente|--vigente303|--vigente390|--vigente110|--vigente190]" >&2
  exit 2
fi

guiones="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
directorio="$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).expanduser().resolve())' "$1")"
if [[ "${2:-}" == --vigente* ]]; then
  modelo="${2#--vigente}"
  modelo="${modelo:-349}"
  mkdir -p "$directorio"
  python3 "$guiones/vigente.py" --directorio "$directorio/originales" --modelo "$modelo" | tee "$directorio/vigente.json"
else
  python3 "$guiones/inventario.py" descargar --directorio "$directorio/originales"
fi
python3 - "$guiones" "$directorio/originales" <<'PY'
import json
from pathlib import Path
import sys
sys.path.insert(0, sys.argv[1])
from inventario import comprobar_artefactos, descargar
manifiesto = json.loads((Path(sys.argv[1]) / "runtime-manifest.json").read_text())
directorio = Path(sys.argv[2])
descargar(directorio, manifiesto)
errores = comprobar_artefactos(directorio, manifiesto)
if errores:
    raise SystemExit("; ".join(errores))
PY

etiqueta_imagen="${KUESTOR_BILA_IMAGEN:-kuestor-bila-lab:inicial}"
docker build --platform linux/amd64 -t "$etiqueta_imagen" -f "$guiones/Dockerfile" "$guiones"
imagen="$(docker image inspect "$etiqueta_imagen" --format '{{.Id}}')"
printf 'Imagen del ensayo: %s\n' "$imagen"
if [[ "${2:-}" == --vigente* ]]; then
  printf 'Laboratorio %s vigente preparado\n' "$modelo"
  exit 0
fi
if [ "${2:-}" = "--preparar" ]; then
  printf 'Laboratorio preparado con los manifiestos fijados\n'
  exit 0
fi
opciones=(--network none)
argumentos=(/ensayos/laboratorio.py)
if [ "${2:-}" = "349" ]; then
  contenedor="${KUESTOR_BILA_CONTENEDOR:-kuestor_devcontainer-app-1}"
  repo="${KUESTOR_BILA_REPO_CONTENEDOR:-}"
  if [ -z "$repo" ]; then
    repo="$(python3 - "$guiones" "$contenedor" <<'PYRUTA'
import json
from pathlib import Path
import subprocess
import sys
raiz = Path(sys.argv[1]).resolve().parents[1]
montajes = json.loads(subprocess.check_output(
    ["docker", "inspect", sys.argv[2], "--format", "{{json .Mounts}}"], text=True))
for montaje in sorted(montajes, key=lambda m: len(m["Source"]), reverse=True):
    origen = Path(montaje["Source"]).resolve()
    if montaje["Type"] == "bind" and raiz.is_relative_to(origen):
        print(Path(montaje["Destination"]) / raiz.relative_to(origen))
        break
else:
    raise SystemExit("El checkout no está montado en el contenedor; indica KUESTOR_BILA_REPO_CONTENEDOR")
PYRUTA
)"
  fi
  printf 'Fuentes Go dentro del contenedor: %s\n' "$repo"
  casos="$(mktemp -d "$directorio/caso349.XXXXXX")"
  trap 'rm -rf -- "$casos"' EXIT
  docker exec "$contenedor" go version
  docker exec -w "$repo" "$contenedor" go run ./scripts/bila/caso349 > "$casos/349.txt"
  python3 - "$casos/349.txt" <<'PYHASH'
import hashlib
from pathlib import Path
import sys
print("TXT de Kuestor SHA-256: " + hashlib.sha256(Path(sys.argv[1]).read_bytes()).hexdigest())
PYHASH
  opciones+=(--mount "type=bind,source=$casos,target=/entradas,readonly")
  argumentos+=(--modelo349 /entradas/349.txt)
fi
docker run --rm --platform linux/amd64 \
  --mount "type=bind,source=$directorio/originales,target=/originales,readonly" \
  --mount "type=bind,source=$guiones,target=/ensayos,readonly" \
  "${opciones[@]}" "$imagen" python3 "${argumentos[@]}"
