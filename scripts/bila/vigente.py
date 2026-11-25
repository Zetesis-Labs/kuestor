#!/usr/bin/env python3
"""Descarga el catálogo oficial vigente y el JAR del modelo y ejercicio seleccionados para un ensayo efímero."""

import argparse
from datetime import datetime, timezone
import json
from pathlib import Path
import re
import sqlite3
import sys
import tempfile
from urllib.request import urlopen
import zipfile

from inventario import huellas, ruta_segura


BASE = "https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila"
CATALOGO = f"{BASE}/InstalacionModelos.sqlite"
PAQUETES = {"349": "YB20349D", "303": "YB25BEZD", "390": "YB25BEZD", "110": "YT19110D", "190": "YW25190D"}
EJERCICIO_POR_DEFECTO = {"349": "2026", "303": "2026", "390": "2025", "110": "2026", "190": "2025"}


def paquete_modelo(catalogo, modelo="349", ejercicio="2026"):
    if modelo not in PAQUETES:
        raise ValueError(f"modelo no admitido: {modelo}")
    nombre_paquete = PAQUETES[modelo]
    uri = catalogo.resolve().as_uri() + "?mode=ro&immutable=1"
    with sqlite3.connect(uri, uri=True) as conexion:
        conexion.row_factory = sqlite3.Row
        filas = conexion.execute(
            "SELECT PAQUETE, PAQUETE_FUENTE FROM MODELO "
            "WHERE CODIGO_MODELO=? AND EJERCICIO=?", (modelo, ejercicio),
        ).fetchall()
        if len(filas) != 1:
            raise ValueError(f"el catálogo vigente contiene {len(filas)} filas del {modelo}/{ejercicio}")
        if filas[0]["PAQUETE"] != nombre_paquete or filas[0]["PAQUETE_FUENTE"] != nombre_paquete:
            raise ValueError(f"el paquete vigente del {modelo} cambió de identificador")
        filas = conexion.execute(
            "SELECT VERSION, HASH, RUTA_FTP, FECHA_PUBLICACION FROM PAQUETE "
            "WHERE nombre_paquete=?", (nombre_paquete,),
        ).fetchall()
        if len(filas) != 1:
            raise ValueError(f"el catálogo vigente contiene {len(filas)} versiones del paquete {modelo}")
        fila = filas[0]
        ruta = fila["RUTA_FTP"]
        if not isinstance(ruta, str) or not re.fullmatch(r"/[A-Za-z0-9_/-]+", ruta) or ".." in ruta.split("/"):
            raise ValueError(f"ruta de paquete insegura: {ruta!r}")
        md5 = fila["HASH"]
        if md5 and not re.fullmatch(r"[0-9a-fA-F]{32}", md5):
            raise ValueError(f"MD5 del catálogo inválido: {md5!r}")
        if not fila["VERSION"]:
            raise ValueError(f"el paquete {modelo} carece de versión en el catálogo")
        return {
            "modelo": modelo,
            "ejercicio": ejercicio,
            "paquete": nombre_paquete,
            "version": fila["VERSION"],
            "fecha_publicacion": fila["FECHA_PUBLICACION"],
            "md5_catalogo": md5.lower() if md5 else None,
            "url_jar": f"{BASE}{ruta}/{nombre_paquete}.jar",
        }


def descargar_nuevo(url, directorio, sufijo):
    with tempfile.NamedTemporaryFile(prefix=".vigente-", suffix=sufijo, dir=directorio, delete=False) as salida:
        temporal = Path(salida.name)
        try:
            with urlopen(url, timeout=60) as entrada:
                tamano = 0
                while bloque := entrada.read(1024 * 1024):
                    tamano += len(bloque)
                    if tamano > 100 * 1024 * 1024:
                        raise ValueError(f"descarga supera 100 MiB: {url}")
                    salida.write(bloque)
        except Exception:
            temporal.unlink(missing_ok=True)
            raise
    return temporal


def verificar_vigente(directorio):
    metadatos = json.loads(ruta_segura(directorio, "vigente.json").read_text(encoding="utf-8"))
    catalogo = ruta_segura(directorio, "InstalacionModelos.sqlite")
    actual = paquete_modelo(catalogo, metadatos["modelo"], metadatos["ejercicio"])
    jar = ruta_segura(directorio, f"{actual['paquete']}.jar")
    for campo in ("modelo", "ejercicio", "paquete", "version", "md5_catalogo", "url_jar"):
        if actual[campo] != metadatos[campo]:
            raise ValueError(f"metadatos vigentes inconsistentes: {campo}")
    if huellas(catalogo) != metadatos["catalogo"] or huellas(jar) != metadatos["jar"]:
        raise ValueError("las huellas del catálogo o del JAR vigente han cambiado")
    if actual["md5_catalogo"] and metadatos["jar"]["md5"] != actual["md5_catalogo"]:
        raise ValueError("el MD5 del JAR no coincide con el catálogo vigente")
    if not zipfile.is_zipfile(jar):
        raise ValueError("el JAR vigente no es un ZIP válido")
    return metadatos


def descargar_vigente(directorio, modelo="349", ejercicio="2026"):
    if modelo not in PAQUETES:
        raise ValueError(f"modelo no admitido: {modelo}")
    nombre_paquete = PAQUETES[modelo]
    directorio.mkdir(parents=True, exist_ok=True)
    destinos = [ruta_segura(directorio, nombre) for nombre in
                ("InstalacionModelos.sqlite", f"{nombre_paquete}.jar", "vigente.json")]
    if any(ruta.exists() for ruta in destinos):
        raise ValueError("el destino ya contiene un catálogo, JAR o registro vigente; usa un directorio nuevo")
    catalogo_tmp = descargar_nuevo(CATALOGO, directorio, ".sqlite")
    try:
        paquete = paquete_modelo(catalogo_tmp, modelo, ejercicio)
        jar_tmp = descargar_nuevo(paquete["url_jar"], directorio, ".jar")
        try:
            jar_huellas = huellas(jar_tmp)
            if paquete["md5_catalogo"] and jar_huellas["md5"] != paquete["md5_catalogo"]:
                raise ValueError("el MD5 del JAR vigente difiere del catálogo recién descargado")
            if not zipfile.is_zipfile(jar_tmp):
                raise ValueError("el JAR vigente no es un ZIP válido")
            metadatos = {
                **paquete,
                "capturado_utc": datetime.now(timezone.utc).isoformat(),
                "url_catalogo": CATALOGO,
                "catalogo": huellas(catalogo_tmp),
                "jar": jar_huellas,
            }
            catalogo_tmp.replace(destinos[0])
            jar_tmp.replace(destinos[1])
            destinos[2].write_text(json.dumps(metadatos, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
            verificar_vigente(directorio)
            return metadatos
        finally:
            jar_tmp.unlink(missing_ok=True)
    finally:
        catalogo_tmp.unlink(missing_ok=True)


def ejecutar():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--directorio", type=Path, required=True)
    parser.add_argument("--modelo", choices=tuple(PAQUETES), default="349")
    parser.add_argument("--ejercicio")
    argumentos = parser.parse_args()
    directorio = argumentos.directorio.expanduser().resolve()
    repo = Path(__file__).resolve().parents[2]
    if directorio.is_relative_to(repo):
        raise ValueError("el directorio de artefactos debe estar fuera del repositorio")
    print(json.dumps(descargar_vigente(directorio, argumentos.modelo, argumentos.ejercicio or EJERCICIO_POR_DEFECTO[argumentos.modelo]), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    try:
        ejecutar()
    except (OSError, ValueError, sqlite3.Error, zipfile.BadZipFile) as error:
        print(f"error: {error}", file=sys.stderr)
        sys.exit(1)
