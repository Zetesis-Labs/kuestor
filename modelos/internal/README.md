# Motores compartidos de los paquetes de modelos

Los paquetes públicos de `modelos/` (303, 390, 349 y, en adelante, 110/111)
reproducen módulos Java de BILA que corren sobre la misma plataforma N4. Estos
motores internos recogen lo que la plataforma impone a todos los módulos y lo
que el laboratorio ha acreditado que coincide entre ellos. Cada motor separa
lo genérico, que se parametriza por esquema o por perfil, de lo que sigue
siendo una regla del IVA y vive en el paquete que lo necesita. Decisión del
26/10/2026: los motores se comparten por esquema; el renombrado `*iva` →
`*bila` queda pospuesto a R19 para no mezclar el cambio de nombre con el
contraste de bytes.

| Motor | Genérico de la plataforma | Regla del IVA (o del modelo) |
| --- | --- | --- |
| `formatobila` | Tipos `Campo`/`Objeto` de `MI_FORMATO_PDF`, `MI_FORMATO_XML` y `MI_OBJETOS`; `HostCampo`, `Ancho`, `EsNumerico`, `EsControl`, `Latin1`; `Decimal`/`Euros`; `Tag`, `Escapar`, `CMP`; `CierreR0(origen)`, `AperturaDeclaracion`, `Bloque` (`<DATOS>`/`<IMPRESOS>` con sus `SUBREG`) y `Envolver(cuerpo, camposRC)`. | Nada: el origen de la declaración (`EE` en los módulos IVA, `PL` en el 110) y la lista de campos de `<RC>` (ocho en el IVA, diez en el 110: `EMAILP` y `TELEFONOP`) los pasa cada módulo. |
| `datosiva` | Usa `formatobila`; `LeerPresentacion` entiende cualquier sobre de la plataforma. | `valores` (resultado, forma de pago, origen `YBM303xx`/`YBM390xx`, versión), `registrosHost` (`PDFIVA` + `PDF303`/`PDF390` por partida), `periodo`, `codigo` (`%02d` en el 303), `AgruparXML`, `CamposCuenta` y `esquema.json` (solo 303 y 390; el 110 lleva el suyo en `modelos/modelo110/esquema.json`). |
| `soporteiva` | Lectura y escritura de BFADAT por catálogo de `MI_FORMATO_ENTRADA` (`NuevoRegistroDe`, `LeerDe`, `GenerarDe`), `Partidas` (`P00IM`, `P00N0`, `P00P*`, `P00D*`, `P00MR`, `P00TX`, `P00FE`, `P00EP`), fechas. `esquema.json` tiene los catálogos `iva` (YB25BEZD, 20 tipos) y `110` (YT19110D, 15 tipos; `R01` de 67 posiciones, `R02`, `RA3` con `IBAN_DC`/`IBAN_CCC_*`, `R05` de 176). | `NuevoRegistro`/`Leer`/`Generar` delegan en `iva`; `DesdeDatos`, `ValidarDeclaracion` (exige `R06`), `RegistroCuenta` (`CODIBAN_n`), `Periodo`/`CodigoPeriodo` son del IVA. |
| `impresioniva` | Páginas y campos de `esquema.json` (RIM, `NET_IMPRESO`) y `pdf.json` (todos los documentos) para 303, 390, 110 y 111; `GenerarRIM` y `GenerarPDF` sobre un `perfil` por modelo con los literales de `ConstantesModImpModelo` de cada módulo (código de aplicación, carpeta de plantilla, ruta WMF, prefijo de página, ancho de `REFERENCIA`, `DESCRIPCION='Modelo %s %d'` y `PARTIDA_NUMERO` en el 110, huellas de las plantillas, clave de casilla) y con lo que el perfil decide del PDF: `datosPDF` (qué completa el motor en `Otros`), `papelOficial` (`PAPEL_*` y `HOJA_PDF` sin marca de borrador) e `imagenesOmitidas` (campos `B`/`B2` en blanco). La posición de los campos (`PX/20 + Num·4,95 + 13 − ancho`, Courier 8), la alineación `I`/`D`/`C` por relleno, la activación de páginas por `vital`, la marca de agua del borrador y `ComponerPDF` son de la plataforma: el 110 las reproduce sin cambios. `NET_IMPRESO` es `NOIMPRIMIBLE` en todos los módulos (sus RIM van en el ZIP y la Sede imprime la hoja); la nota anterior que decía que el 110 la imprimía leía mal el laboratorio: la página telemática es `NET_INS_IND`. `ErrDocumentoSinPaginas` señala un documento sin páginas en `pdf.json` (`HOJA_PDF` en el 110). `Datos.Enteros` proyecta las partidas contador (`ENTERO`); `EMAILP`/`TELEFONOP` se sustituyen como el resto de marcadores del presentador. | El `datosPDF` del IVA (resultado por casillas 36/43 o 110/117, tipo de declaración, forma de pago, ejemplares); el del 110 (`datosFicheroPDF`) solo añade la identificación del fichero telemático (`XML_FIC_NOM`, `XML_NOM_FIC_AJUSTADO`, `XML_FIC_TAM`, `XML_FIC_FECHA`, `XML_NUM_DEC`) y el resto de `Otros`/`Xmlimp` lo calcula el paquete. `validarCobertura` de prorratas y facturas y `descripcionPeriodo` son del IVA. Los códigos de barras Code 128 del 110 (imágenes JPEG en el módulo) no se reproducen; véase `modelos/modelo110/README.md`. Un contador a cero se omite como un importe a cero; el laboratorio no tiene caso que lo acredite. |
| `identidadiva`, `intercambioiva`, `archivobila`, `deflatebila` | `archivobila` (huella y ZIP) y `deflatebila` son de la plataforma. | `identidadiva` e `intercambioiva` son del IVA. |

## Esquemas y guiones

Los JSON embebidos son proyecciones de las SQLite de los JAR oficiales, con
hash fijado; nunca se editan a mano y CI no los regenera.

| Fichero | Guion | Fuente |
| --- | --- | --- |
| `datosiva/esquema.json` | `scripts/bila/extraer-esquema-datos-iva.py <sqlite> <destino>` | `MI_FORMATO_PDF`, `MI_FORMATO_XML`, `PARTIDAS`, `MI_OBJETOS` de YB25BEZD |
| `modelos/modelo110/esquema.json` | el mismo con `--modelo 110 --jar --version` | sin filtros por `MODELO`; partidas desde `OBJETOS.TIPO_REG_MI` |
| `soporteiva/esquema.json` | `scripts/bila/extraer-esquema-soporte.py <sqlite> <catalogo> <destino> --fuente --jar` | `MI_FORMATO_ENTRADA`; un catálogo por módulo |
| `impresioniva/pdf.json` y `esquema.json` | `scripts/bila/extraer-esquema-pdf-iva.py <sqlite> pdf.json --rim esquema.json [--modelos 110 111] --jar --url --version` | `MI_DEFIMP_*` y `MI_OBJETOS`; el bloque `origen` va por JAR |

Los tres guiones regeneran las entradas del IVA idénticas a las vigentes; se
comprobó con `diff` el 26/10/2026. Los `testdata` del 110 (`bfadat110-*.txt`,
`rim110-*.txt`, `valores110-*.json`) son salidas sintéticas del laboratorio de
`docs/investigacion/bila-110-laboratorio.md`; la plantilla `YTM11019.PDF`
(SHA-256 `db6010293cc303e3a039e76013db3d58ccde9b5dae49e48c8e7e3caec414287a`,
dentro del JAR) no se commitea y se pasa en `PedidoPDF.Plantilla`; los tests
que la necesitan la buscan en `~/.cache/kuestor/bila-lab/originales/` y se
saltan si no está.
