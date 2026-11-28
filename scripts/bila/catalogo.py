#!/usr/bin/env python3
"""Vigila el catálogo oficial de BILA y señala cualquier cambio que afecte a los paquetes contrastados."""

import argparse
from datetime import datetime, timedelta, timezone
import json
from pathlib import Path
import re
import sqlite3
import sys
import tempfile

from inventario import cargar_manifiesto
from vigente import CATALOGO, descargar_nuevo


SALIDA_OK = 0
SALIDA_CAMBIOS = 1
SALIDA_INACCESIBLE = 2
ALERTA = "BilaCatalogoCambiado"
RESUMEN_ALERTA = "El catálogo oficial de BILA cambió respecto a los paquetes contrastados"
REPOSITORIO = "Zetesis-Labs/kuestor"


def ahora_utc():
    return datetime.now(timezone.utc).replace(microsecond=0)


def rfc3339(momento):
    return momento.astimezone(timezone.utc).isoformat().replace("+00:00", "Z")


def contrastados_del_manifiesto(manifiesto):
    filas = manifiesto.get("contrastados") or []
    if not filas:
        raise ValueError("el manifiesto no declara ningún paquete contrastado")
    md5_por_paquete = {}
    for paquete in manifiesto.get("catalogo", {}).get("paquetes", []):
        md5 = paquete.get("md5_catalogo")
        if md5:
            md5_por_paquete[paquete["nombre"]] = md5.lower()
    for fila in filas:
        for campo in ("modelo", "ejercicio", "paquete", "version"):
            if not fila.get(campo):
                raise ValueError(f"fila contrastada incompleta: {fila!r}")
        if fila["paquete"] not in md5_por_paquete:
            raise ValueError(f"el manifiesto no fija el MD5 del paquete {fila['paquete']} en catalogo.paquetes")
    return filas, md5_por_paquete


def abrir_catalogo(ruta):
    uri = Path(ruta).resolve().as_uri() + "?mode=ro&immutable=1"
    conexion = sqlite3.connect(uri, uri=True)
    conexion.row_factory = sqlite3.Row
    return conexion


def version_publicada(conexion, paquete):
    fila = conexion.execute(
        "SELECT VERSION FROM PAQUETE WHERE NOMBRE_PAQUETE=?", (paquete,)
    ).fetchone()
    if fila is None or not fila["VERSION"]:
        return "sin fila en PAQUETE"
    return str(fila["VERSION"])


def comprobar_fila(conexion, fila, md5_contrastado):
    modelo, ejercicio, paquete, version = fila["modelo"], fila["ejercicio"], fila["paquete"], fila["version"]
    etiqueta = f"{modelo}/{ejercicio}"
    cambios = []
    asignaciones = conexion.execute(
        "SELECT PAQUETE, PAQUETE_FUENTE FROM MODELO WHERE CODIGO_MODELO=? AND EJERCICIO=?",
        (modelo, ejercicio),
    ).fetchall()
    if not asignaciones:
        cambios.append(f"{etiqueta} ya no figura en el catálogo")
    elif len(asignaciones) > 1:
        cambios.append(f"{etiqueta} tiene {len(asignaciones)} filas en MODELO")
    else:
        asignacion = asignaciones[0]
        if asignacion["PAQUETE"] != paquete:
            cambios.append(f"{etiqueta} pasó de {paquete} a {asignacion['PAQUETE']}")
        if asignacion["PAQUETE_FUENTE"] != paquete:
            cambios.append(f"{etiqueta} cambió PAQUETE_FUENTE de {paquete} a {asignacion['PAQUETE_FUENTE']}")
    publicado = conexion.execute(
        "SELECT VERSION, HASH FROM PAQUETE WHERE NOMBRE_PAQUETE=?", (paquete,)
    ).fetchall()
    if not publicado:
        cambios.append(f"{paquete} ya no figura en PAQUETE")
    elif len(publicado) > 1:
        cambios.append(f"{paquete} tiene {len(publicado)} filas en PAQUETE")
    else:
        version_actual = str(publicado[0]["VERSION"] or "")
        md5_actual = str(publicado[0]["HASH"] or "").lower()
        if version_actual != version:
            cambios.append(f"{paquete} pasó de {version} a {version_actual or 'sin versión'}")
        elif md5_actual != md5_contrastado:
            cambios.append(
                f"{paquete} cambió de MD5 con la misma versión {version} "
                f"({md5_contrastado} → {md5_actual or 'sin MD5'})"
            )
    posteriores = conexion.execute(
        "SELECT EJERCICIO, PAQUETE FROM MODELO WHERE CODIGO_MODELO=? ORDER BY EJERCICIO", (modelo,)
    ).fetchall()
    for posterior in posteriores:
        if not re.fullmatch(r"\d{4}", str(posterior["EJERCICIO"] or "")):
            continue
        if int(posterior["EJERCICIO"]) > int(ejercicio):
            cambios.append(
                f"{modelo}/{posterior['EJERCICIO']} publicado con {posterior['PAQUETE']} "
                f"{version_publicada(conexion, posterior['PAQUETE'])}"
            )
    return cambios


def comprobar(ruta_catalogo, contrastados, md5_por_paquete):
    resultados = []
    with abrir_catalogo(ruta_catalogo) as conexion:
        for fila in contrastados:
            resultados.append({
                **{campo: fila[campo] for campo in ("modelo", "ejercicio", "paquete", "version")},
                "cambios": comprobar_fila(conexion, fila, md5_por_paquete[fila["paquete"]]),
            })
    return resultados


def linea_resultado(resultado):
    sujeto = f"{resultado['modelo']}/{resultado['ejercicio']} ({resultado['paquete']} {resultado['version']})"
    if resultado["cambios"]:
        return "CAMBIO", f"{sujeto}: {'; '.join(resultado['cambios'])}"
    return "OK", sujeto


def pie_informe(resultados):
    total = sum(1 for resultado in resultados if resultado["cambios"])
    return "Todo coincide con lo contrastado." if not total else f"{total} modelo(s) con cambios."


def informe_texto(resultados, origen, momento):
    cabecera = f"Catálogo BILA · {origen} · comprobado {rfc3339(momento)}"
    lineas = [f"{marca:<7}{linea}" for marca, linea in map(linea_resultado, resultados)]
    return "\n".join([cabecera, *lineas, pie_informe(resultados)]) + "\n"


def informe_markdown(resultados, origen, momento):
    hay_cambios = any(resultado["cambios"] for resultado in resultados)
    titulo = "# Catálogo BILA: cambio detectado" if hay_cambios else "# Catálogo BILA: sin cambios"
    lineas = [titulo, "", f"Origen: `{origen}`  ", f"Comprobado: {rfc3339(momento)}", ""]
    for marca, linea in map(linea_resultado, resultados):
        lineas.append(f"- **{marca}** {linea}")
    pie = pie_informe(resultados)
    lineas.extend(["", f"**{pie}**" if hay_cambios else pie])
    return "\n".join(lineas) + "\n"


def informe_inaccesible(origen, momento, error):
    texto = f"No se pudo leer el catálogo: {error}"
    markdown = "\n".join([
        "# Catálogo BILA: catálogo inaccesible", "",
        f"Origen: `{origen}`  ", f"Comprobado: {rfc3339(momento)}", "", texto, "",
    ])
    return texto + "\n", markdown


def texto_plano(markdown):
    lineas = []
    for linea in markdown.splitlines():
        linea = re.sub(r"^#+\s*", "", linea.rstrip())
        linea = linea.replace("**", "").replace("`", "")
        lineas.append(linea)
    return "\n".join(lineas).strip()


def resumen_corto(markdown):
    lineas = [linea.strip() for linea in texto_plano(markdown).splitlines() if linea.strip()]
    candidatas = [linea[len("- CAMBIO "):] for linea in lineas if linea.startswith("- CAMBIO ")]
    if not candidatas:
        candidatas = [linea for linea in lineas[1:]
                      if not linea.startswith(("Origen:", "Comprobado:", "- OK "))] or lineas
    resumen = " ".join((candidatas or ["Catálogo BILA"])[0].split())
    return resumen[:120]


def alerta(markdown, enlace=None, momento=None, duracion=timedelta(days=7)):
    inicio = momento or ahora_utc()
    anotaciones = {"summary": RESUMEN_ALERTA, "description": texto_plano(markdown)[:2000]}
    if enlace:
        anotaciones["runbook_url"] = enlace
    return [{
        "labels": {
            "alertname": ALERTA,
            "severity": "warning",
            "namespace": "kuestor",
            "job_name": resumen_corto(markdown),
            "repo": REPOSITORIO,
        },
        "annotations": anotaciones,
        "startsAt": rfc3339(inicio),
        "endsAt": rfc3339(inicio + duracion),
    }]


def escribir_informe(ruta, markdown):
    if ruta is None:
        return
    ruta = Path(ruta).expanduser()
    ruta.parent.mkdir(parents=True, exist_ok=True)
    ruta.write_text(markdown, encoding="utf-8")


def vigilar(argumentos):
    momento = ahora_utc()
    contrastados, md5_por_paquete = contrastados_del_manifiesto(cargar_manifiesto())
    if argumentos.catalogo is not None:
        origen = str(argumentos.catalogo.expanduser().resolve())
        try:
            if not argumentos.catalogo.expanduser().is_file():
                raise OSError(f"no existe el fichero {origen}")
            resultados = comprobar(argumentos.catalogo.expanduser(), contrastados, md5_por_paquete)
        except (OSError, sqlite3.Error) as error:
            texto, markdown = informe_inaccesible(origen, momento, error)
            escribir_informe(argumentos.informe, markdown)
            print(texto, end="", file=sys.stderr)
            return SALIDA_INACCESIBLE
    else:
        origen = CATALOGO
        repo = Path(__file__).resolve().parents[2]
        temporal_base = Path(tempfile.gettempdir()).resolve()
        if temporal_base.is_relative_to(repo):
            raise ValueError("el directorio temporal del sistema está dentro del repositorio")
        try:
            with tempfile.TemporaryDirectory(prefix="bila-catalogo-", dir=temporal_base) as temporal:
                descarga = descargar_nuevo(CATALOGO, Path(temporal), ".sqlite")
                resultados = comprobar(descarga, contrastados, md5_por_paquete)
        except (OSError, ValueError, sqlite3.Error) as error:
            texto, markdown = informe_inaccesible(origen, momento, error)
            escribir_informe(argumentos.informe, markdown)
            print(texto, end="", file=sys.stderr)
            return SALIDA_INACCESIBLE
    escribir_informe(argumentos.informe, informe_markdown(resultados, origen, momento))
    print(informe_texto(resultados, origen, momento), end="")
    return SALIDA_CAMBIOS if any(resultado["cambios"] for resultado in resultados) else SALIDA_OK


def ejecutar(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalogo", type=Path, help="SQLite local en vez de descargar el catálogo vigente")
    parser.add_argument("--informe", type=Path, help="escribe el informe en Markdown en esta ruta")
    parser.add_argument("--alerta", type=Path, help="informe Markdown del que construir la alerta de Alertmanager")
    parser.add_argument("--imprimir-json", action="store_true", help="imprime el cuerpo JSON de la alerta")
    parser.add_argument("--enlace", help="URL de la ejecución que se anota como runbook_url en la alerta")
    argumentos = parser.parse_args(argv)
    if argumentos.alerta is not None:
        if not argumentos.imprimir_json:
            parser.error("--alerta requiere --imprimir-json")
        markdown = argumentos.alerta.expanduser().read_text(encoding="utf-8")
        print(json.dumps(alerta(markdown, argumentos.enlace), ensure_ascii=False))
        return SALIDA_OK
    return vigilar(argumentos)


if __name__ == "__main__":
    try:
        sys.exit(ejecutar())
    except (OSError, ValueError, sqlite3.Error) as error:
        print(f"error: {error}", file=sys.stderr)
        sys.exit(SALIDA_INACCESIBLE)
