# Origen de los BFADAT de prueba

Seis ficheros se capturaron con el JAR oficial `YB25BEZD` 1.1.1 del
laboratorio aislado. SHA-256 del JAR:
`18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`.
El diseño de registros se extrajo de la tabla `MI_FORMATO_ENTRADA` de su base
SQLite. Todas las identidades de estos casos son sintéticas (`00000000T`,
`PRUEBA GOMEZ ANA`); no son declaraciones ni cuentas de contribuyentes reales.
Los casos `sintetico` adaptan las cifras del ejemplo TXT público de Sede 2022
al ejercicio soportado por el módulo, mediante el laboratorio documentado en
[`docs/investigacion/bila-303-390-conformidad.md`](../../../../docs/investigacion/bila-303-390-conformidad.md).
Los casos `domiciliacion` y `concursal` son entradas sintéticas del laboratorio.
La redistribución se limita a estas salidas de prueba, no incluye el JAR.

| Archivo | SHA-256 |
| --- | --- |
| `bfadat303-sintetico.txt` | `194535b470f84afccbd497437b61bb56dc3f88ea3c55b05fc635a21e7629d8c7` |
| `bfadat390-sintetico.txt` | `c86e17e5fb6838280d2bc6bf5a271d0bb067d1222f2570e44ba044fe0c6b672d` |
| `bfadat303-domiciliacion.txt` | `3e7b3cf04e9aa35c0bb167b5e994f0af96f78b665c4b6479dacf44fefda12c5c` |
| `bfadat390-domiciliacion.txt` | `09f025bc3d1238497bd105d62f885e3eadc08ca1844d4d886bc9ae6ae3ee9f0c` |
| `bfadat303-concursal.txt` | `c65c5f952716fc79d6ff1f882595584d6c4d83a4b8a4bf10aa5792d61497d327` |
| `bfadat390-concursal.txt` | `2797885fbb056ce1f4424df4392a5c276b7017b521deebff1bb8c20ed69a0853` |

## Modelo 110

Dos ficheros proceden del laboratorio del 110 del 26/10/2026
([`docs/investigacion/bila-110-laboratorio.md`](../../../../docs/investigacion/bila-110-laboratorio.md)),
generados con el JAR oficial `YT19110D` 1.1.3 (SHA-256
`8b3dda7e0c9c4efb1e626612e9b69926116d7470ac7de626a9d46927c28cee66`) a partir de
entradas sintéticas (NIF `12345678Z`, `PRUEBA GOMEZ ANA`, cuenta inventada).
Su diseño de registros es el catálogo `110` de `esquema.json`, extraído de la
`MI_FORMATO_ENTRADA` de ese módulo con `scripts/bila/extraer-esquema-soporte.py`.
A diferencia del IVA, no terminan en CRLF.

| Archivo | Caso del laboratorio | SHA-256 |
| --- | --- | --- |
| `bfadat110-base-telematico.txt` | `base-telematico` | `7178e916f17dee7e8b0dedb10963ef24f5b666042288416b6cdd61e6352a219f` |
| `bfadat110-con-cuenta.txt` | `con-cuenta` | `df75b459a1d1bd269de3ac57c4eb54bbee5fd0e3d2c82ed117ea1ed905edd26b` |
