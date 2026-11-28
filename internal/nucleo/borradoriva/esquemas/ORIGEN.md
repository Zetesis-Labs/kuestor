# Esquemas oficiales del borrador de IVA

Copias literales extraídas el 25/10/2026 del [archivo 7z publicado por Batuz](https://www.batuz.eus/fitxategiak/batuz/lroe/iva-sw-borradores-esquemas.7z), listado en su [catálogo de documentación técnica](https://www.batuz.eus/es/documentacion-tecnica) con fecha 26/02/2026. Solo se incluyen los modelos 303 y 390 y la cabecera común. No contienen datos de contribuyentes.

| Fichero | SHA-256 |
| --- | --- |
| `iva-eus-bizkaia-m2m-data-esquema.json` | `c20a7b5064c4088694ee1e3369b32d7021928f14d6817c83a4f795b727c0f162` |
| `iva-individual-esquema-respuestaRecogida.json` | `61a815060bb15edd543efcea9d1c72eb9a5f6cb8a8222ebc1078107074d625ba` |
| `iva-individual-esquema-respuestaSolicitud.json` | `9c91f2ddc4b32870e563be0b45735597b32d7109689efffbe51b18e06d24a767` |
| `iva-individual-esquema-solicitud-body.json` | `bf9c8e3b015ac9ab7abddd4fce6b0b97749ab55d022b7a4a6500e7f83158a4c7` |
| `iva-resumenAnual-esquema-respuestaRecogida.json` | `0c9a7a06708bcb720df8808fae5741ba703ea74c5b738e6db541e0f77a8c82e7` |
| `iva-resumenAnual-esquema-respuestaSolicitud.json` | `29495d1ea986c96dccbb7aed14e7c3e521a4876271bfb2e392237a13cf89fe7d` |
| `iva-resumenAnual-esquema-solicitud-body.json` | `2206f27ebd7156949bf59cd71ef8172f2c6d45e991edd9f20a692a9252fc1ad4` |

El mapeo campo → número de casilla de `casillas.go` se contrasta con [reglas del borrador 303 v1.0.4](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas%20_borrador_303_cas_v1.0.4.pdf) y [390 v1.0.3](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas_borrador_390_cas_v1.0.3.pdf), no se infiere del orden JSON. Los ejemplos sintéticos en tests usan identificadores ficticios tomados de la [publicación oficial de ejemplos](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_iva_sw_peticion_borrador_ejemplos_v1_0_0.pdf); no proceden de una instancia personal.
