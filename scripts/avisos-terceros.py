"""Genera y comprueba los avisos de licencias de terceros que viajan con Kuestor.

Cada ecosistema sale de lo que de verdad se distribuye: los módulos Go que enlaza `kuestor` en el servidor y en el
escritorio, los paquetes que acaban en el panel compilado y los crates que enlaza la ventana de escritorio. Escribe un
fichero por ecosistema en `third_party/licencias/`; con `comprobar` falla si alguno no está al día.

Uso: python3 scripts/avisos-terceros.py generar|comprobar go|panel|rust...
"""

import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

RAIZ = Path(__file__).resolve().parent.parent
DESTINO = RAIZ / "third_party" / "licencias"
FICHEROS = {"go": "go.txt", "panel": "panel.txt", "rust": "escritorio-rust.txt"}
LICENCIA = re.compile(r"^(licen[cs]e|copying|notice|copyright|unlicense|patents)([.\-_].*)?$", re.I)
COMPILACIONES_GO = [
    ("linux", "amd64", ""),
    ("darwin", "arm64", "kuestor_escritorio"),
    ("darwin", "amd64", "kuestor_escritorio"),
    ("windows", "amd64", "kuestor_escritorio"),
]
OBJETIVOS_RUST = ["aarch64-apple-darwin", "x86_64-apple-darwin", "x86_64-pc-windows-msvc"]
INCLUIDOS_SIN_MAPA = ["tailwindcss", "tw-animate-css", "vite", "@fontsource-variable/inter", "@fontsource-variable/manrope",
                      "@fontsource/ibm-plex-mono"]
SEPARADOR = "=" * 78


def ficheros_de_licencia(carpeta):
    if not carpeta or not os.path.isdir(carpeta):
        return []
    return sorted(f for f in os.listdir(carpeta) if LICENCIA.match(f) and os.path.isfile(os.path.join(carpeta, f)))


def clasificar(texto):
    t = " ".join(texto.split())
    clases = []
    if "Apache License" in t and "Version 2.0" in t:
        clases.append("Apache-2.0")
    if "Mozilla Public License" in t and "2.0" in t:
        clases.append("MPL-2.0")
    if "Permission is hereby granted, free of charge" in t:
        clases.append("MIT")
    if "Redistribution and use in source and binary forms" in t:
        clases.append("BSD-3-Clause" if "either the name" in t else "BSD-2-Clause")
    if "Permission to use, copy, modify, and/or distribute" in t:
        clases.append("ISC")
    if "This software is provided 'as-is'" in t:
        clases.append("Zlib")
    if "GNU GENERAL PUBLIC LICENSE" in t or "GNU LESSER GENERAL PUBLIC LICENSE" in t:
        clases.append("GPL")
    return clases


def objetos_json(texto):
    lector = json.JSONDecoder()
    posicion = 0
    while True:
        while posicion < len(texto) and texto[posicion].isspace():
            posicion += 1
        if posicion >= len(texto):
            return
        objeto, posicion = lector.raw_decode(texto, posicion)
        yield objeto


def paquetes_go():
    modulos = {}
    for goos, goarch, etiquetas in COMPILACIONES_GO:
        entorno = dict(os.environ, GOOS=goos, GOARCH=goarch, CGO_ENABLED="0", GOFLAGS="-buildvcs=false")
        orden = ["go", "list", "-deps", "-json"] + (["-tags", etiquetas] if etiquetas else []) + ["./cmd/kuestor"]
        salida = subprocess.run(orden, cwd=RAIZ, env=entorno, capture_output=True, text=True, check=True).stdout
        for paquete in objetos_json(salida):
            modulo = paquete.get("Module")
            if paquete.get("Standard") or not modulo or modulo.get("Main"):
                continue
            modulo = modulo.get("Replace") or modulo
            modulos[(modulo["Path"], modulo["Version"])] = modulo["Dir"]
    resultado = []
    for (nombre, version), carpeta in sorted(modulos.items()):
        ficheros = ficheros_de_licencia(carpeta)
        clases = sorted({c for f in ficheros for c in clasificar(leer(Path(carpeta) / f))})
        resultado.append({"nombre": nombre, "version": version, "licencia": " y ".join(clases) or "sin identificar",
                          "carpeta": carpeta, "ficheros": ficheros})
    return resultado


def raiz_de_paquete(ruta):
    partes = ruta.split("/node_modules/")
    if len(partes) < 2:
        return None, None
    resto = partes[-1].split("/")
    nombre = "/".join(resto[:2]) if resto[0].startswith("@") else resto[0]
    return "/node_modules/".join(partes[:-1]) + "/node_modules/" + nombre, nombre


def paquetes_panel():
    panel = RAIZ / "panel"
    carpetas = set()
    with tempfile.TemporaryDirectory(prefix="kuestor-avisos-panel-") as salida:
        subprocess.run(["pnpm", "exec", "vite", "build", "--sourcemap", "--outDir", salida, "--emptyOutDir", "--logLevel",
                        "error"], cwd=panel, check=True, capture_output=True)
        for mapa in sorted(Path(salida).rglob("*.map")):
            for fuente in json.loads(leer(mapa)).get("sources", []):
                carpeta, _ = raiz_de_paquete(os.path.realpath(os.path.join(mapa.parent, fuente)))
                if carpeta:
                    carpetas.add(carpeta)
    carpetas |= {os.path.realpath(panel / "node_modules" / nombre) for nombre in INCLUIDOS_SIN_MAPA}
    paquetes = {}
    for carpeta in carpetas:
        datos = json.loads(leer(Path(carpeta) / "package.json"))
        licencia = datos.get("license") or " o ".join(l.get("type", "") for l in datos.get("licenses", [])) or "sin declarar"
        paquetes[(datos["name"], datos.get("version", ""))] = {
            "nombre": datos["name"], "version": datos.get("version", ""), "licencia": licencia, "carpeta": carpeta,
            "ficheros": ficheros_de_licencia(carpeta), "autores": datos.get("author")}
    return [paquetes[clave] for clave in sorted(paquetes)]


def paquetes_rust():
    manifiesto = RAIZ / "escritorio" / "src-tauri" / "Cargo.toml"
    elegidos = {}
    for objetivo in OBJETIVOS_RUST:
        salida = subprocess.run(["cargo", "metadata", "--format-version", "1", "--filter-platform", objetivo,
                                 "--manifest-path", str(manifiesto)], capture_output=True, text=True, check=True).stdout
        metadatos = json.loads(salida)
        paquetes = {p["id"]: p for p in metadatos["packages"]}
        nodos = {n["id"]: n for n in metadatos["resolve"]["nodes"]}
        de_macros = {i for i, p in paquetes.items() if any("proc-macro" in d["kind"] for d in p["targets"])}
        pendientes = list(metadatos["workspace_members"])
        vistos = set(pendientes)
        while pendientes:
            for dependencia in nodos[pendientes.pop()]["deps"]:
                normal = any(tipo["kind"] is None for tipo in dependencia["dep_kinds"])
                if normal and dependencia["pkg"] not in vistos and dependencia["pkg"] not in de_macros:
                    vistos.add(dependencia["pkg"])
                    pendientes.append(dependencia["pkg"])
        for identificador in vistos - set(metadatos["workspace_members"]):
            paquete = paquetes[identificador]
            elegidos[(paquete["name"], paquete["version"])] = paquete
    resultado = []
    for (nombre, version), paquete in sorted(elegidos.items()):
        carpeta = str(Path(paquete["manifest_path"]).parent)
        resultado.append({"nombre": nombre, "version": version, "licencia": paquete.get("license") or "sin declarar",
                          "carpeta": carpeta, "ficheros": ficheros_de_licencia(carpeta), "autores": paquete.get("authors")})
    return resultado


def leer(ruta):
    return Path(ruta).read_text(encoding="utf-8", errors="replace")


def alternativas(expresion):
    expresion = expresion.replace("(", "").replace(")", "")
    if " AND " in expresion:
        return []
    return [parte.strip() for parte in re.split(r" OR |/", expresion) if parte.strip()]


def elegir(paquete):
    opciones = alternativas(paquete["licencia"])
    if len(opciones) > 1 and "MIT" in opciones:
        mit = [f for f, clases in paquete["clases"].items() if clases == ["MIT"]]
        avisos = [f for f in paquete["ficheros"] if f.upper().startswith("NOTICE")]
        if mit:
            return "MIT", sorted(set(mit + avisos))
    return None, paquete["ficheros"]


def licencias_requeridas(expresion, modelos):
    opciones = alternativas(expresion)
    if opciones:
        preferidas = sorted(opciones, key=lambda licencia: licencia != "MIT")
        return [next((licencia for licencia in preferidas if licencia in modelos), preferidas[0])]
    return [parte.strip() for parte in expresion.replace("(", "").replace(")", "").split(" AND ")]


def componer(ecosistema, paquetes):
    for p in paquetes:
        p["clases"] = {f: clasificar(leer(Path(p["carpeta"]) / f)) for f in p["ficheros"]}
        p["elegida"], p["textos"] = elegir(p)
    lineas = [f"Avisos de licencias de terceros: {ecosistema}",
              "Generado por scripts/avisos-terceros.py a partir de lo que se distribuye; no se edita a mano.",
              "", f"Paquetes ({len(paquetes)}):"]
    lineas += [f"  {p['nombre']} {p['version']}: {p['licencia']}" + (f" (se elige {p['elegida']})" if p["elegida"] else "")
               for p in paquetes]
    sin_texto = [p for p in paquetes if not p["ficheros"]]
    if sin_texto:
        modelos = {}
        for p in paquetes:
            for fichero, clases in p["clases"].items():
                if len(clases) == 1:
                    modelos.setdefault(clases[0], f"{p['nombre']} {p['version']}: {fichero}")
        lineas += ["", "Paquetes que no incluyen el texto de su licencia: se reproduce su autoría y el texto de su licencia es el",
                   "del paquete indicado, con esta autoría en lugar de la suya."]
        for p in sin_texto:
            autores = p.get("autores")
            if isinstance(autores, dict):
                autores = autores.get("name")
            if isinstance(autores, list):
                autores = ", ".join(autores)
            textos = [modelos.get(licencia) for licencia in licencias_requeridas(p["licencia"], modelos)]
            if not textos or None in textos:
                raise SystemExit(f"{p['nombre']} {p['version']} no trae el texto de {p['licencia']} y ningún otro paquete lo tiene")
            lineas.append(f"  {p['nombre']} {p['version']}: {p['licencia']}; autoría: {autores or 'sin declarar'}; "
                          f"texto: {'; '.join(textos)}")
    vistos = {}
    for p in paquetes:
        for fichero in p["textos"]:
            texto = leer(Path(p["carpeta"]) / fichero).replace("\r\n", "\n").strip("\n")
            huella = hashlib.sha256(" ".join(texto.split()).encode()).hexdigest()
            lineas += ["", SEPARADOR, f"{p['nombre']} {p['version']}: {fichero}", SEPARADOR]
            if huella in vistos:
                lineas.append(f"(Mismo texto que {vistos[huella]}.)")
            else:
                vistos[huella] = f"{p['nombre']} {p['version']}: {fichero}"
                lineas.append(texto)
    return "\n".join(lineas) + "\n"


def contenido(ecosistema):
    paquetes = {"go": paquetes_go, "panel": paquetes_panel, "rust": paquetes_rust}[ecosistema]()
    nombre = {"go": "módulos Go de kuestor (servidor y escritorio)", "panel": "panel compilado",
              "rust": "ventana de escritorio (Tauri)"}[ecosistema]
    return componer(nombre, paquetes)


def main(argumentos):
    if len(argumentos) < 2 or argumentos[0] not in ("generar", "comprobar") or any(e not in FICHEROS for e in argumentos[1:]):
        raise SystemExit(__doc__.strip().splitlines()[-1])
    desfasados = []
    for ecosistema in argumentos[1:]:
        texto = contenido(ecosistema)
        ruta = DESTINO / FICHEROS[ecosistema]
        if argumentos[0] == "generar":
            ruta.write_text(texto, encoding="utf-8")
            print(f"{ruta.relative_to(RAIZ)}: escrito")
        elif not ruta.is_file() or leer(ruta) != texto:
            desfasados.append(str(ruta.relative_to(RAIZ)))
    if desfasados:
        raise SystemExit("Avisos de terceros desfasados: " + ", ".join(desfasados)
                         + ". Regenéralos con python3 scripts/avisos-terceros.py generar <ecosistema>.")


if __name__ == "__main__":
    main(sys.argv[1:])
