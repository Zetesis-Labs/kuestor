import importlib.util
from pathlib import Path
import tempfile
import unittest

_especificacion = importlib.util.spec_from_file_location("avisos", Path(__file__).with_name("avisos-terceros.py"))
avisos = importlib.util.module_from_spec(_especificacion)
_especificacion.loader.exec_module(avisos)

MIT = """MIT License

Copyright (c) {autor}

Permission is hereby granted, free of charge, to any person obtaining a copy of this software.
"""
APACHE = "Apache License\nVersion 2.0, January 2004\nTERMS AND CONDITIONS"
MPL = "Mozilla Public License Version 2.0\n1.12. \"Secondary License\" means the GNU General Public License, Version 2.0"


class AvisosTest(unittest.TestCase):
    def paquete(self, carpeta, nombre, licencia, ficheros):
        destino = Path(carpeta) / nombre
        destino.mkdir()
        for fichero, texto in ficheros.items():
            (destino / fichero).write_text(texto)
        return {"nombre": nombre, "version": "1.0.0", "licencia": licencia, "carpeta": str(destino),
                "ficheros": avisos.ficheros_de_licencia(str(destino)), "autores": [f"Autoría de {nombre}"]}

    def test_la_mpl_no_se_confunde_con_la_gpl_que_menciona(self):
        self.assertEqual(avisos.clasificar(MPL), ["MPL-2.0"])
        self.assertEqual(avisos.clasificar("GNU GENERAL PUBLIC LICENSE\nVersion 3"), ["GPL"])

    def test_con_doble_licencia_se_elige_mit_y_un_texto_repetido_se_cita(self):
        with tempfile.TemporaryDirectory() as carpeta:
            uno = self.paquete(carpeta, "uno", "MIT OR Apache-2.0",
                               {"LICENSE-MIT": MIT.format(autor="Uno"), "LICENSE-APACHE": APACHE})
            dos = self.paquete(carpeta, "dos", "Apache-2.0", {"LICENSE": APACHE})
            tres = self.paquete(carpeta, "tres", "Apache-2.0", {"LICENSE": APACHE})
            texto = avisos.componer("prueba", [uno, dos, tres])
        self.assertIn("  uno 1.0.0: MIT OR Apache-2.0 (se elige MIT)", texto)
        self.assertNotIn("uno 1.0.0: LICENSE-APACHE", texto)
        self.assertEqual(texto.count("TERMS AND CONDITIONS"), 1)
        self.assertIn("(Mismo texto que dos 1.0.0: LICENSE.)", texto)

    def test_un_paquete_sin_texto_remite_al_de_otro_con_su_licencia(self):
        with tempfile.TemporaryDirectory() as carpeta:
            con_texto = self.paquete(carpeta, "con-texto", "MIT", {"LICENSE": MIT.format(autor="Con texto")})
            sin_texto = self.paquete(carpeta, "sin-texto", "Zlib OR Apache-2.0 OR MIT", {})
            texto = avisos.componer("prueba", [con_texto, sin_texto])
        self.assertIn("sin-texto 1.0.0: Zlib OR Apache-2.0 OR MIT; autoría: Autoría de sin-texto; "
                      "texto: con-texto 1.0.0: LICENSE", texto)

    def test_falla_si_ningun_paquete_tiene_el_texto_que_falta(self):
        with tempfile.TemporaryDirectory() as carpeta:
            sin_texto = self.paquete(carpeta, "sin-texto", "BSD-3-Clause", {})
            with self.assertRaises(SystemExit):
                avisos.componer("prueba", [sin_texto])

    def test_la_raiz_de_un_paquete_sale_de_su_ruta_en_node_modules(self):
        ruta = "/w/node_modules/.pnpm/@radix-ui+react-tabs@1.2.1/node_modules/@radix-ui/react-tabs/dist/index.mjs"
        self.assertEqual(avisos.raiz_de_paquete(ruta),
                         ("/w/node_modules/.pnpm/@radix-ui+react-tabs@1.2.1/node_modules/@radix-ui/react-tabs",
                          "@radix-ui/react-tabs"))
        self.assertEqual(avisos.raiz_de_paquete("/w/panel/src/main.tsx"), (None, None))


if __name__ == "__main__":
    unittest.main()
