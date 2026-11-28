"""Prepara las plantillas oficiales de los modelos fiscales para el paquete de escritorio."""

import hashlib
import io
import sys
import urllib.request
import zipfile
from pathlib import Path


def comprobar(datos, huella, nombre):
    if hashlib.sha256(datos).hexdigest() != huella:
        raise ValueError(f"La huella de {nombre} difiere de la versión de Kuestor")
    return datos


def preparar(destino):
    destino.mkdir(parents=True, exist_ok=True)
    nombre349 = "YB34920.pdf"
    huella349 = "ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e"
    plantilla = destino / nombre349
    if not plantilla.exists() or hashlib.sha256(plantilla.read_bytes()).hexdigest() != huella349:
        url = "https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_349/YB20349D.jar"
        with urllib.request.urlopen(url, timeout=60) as respuesta:
            jar = comprobar(respuesta.read(), "65af392c91c62b7ee7f3c6bfe8a625e5cc4cd85ca9580f23440901015a7d2572", url)
        with zipfile.ZipFile(io.BytesIO(jar)) as archivo:
            pdf = archivo.read("net/bizkaia/yb20349d/impresion/plantillas/" + nombre349)
        (destino / nombre349).write_bytes(comprobar(pdf, huella349, nombre349))

    iva = Path(__file__).resolve().parents[1] / "modelos/internal/impresioniva/testdata"
    for nombre, huella in (
        ("YBIVA25.PDF", "2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa"),
        ("YBIVA25B.PDF", "5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f"),
    ):
        (destino / nombre).write_bytes(comprobar((iva / nombre).read_bytes(), huella, nombre))


if __name__ == "__main__":
    preparar(Path(sys.argv[1]))
