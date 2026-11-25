#!/usr/bin/env python3
"""Extrae el esquema HOST/XML de la SQLite oficial de un módulo BILA sin modificarla.

Sin opciones reproduce `modelos/internal/datosiva/esquema.json` (303 y 390 de YB25BEZD, con sus
filtros por MODELO e INTERNET). Con `--modelo 110` lee la SQLite de YT19110D, que no tiene columna
MODELO ni tabla PARTIDAS: el host es todo MI_FORMATO_PDF, el xml todo MI_FORMATO_XML y las partidas
salen de OBJETOS por TIPO_REG_MI; `--jar` y `--version` añaden el bloque `origen`.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sqlite3

CAMPOS = "GENERABLE NOMBRE LONGITUD OBJETO PROPIEDAD TIPO_DATO TIPO_REG VAL_DEF IMPRIMIBLE TRATABLE".split()
OBJETOS = "OBJETO CAMPO PARTIDA TIPO_DATO DECIMALES".split()
PARTIDAS = "OBJETO PROPIEDAD PARTIDA TIPO_DATO TIPO_REG_MI".split()


def limpio(valor):
    return valor.strip() if isinstance(valor, str) else valor


def extraer(base, modelos):
    conexion = sqlite3.connect(f"{base.resolve().as_uri()}?mode=ro", uri=True)
    conexion.row_factory = sqlite3.Row
    con_modelo = "MODELO" in [fila[1] for fila in conexion.execute("PRAGMA table_info(MI_OBJETOS)")]
    salida = {}

    def filas(tabla, condicion, parametros, columnas, orden=""):
        consulta = f"SELECT * FROM {tabla} WHERE {condicion}{orden}"
        return [{k: limpio(r[k]) for k in columnas if k in r.keys() and r[k] is not None}
                for r in conexion.execute(consulta, parametros)]

    for modelo in modelos:
        if con_modelo:
            salida[modelo] = {
                "host": filas("MI_FORMATO_PDF", "MODELO=?" + (" AND INTERNET=1" if modelo == "303" else ""), (modelo,), CAMPOS, " ORDER BY ORDEN"),
                "xml": filas("MI_FORMATO_XML", "MODELO=? OR MODELO IS NULL OR MODELO=0", (modelo,), CAMPOS, " ORDER BY ORDEN"),
                "partidas": filas("PARTIDAS", "MODELO=?", (modelo,), PARTIDAS, " ORDER BY ORDEN"),
                "objetos": filas("MI_OBJETOS", "(MODELO=? OR MODELO=0) AND PARTIDA IS NOT NULL AND PARTIDA!=0", (modelo,), OBJETOS),
            }
        else:
            salida[modelo] = {
                "host": filas("MI_FORMATO_PDF", "1=1", (), CAMPOS, " ORDER BY ORDEN"),
                "xml": filas("MI_FORMATO_XML", "1=1", (), CAMPOS, " ORDER BY ORDEN"),
                "partidas": filas("OBJETOS", "TIPO_REG_MI IS NOT NULL", (), PARTIDAS, " ORDER BY ORDEN"),
                "objetos": filas("MI_OBJETOS", "PARTIDA IS NOT NULL AND PARTIDA!=0", (), OBJETOS),
            }
    conexion.close()
    return salida


def escribir(esquema, destino, origen=None):
    lineas = ["{"]
    if origen:
        lineas.append('  "origen": ' + json.dumps(origen, ensure_ascii=False, separators=(",", ":")) + ",")
    modelos = list(esquema.items())
    for im, (modelo, tablas) in enumerate(modelos):
        lineas.append(f'  "{modelo}": {{')
        for it, (tabla, filas) in enumerate(tablas.items()):
            lineas.append(f'    "{tabla}": [')
            lineas.extend("      " + json.dumps(f, ensure_ascii=False, separators=(",", ":")) + ("," if i < len(filas)-1 else "") for i, f in enumerate(filas))
            lineas.append("    ]" + ("," if it < len(tablas)-1 else ""))
        lineas.append("  }" + ("," if im < len(modelos)-1 else ""))
    lineas.append("}")
    destino.write_text("\n".join(lineas) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sqlite", type=Path)
    parser.add_argument("destino", type=Path)
    parser.add_argument("--modelo", nargs="+", default=["303", "390"], help="modelos a extraer; 110 para la SQLite de YT19110D")
    parser.add_argument("--jar", type=Path, help="JAR oficial del módulo; se fija su SHA-256 en origen")
    parser.add_argument("--version", help='versión del módulo para origen, p. ej. "YT19110D 1.1.3"')
    args = parser.parse_args()
    origen = None
    if args.jar:
        origen = {"jar": args.jar.name, "sha256": hashlib.sha256(args.jar.read_bytes()).hexdigest(), "version": args.version or ""}
    escribir(extraer(args.sqlite, args.modelo), args.destino, origen)
