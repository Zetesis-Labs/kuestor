#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -lt 2 ] || [ "$#" -gt 3 ] || { [ "$2" != 303 ] && [ "$2" != 390 ]; } || { [ "$#" -eq 3 ] && [ "$3" != --vigente ]; }; then
  echo "Uso: $0 /ruta/externa/bila-lab 303|390 [--vigente]" >&2
  exit 2
fi
guiones="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cache="$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).expanduser().resolve())' "$1")"
modelo="$2"
argumentos_java=()
if [ "${3:-}" = --vigente ]; then
  bash "$guiones/ejecutar.sh" "$cache" "--vigente$modelo"
  argumentos_java+=(--vigente)
else
  bash "$guiones/ejecutar.sh" "$cache"
fi
contenedor="${KUESTOR_BILA_CONTENEDOR:-kuestor_devcontainer-app-1}"
repo="${KUESTOR_BILA_REPO_CONTENEDOR:-}"
if [ -z "$repo" ]; then
  repo="$(python3 - "$guiones" "$contenedor" <<'PY'
import json, subprocess, sys
from pathlib import Path
r=Path(sys.argv[1]).resolve().parents[1]
for m in sorted(json.loads(subprocess.check_output(['docker','inspect',sys.argv[2],'--format','{{json .Mounts}}'],text=True)),key=lambda x:len(x['Source']),reverse=True):
 p=Path(m['Source']).resolve()
 if m['Type']=='bind' and r.is_relative_to(p):
  print(Path(m['Destination'])/r.relative_to(p));break
else: raise SystemExit('El checkout no está montado en el devcontainer')
PY
)"
fi
docker exec -w "$repo" "$contenedor" python3 -m unittest discover -s scripts/bila -p 'test_comparar_pdf_iva.py'
resultado="$(mktemp -d "$cache/paquete$modelo.XXXXXX")"
trabajo="$(docker exec "$contenedor" mktemp -d /tmp/contrasteiva.XXXXXX)"
limpiar() {
  codigo=$?
  trap - EXIT
  if ! docker cp "$contenedor:$trabajo/." "$resultado/"; then codigo=1; fi
  if ! docker exec -u 0 "$contenedor" rm -rf -- "$trabajo"; then codigo=1; fi
  exit "$codigo"
}
trap limpiar EXIT
imagen="$(docker image inspect "${KUESTOR_BILA_IMAGEN:-kuestor-bila-lab:inicial}" --format '{{.Id}}')"
printf 'Resultados: %s\nImagen: %s\nCheckout: %s\n' "$resultado" "$imagen" "$repo"
cp "$guiones/runtime-manifest.json" "$resultado/runtime-manifest.json"
if [ -f "$cache/vigente.json" ]; then cp "$cache/vigente.json" "$resultado/vigente.json"; fi
python3 "$guiones/casos-iva.py" "$modelo" "$resultado"
java() {
  docker run --rm --platform linux/amd64 --network none \
    --mount "type=bind,source=$cache/originales,target=/originales,readonly" \
    --mount "type=bind,source=$guiones,target=/ensayos,readonly" \
    --mount "type=bind,source=$resultado,target=/resultados" \
    "$imagen" python3 /ensayos/laboratorio.py "${argumentos_java[@]}" --modelo-iva "$modelo" "$@"
}
fallos=()
mkdir -p "$resultado/hash"
if ! java --ensayo EnsayoIVAHash --salida /resultados/hash || ! cmp "$resultado/hash/hash-java.csv" "$guiones/testdata/hash-java.csv"; then
  fallos+=("hash histórico Java")
fi
mkdir -p "$resultado/calculos"
if ! java --ensayo EnsayoIVACalculos --salida /resultados/calculos || ! cmp "$resultado/calculos/iva-calculos-java.csv" "$guiones/testdata/iva-calculos-java.csv"; then
  fallos+=("cálculos Java frente al CSV esperado")
fi
mkdir -p "$resultado/calculos-bordes"
golden_bordes="$guiones/testdata/calculos$modelo-bordes-java.csv"
if [ "$modelo" = 303 ]; then golden_bordes="$guiones/../../modelos/modelo303/testdata/calculos303-bordes-java.csv"; fi
if ! java --ensayo "EnsayoCalculos${modelo}Bordes" --salida /resultados/calculos-bordes || ! cmp "$resultado/calculos-bordes/calculos$modelo-bordes-java.csv" "$golden_bordes"; then
  fallos+=("cálculos de borde Java frente al CSV esperado")
fi
mkdir -p "$resultado/calculos-estado"
if ! java --ensayo "EnsayoCalculos${modelo}Estado" --salida /resultados/calculos-estado || ! cmp "$resultado/calculos-estado/calculos$modelo-estado-java.csv" "$guiones/testdata/calculos$modelo-estado-java.csv"; then
  fallos+=("cálculos de estado Java frente al CSV esperado")
fi
mkdir -p "$resultado/validaciones"
golden_validaciones="$guiones/testdata/validaciones$modelo-java.csv"
if [ "$modelo" = 303 ]; then golden_validaciones="$guiones/../../modelos/modelo303/testdata/validaciones303-java.csv"; fi
if ! java --ensayo "EnsayoValidaciones$modelo" --salida /resultados/validaciones || ! cmp "$resultado/validaciones/validaciones$modelo-java.csv" "$golden_validaciones"; then
  fallos+=("validaciones Java frente al CSV esperado")
fi
while IFS= read -r caso; do
  echo "CASO $modelo/$caso: generación Java original"
  if ! java --ensayo EnsayoFormatosIVA --salida "/resultados/$caso" || ! java --ensayo EnsayoPDFIVA --salida "/resultados/$caso"; then
    fallos+=("$caso: generación Java")
  fi
done < "$resultado/casos.txt"
if [ -f "$resultado/rechazos.txt" ]; then
  while IFS= read -r caso; do
    echo "CASO $modelo/$caso: rechazo original esperado"
    if ! java --ensayo EnsayoFormatosIVA --salida "/resultados/$caso" || ! java --ensayo EnsayoPDFIVA --salida "/resultados/$caso"; then
      fallos+=("$caso: rechazo Java distinto")
    fi
  done < "$resultado/rechazos.txt"
fi
while IFS= read -r caso; do
  echo "DOCUMENTO $modelo/$caso: generación Java original"
  if ! java --ensayo EnsayoFormatosIVA --salida "/resultados/$caso" || ! java --ensayo EnsayoPDFIVA --salida "/resultados/$caso"; then
    fallos+=("$caso: documento Java")
  fi
done < "$resultado/documentos.txt"
docker cp "$resultado/." "$contenedor:$trabajo"
docker exec -u 0 "$contenedor" chown -R "$(docker exec "$contenedor" id -u):$(docker exec "$contenedor" id -g)" "$trabajo"
while IFS= read -r caso; do
  if [ ! -s "$resultado/$caso/bila-iva.zip" ] || [ ! -s "$resultado/$caso/BFANET.txt" ]; then
    fallos+=("$caso: sin salida telemática Java")
    continue
  fi
  echo "CASO $modelo/$caso: contraste Go/Java"
  if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/formatosiva "$trabajo/$caso" "$modelo" --pdf || ! docker exec -w "$repo" "$contenedor" python3 scripts/bila/comparar-pdf-iva.py "$trabajo/$caso/bila-iva-sin-borrador.pdf" "$trabajo/$caso/go-iva.pdf"; then
    fallos+=("$caso: XML/ZIP/PDF Go/Java")
  fi
done < "$resultado/casos.txt"
while IFS= read -r caso; do
  echo "DOCUMENTO $modelo/$caso: contraste PDF Go/Java"
  if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/formatosiva "$trabajo/$caso" "$modelo" --pdf || ! docker exec -w "$repo" "$contenedor" python3 scripts/bila/comparar-pdf-iva.py "$trabajo/$caso/bila-iva.pdf" "$trabajo/$caso/go-iva.pdf"; then
    fallos+=("$caso: PDF Go/Java")
  fi
done < "$resultado/documentos.txt"
if ! docker exec -w "$repo" "$contenedor" go test "./modelos/modelo$modelo"; then fallos+=("suite Go"); fi
if [ "${#fallos[@]}" -ne 0 ]; then
  printf 'FALLOS (%d):\n' "${#fallos[@]}" >&2
  printf ' - %s\n' "${fallos[@]}" >&2
  exit 1
fi
aceptados="$(wc -l < "$resultado/casos.txt" | tr -d ' ')"
rechazos=0
if [ -f "$resultado/rechazos.txt" ]; then rechazos="$(wc -l < "$resultado/rechazos.txt" | tr -d ' ')"; fi
calculos="$(($(wc -l < "$resultado/calculos/iva-calculos-java.csv") - 1))"
validaciones="$(($(wc -l < "$resultado/validaciones/validaciones$modelo-java.csv") - 1))"
bordes="$(($(wc -l < "$resultado/calculos-bordes/calculos$modelo-bordes-java.csv") - 1))"
estado="$(($(wc -l < "$resultado/calculos-estado/calculos$modelo-estado-java.csv") - 1))"
documentos="$(wc -l < "$resultado/documentos.txt" | tr -d ' ')"
echo "PASS paquete $modelo: $aceptados XML/ZIP idénticos y carátulas PDF conformes, $documentos borradores PDF conformes, $rechazos rechazos exactos, $calculos cálculos compartidos, $bordes cálculos de borde, $estado cálculos de estado y $validaciones validaciones Java idénticos al CSV; resultados en $resultado"
