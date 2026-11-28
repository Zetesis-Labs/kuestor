#!/usr/bin/env python3
"""Ejecuta ensayos sintéticos contra los JAR originales, dentro del contenedor aislado."""

import argparse
import json
import hashlib
from datetime import datetime, timezone
from pathlib import Path
import stat
import subprocess
import tempfile
import zipfile

from inventario import cargar_manifiesto, comprobar_artefactos
from vigente import verificar_vigente


def extraer(archivo, destino):
    destino.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(archivo) as comprimido:
        for entrada in comprimido.infolist():
            ruta = destino / entrada.filename
            modo = entrada.external_attr >> 16
            if not ruta.resolve().is_relative_to(destino.resolve()) or stat.S_ISLNK(modo):
                raise ValueError(f"entrada insegura: {entrada.filename}")
            comprimido.extract(entrada, destino)
            if not entrada.is_dir():
                ruta.chmod(0o755 if modo & 0o111 else 0o644)


def ejecutar():
    opciones = argparse.ArgumentParser(description=__doc__)
    opciones.add_argument("--modelo349", type=Path)
    opciones.add_argument("--ensayo", choices=("EnsayoIVA", "Ensayo349", "EnsayoFormatos349", "EnsayoPDF349", "EnsayoReglas349", "EnsayoCodigos349", "EnsayoFormatosIVA", "EnsayoPDFIVA", "EnsayoIVACalculos", "EnsayoIVAHash", "EnsayoValidaciones303", "EnsayoValidaciones390", "EnsayoCalculos303Bordes", "EnsayoCalculos390Bordes", "EnsayoCalculos390Estado", "EnsayoCalculos303Estado", "Ensayo110", "EnsayoPDF110"))
    opciones.add_argument("--salida", type=Path)
    opciones.add_argument("--modelo-iva", choices=("303", "390"), default="303")
    opciones.add_argument("--modelo-ret", choices=("110",))
    opciones.add_argument("--periodo349", default="2M")
    opciones.add_argument("--vigente", action="store_true")
    opciones.add_argument("--trazar-excepciones", action="store_true")
    argumentos = opciones.parse_args()
    originales = Path("/originales")
    guiones = Path(__file__).parent
    runtime = json.loads((guiones / "runtime-manifest.json").read_text())
    version_349 = "1.1.5"
    version_iva = "1.1.1"
    version_110 = "1.1.3"
    ejercicio_110 = "2026"
    ejercicio_iva = "2026" if argumentos.modelo_iva == "303" else "2025"
    paquetes = ["YT19110D"] if argumentos.modelo_ret else ["YB25BEZD", "YB20349D"]
    if argumentos.vigente:
        vigente = verificar_vigente(originales)
        paquetes = [vigente["paquete"]]
        if vigente["modelo"] == "349":
            version_349 = vigente["version"]
        elif vigente["modelo"] == "110":
            if vigente["paquete"] != "YT19110D":
                raise ValueError(f"El laboratorio 110 debe adaptarse al nuevo paquete {vigente['paquete']}")
            argumentos.modelo_ret = "110"
            ejercicio_110 = str(vigente["ejercicio"])
            version_110 = vigente["version"]
        else:
            if vigente["modelo"] != argumentos.modelo_iva:
                raise ValueError("El modelo solicitado no corresponde al manifiesto vigente")
            if vigente["paquete"] != "YB25BEZD":
                raise ValueError(f"El laboratorio IVA debe adaptarse al nuevo paquete {vigente['paquete']}")
            argumentos.modelo_iva = vigente["modelo"]
            ejercicio_iva = str(vigente["ejercicio"])
            version_iva = vigente["version"]
    manifiestos = (runtime,) if argumentos.vigente else (cargar_manifiesto(), runtime)
    for manifiesto_comprobar in manifiestos:
        errores = comprobar_artefactos(originales, manifiesto_comprobar)
        if errores:
            raise ValueError("; ".join(errores))
    if argumentos.ensayo == "EnsayoCodigos349":
        errores = comprobar_artefactos(originales, json.loads((guiones / "oracle-manifest.json").read_text()))
        if errores:
            raise ValueError("; ".join(errores))
    with tempfile.TemporaryDirectory(prefix="bila-") as temporal:
        raiz = Path(temporal)
        plataforma = raiz / "plataforma"
        extraer(originales / "N4BILA.jar", plataforma)
        extraer(originales / "LIBS_1.0.0.jar", plataforma / "libs")
        extraer(originales / "LIBS_1.0.1.jar", plataforma / "libs")
        with zipfile.ZipFile(originales / "BILA.zip") as instalador:
            for nombre in ("commons-net-3.3.jar", "log4j-1.2.17.jar", "sqlite-jdbc-3.8.6.jar"):
                (plataforma / "libs" / nombre).write_bytes(instalador.read(f"BILA/libs/{nombre}"))
        extraer(originales / "ENT_EJEC_1.8.25_LINUX64.jar", raiz)
        java = raiz / "entornoEjecucion/bin/java"
        java.chmod(0o755)
        clases = raiz / "clases"
        clases.mkdir()
        usuario = raiz / "usuario"
        usuario.mkdir()
        configuracion = usuario / "BFA"
        configuracion.mkdir()
        (configuracion / "BFAConfig.txt").write_text(
            f"[Configuracion]\nmodotrabajo=Local\n[ACTUALIZACION]\nRutaInstalacion={plataforma}\n", encoding="utf-8")
        classpath = ":".join([
            *[str(originales / f"{paquete}.jar") for paquete in paquetes],
            str(plataforma / "*"),
            str(plataforma / "libs/*"),
            str(raiz / "entornoEjecucion/lib/ext/jfxrt.jar"),
        ])
        if argumentos.ensayo == "EnsayoCodigos349":
            classpath += ":" + str(originales / "zxing-core-3.5.3.jar")
        subprocess.run(["javac", "-version"], check=True, timeout=30)
        subprocess.run([str(java), "-version"], check=True, timeout=30)
        ensayo = argumentos.ensayo or ("Ensayo349" if argumentos.modelo349 else "EnsayoIVA")
        fuentes = [str(guiones / f"{ensayo}.java")]
        if ensayo == "EnsayoPDF110":
            fuentes.append(str(guiones / "Ensayo110.java"))
        elif ensayo == "Ensayo110":
            pass
        elif ensayo in ("EnsayoFormatosIVA", "EnsayoPDFIVA", "EnsayoIVACalculos", "EnsayoValidaciones303", "EnsayoValidaciones390", "EnsayoCalculos303Bordes", "EnsayoCalculos390Bordes", "EnsayoCalculos390Estado", "EnsayoCalculos303Estado"):
            for dependencia in ("EnsayoFormatosIVA", "EnsayoIVACalculos"):
                if dependencia != ensayo:
                    fuentes.append(str(guiones / f"{dependencia}.java"))
        elif ensayo not in ("EnsayoIVA", "Ensayo349", "EnsayoFormatosIVA", "EnsayoIVACalculos", "EnsayoIVAHash"):
            fuentes.append(str(guiones / "Ensayo349.java"))
        subprocess.run([
            "javac", "--release", "8", "-encoding", "UTF-8", "-cp", classpath,
            "-d", str(clases), *fuentes,
        ], check=True, timeout=60)
        orden = [
            "xvfb-run", "-a", str(java), f"-Duser.home={usuario}",
            f"-Dbila.version349={version_349}",
            f"-Dbila.modeloIVA={argumentos.modelo_iva}",
            f"-Dbila.ejercicioIVA={ejercicio_iva}",
            f"-Dbila.versionIVA={version_iva}",
            f"-Dbila.periodo349={argumentos.periodo349}",
            f"-Dbila.version110={version_110}",
            f"-Dbila.ejercicio110={ejercicio_110}",
            "-cp", f"{clases}:{classpath}", ensayo,
            *([str(argumentos.modelo349)] if argumentos.modelo349 else []),
            *([str(argumentos.salida)] if argumentos.salida else []),
        ]
        if argumentos.trazar_excepciones:
            subprocess.run(["javac", "--add-modules", "jdk.jdi", "-d", str(clases), str(guiones / "TrazaExcepciones.java")], check=True, timeout=30)
            orden.insert(4, "-agentlib:jdwp=transport=dt_socket,address=127.0.0.1:5005,server=y,suspend=y")
            proceso = subprocess.Popen(orden)
            try:
                subprocess.run(["java", "--add-modules", "jdk.jdi", "-cp", str(clases), "TrazaExcepciones"], check=True, timeout=60)
                if proceso.wait(timeout=10) != 0:
                    raise RuntimeError("El ensayo falló bajo el trazador")
            finally:
                if proceso.poll() is None:
                    proceso.kill()
                    proceso.wait()
        else:
            inicio = datetime.now(timezone.utc).isoformat()
            subprocess.run(orden, check=True, timeout=60)
            if ensayo in ("EnsayoFormatosIVA", "EnsayoPDFIVA", "Ensayo110", "EnsayoPDF110") and argumentos.salida:
                retenciones = ensayo in ("Ensayo110", "EnsayoPDF110")
                paquete = "YT19110D" if retenciones else "YB25BEZD"
                metadata = {
                    "ensayo": ensayo, "modelo": "110" if retenciones else argumentos.modelo_iva,
                    "ejercicio": ejercicio_110 if retenciones else ejercicio_iva, "paquete": paquete,
                    "version": version_110 if retenciones else version_iva,
                    "java": "1.8.0_66", "inicio_utc": inicio,
                    "fin_utc": datetime.now(timezone.utc).isoformat(),
                    "sha256_jar": hashlib.sha256((originales / f"{paquete}.jar").read_bytes()).hexdigest(),
                    "artefactos": {p.name: {"bytes": p.stat().st_size, "sha256": hashlib.sha256(p.read_bytes()).hexdigest()}
                                   for p in sorted(argumentos.salida.iterdir()) if p.is_file() and p.suffix != ".json"},
                    "alcance": "Laboratorio local con identidades sintéticas y casos sintéticos o ejemplos públicos adaptados; sin firma ni envío",
                }
                (argumentos.salida / f"{ensayo}-metadata.json").write_text(json.dumps(metadata, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"PASS: {ensayo} completado; alcance y límites en scripts/bila/README.md.")


if __name__ == "__main__":
    ejecutar()
