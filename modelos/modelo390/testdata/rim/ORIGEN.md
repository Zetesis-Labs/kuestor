# Oráculo RIM del 390

Estas capturas las generó el módulo **oficial** [`YB25BEZD.jar` 1.1.1 de Bizkaia](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar), SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`, mediante el laboratorio sintético [`EnsayoFormatosIVA.java`](../../../../scripts/bila/EnsayoFormatosIVA.java) y [`EnsayoPDFIVA.java`](../../../../scripts/bila/EnsayoPDFIVA.java). No son ficheros de ejemplo publicados por la Diputación ni presentaciones aceptadas. El NIF y el nombre de las capturas pertenecen al caso sintético del laboratorio; no hay datos de una instancia real.

| Captura | Entrada principal | SHA-256 |
| --- | --- | --- |
| `java-390-c.txt` | Anual sin actividad, castellano | `04f72c8f919c881bcec1eafeae88db191fdd211781f4387d6c523fef3bc5c971` |
| `java-390-sin-actividad-e.txt` | Igual, euskera | `d9f2c541a412e6b59553aaf43a3836ab50a73a2d6c9bbb7e2c11298b741a3105` |
| `java-390-interior-c.txt` | Anual con base 1.000,00 € y cuota 210,00 €, castellano | `c75bea2a82b756c361210af3eadbbbb309a506f9d2fe755a90cce50d89c50dbb` |
| `java-390-interior-e.txt` | Igual, euskera | `f9dc73dd8040b0baae9b6e2d10da0963f7813180b550faf204dfeac5c08d0053` |

Los campos de disposición se extrajeron del SQLite **embebido en el JAR oficial** a [`esquema.json`](../../../internal/impresioniva/esquema.json), con URL, huellas y tablas de procedencia. Los tests dan las casillas y metadatos de generación como entradas explícitas a la interfaz pública, y comparan cada línea completa con estas capturas. La licencia del módulo oficial no consta como licencia libre; las capturas se conservan únicamente como evidencia de contraste de interoperabilidad con atribución a Bizkaia.
