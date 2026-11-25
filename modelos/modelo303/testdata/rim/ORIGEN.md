# Oráculo RIM del 303

Estas capturas las generó el módulo **oficial** [`YB25BEZD.jar` 1.1.1 de Bizkaia](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar), SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`, mediante el laboratorio sintético [`EnsayoFormatosIVA.java`](../../../../scripts/bila/EnsayoFormatosIVA.java) y [`EnsayoPDFIVA.java`](../../../../scripts/bila/EnsayoPDFIVA.java). No son ficheros de ejemplo publicados por la Diputación ni presentaciones aceptadas. El NIF y el nombre de las capturas pertenecen al caso sintético del laboratorio; no hay datos de una instancia real.

| Captura | Entrada principal | SHA-256 |
| --- | --- | --- |
| `java-303-c.txt` | Interior 21 %, 1T, castellano | `801df09673c8ebe080a18cdc884ed3901bf90f10472b9b76cb9d11ad041bd882` |
| `java-303-e.txt` | Igual, euskera | `05f728514ea7b5ef3790018b77da736f5bcf9d91acafbf2f1fcce302f40a3930` |
| `java-303-enero.txt` | Enero mensual; plantilla y origen anteriores | `cf64ab3d1d6e928eab001ab807e5aa8a13bb889ef2c5cc6edf6cd8f6cdf36b26` |
| `java-303-febrero-44.txt` | Febrero mensual, pago a cuenta 5,00 € en casilla 44 | `fa2c6df07afd36db98528fc8b21952cb1655f0c6b40a3d2d7711695c4cef3379` |
| `java-303-compensacion.txt` | Compensación previa 20,00 € | `42b068e87709888542ebf1c473982f58230ccfbd73f60bbe9f9c06a93365d0bc` |
| `java-303-deducible.txt` | IVA soportado 105,00 € y deducible 50,00 € | `2d34eb1175c821a7c7d8395156ae61b06e6e56e5ae9140aeac4b990bf7897fe4` |
| `java-303-sin-actividad.txt` | Sin actividad, porcentaje de Bizkaia 100 % | `0612f94c384f1bda1b808f989e4420dbe8c6ad10e8d34a9c9af4d11a86f293b4` |

Los campos de disposición se extrajeron del SQLite **embebido en el JAR oficial** a [`esquema.json`](../../../internal/impresioniva/esquema.json), con URL, huellas y tablas de procedencia. Los tests dan las casillas y metadatos de generación como entradas explícitas a la interfaz pública, y comparan cada línea completa con estas capturas. La licencia del módulo oficial no consta como licencia libre; las capturas se conservan únicamente como evidencia de contraste de interoperabilidad con atribución a Bizkaia.
