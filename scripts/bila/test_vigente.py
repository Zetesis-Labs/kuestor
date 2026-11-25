import hashlib
import io
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch
import zipfile

import vigente


class VigenteTest(unittest.TestCase):
    def crear_catalogo(self, directorio, md5):
        ruta = directorio / "catalogo.sqlite"
        with sqlite3.connect(ruta) as conexion:
            conexion.execute("CREATE TABLE MODELO (CODIGO_MODELO TEXT, EJERCICIO TEXT, PAQUETE TEXT, PAQUETE_FUENTE TEXT)")
            conexion.execute("CREATE TABLE PAQUETE (NOMBRE_PAQUETE TEXT, VERSION TEXT, HASH TEXT, RUTA_FTP TEXT, FECHA_PUBLICACION TEXT)")
            conexion.execute("INSERT INTO MODELO VALUES ('349', '2026', 'YB20349D', 'YB20349D')")
            conexion.execute("INSERT INTO PAQUETE VALUES ('YB20349D', '1.2.0', ?, '/MOD_349', '26/10/2026')", (md5,))
        return ruta.read_bytes()

    def test_selecciona_iva_por_modelo_y_ejercicio_sin_inventar_390_2026(self):
        with tempfile.TemporaryDirectory() as temporal:
            raiz = Path(temporal)
            self.crear_catalogo(raiz, "0" * 32)
            ruta = raiz / "catalogo.sqlite"
            with sqlite3.connect(ruta) as conexion:
                conexion.execute("INSERT INTO PAQUETE VALUES ('YB25BEZD', '1.1.1', ?, '/MOD_BEZ', '26/10/2026')", ("a" * 32,))
                conexion.executemany("INSERT INTO MODELO VALUES (?, ?, 'YB25BEZD', 'YB25BEZD')", [("303", "2026"), ("390", "2025")])
            for modelo, ejercicio in (("303", "2026"), ("390", "2025")):
                with self.subTest(modelo=modelo):
                    actual = vigente.paquete_modelo(ruta, modelo, ejercicio)
                    self.assertEqual(actual["paquete"], "YB25BEZD")
                    self.assertEqual(actual["modelo"], modelo)
                    self.assertEqual(actual["ejercicio"], ejercicio)
                    self.assertEqual(actual["url_jar"], f"{vigente.BASE}/MOD_BEZ/YB25BEZD.jar")
            with self.assertRaisesRegex(ValueError, "0 filas del 390/2026"):
                vigente.paquete_modelo(ruta, "390", "2026")

    def test_selecciona_retenciones_por_modelo_y_ejercicio_sin_inventar_190_2026(self):
        with tempfile.TemporaryDirectory() as temporal:
            raiz = Path(temporal)
            self.crear_catalogo(raiz, "0" * 32)
            ruta = raiz / "catalogo.sqlite"
            with sqlite3.connect(ruta) as conexion:
                conexion.execute("INSERT INTO PAQUETE VALUES ('YT19110D', '1.1.3', ?, '/MOD_110', '17/12/2024')", ("b" * 32,))
                conexion.execute("INSERT INTO PAQUETE VALUES ('YW25190D', '1.0.1', ?, '/MOD_190', '16/12/2025')", ("c" * 32,))
                conexion.executemany("INSERT INTO MODELO VALUES (?, ?, ?, ?)", [
                    ("110", "2025", "YT19110D", "YT19110D"), ("110", "2026", "YT19110D", "YT19110D"),
                    ("190", "2025", "YW25190D", "YW25190D")])
            for modelo, ejercicio, paquete, ruta_ftp in (("110", "2026", "YT19110D", "/MOD_110"), ("190", "2025", "YW25190D", "/MOD_190")):
                with self.subTest(modelo=modelo):
                    self.assertEqual(vigente.EJERCICIO_POR_DEFECTO[modelo], ejercicio)
                    actual = vigente.paquete_modelo(ruta, modelo, ejercicio)
                    self.assertEqual(actual["paquete"], paquete)
                    self.assertEqual(actual["url_jar"], f"{vigente.BASE}{ruta_ftp}/{paquete}.jar")
            with self.assertRaisesRegex(ValueError, "0 filas del 190/2026"):
                vigente.paquete_modelo(ruta, "190", "2026")

    def jar(self):
        salida = io.BytesIO()
        with zipfile.ZipFile(salida, "w") as archivo:
            archivo.writestr("META-INF/MANIFEST.MF", "Manifest-Version: 1.0\n")
        return salida.getvalue()

    def test_descarga_catalogo_y_jar_vigentes(self):
        with tempfile.TemporaryDirectory() as temporal:
            raiz = Path(temporal)
            jar = self.jar()
            catalogo = self.crear_catalogo(raiz, hashlib.md5(jar).hexdigest())
            with patch.object(vigente, "urlopen", side_effect=[io.BytesIO(catalogo), io.BytesIO(jar)]) as abrir:
                metadatos = vigente.descargar_vigente(raiz / "originales")
            self.assertEqual([llamada.args[0] for llamada in abrir.call_args_list], [
                vigente.CATALOGO, f"{vigente.BASE}/MOD_349/YB20349D.jar"])
            self.assertEqual(metadatos["version"], "1.2.0")
            self.assertEqual(metadatos["jar"]["sha256"], hashlib.sha256(jar).hexdigest())
            self.assertEqual(vigente.verificar_vigente(raiz / "originales"), metadatos)
            with self.assertRaisesRegex(ValueError, "directorio nuevo"):
                vigente.descargar_vigente(raiz / "originales")

    def test_md5_incorrecto_no_publica_jar_viejo(self):
        with tempfile.TemporaryDirectory() as temporal:
            raiz = Path(temporal)
            jar = self.jar()
            catalogo = self.crear_catalogo(raiz, "0" * 32)
            with patch.object(vigente, "urlopen", side_effect=[io.BytesIO(catalogo), io.BytesIO(jar)]):
                with self.assertRaisesRegex(ValueError, "MD5"):
                    vigente.descargar_vigente(raiz / "originales")
            self.assertFalse((raiz / "originales" / "YB20349D.jar").exists())
            self.assertFalse((raiz / "originales" / "vigente.json").exists())

    def test_fallo_de_red_no_recurre_a_cache(self):
        with tempfile.TemporaryDirectory() as temporal:
            with patch.object(vigente, "urlopen", side_effect=OSError("red caída")):
                with self.assertRaisesRegex(OSError, "red caída"):
                    vigente.descargar_vigente(Path(temporal) / "originales")


if __name__ == "__main__":
    unittest.main()
