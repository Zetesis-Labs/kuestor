import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


CLAVE_FICTICIA = "secreto-sintetico-del-test"
HIJO = """
import json, os, pathlib, stat, sys
ruta = pathlib.Path(os.environ['KUESTOR_TEST_LROE_CONTRASENA_FICHERO'])
print(json.dumps({
    'clave_correcta': ruta.read_text() == 'secreto-sintetico-del-test',
    'modo': stat.S_IMODE(ruta.stat().st_mode),
    'clave_en_entorno': 'KUESTOR_TEST_LROE_CONTRASENA' in os.environ,
    'ruta': str(ruta),
}))
sys.exit(int(sys.argv[1]))
"""


class EntornoLroeTest(unittest.TestCase):
    def ejecutar(self, modo, codigo_hijo=0):
        with tempfile.TemporaryDirectory(prefix="kuestor-loader-test-") as temporal:
            raiz = Path(temporal)
            guiones = raiz / "scripts"
            guiones.mkdir()
            cargador = guiones / "entorno-lroe.py"
            shutil.copyfile(Path(__file__).with_name("entorno-lroe.py"), cargador)
            configuracion = raiz / ".env"
            configuracion.write_text(
                'KUESTOR_TEST_LROE_REMOTO=1\n'
                f'KUESTOR_TEST_LROE_CONTRASENA={CLAVE_FICTICIA}\n'
            )
            configuracion.chmod(modo)
            entorno = os.environ.copy()
            for clave in tuple(entorno):
                if clave.startswith("KUESTOR_TEST_LROE_"):
                    del entorno[clave]
            resultado = subprocess.run(
                [sys.executable, str(cargador), sys.executable, "-c", HIJO, str(codigo_hijo)],
                cwd=raiz,
                env=entorno,
                capture_output=True,
                text=True,
                check=False,
            )
            salida = json.loads(resultado.stdout) if resultado.stdout else None
            borrado = salida is not None and not Path(salida["ruta"]).exists()
            return resultado, salida, borrado

    def test_rechaza_configuracion_legible_por_otros_antes_de_lanzar_hijo(self):
        resultado, salida, _ = self.ejecutar(0o644)
        self.assertNotEqual(resultado.returncode, 0)
        self.assertIsNone(salida)
        self.assertIn("permisos privados", resultado.stderr)

    def test_hijo_lee_fichero_privado_sin_contrasena_en_su_entorno_y_se_retira(self):
        resultado, salida, borrado = self.ejecutar(0o600)
        self.assertEqual(resultado.returncode, 0, resultado.stderr)
        self.assertIsNotNone(salida)
        self.assertTrue(salida["clave_correcta"])
        self.assertEqual(salida["modo"], 0o600)
        self.assertFalse(salida["clave_en_entorno"])
        self.assertTrue(borrado)

    def test_fichero_privado_se_retira_si_falla_el_hijo(self):
        resultado, salida, borrado = self.ejecutar(0o600, codigo_hijo=7)
        self.assertEqual(resultado.returncode, 7, resultado.stderr)
        self.assertIsNotNone(salida)
        self.assertTrue(salida["clave_correcta"])
        self.assertEqual(salida["modo"], 0o600)
        self.assertFalse(salida["clave_en_entorno"])
        self.assertTrue(borrado)


if __name__ == "__main__":
    unittest.main()
