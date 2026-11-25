# Plantillas oficiales de los impresos de IVA

`YBIVA25.PDF` (390) y `YBIVA25B.PDF` (303) son las plantillas de impresión que la Diputación Foral de Bizkaia distribuye dentro del módulo **oficial** [`YB25BEZD.jar` 1.1.1 de BILA](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar), SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`, en `net/bizkaia/yb25bezd/impresion/plantillas/`. Se conservan sin alterar:

| Fichero | SHA-256 |
| --- | --- |
| `YBIVA25.PDF` | `2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa` |
| `YBIVA25B.PDF` | `5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f` |

Son obra de la Diputación Foral de Bizkaia y no las cubre la licencia MIT de este repositorio. La licencia del módulo oficial no consta como licencia libre; se incluyen únicamente para que las pruebas contrasten la composición de los documentos con el impreso oficial, con atribución a Bizkaia. Kuestor no tiene relación con la Diputación ni cuenta con su aval. La imagen de producción no las toma de aquí: el `Dockerfile` las descarga del JAR oficial y comprueba estas mismas huellas.

Los ficheros `rim110-*.txt` y `valores110-*.json` son capturas del laboratorio sintético del 110 (`scripts/bila`, [`docs/investigacion/bila-110-laboratorio.md`](../../../../docs/investigacion/bila-110-laboratorio.md)), con identidades inventadas.
