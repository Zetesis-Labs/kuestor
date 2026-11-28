import importlib.util
from collections import Counter
from pathlib import Path
import unittest


spec = importlib.util.spec_from_file_location(
    "comparar_pdf_iva", Path(__file__).with_name("comparar-pdf-iva.py")
)
comparador = importlib.util.module_from_spec(spec)
spec.loader.exec_module(comparador)


class CompararPDFIVATest(unittest.TestCase):
    def test_une_fragmentos_contiguos_solo_si_texto_y_caja_coinciden(self):
        referencia = [
            ("ezteko", (360.246011, 375.149424, 412.807514, 397.493196))
        ]
        observado = [
            ("e", (360.244176, 375.150154, 370.164105, 391.800104)),
            ("93", (342.24, 369.66048, 350.3568, 378.01248)),
            ("zteko", (370.164105, 376.474713, 412.805529, 397.493801)),
        ]
        self.assertEqual(
            comparador.reconciliar_segmentacion(referencia + [observado[1]], observado, 0.02),
            [("ezteko", (360.244176, 375.150154, 412.805529, 397.493801)), observado[1]],
        )

    def test_no_une_con_hueco_ni_con_caja_desplazada(self):
        referencia = [("ezteko", (360.246011, 375.149424, 412.807514, 397.493196))]
        separados = [
            ("e", (360.244176, 375.150154, 370.164105, 391.800104)),
            ("zteko", (370.3, 376.474713, 412.805529, 397.493801)),
        ]
        desplazados = [
            ("e", (360.244176, 375.150154, 370.164105, 391.800104)),
            ("zteko", (370.164105, 376.474713, 413.1, 397.493801)),
        ]
        texto_distinto = [
            ("e", (360.244176, 375.150154, 370.164105, 391.800104)),
            ("ztako", (370.164105, 376.474713, 412.805529, 397.493801)),
        ]
        self.assertEqual(comparador.reconciliar_segmentacion(referencia, separados, 0.02), separados)
        self.assertEqual(comparador.reconciliar_segmentacion(referencia, desplazados, 0.02), desplazados)
        self.assertEqual(comparador.reconciliar_segmentacion(referencia, texto_distinto, 0.02), texto_distinto)

    def test_no_oculta_perdida_ni_duplicado(self):
        referencia = [("ezteko", (360.246011, 375.149424, 412.807514, 397.493196))]
        fragmentos = [
            ("e", (360.244176, 375.150154, 370.164105, 391.800104)),
            ("zteko", (370.164105, 376.474713, 412.805529, 397.493801)),
        ]
        for observado in (fragmentos[:1], fragmentos + fragmentos[1:]):
            normalizado = comparador.reconciliar_segmentacion(referencia, observado, 0.02)
            self.assertNotEqual(
                Counter(texto for texto, _ in normalizado),
                Counter(texto for texto, _ in referencia),
            )


if __name__ == "__main__":
    unittest.main()
