#!/usr/bin/env python3
"""Contrasta todas las palabras y sus cajas PDF, incluidas plantilla y datos."""
import argparse
import collections
import subprocess
import tempfile
import xml.etree.ElementTree as ET
from pathlib import Path


def paginas(ruta):
    with tempfile.TemporaryDirectory(prefix='bila-pdf-') as tmp:
        bbox = Path(tmp) / 'palabras.html'
        subprocess.run(['pdftotext', '-bbox', str(ruta), str(bbox)], check=True)
        raiz = ET.parse(bbox)
    ns = {'h': 'http://www.w3.org/1999/xhtml'}
    return [(p.attrib, [(w.text or '', tuple(float(w.attrib[k]) for k in ('xMin', 'yMin', 'xMax', 'yMax'))) for w in p.findall('h:word', ns)]) for p in raiz.findall('.//h:page', ns)]


def reconciliar_segmentacion(referencia, observado, tolerancia):
    palabras = list(observado)
    while True:
        faltan = collections.Counter(texto for texto, _ in referencia) - collections.Counter(texto for texto, _ in palabras)
        sobran = collections.Counter(texto for texto, _ in palabras) - collections.Counter(texto for texto, _ in referencia)
        sobrantes = [i for i, (texto, _) in enumerate(palabras) if sobran[texto] > 0]
        unido_par = None
        for posicion, i in enumerate(sobrantes):
            primero, caja_a = palabras[i]
            for j in sobrantes[posicion + 1:]:
                segundo, caja_b = palabras[j]
                unido = primero + segundo
                if faltan[unido] == 0 or sobran[primero] < (2 if primero == segundo else 1):
                    continue
                if abs(caja_a[2] - caja_b[0]) > 0.000001:
                    continue
                caja = (min(caja_a[0], caja_b[0]), min(caja_a[1], caja_b[1]), max(caja_a[2], caja_b[2]), max(caja_a[3], caja_b[3]))
                if any(texto == unido and max(abs(x - y) for x, y in zip(caja, original)) <= tolerancia for texto, original in referencia):
                    unido_par = i, j, unido, caja
                    break
            if unido_par is not None:
                break
        if unido_par is not None:
            i, j, unido, caja = unido_par
            palabras[i] = (unido, caja)
            del palabras[j]
        else:
            return palabras


def contrastar(java, go, tolerancia):
    a, b = paginas(java), paginas(go)
    if len(a) != len(b):
        raise ValueError(f'Páginas Java={len(a)}, Go={len(b)}')
    mayor = 0
    total = 0
    for numero, ((ma, palabras_a), (mb, palabras_b)) in enumerate(zip(a, b), 1):
        for dimension in ('width', 'height'):
            if abs(float(ma[dimension]) - float(mb[dimension])) > tolerancia:
                raise ValueError(f'Página {numero}: {dimension} diferente')
        palabras_b = reconciliar_segmentacion(palabras_a, palabras_b, tolerancia)
        if collections.Counter(w[0] for w in palabras_a) != collections.Counter(w[0] for w in palabras_b):
            faltan = collections.Counter(w[0] for w in palabras_a) - collections.Counter(w[0] for w in palabras_b)
            sobran = collections.Counter(w[0] for w in palabras_b) - collections.Counter(w[0] for w in palabras_a)
            raise ValueError(f'Página {numero}: faltan {dict(faltan)}, sobran {dict(sobran)}')
        candidatas = collections.defaultdict(list)
        for texto, caja in palabras_b:
            candidatas[texto].append(caja)
        for texto, caja in palabras_a:
            posibles = candidatas[texto]
            distancia = lambda otra: max(abs(x - y) for x, y in zip(caja, otra))
            indice = min(range(len(posibles)), key=lambda i: distancia(posibles[i]))
            delta = distancia(posibles.pop(indice))
            if delta > tolerancia:
                raise ValueError(f'Página {numero}: {texto!r} desplazado {delta:.6f} pt (máximo {tolerancia})')
            mayor = max(mayor, delta)
        total += len(palabras_a)
    print(f'PDF conforme: {len(a)} páginas, {total} palabras; diferencia máxima {mayor:.6f} pt')


if __name__ == '__main__':
    p = argparse.ArgumentParser()
    p.add_argument('java', type=Path)
    p.add_argument('go', type=Path)
    p.add_argument('--tolerancia', type=float, default=0.02)
    a = p.parse_args()
    contrastar(a.java, a.go, a.tolerancia)
