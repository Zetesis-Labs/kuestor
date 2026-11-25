#!/usr/bin/env bash
# Alta limpia (R13/R16): construye la imagen del repositorio y, contra una base y un cubo recién creados,
# recorre lo que haría quien instala Kuestor por primera vez: crear el obligado y los usuarios por CLI,
# entrar como titular, configurar las obligaciones, subir las exportaciones del LROE, importar, ver el
# expediente y el cálculo del 303, comprobar que el rol de lectura no escribe, cambiar la contraseña y
# reconstruir el árbol tras reiniciar y pasar `estructurar -check`. No copia ningún dato de referencia.
#
# Se lanza desde el anfitrión con Docker y el devcontainer en marcha: usa su red, su PostgreSQL y su RustFS
# (las credenciales se leen del contenedor app, no van en este fichero). Variables opcionales:
#   KUESTOR_ALTA_APP (kuestor_devcontainer-app-1), KUESTOR_ALTA_PG (kuestor_devcontainer-postgres-1),
#   KUESTOR_ALTA_RED (kuestor_devcontainer_default), KUESTOR_ALTA_PUERTO (5181), KUESTOR_ALTA_IMAGEN
#   (si ya está construida, no la construye), KUESTOR_ALTA_EJERCICIO (2026), KUESTOR_ALTA_CONSERVAR=1
#   (no borra la base ni para el servidor).
set -euo pipefail

raiz=$(cd "$(dirname "$0")/.." && pwd)
app=${KUESTOR_ALTA_APP:-kuestor_devcontainer-app-1}
pg=${KUESTOR_ALTA_PG:-kuestor_devcontainer-postgres-1}
red=${KUESTOR_ALTA_RED:-kuestor_devcontainer_default}
puerto=${KUESTOR_ALTA_PUERTO:-5181}
ejercicio=${KUESTOR_ALTA_EJERCICIO:-2026}
if [[ ! "$ejercicio" =~ ^[1-9][0-9]{3}$ ]]; then
  echo "KUESTOR_ALTA_EJERCICIO debe ser un año de cuatro cifras" >&2
  exit 2
fi
sello=$(date +%Y%m%d%H%M%S)
base_datos="alta_$sello"
cubo="alta-$sello"
servidor="kuestor-alta-$sello"
nif="00000000T"
titular="titular-$sello@alta.test"
lectura="lectura-$sello@alta.test"
secretos=$(mktemp -d)
chmod 700 "$secretos"
cookies=$(mktemp)
registro=$(mktemp -d)

limpiar() {
  local estado=$?
  rm -f "$cookies"
  if [[ "${KUESTOR_ALTA_CONSERVAR:-0}" == "1" ]]; then
    echo "Conservado: servidor $servidor, base $base_datos, cubo $cubo, contraseñas en $secretos"
  else
    docker rm -f "$servidor" >/dev/null 2>&1 || true
    docker exec "$pg" psql -U "$pg_usuario" -d postgres -qc "drop database if exists $base_datos with (force)" >/dev/null 2>&1 || true
    rm -rf "$secretos"
  fi
  [[ $estado -eq 0 ]] || echo "Registros en $registro"
  exit $estado
}
trap limpiar EXIT

paso() { echo "== $*"; }
fallo() { echo "FALLO: $*" >&2; exit 1; }

for programa in docker curl python3; do
  command -v "$programa" >/dev/null || fallo "falta $programa"
done
docker inspect "$app" >/dev/null 2>&1 || fallo "no corre el devcontainer $app"

entorno() { docker exec "$app" printenv "$1"; }
bd_url=$(entorno KUESTOR_BD_URL)
pg_usuario=$(python3 -c 'import sys,urllib.parse as u; print(u.urlparse(sys.argv[1]).username)' "$bd_url")
bd_url_alta=$(python3 -c 'import sys,urllib.parse as u; p=u.urlparse(sys.argv[1]); print(u.urlunparse(p._replace(path="/"+sys.argv[2])))' "$bd_url" "$base_datos")
s3_endpoint=$(entorno KUESTOR_S3_ENDPOINT)
s3_clave=$(entorno KUESTOR_S3_CLAVE)
s3_secreto=$(entorno KUESTOR_S3_SECRETO)
clave_secretos=$(openssl rand -base64 32)

if [[ -n "${KUESTOR_ALTA_IMAGEN:-}" ]]; then
  imagen=$KUESTOR_ALTA_IMAGEN
else
  imagen="kuestor:alta-limpia"
  paso "Construir la imagen $imagen"
  docker build -q -t "$imagen" "$raiz" > "$registro/build.log"
fi

kuestor() {
  docker run --rm --network "$red" -v "$secretos:/secretos" \
    -e KUESTOR_BD_URL="$bd_url_alta" -e KUESTOR_S3_ENDPOINT="$s3_endpoint" -e KUESTOR_S3_CUBO="$cubo" \
    -e KUESTOR_S3_CLAVE="$s3_clave" -e KUESTOR_S3_SECRETO="$s3_secreto" -e KUESTOR_CLAVE_SECRETOS="$clave_secretos" \
    "$imagen" "$@"
}

paso "Base de datos vacía $base_datos"
docker exec "$pg" psql -U "$pg_usuario" -d postgres -qc "create database $base_datos" >/dev/null

paso "Alta del obligado $nif y de dos usuarios por CLI"
kuestor obligados crear -nif "$nif" -nombre "Prueba" -apellido1 "Alta" -apellido2 "Limpia" > "$registro/cli.log"
kuestor usuarios crear -correo "$titular" -nombre "Titular" -fichero-contrasena /secretos/titular -obligado "$nif" -rol titular >> "$registro/cli.log"
kuestor usuarios crear -correo "$lectura" -nombre "Lectura" -fichero-contrasena /secretos/lectura -obligado "$nif" -rol lectura >> "$registro/cli.log"
kuestor obligados listar | grep -q "$nif" || fallo "el obligado no aparece en obligados listar"

base="http://127.0.0.1:$puerto"
iniciar() {
  docker run -d --name "$servidor" --network "$red" -p "127.0.0.1:$puerto:5180" \
    -e KUESTOR_BD_URL="$bd_url_alta" -e KUESTOR_S3_ENDPOINT="$s3_endpoint" -e KUESTOR_S3_CUBO="$cubo" \
    -e KUESTOR_S3_CLAVE="$s3_clave" -e KUESTOR_S3_SECRETO="$s3_secreto" -e KUESTOR_CLAVE_SECRETOS="$clave_secretos" \
    -e KUESTOR_COOKIE_SEGURA=0 -e TZ=Europe/Madrid "$imagen" >/dev/null
  for _ in $(seq 1 60); do
    curl -s -o /dev/null -w '%{http_code}' "$base/salud" 2>/dev/null | grep -q 200 && break
    sleep 1
  done
  curl -s "$base/salud" | grep -q '"base":"ok"' || fallo "/salud no responde: $(curl -s "$base/salud")"
}
paso "Servidor $servidor en el puerto $puerto"
iniciar

# pedir METODO RUTA [cuerpo] [content-type] → deja el estado en $estado y el cuerpo en $cuerpo. La cabecera
# X-Archivo-Panel es la que manda el panel; sin ella el servidor no deja entrar ni escribir.
pedir() {
  local metodo=$1 ruta=$2 datos=${3:-} tipo=${4:-application/json}
  if [[ -n "$datos" ]]; then
    cuerpo=$(curl -s -b "$cookies" -c "$cookies" -X "$metodo" -H "X-Archivo-Panel: 1" -H "Content-Type: $tipo" --data-binary "$datos" -w '\n%{http_code}' "$base$ruta")
  else
    cuerpo=$(curl -s -b "$cookies" -c "$cookies" -X "$metodo" -H "X-Archivo-Panel: 1" -w '\n%{http_code}' "$base$ruta")
  fi
  estado=${cuerpo##*$'\n'}
  cuerpo=${cuerpo%$'\n'*}
}
exigir() { [[ "$estado" == "$1" ]] || fallo "$2: $estado $(echo "$cuerpo" | head -c 400)"; }
json() { python3 -c "import json,sys; ejercicio=int(sys.argv[1]); d=json.load(sys.stdin); $1" "$ejercicio"; }

entrar() {
  : > "$cookies"
  local contrasena
  contrasena=$(tr -d '\n' < "$secretos/$2")
  pedir POST /acceso/entrar "$(python3 -c 'import json,sys; print(json.dumps({"correo":sys.argv[1],"contrasena":sys.argv[2]}))' "$1" "$contrasena")"
}

paso "Entrar como titular y activar el obligado"
entrar "$titular" titular; exigir 200 "entrar como titular"
pedir GET /acceso/sesion; exigir 200 "sesión"
obligado_id=$(echo "$cuerpo" | json 'print(d["obligados"][0]["id"])')
[[ "$(echo "$cuerpo" | json 'print(d["obligados"][0]["rol"])')" == "titular" ]] || fallo "el rol no es titular"
if [[ "$(echo "$cuerpo" | json 'print(d.get("obligado_activo") or "")')" != "$obligado_id" ]]; then
  pedir POST /acceso/obligado "{\"obligado_id\":\"$obligado_id\"}"; exigir 200 "activar el obligado"
fi
for ruta in /archivo/expedientes /archivo/calendario /archivo/cola /archivo/datos/indice.json /archivo/configuracion-fiscal; do
  pedir GET "$ruta"; exigir 200 "$ruta en una instancia vacía"
done
echo "$cuerpo" | json 'assert d["obligaciones"] in (None, []), d["obligaciones"]' || fallo "la instancia nace con obligaciones ajenas"
pedir GET /archivo/datos/indice.json; exigir 200 "índice vacío"
echo "$cuerpo" | json 'assert d["ejercicios"]==[], d["ejercicios"]' || fallo "la instancia nace con ejercicios ajenos"

paso "Configurar las obligaciones (303 trimestral y 390 anual desde $ejercicio)"
pedir GET /archivo/configuracion-fiscal; exigir 200 "leer la configuración"
peticion=$(echo "$cuerpo" | json '
d["obligaciones"] = d.get("obligaciones") or []
d["obligaciones"] += [
  {"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":f"{ejercicio}-1T","fuente":"alta de prueba"},
  {"modelo":"390","nombre":"Resumen anual de IVA","periodicidad":"anual","primer_periodo":str(ejercicio),"fuente":"alta de prueba"}]
print(json.dumps({"huella":d["huella"],"perfil":d["perfil"],"obligaciones":d["obligaciones"],"calendarios":d.get("calendarios") or [],"motivo":"Alta limpia de prueba"}))')
pedir POST /archivo/configuracion-fiscal "$peticion"; exigir 200 "guardar la configuración"
comprobar_calendario() {
  pedir GET /archivo/configuracion-fiscal; exigir 200 "configuración guardada"
  echo "$cuerpo" | json '
o=d["obligaciones"]
assert len(o)==2 and {(x["modelo"],x["primer_periodo"]) for x in o}=={("303",f"{ejercicio}-1T"),("390",str(ejercicio))}, o' || fallo "las obligaciones no conservan el alta de $ejercicio"
  pedir GET /archivo/calendario; exigir 200 "calendario"
  echo "$cuerpo" | json '
v=[v for v in d["vencimientos"] if v["modelo"]=="303" and v["ejercicio"]==ejercicio and v["periodo"]=="1T"]
assert len(v)==1, v
assert v[0]["plazo_inicio"]==f"{ejercicio}-04-01", v[0]
assert sum(v["modelo"]=="390" and v["ejercicio"]==ejercicio and v["periodo"]=="ANUAL" for v in d["vencimientos"])==1, d["vencimientos"]
assert not any(v["ejercicio"]<ejercicio for v in d["vencimientos"]), d["vencimientos"]' || fallo "el calendario no respeta el alta del 303 y 390 de $ejercicio"
}
comprobar_calendario

paso "Primer documento: las tres exportaciones del LROE, generadas aquí"
subir() {
  local nombre=$1 contenido=$2
  cuerpo=$(curl -s -b "$cookies" -c "$cookies" -H "X-Archivo-Panel: 1" -F "destino=originales/lroe/$nombre" -F "fichero=@-;filename=$nombre" -w '\n%{http_code}' "$base/ficheros/subir" <<< "$contenido")
  estado=${cuerpo##*$'\n'}; cuerpo=${cuerpo%$'\n'*}
  exigir 200 "subir $nombre"
}
subir "$ejercicio 10 25 Gastos y facturas recibidas.csv" "Fecha expedición;Fecha recepción;Fecha operación;ID Emisor;Tipo ID Emisor;Serie factura;Número factura;Estado;Tipo factura;Clave régimen de IVA 1;Inversión sujeto pasivo 1;Recargo de equivalencia o Régimen simplificado 1;Base imponible 1;Tipo impositivo 1;Cuota IVA soportada 1;Cuota IVA deducible 1
15/02/$ejercicio;15/02/$ejercicio;15/02/$ejercicio;B00000001;01 - NIF;A;7;Correcto;F1;01;N;N;1000,00;21,00;210,00;210,00"
subir "$ejercicio 10 25 Ingresos y facturas emitidas.csv" "Fecha expedición;Fecha operación;ID Destinatario;Serie factura;Número factura;Estado;Importe total;Clave régimen de IVA 1;D.Fact.: Sujeta no exenta.Tipo no exenta 1;D.Fact.: Sujeta no exenta.Base imponible 1;D.Fact.: Sujeta no exenta.Tipo impositivo 1;D.Fact.: Sujeta no exenta.Cuota impuesto 1
20/02/$ejercicio;20/02/$ejercicio;B00000002;F;1;Correcto;605,00;01;S1;500,00;21,00;105,00"
subir "$ejercicio 10 25 Bienes.csv" "Referencia bien;Referencia bien original;Fecha operación;Tipo operación;Tipo bien;Subtipo bien;Descripción;Titularidad;Estado"

paso "Importar y preparar la declaración"
pedir POST /archivo/importar "{}"; exigir 200 "importar"
comprobar_datos() {
  comprobar_calendario
  pedir GET /archivo/datos/indice.json; exigir 200 "índice de ejercicios"
  echo "$cuerpo" | json 'assert [e["ejercicio"] for e in d["ejercicios"]]==[ejercicio], d["ejercicios"]' || fallo "el índice contiene ejercicios ajenos"
  pedir GET "/archivo/datos/ejercicios/$ejercicio/lroe.json"; exigir 200 "libro de $ejercicio"
  echo "$cuerpo" | json '
assert d["ejercicio"]==ejercicio, d["ejercicio"]
assert len(d["registros"])==2, len(d["registros"])
assert {r["fecha"] for r in d["registros"]}=={f"{ejercicio}-02-15", f"{ejercicio}-02-20"}, d["registros"]
assert all(r["ejercicio_derivado_fecha"]==ejercicio and (r.get("fecha_iva") or r["fecha"])==r["fecha"] for r in d["registros"]), d["registros"]' || fallo "el libro no conserva las fechas y las dos anotaciones de $ejercicio"
  pedir GET "/archivo/datos/ejercicios/$ejercicio/iva.json"; exigir 200 "IVA de $ejercicio"
  echo "$cuerpo" | json '
assert d["ejercicio"]==ejercicio, d["ejercicio"]
t=[x for x in d["trimestres"] if x["trimestre"]=="1T"][0]
assert t["fin_trimestre"]==f"{ejercicio}-03-31", t["fin_trimestre"]
c={x["casilla"]:x["importe"] for x in t["simulacion_303"]["casillas"]}
assert {k:c.get(k) for k in ("23","30","36")}=={"23":"105.00","30":"210.00","36":"-105.00"}, c
assert t["simulacion_303"]["incompleta"] is False, t["simulacion_303"]["avisos"]' || fallo "el 303 1T de $ejercicio no refleja el alta sin saldo previo y sus cuotas"
  pedir GET /archivo/expedientes; exigir 200 "expedientes"
  echo "$cuerpo" | json '
e=[x for x in d["expedientes"] if x["modelo"]=="303" and x["ejercicio"]==ejercicio and x["periodo"]=="1T"]
assert len(e)==1, e
assert e[0]["resultado_libro"]=="-105.00", e[0]
assert all(x["ejercicio"]==ejercicio for x in d["expedientes"] if x["resultado_libro"] is not None), d["expedientes"]' || fallo "el expediente no conserva el resultado del libro en $ejercicio"
  pedir GET /archivo/cola; exigir 200 "cola"
}
comprobar_datos

paso "El rol de lectura ve pero no escribe"
entrar "$lectura" lectura; exigir 200 "entrar como lectura"
pedir GET /archivo/expedientes; exigir 200 "lectura lee los expedientes"
pedir POST /archivo/importar "{}"; exigir 403 "lectura no puede importar"
pedir POST /archivo/configuracion-fiscal "$peticion"; exigir 403 "lectura no puede configurar"

paso "Recuperar el acceso: contraseña nueva del titular por CLI"
cp "$secretos/titular" "$secretos/titular-anterior"
kuestor usuarios contrasena -correo "$titular" -fichero-contrasena /secretos/titular >> "$registro/cli.log"
entrar "$titular" titular-anterior; exigir 401 "la contraseña anterior ya no vale"
entrar "$titular" titular; exigir 200 "entrar con la contraseña nueva"

paso "estructurar -check sobre el árbol vivo"
docker exec "$servidor" kuestor estructurar -check -raiz "/trabajo/$obligado_id" > "$registro/check.log" 2>&1 || { cat "$registro/check.log"; fallo "estructurar -check"; }
head -1 "$registro/check.log"
docker logs "$servidor" 2>&1 | grep -q 'POST /archivo/importar' || fallo "la importación no dejó su línea en el registro"

paso "Recrear el servidor con caché vacía y comprobar los datos de $ejercicio"
docker logs "$servidor" > "$registro/servidor.log" 2>&1
docker stop -t 40 "$servidor" >/dev/null
docker rm "$servidor" >/dev/null
iniciar
entrar "$titular" titular; exigir 200 "acceso tras reiniciar"
comprobar_datos
docker exec "$servidor" kuestor estructurar -check -raiz "/trabajo/$obligado_id" > "$registro/check-reinicio.log" 2>&1 || { cat "$registro/check-reinicio.log"; fallo "estructurar -check tras reiniciar"; }

echo "PASS alta limpia: imagen $imagen, obligado $nif, ejercicio $ejercicio, titular y lectura, configuración, importación, 303 1T (-105.00), contraseña nueva, caché reconstruida y estructurar -check"
