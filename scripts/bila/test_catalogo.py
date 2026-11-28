from datetime import datetime, timezone
import io
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

import catalogo


CONTRASTADOS = [
    {"modelo": "349", "ejercicio": "2026", "paquete": "YB20349D", "version": "1.1.5"},
    {"modelo": "110", "ejercicio": "2026", "paquete": "YT19110D", "version": "1.1.3"},
]
MD5 = {"YB20349D": "a" * 32, "YT19110D": "b" * 32}


class CatalogoTest(unittest.TestCase):
    def setUp(self):
        self.temporal = tempfile.TemporaryDirectory()
        self.raiz = Path(self.temporal.name)
        self.ruta = self.raiz / "catalogo.sqlite"

    def tearDown(self):
        self.temporal.cleanup()

    def crear_catalogo(self, modelos=None, paquetes=None):
        if modelos is None:
            modelos = [("349", "2025", "YB20349D", "YB20349D"), ("349", "2026", "YB20349D", "YB20349D"),
                       ("110", "2026", "YT19110D", "YT19110D")]
        if paquetes is None:
            paquetes = [("YB20349D", "1.1.5", MD5["YB20349D"], "/MOD_349", "03/06/2026"),
                        ("YT19110D", "1.1.3", MD5["YT19110D"].upper(), "/MOD_110", "17/12/2024")]
        with sqlite3.connect(self.ruta) as conexion:
            conexion.execute("CREATE TABLE MODELO (CODIGO_MODELO TEXT, EJERCICIO TEXT, PAQUETE TEXT, PAQUETE_FUENTE TEXT)")
            conexion.execute("CREATE TABLE PAQUETE (NOMBRE_PAQUETE TEXT, VERSION TEXT, HASH TEXT, RUTA_FTP TEXT, FECHA_PUBLICACION TEXT)")
            conexion.executemany("INSERT INTO MODELO VALUES (?, ?, ?, ?)", modelos)
            conexion.executemany("INSERT INTO PAQUETE VALUES (?, ?, ?, ?, ?)", paquetes)
        return self.ruta

    def cambios(self, modelo="349"):
        resultados = catalogo.comprobar(self.ruta, CONTRASTADOS, MD5)
        return next(resultado["cambios"] for resultado in resultados if resultado["modelo"] == modelo)

    def test_todo_coincide(self):
        self.crear_catalogo()
        resultados = catalogo.comprobar(self.ruta, CONTRASTADOS, MD5)
        self.assertEqual([resultado["cambios"] for resultado in resultados], [[], []])
        texto = catalogo.informe_texto(resultados, "local", datetime(2026, 11, 1, tzinfo=timezone.utc))
        self.assertIn("OK     349/2026 (YB20349D 1.1.5)", texto)
        self.assertIn("Todo coincide con lo contrastado.", texto)

    def test_paquete_cambiado_para_el_ejercicio(self):
        self.crear_catalogo(modelos=[("349", "2026", "YB26349D", "YB26349D"), ("110", "2026", "YT19110D", "YT19110D")])
        self.assertEqual(self.cambios(), [
            "349/2026 pasó de YB20349D a YB26349D",
            "349/2026 cambió PAQUETE_FUENTE de YB20349D a YB26349D",
        ])

    def test_version_nueva_del_mismo_paquete(self):
        self.crear_catalogo(paquetes=[("YB20349D", "1.1.6", "c" * 32, "/MOD_349", "01/11/2026"),
                                      ("YT19110D", "1.1.3", MD5["YT19110D"], "/MOD_110", "17/12/2024")])
        self.assertEqual(self.cambios(), ["YB20349D pasó de 1.1.5 a 1.1.6"])

    def test_md5_distinto_con_la_misma_version(self):
        self.crear_catalogo(paquetes=[("YB20349D", "1.1.5", "c" * 32, "/MOD_349", "01/11/2026"),
                                      ("YT19110D", "1.1.3", MD5["YT19110D"], "/MOD_110", "17/12/2024")])
        self.assertEqual(self.cambios(), [
            f"YB20349D cambió de MD5 con la misma versión 1.1.5 ({'a' * 32} → {'c' * 32})"])

    def test_ejercicio_posterior_publicado(self):
        self.crear_catalogo(
            modelos=[("349", "2026", "YB20349D", "YB20349D"), ("110", "2026", "YT19110D", "YT19110D"),
                     ("110", "2027", "YT27110D", "YT27110D"), ("110", "2028", "YT28110D", "YT28110D")],
            paquetes=[("YB20349D", "1.1.5", MD5["YB20349D"], "/MOD_349", "03/06/2026"),
                      ("YT19110D", "1.1.3", MD5["YT19110D"], "/MOD_110", "17/12/2024"),
                      ("YT27110D", "1.0.0", "d" * 32, "/MOD_110", "01/12/2026")])
        self.assertEqual(self.cambios("349"), [])
        self.assertEqual(self.cambios("110"), [
            "110/2027 publicado con YT27110D 1.0.0",
            "110/2028 publicado con YT28110D sin fila en PAQUETE",
        ])

    def test_modelo_ausente_del_catalogo(self):
        self.crear_catalogo(modelos=[("110", "2026", "YT19110D", "YT19110D")],
                            paquetes=[("YT19110D", "1.1.3", MD5["YT19110D"], "/MOD_110", "17/12/2024")])
        self.assertEqual(self.cambios(), ["349/2026 ya no figura en el catálogo", "YB20349D ya no figura en PAQUETE"])

    def test_ejecutar_con_catalogo_local_escribe_informe_y_codigo_de_salida(self):
        self.crear_catalogo(modelos=[("349", "2026", "YB20349D", "YB20349D"), ("110", "2026", "YT19110D", "YT19110D"),
                                     ("349", "2027", "YB27349D", "YB27349D")])
        informe = self.raiz / "informe.md"
        manifiesto = {"contrastados": CONTRASTADOS,
                      "catalogo": {"paquetes": [{"nombre": nombre, "md5_catalogo": md5} for nombre, md5 in MD5.items()]}}
        with patch.object(catalogo, "cargar_manifiesto", return_value=manifiesto):
            with patch("sys.stdout", new_callable=io.StringIO) as salida:
                codigo = catalogo.ejecutar(["--catalogo", str(self.ruta), "--informe", str(informe)])
        self.assertEqual(codigo, catalogo.SALIDA_CAMBIOS)
        self.assertIn("CAMBIO 349/2026 (YB20349D 1.1.5): 349/2027 publicado con YB27349D sin fila en PAQUETE", salida.getvalue())
        markdown = informe.read_text(encoding="utf-8")
        self.assertTrue(markdown.startswith("# Catálogo BILA: cambio detectado"))
        self.assertIn("- **CAMBIO** 349/2026 (YB20349D 1.1.5): 349/2027 publicado con YB27349D sin fila en PAQUETE", markdown)
        self.assertIn("- **OK** 110/2026 (YT19110D 1.1.3)", markdown)
        self.assertIn("**1 modelo(s) con cambios.**", markdown)

    def test_catalogo_inaccesible_es_fallo_distinto(self):
        informe = self.raiz / "informe.md"
        manifiesto = {"contrastados": CONTRASTADOS,
                      "catalogo": {"paquetes": [{"nombre": nombre, "md5_catalogo": md5} for nombre, md5 in MD5.items()]}}
        with patch.object(catalogo, "cargar_manifiesto", return_value=manifiesto):
            with patch("sys.stderr", new_callable=io.StringIO) as errores:
                codigo = catalogo.ejecutar(["--catalogo", str(self.raiz / "no-existe.sqlite"), "--informe", str(informe)])
        self.assertEqual(codigo, catalogo.SALIDA_INACCESIBLE)
        self.assertIn("No se pudo leer el catálogo", errores.getvalue())
        self.assertTrue(informe.read_text(encoding="utf-8").startswith("# Catálogo BILA: catálogo inaccesible"))
        with patch.object(catalogo, "cargar_manifiesto", return_value=manifiesto):
            with patch.object(catalogo, "descargar_nuevo", side_effect=OSError("red caída")):
                with patch("sys.stderr", new_callable=io.StringIO) as errores:
                    codigo = catalogo.ejecutar(["--informe", str(informe)])
        self.assertEqual(codigo, catalogo.SALIDA_INACCESIBLE)
        self.assertIn("red caída", errores.getvalue())
        self.assertIn(catalogo.CATALOGO, informe.read_text(encoding="utf-8"))

    def test_manifiesto_sin_md5_del_paquete_contrastado(self):
        with self.assertRaisesRegex(ValueError, "MD5 del paquete YB20349D"):
            catalogo.contrastados_del_manifiesto({"contrastados": CONTRASTADOS[:1], "catalogo": {"paquetes": []}})

    def test_alerta_para_alertmanager(self):
        momento = datetime(2026, 11, 1, 6, 0, tzinfo=timezone.utc)
        resultados = [{"modelo": "349", "ejercicio": "2026", "paquete": "YB20349D", "version": "1.1.5",
                       "cambios": ["YB20349D pasó de 1.1.5 a 1.1.6", "349/2027 publicado con YB27349D 1.0.0"]},
                      {"modelo": "110", "ejercicio": "2026", "paquete": "YT19110D", "version": "1.1.3", "cambios": []}]
        markdown = catalogo.informe_markdown(resultados, catalogo.CATALOGO, momento)
        alertas = catalogo.alerta(markdown, "https://github.com/Zetesis-Labs/kuestor/actions/runs/1", momento)
        self.assertEqual(len(alertas), 1)
        alerta = alertas[0]
        self.assertEqual(alerta["labels"], {
            "alertname": "BilaCatalogoCambiado", "severity": "warning", "namespace": "kuestor",
            "job_name": "349/2026 (YB20349D 1.1.5): YB20349D pasó de 1.1.5 a 1.1.6; 349/2027 publicado con YB27349D 1.0.0",
            "repo": "Zetesis-Labs/kuestor",
        })
        self.assertEqual(alerta["startsAt"], "2026-11-01T06:00:00Z")
        self.assertEqual(alerta["endsAt"], "2026-11-08T06:00:00Z")
        self.assertEqual(alerta["annotations"]["summary"], catalogo.RESUMEN_ALERTA)
        self.assertEqual(alerta["annotations"]["runbook_url"], "https://github.com/Zetesis-Labs/kuestor/actions/runs/1")
        descripcion = alerta["annotations"]["description"]
        self.assertTrue(descripcion.startswith("Catálogo BILA: cambio detectado"))
        self.assertNotIn("**", descripcion)
        self.assertNotIn("`", descripcion)
        self.assertIn("- CAMBIO 349/2026", descripcion)
        self.assertIn("- OK 110/2026", descripcion)
        larga = markdown + "x" * 5000
        self.assertEqual(len(catalogo.alerta(larga)[0]["annotations"]["description"]), 2000)
        self.assertLessEqual(len(catalogo.alerta("# " + "y" * 300)[0]["labels"]["job_name"]), 120)
        self.assertNotIn("runbook_url", catalogo.alerta(markdown)[0]["annotations"])
        inaccesible = catalogo.informe_inaccesible(catalogo.CATALOGO, momento, "red caída")[1]
        self.assertEqual(catalogo.alerta(inaccesible)[0]["labels"]["job_name"], "No se pudo leer el catálogo: red caída")

    def test_imprimir_json_de_la_alerta(self):
        informe = self.raiz / "informe.md"
        informe.write_text("# Catálogo BILA: cambio detectado\n\n- **CAMBIO** 349/2026: YB20349D pasó de 1.1.5 a 1.1.6\n", encoding="utf-8")
        with patch("sys.stdout", new_callable=io.StringIO) as salida:
            codigo = catalogo.ejecutar(["--alerta", str(informe), "--imprimir-json", "--enlace", "https://ejemplo/run/1"])
        self.assertEqual(codigo, 0)
        cuerpo = json.loads(salida.getvalue())
        self.assertEqual(cuerpo[0]["labels"]["job_name"], "349/2026: YB20349D pasó de 1.1.5 a 1.1.6")
        self.assertEqual(cuerpo[0]["annotations"]["runbook_url"], "https://ejemplo/run/1")


if __name__ == "__main__":
    unittest.main()
