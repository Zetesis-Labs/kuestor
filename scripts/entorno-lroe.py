import json
import os
from pathlib import Path
import signal
import stat
import subprocess
import sys
import tempfile


def ejecutar():
    if len(sys.argv) < 2:
        raise SystemExit("Indica la orden que debe usar el entorno de pruebas del LROE")
    raiz = Path(__file__).resolve().parent.parent
    entorno = os.environ.copy()
    fichero = raiz / ".env"
    if fichero.exists():
        if stat.S_IMODE(fichero.stat().st_mode) & 0o077:
            raise SystemExit("El .env contiene acceso fiscal: requiere permisos privados (chmod 600 .env)")
        for linea in fichero.read_text().splitlines():
            linea = linea.strip()
            if not linea or linea.startswith("#"):
                continue
            clave, separador, valor = linea.partition("=")
            clave = clave.strip()
            if not separador or not clave.startswith("KUESTOR_TEST_LROE_"):
                continue
            valor = valor.strip()
            if valor.startswith('"'):
                valor = json.loads(valor)
            elif valor.startswith("'") and valor.endswith("'"):
                valor = valor[1:-1]
            entorno.setdefault(clave, valor)
    if entorno.get("KUESTOR_TEST_LROE_REMOTO") != "1":
        raise SystemExit("Configura KUESTOR_TEST_LROE_REMOTO=1 para ejecutar contra el sandbox oficial")
    contrasena = entorno.pop("KUESTOR_TEST_LROE_CONTRASENA", "")
    with tempfile.TemporaryDirectory(prefix="kuestor-acceso-lroe-") as temporal:
        if contrasena:
            secreto = Path(temporal) / "contrasena"
            descriptor = os.open(secreto, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
            with os.fdopen(descriptor, "w") as salida:
                salida.write(contrasena)
            entorno["KUESTOR_TEST_LROE_CONTRASENA_FICHERO"] = str(secreto)
        elif not entorno.get("KUESTOR_TEST_LROE_CONTRASENA_FICHERO"):
            raise SystemExit("Falta la contraseña o su fichero privado")
        proceso = subprocess.Popen(sys.argv[1:], env=entorno, cwd=raiz)
        for senal in (signal.SIGTERM, signal.SIGINT):
            signal.signal(senal, lambda numero, _: proceso.send_signal(numero))
        return proceso.wait()


if __name__ == "__main__":
    sys.exit(ejecutar())
