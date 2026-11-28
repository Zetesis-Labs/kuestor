#!/usr/bin/env python3
"""Inventario reproducible de los paquetes públicos de BILA."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import sys
import tempfile
from urllib.request import urlopen


MANIFIESTO = Path(__file__).with_name("manifest.json")
MODELOS = ("110", "190", "303", "349", "390")
EJERCICIOS = ("2025", "2026")
INDICADORES = (
    "PERMITE_NUEVA",
    "PERMITE_BORRADOR",
    "PERMITE_TELEMATICA",
    "PERMITE_IMPRESOS",
    "PERMITE_ENVIO_DIRECTO",
    "IMPORTABLE_FORMATO_OFICIAL",
)


def cargar_manifiesto():
    with MANIFIESTO.open(encoding="utf-8") as fichero:
        return json.load(fichero)


def ruta_segura(directorio, nombre):
    if nombre != Path(nombre).name or nombre in ("", ".", ".."):
        raise ValueError(f"nombre de artefacto inseguro: {nombre!r}")
    ruta = directorio / nombre
    if ruta.is_symlink():
        raise ValueError(f"el artefacto es un enlace simbólico: {ruta}")
    return ruta


def huellas(ruta):
    sha256 = hashlib.sha256()
    md5 = hashlib.md5()
    tamano = 0
    with ruta.open("rb") as fichero:
        for bloque in iter(lambda: fichero.read(1024 * 1024), b""):
            sha256.update(bloque)
            md5.update(bloque)
            tamano += len(bloque)
    return {"sha256": sha256.hexdigest(), "md5": md5.hexdigest(), "tamano": tamano}


def comprobar_artefactos(directorio, manifiesto):
    errores = []
    for artefacto in manifiesto["artefactos"]:
        ruta = ruta_segura(directorio, artefacto["archivo"])
        if not ruta.is_file():
            errores.append(f"falta {ruta}")
            continue
        real = huellas(ruta)
        for campo in ("sha256", "tamano", "md5"):
            if campo in artefacto and real[campo] != artefacto[campo]:
                errores.append(
                    f"{ruta.name}: {campo} esperado {artefacto[campo]}, obtenido {real[campo]}"
                )
    return errores


def leer_catalogo(ruta):
    uri = ruta.resolve().as_uri() + "?mode=ro&immutable=1"
    with sqlite3.connect(uri, uri=True) as conexion:
        conexion.row_factory = sqlite3.Row
        columnas = ", ".join(INDICADORES)
        marcadores_modelos = ", ".join("?" for _ in MODELOS)
        marcadores_ejercicios = ", ".join("?" for _ in EJERCICIOS)
        filas = conexion.execute(
            "SELECT CODIGO_MODELO, EJERCICIO, PAQUETE, PAQUETE_FUENTE, "
            + columnas
            + f" FROM MODELO WHERE CODIGO_MODELO IN ({marcadores_modelos}) "
            + f"AND EJERCICIO IN ({marcadores_ejercicios}) ORDER BY CODIGO_MODELO, EJERCICIO",
            MODELOS + EJERCICIOS,
        ).fetchall()
        modelos = []
        for fila in filas:
            modelos.append(
                {
                    "modelo": fila["CODIGO_MODELO"],
                    "ejercicio": fila["EJERCICIO"],
                    "paquete": fila["PAQUETE"],
                    "paquete_fuente": fila["PAQUETE_FUENTE"],
                    "indicadores_catalogo": {
                        columna.lower(): bool(fila[columna]) for columna in INDICADORES
                    },
                }
            )
        paquetes = []
        nombres_paquetes = sorted({fila["PAQUETE"] for fila in filas})
        marcadores_paquetes = ", ".join("?" for _ in nombres_paquetes)
        for fila in conexion.execute(
            "SELECT NOMBRE_PAQUETE, VERSION, HASH, RUTA_FTP, TAMANO, FECHA_PUBLICACION "
            f"FROM PAQUETE WHERE NOMBRE_PAQUETE IN ({marcadores_paquetes}) "
            "ORDER BY NOMBRE_PAQUETE",
            nombres_paquetes,
        ):
            paquetes.append(
                {
                    "nombre": fila["NOMBRE_PAQUETE"],
                    "version": fila["VERSION"],
                    "md5_catalogo": fila["HASH"],
                    "ruta_catalogo": fila["RUTA_FTP"],
                    "tamano_catalogo": fila["TAMANO"],
                    "fecha_publicacion": fila["FECHA_PUBLICACION"],
                }
            )
    return {"modelos": modelos, "paquetes": paquetes}


def descargar(directorio, manifiesto):
    directorio.mkdir(parents=True, exist_ok=True)
    for artefacto in manifiesto["artefactos"]:
        ruta = ruta_segura(directorio, artefacto["archivo"])
        if ruta.exists():
            errores = []
            real = huellas(ruta)
            for campo in ("sha256", "tamano", "md5"):
                if campo in artefacto and real[campo] != artefacto[campo]:
                    errores.append(campo)
            if errores:
                raise ValueError(f"{ruta}: ya existe y difiere en {', '.join(errores)}")
            print(f"ya verificado: {ruta}")
            continue
        descriptor, temporal = tempfile.mkstemp(prefix=".bila-", dir=directorio)
        try:
            with os.fdopen(descriptor, "wb") as salida, urlopen(
                artefacto["url"], timeout=60
            ) as entrada:
                for bloque in iter(lambda: entrada.read(1024 * 1024), b""):
                    salida.write(bloque)
            real = huellas(Path(temporal))
            for campo in ("sha256", "tamano", "md5"):
                if campo in artefacto and real[campo] != artefacto[campo]:
                    raise ValueError(
                        f"{ruta.name}: {campo} esperado {artefacto[campo]}, descargado {real[campo]}"
                    )
            os.replace(temporal, ruta)
            print(f"descargado y verificado: {ruta}")
        finally:
            if os.path.exists(temporal):
                os.unlink(temporal)


def ejecutar():
    analizador = argparse.ArgumentParser(description=__doc__)
    analizador.add_argument("accion", choices=("inventariar", "verificar", "descargar"))
    analizador.add_argument("--directorio", type=Path, required=True)
    analizador.add_argument("--ejercicio", choices=EJERCICIOS, default="2026")
    argumentos = analizador.parse_args()
    manifiesto = cargar_manifiesto()
    directorio = argumentos.directorio.expanduser().resolve()
    raiz_repo = Path(__file__).resolve().parents[2]
    if os.path.commonpath((directorio, raiz_repo)) == str(raiz_repo):
        raise ValueError("el directorio de artefactos debe estar fuera del repositorio")
    if argumentos.accion == "descargar":
        descargar(directorio, manifiesto)
    errores = comprobar_artefactos(directorio, manifiesto)
    if errores:
        raise ValueError("; ".join(errores))
    catalogo = leer_catalogo(ruta_segura(directorio, "InstalacionModelos.sqlite"))
    if catalogo != manifiesto["catalogo"]:
        raise ValueError("el contenido del catálogo difiere del manifiesto fijado")
    ausencias = [
        {"modelo": modelo, "ejercicio": ejercicio}
        for modelo in MODELOS
        for ejercicio in EJERCICIOS
        if not any(fila["modelo"] == modelo and fila["ejercicio"] == ejercicio
                   for fila in catalogo["modelos"])
    ]
    if ausencias != manifiesto["ausencias_catalogo"]:
        raise ValueError("las ausencias de modelos difieren del manifiesto fijado")
    presentes = {fila["modelo"] for fila in catalogo["modelos"] if fila["ejercicio"] == argumentos.ejercicio}
    faltantes = sorted(set(MODELOS) - presentes)
    if argumentos.accion == "inventariar":
        print(json.dumps({"ejercicio": argumentos.ejercicio, "catalogo": catalogo,
                          "modelos_sin_fila": faltantes}, ensure_ascii=False, indent=2))
    else:
        print(f"{len(manifiesto['artefactos'])} artefactos y catálogo verificados; modelos sin fila en {argumentos.ejercicio}: {', '.join(faltantes) or 'ninguno'}")


if __name__ == "__main__":
    try:
        ejecutar()
    except (OSError, ValueError, sqlite3.Error) as error:
        print(f"error: {error}", file=sys.stderr)
        sys.exit(1)
