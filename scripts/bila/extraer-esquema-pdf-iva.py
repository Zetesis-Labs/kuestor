#!/usr/bin/env python3
"""Extrae el layout de documentos de un módulo BILA desde su SQLite oficial, sin datos fiscales.

Escribe en `destino` (pdf.json de impresioniva) las páginas y campos de cada documento de los
modelos pedidos y, con `--rim`, las páginas NET_IMPRESO con que se generan los registros RIM
(esquema.json). Los modelos ya presentes de otros módulos se conservan; el bloque `origen`
registra cada JAR del que procede un modelo. Con los valores por defecto reproduce las entradas
303 y 390 vigentes a partir de `modeloYB25BEZD.sqlite`.
"""
import argparse
import hashlib
import json
import sqlite3
from pathlib import Path


def columnas(c, tabla):
    return [fila[1] for fila in c.execute(f'PRAGMA table_info({tabla})')]


def objeto(c, con_modelo, modelo, nombre, campo):
    if con_modelo:
        return c.execute('SELECT * FROM MI_OBJETOS WHERE OBJETO=? AND CAMPO=? AND MODELO IN (?,0) ORDER BY MODELO DESC LIMIT 1', (nombre, campo, modelo)).fetchone()
    return c.execute('SELECT * FROM MI_OBJETOS WHERE OBJETO=? AND CAMPO=? LIMIT 1', (nombre, campo)).fetchone()


def campo_base(f, obj):
    return {'objeto': f['OBJETO'], 'propiedad': f['PROPIEDAD'], 'num': f['NUM'], 'px': f['PX_AJUSTADO'] or f['PX'], 'py': f['PY_AJUSTADO'] or f['PY'], 'tipo': f['TIPO'], 'alineacion': f['ALINEACION']}


def partida(obj):
    return (obj['PARTIDA'] or None) if obj else None


def paginas_documento(c, con_modelo, modelo, documento):
    paginas = []
    for pagina in c.execute('SELECT p.*, d.ORDEN FROM MI_DEFIMP_DOC_PAG d JOIN MI_DEFIMP_PAGINAS p ON p.ID_PAGINA=d.ID_PAGINA WHERE d.ID_MODELO=? AND d.ID_DOCUMENTO=? ORDER BY d.ORDEN', (modelo, documento)):
        campos = []
        for f in c.execute('SELECT * FROM MI_DEFIMP_CAMPOS WHERE ID_PAGINA=? ORDER BY OBJETO,PROPIEDAD', (pagina['ID_PAGINA'],)):
            obj = objeto(c, con_modelo, modelo, f['OBJETO'], f['PROPIEDAD'])
            campos.append({**campo_base(f, obj), 'partida': partida(obj), 'tipo_dato': obj['TIPO_DATO'] if obj else '', 'lista': f['LST_ID'] or '', 'vital': f['VITAL'] or ''})
        paginas.append({'id': pagina['ID_PAGINA'], 'plantilla_cas': pagina['NUM_HOJA_EN_PLANTILLA_CAS'], 'plantilla_eus': pagina['NUM_HOJA_EN_PLANTILLA_EUS'], 'especial': pagina['ESPECIAL'], 'vital': pagina['VITAL'], 'campos': campos})
    return paginas


def paginas_rim(c, con_modelo, modelo):
    paginas = []
    for pagina in c.execute("SELECT p.*, d.ORDEN FROM MI_DEFIMP_DOC_PAG d JOIN MI_DEFIMP_PAGINAS p ON p.ID_PAGINA=d.ID_PAGINA WHERE d.ID_MODELO=? AND d.ID_DOCUMENTO='NET_IMPRESO' ORDER BY d.ORDEN", (modelo,)):
        campos = []
        for f in c.execute('SELECT * FROM MI_DEFIMP_CAMPOS WHERE ID_PAGINA=? ORDER BY PY,PX', (pagina['ID_PAGINA'],)):
            obj = objeto(c, con_modelo, modelo, f['OBJETO'], f['PROPIEDAD'])
            campos.append({**campo_base(f, obj), 'contador': obj['CONTADOR'] if obj else 0, 'partida': partida(obj), 'tipo_dato': obj['TIPO_DATO'] if obj else '', 'decimales': (obj['DECIMALES'] or 0) if obj else 0})
        paginas.append({'id': pagina['ID_PAGINA'], 'orden': pagina['ORDEN'], 'descripcion_cas': pagina['DES_CAS'], 'descripcion_eus': pagina['DES_EUS'], 'wmf_cas': pagina['FIC_CAS'], 'wmf_eus': pagina['FIC_EUS'], 'plantilla_cas': pagina['NUM_HOJA_EN_PLANTILLA_CAS'], 'plantilla_eus': pagina['NUM_HOJA_EN_PLANTILLA_EUS'], 'especial': pagina['ESPECIAL'], 'campos': campos})
    return paginas


def cargar(ruta):
    if ruta and ruta.exists():
        return json.loads(ruta.read_text(encoding='utf-8'))
    return {}


def guardar(ruta, origen, modelos, anterior):
    origenes = {k: v for k, v in anterior.get('origen', {}).items() if isinstance(v, dict) and k != origen['jar']}
    origenes[origen['jar']] = {k: v for k, v in origen.items() if k != 'jar'}
    salida = {'origen': origenes, 'modelos': {**anterior.get('modelos', {}), **modelos}}
    ruta.write_text(json.dumps(salida, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('sqlite', type=Path)
    p.add_argument('destino', type=Path, help='pdf.json de impresioniva')
    p.add_argument('--modelos', nargs='+', default=['303', '390'])
    p.add_argument('--rim', type=Path, help='esquema.json de impresioniva con las páginas NET_IMPRESO')
    p.add_argument('--jar', type=Path, required=True, help='JAR oficial del módulo; se fija su SHA-256')
    p.add_argument('--url', default='', help='URL de descarga del JAR')
    p.add_argument('--version', required=True, help='versión del módulo, p. ej. "YT19110D 1.1.3"')
    a = p.parse_args()
    c = sqlite3.connect(f'{a.sqlite.resolve().as_uri()}?mode=ro', uri=True)
    c.row_factory = sqlite3.Row
    con_modelo = 'MODELO' in columnas(c, 'MI_OBJETOS')
    origen = {'jar': a.jar.name, 'url': a.url, 'jar_sha256': hashlib.sha256(a.jar.read_bytes()).hexdigest(), 'sqlite_embebida': a.sqlite.name, 'sqlite_sha256': hashlib.sha256(a.sqlite.read_bytes()).hexdigest(), 'tablas': ['MI_DEFIMP_DOC_PAG', 'MI_DEFIMP_PAGINAS', 'MI_DEFIMP_CAMPOS', 'MI_OBJETOS'], 'version': a.version, 'modelos': a.modelos}
    documentos, rim = {}, {}
    for modelo in a.modelos:
        documentos[modelo] = {doc[0]: paginas_documento(c, con_modelo, modelo, doc[0]) for doc in c.execute('SELECT DISTINCT ID_DOCUMENTO FROM MI_DEFIMP_DOC_PAG WHERE ID_MODELO=? ORDER BY ID_DOCUMENTO', (modelo,))}
        rim[modelo] = paginas_rim(c, con_modelo, modelo)
    guardar(a.destino, origen, documentos, cargar(a.destino))
    if a.rim:
        guardar(a.rim, origen, rim, cargar(a.rim))
