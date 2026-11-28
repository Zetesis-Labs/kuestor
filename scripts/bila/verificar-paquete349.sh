#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ] || { [ "$#" -eq 2 ] && [ "$2" != "--vigente" ]; }; then
  echo "Uso: $0 /ruta/externa/bila-lab [--vigente]" >&2
  exit 2
fi

guiones="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cache="$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).expanduser().resolve())' "$1")"
vigente=0
if [ "${2:-}" = "--vigente" ]; then
  vigente=1
  bash "$guiones/ejecutar.sh" "$cache" --vigente
else
  bash "$guiones/ejecutar.sh" "$cache"
fi
python3 - "$guiones" "$cache/originales" <<'PY'
import json, sys
from pathlib import Path
sys.path.insert(0, sys.argv[1])
from inventario import descargar, comprobar_artefactos
m=json.loads((Path(sys.argv[1])/'oracle-manifest.json').read_text())
p=Path(sys.argv[2]); descargar(p,m)
e=comprobar_artefactos(p,m)
if e: raise SystemExit('; '.join(e))
PY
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
resultado="$(mktemp -d "$cache/paquete349.XXXXXX")"
if [ "$vigente" -eq 1 ]; then
  cp "$cache/vigente.json" "$resultado/vigente.json"
fi
cp "$guiones/runtime-manifest.json" "$resultado/runtime-manifest.json"
cp "$guiones/oracle-manifest.json" "$resultado/oracle-manifest.json"
trabajo="$(docker exec "$contenedor" mktemp -d /tmp/contraste349.XXXXXX)"
limpiar() {
  codigo=$?
  trap - EXIT
  if ! docker cp "$contenedor:$trabajo/." "$resultado/"; then codigo=1; fi
  if ! python3 - "$resultado" <<'PYHUELLAS'
import hashlib, json, sys
from pathlib import Path
raiz = Path(sys.argv[1])
archivos = {}
for ruta in sorted(raiz.rglob('*')):
    if ruta.is_file() and (ruta.suffix == '.349' or ruta.name in ('BFADAT.txt', 'BFANET.txt', 'go-BFANET.txt')):
        archivos[str(ruta.relative_to(raiz))] = hashlib.sha256(ruta.read_bytes()).hexdigest()
(raiz / 'huellas.json').write_text(json.dumps(archivos, indent=2) + '\n')
PYHUELLAS
  then codigo=1; fi
  if ! docker exec -u 0 "$contenedor" rm -rf -- "$trabajo"; then codigo=1; fi
  exit "$codigo"
}
trap limpiar EXIT
imagen="$(docker image inspect "${KUESTOR_BILA_IMAGEN:-kuestor-bila-lab:inicial}" --format '{{.Id}}')"
printf 'Resultados: %s\nImagen: %s\nCheckout: %s\n' "$resultado" "$imagen" "$repo"
java() {
  argumentos_java=()
  if [ "$vigente" -eq 1 ]; then argumentos_java+=(--vigente); fi
  docker run --rm --platform linux/amd64 --network none \
    --mount "type=bind,source=$cache/originales,target=/originales,readonly" \
    --mount "type=bind,source=$guiones,target=/ensayos,readonly" \
    --mount "type=bind,source=$resultado,target=/resultados" \
    "$imagen" python3 /ensayos/laboratorio.py "${argumentos_java[@]}" "$@"
}
python3 - "$guiones/casos-presentacion349.json" "$resultado/casos.txt" <<'PYCASOS'
import json, re, sys
from pathlib import Path
casos = json.loads(Path(sys.argv[1]).read_text(encoding='utf-8'))
if not casos or len({caso['nombre'] for caso in casos}) != len(casos):
    raise SystemExit('Registro de casos vacío o con nombres duplicados')
lineas = []
for caso in casos:
    nombre, flag, periodo, idioma = (caso[clave] for clave in ('nombre', 'flag', 'periodo', 'idioma'))
    if not re.fullmatch(r'[a-z0-9-]+', nombre) or (flag and not re.fullmatch(r'-[a-z0-9-]+', flag)) or not re.fullmatch(r'(?:[1-9]|1[0-2])[MTB]', periodo) or idioma not in ('C', 'E'):
        raise SystemExit(f'Caso inválido: {caso}')
    lineas.append('|'.join((nombre, flag or '-', periodo, idioma)))
Path(sys.argv[2]).write_text('\n'.join(lineas) + '\n', encoding='utf-8')
PYCASOS
mkdir -p "$resultado/borrador" "$resultado/reglas" "$resultado/formatos"
docker exec -w "$repo" "$contenedor" go run ./scripts/bila/caso349 -paquete > "$resultado/BFADAT.txt"
java --modelo349 /resultados/BFADAT.txt
java --ensayo EnsayoReglas349 --salida /resultados/reglas
java --ensayo EnsayoFormatos349 --salida /resultados/formatos
cp "$resultado/BFADAT.txt" "$resultado/borrador/BFADAT.txt"
java --ensayo EnsayoPDF349 --salida /resultados/borrador
fallos=()
while IFS='|' read -r variante flag periodo idioma; do
  mkdir -p "$resultado/$variante"
  if [ "$flag" = '-' ]; then
    cp "$resultado/BFADAT.txt" "$resultado/$variante/BFADAT.txt"
  else
    if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/caso349 "$flag" > "$resultado/$variante/BFADAT.txt"; then
      fallos+=("$variante: BFADAT Go")
      continue
    fi
  fi
  touch "$resultado/$variante/sin-borrador" "$resultado/$variante/telematico"
  if [ "$idioma" = E ]; then touch "$resultado/$variante/euskera"; fi
  if [ "$variante" = colectivo-reloj ]; then touch "$resultado/$variante/espera-entre-documentos"; fi
  echo "CASO $variante: Java 349/$periodo/$idioma"
  if ! java --ensayo EnsayoPDF349 --periodo349 "$periodo" --salida "/resultados/$variante"; then
    fallos+=("$variante: generación Java")
  fi
done < "$resultado/casos.txt"
mkdir -p "$resultado/colectivo-borrador" "$resultado/papel-final"
if [ -f "$resultado/colectivo/BFADAT.txt" ]; then
  cp "$resultado/colectivo/BFADAT.txt" "$resultado/colectivo-borrador/BFADAT.txt"
else
  fallos+=("colectivo-borrador: sin BFADAT")
fi
cp "$resultado/BFADAT.txt" "$resultado/papel-final/BFADAT.txt"
touch "$resultado/papel-final/sin-borrador"
if [ -f "$resultado/colectivo-borrador/BFADAT.txt" ]; then
  if ! java --ensayo EnsayoPDF349 --salida /resultados/colectivo-borrador; then fallos+=("colectivo-borrador: Java"); fi
fi
if ! java --ensayo EnsayoPDF349 --salida /resultados/papel-final; then fallos+=("papel-final: Java"); fi
if ! python3 - "$cache/originales/YB20349D.jar" "$resultado/YB34920.pdf" <<'PYT'
import sys, zipfile
from pathlib import Path
with zipfile.ZipFile(sys.argv[1]) as z:
 Path(sys.argv[2]).write_bytes(z.read('net/bizkaia/yb20349d/impresion/plantillas/YB34920.pdf'))
PYT
then fallos+=("plantilla PDF del JAR vigente"); fi
for nombre in nif-349 nif-declarante periodos-349 nombre-declarante-349 negocio-operacion-349 negocio-rectificacion-349 claves-historicas-rectificacion-349; do
  destino="$nombre"
  case "$nombre" in
    nif-349) destino=nif-bila ;;
    nif-declarante) destino=nif-declarante-bila ;;
    periodos-349) destino=periodos-bila ;;
    nombre-declarante-349) destino=nombre-declarante-bila ;;
    negocio-operacion-349) destino=negocio-operacion-bila ;;
    negocio-rectificacion-349) destino=negocio-rectificacion-bila ;;
    claves-historicas-rectificacion-349) destino=claves-historicas-rectificacion-bila ;;
  esac
  if ! cmp "$resultado/reglas/$nombre.csv" "$guiones/../../modelos/modelo349/testdata/$destino.csv"; then
    fallos+=("reglas: $nombre")
  fi
done
if docker exec -w "$repo" "$contenedor" go run ./scripts/bila/codigos349 "$trabajo/codigos"; then
  if ! docker cp "$contenedor:$trabajo/codigos" "$resultado/codigos" || ! java --ensayo EnsayoCodigos349 --salida /resultados/codigos; then
    fallos+=("códigos PDF417")
  fi
else
  fallos+=("códigos PDF417 Go")
fi
docker cp "$resultado/." "$contenedor:$trabajo"
docker exec -u 0 "$contenedor" chown -R "$(docker exec "$contenedor" id -u):$(docker exec "$contenedor" id -g)" "$trabajo"
while IFS='|' read -r variante flag periodo idioma; do
  if [ ! -f "$resultado/$variante/bila-349.349" ]; then
    fallos+=("$variante: sin ZIP Java")
    continue
  fi
  echo "CASO $variante: comparación Go/Java"
  if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/formatos349 "$trabajo/$variante"; then
    fallos+=("$variante: bytes Go/Java")
  fi
done < "$resultado/casos.txt"
if [ -f "$resultado/YB34920.pdf" ] && [ -f "$resultado/internet/bila-349.349" ] && [ -f "$resultado/colectivo/bila-349.349" ]; then
  if ! docker exec -w "$repo" "$contenedor" go run ./scripts/bila/documentos349 \
    "$trabajo/YB34920.pdf" "$trabajo/documentos-go" "$trabajo/internet/BFADAT.txt" \
    "$trabajo/internet/bila-349.349" "26/10/2026" "$trabajo/colectivo/bila-349.349"; then
    fallos+=("documentos Go")
  fi
else
  fallos+=("documentos Go: sin ZIP base")
fi
if docker exec "$contenedor" test -d "$trabajo/documentos-go"; then
if ! docker exec -i "$contenedor" python3 - "$trabajo" <<'PYP'
import re, subprocess, sys
from pathlib import Path
p=Path(sys.argv[1])
for fichero, paginas in [
 ('borrador/bila-349.pdf',3), ('colectivo-borrador/bila-349.pdf',5),
 ('documentos-go/go-349-borrador.pdf',3), ('documentos-go/go-349-colectivo-borrador.pdf',5),
 ('documentos-go/go-349-telematico.pdf',1), ('documentos-go/go-349-telematico-euskera.pdf',1),
 ('documentos-go/go-349-colectivo.pdf',1)]:
 info=subprocess.check_output(['pdfinfo',str(p/fichero)],text=True)
 m=re.search(r'^Pages:\s+(\d+)$',info,re.M)
 if not m or int(m[1])!=paginas: raise SystemExit('Paginación incorrecta: '+fichero)
print('PASS documentos PDF: paginación original y Go individual/colectiva, carátulas C/E')
PYP
then fallos+=("documentos: paginación"); fi
fi
if ! docker exec -w "$repo" "$contenedor" go test ./modelos/...; then fallos+=("suite Go"); fi
if [ "${#fallos[@]}" -ne 0 ]; then
  printf 'FALLOS (%d):\n' "${#fallos[@]}" >&2
  printf ' - %s\n' "${fallos[@]}" >&2
  exit 1
fi
echo "PASS contraste del paquete 349; resultados conservados en $resultado"
