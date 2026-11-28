#!/usr/bin/env python3
"""Extrae el diseño de registros BFADAT (MI_FORMATO_ENTRADA) de la SQLite de un módulo BILA.

Escribe o actualiza el catálogo pedido dentro de `catalogos` del JSON destino sin tocar los
demás catálogos; la SQLite se abre en solo lectura. Reproduce el catálogo `iva` vigente de
`modelos/internal/soporteiva/esquema.json` a partir de `modeloYB25BEZD.sqlite`.
"""
import argparse
import hashlib
import json
import sqlite3
from pathlib import Path


def extraer(base):
    conexion = sqlite3.connect(f"{base.resolve().as_uri()}?mode=ro", uri=True)
    conexion.row_factory = sqlite3.Row
    registros = {}
    for fila in conexion.execute("SELECT TIPO_REG, NOMBRE, LONGITUD, TIPO_DATO, ORDEN, VAL_DEF FROM MI_FORMATO_ENTRADA ORDER BY TIPO_REG, ORDEN"):
        registros.setdefault(fila["TIPO_REG"], []).append({
            "nombre": fila["NOMBRE"],
            "longitud": fila["LONGITUD"],
            "tipo": fila["TIPO_DATO"],
            "orden": fila["ORDEN"],
            "defecto": fila["VAL_DEF"] if fila["VAL_DEF"] is not None else "",
        })
    conexion.close()
    return registros


def cargar(destino):
    if not destino.exists():
        return {"catalogos": {}}
    actual = json.loads(destino.read_text(encoding="utf-8"))
    if "catalogos" not in actual:
        return {"catalogos": {"iva": actual}}
    return actual


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sqlite", type=Path)
    parser.add_argument("catalogo", help="nombre del catálogo: iva, 110…")
    parser.add_argument("destino", type=Path)
    parser.add_argument("--fuente", required=True, help='origen del catálogo, p. ej. "YT19110D 1.1.3 MI_FORMATO_ENTRADA"')
    parser.add_argument("--jar", type=Path, required=True, help="JAR oficial del que procede la SQLite; se fija su SHA-256")
    args = parser.parse_args()
    esquema = cargar(args.destino)
    esquema["catalogos"][args.catalogo] = {
        "fuente": args.fuente,
        "jar_sha256": hashlib.sha256(args.jar.read_bytes()).hexdigest(),
        "registros": extraer(args.sqlite),
    }
    args.destino.write_text(json.dumps(esquema, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
