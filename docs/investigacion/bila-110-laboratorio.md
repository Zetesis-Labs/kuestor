# BILA-01/02 del 110/111: primer ensayo de laboratorio con las clases oficiales

Ejecución del 26/10/2026 del paquete `YT19110D` 1.1.3 (SHA-256
`8b3dda7e0c9c4efb1e626612e9b69926116d7470ac7de626a9d46927c28cee66`) en el
contenedor aislado del laboratorio (`scripts/bila/verificar-paquete110.sh`),
imagen `sha256:0c57dbda4b75b90f3d392ffeb2e297ba7e62d0cd62b0b5f3fd7c778fa5bdec8f`
(resultados en `~/.cache/kuestor/bila-lab/paquete110.UDzwYv` con los manifiestos
fijados y en `~/.cache/kuestor/bila-lab-110/paquete110.QztNOy` con el modo
`--vigente`, que descargó el catálogo y el JAR el 26/10/2026 14:42 UTC con el
mismo MD5 `3b36728d…` y el mismo SHA-256; ambos fuera del repositorio), `javac 17.0.21` para el ensayo y Java oficial
`1.8.0_66` para las clases originales, sin red, sin firma y sin envío. Continúa
el [inventario estático](bila-110-modulo.md): aquí todo es **observado** al
ejecutar, salvo donde se marca lo contrario. Datos sintéticos: NIF `12345678Z`,
ANA PRUEBA GOMEZ, importes inventados; ningún dato de un obligado.

## 1. Qué se ejecuta

`Ensayo110` (programa de ayuda, proceso BILA) construye `CabeceraDeclaracion`,
`Declarante` con `DatosEspecificosDeclaracionYT` (`marcaUsoFamilia110111`,
`noGranEmpresa`), `DeclaracionModelo` y `DatosPresentacion` con setters
públicos desde `entrada.properties`, y encadena las clases originales:
`validarAccionDeclaracion` (acción `PresentarDeclaracion`), `grabarDeclarante`
de la plataforma, `grabarDeclaracion`, `calculosPantalla`, `validarDeclaracion`
(las validaciones de pantalla sin interfaz), `modificarDeclaracion`,
`obtenerDatosDeclaracion` (relectura de la SQLite de usuario),
`generarFicheroDatos` (`BFADAT.txt`) y `MetodosComunes.generarFicheroParametros`
(`BFAPAR.txt`). No lanza `N4MI.jar` como proceso: `EnsayoPDF110` lee ese
`BFAPAR.txt` con `leeFicheroProperties`, construye `FicheroParametrosEntrada`
igual que `ProcesadorParametros` de N4MI, usa el `Logger` de
`MetodosComunes.obtenerLogMI` sobre `FicheroErrores` (por eso `BFAERR.txt` es
el fichero real del módulo, ISO-8859-1) y llama a
`ModuloImpresionModelo.incializaModulo().procesar(...)` en el mismo proceso. Lo
que N4MI hace alrededor (comprobación de hashes de instalación, borrado de
salidas si hay errores, pantalla de progreso) no se reproduce. El `BFAPAR.txt`
del programa de ayuda se conserva intacto como `BFAPAR-programa.txt`; el que
lee el módulo (`BFAPAR.txt`, que debe estar en la carpeta `Temp` al construir
el módulo) solo cambia con las marcas `interesado` (`copiasInteresado=1`) y
`administracion` (`Administracion=S`), ninguna usada por los casos base.

Por caso quedan en `<cache>/paquete110.XXXXXX/<caso>/`: `BFADAT.txt`,
`BFAPAR.txt`, `calculos.tsv`, `errores-pantalla.txt`, `aviso-accion.txt`,
`persistencia.txt`, `BFAERR.txt`, `incidencias.txt`, `BFAPDF.txt` (registro
host `PDF110`), `BFAEAN.txt` (códigos de barras), `BFANET.txt` + `BFANET.zip`
+ `bila-110.110`/`.111` + `zip-entradas.tsv` + `hash-xml.tsv` (telemático),
`bila-110.pdf` o `bila-110_ZIRRIBORROA.pdf`, `RIM-nn-<doc>.txt` y
`valores-nn-<doc>.json` (todas las propiedades calculadas de cada documento) y
los dos JSON de metadatos con versión, hash del JAR, Java, intervalo UTC y
huellas de cada artefacto.

## 2. Casos y resultado

| Caso | Entrada | Pantalla (`validarDeclaracion`) | Módulo de impresión | Salidas |
| --- | --- | --- | --- | --- |
| `base-telematico` | 1T, fila 07 (2; 1 000,00; 150,00), fila 01 (1; 2 000,00; 300,00), sin cuenta, telemático | sin errores; 34=3, 35=3 000,00, 36=39=450,00; `tipoResultado` 3 | sin errores (`098 MEN Declaración Correcta`) | BFADAT 14 líneas, ZIP `.110`, XML, PDF 1 página (NET), host `PDF110`, 3 códigos de barras |
| `base-borrador` | ídem, borrador con ejemplar del interesado | igual | sin errores, `119 MEN Creación del fichero PDF` | `bila-110_ZIRRIBORROA.pdf`, documentos `HOJA_PDF` y `PAPEL_IMPRESO_INT`; no genera host ni XML |
| `base-papel` | ídem, papel oficial (sin borrador, sin Internet) | igual | sin errores | PDF 2 páginas (`PAPEL_IMPRESO_ADM` + `PAPEL_IMPRESO_INT`), `BFAPDF.txt` con `TIPO_ENTRADA` F y marcadores sustituidos por blancos |
| `base-euskera` | ídem, idioma EU | igual | sin errores | `R01` con `E`, mes `Apirila`, `IMP_FECHA` `15 APIRILA 2026`; el XML lleva `<CMP ID='IDIOMA'>B</CMP>` y `LEUSK`/`LCAST` vacíos en ambos idiomas |
| `ret-igual-cant` | fila 07 con retención 1 000,00 = cantidad | **bloquea**: `ERROR_RETEN_MAYOR_CANT_ABONADA`, campo `impActArtisticasRetenciones`, «La retención introducida debe ser inferior a la cantidad abonada: Rendimentos de actividades profesionales» (sic) | **no bloquea**: sin errores, genera ZIP y PDF con 36=39=1 300,00 | asimetría confirmada |
| `ret-sin-contribuyentes` | fila 07 con 0 contribuyentes, 0,00 abonado y 150,00 retenido | bloquea: `ERROR_INFORMAR_NUM_CONTRIB_CANT_ABONADA`, campos `impActArtisticasContribuyentes, impActArtisticasCantAbonadas` | bloquea: `095 GRV Falta Dato Obligatorio. Partida 7` y `125 GRV Error en Registros del Fichero Principal.`; no hay PDF ni ZIP | BFADAT sin `P00N00007` ni `P00IM0018`, con `P00IM0029` |
| `con-cuenta` | base + IBAN sintético ES91 2100 0418 45 0200051332, entidad «ENTIDAD SINTETICA» | sin errores | sin errores | aparece `RA3`; `DOMIC`=1, `XML_FP`=2, `XML_FORMA_PAGO`=`PIE_PAG`=`ES91-2100-0418-4502-0005-1332`, `IBAN_1..6` en XML y hoja NET |
| `mensual-2m` | periodo 2M, declarante no gran empresa | `validarAccionDeclaracion`: **bloqueante** «Ha seleccionado un periodo mensual y su situación tributaria no es Gran Empresa…»; el resto sigue | sin errores | `grabarDeclaracion` pasa la cabecera a 111; BFAPAR `modelo=111`; ZIP `.111`; XML `<MOD>111</MOD>`, `<PERIODO>F</PERIODO>`, `<ORIGEN>YVM11119</ORIGEN>` |
| `mensual-2m-gran-empresa` | 2M con `granEmpresa` | sin aviso ni errores | sin errores | igual que el anterior; `IMP_LIT_PERIODO` «Otsaila / Febrero»; código de barras con `2M` |
| `mensual-2m-papel` | 2M gran empresa, papel | sin errores | bloquea: `014 GRV El modelo 111 (Grandes Empresas) sólo puede presentarse telemáticamente por Internet` + `125 GRV` | sin PDF |
| `complementaria` | base con `cabecera.complementaria=S` | sin errores | sin errores | `R02S`; `COMPLEM`=X, `DEC_COMPLEMENTARIA`=«COMPLEMENTARIA», `<CMP ID='COMPLEMENTARIA'>X</CMP>`; 39 sigue siendo 450,00 |
| `nombre-acentos` | base con JOSÉ PEÑA GÓMEZ | sin errores | sin errores | el nombre completo queda «PEÑA GOMEZ JOSE»: la plataforma quita las tildes y conserva la Ñ; `R05`, `NOMD`, `BFAEAN` y `PDF110` llevan `Ñ` como byte `D1` (ISO-8859-1); el `HASH` declarado solo lo reproduce el recálculo en UTF-8 |
| `papel-administracion` | base en papel con `Administracion=S` en el BFAPAR | sin errores | sin errores | mismos documentos que `base-papel`: la hoja `PAPEL_IMPRESO_ADM` se imprime también con `Administracion=""`, que es lo que escribe el programa de ayuda |
| `fecha-incorrecta` | base telemática con el mes de la firma en número (`04`) | sin errores: el programa de ayuda no valida la fecha | aviso `028 AVI Fecha del impreso incorrecta` en `BFAERR`, sin errores | `R01` conserva `1504`; el módulo vacía `DIA`, `MES` y `ANYO` (y `IMP_FECHA`) en host, XML, RIM y PDF y conserva `LOCALIDAD` |

Persistencia (`persistencia.txt`, todos los casos): `grabarDeclarante` y
`grabarDeclaracion` devuelven `true`; `modificarDeclaracion` solo funciona si el
declarante está en `TBN4_DECLARANTE` (la cabecera tiene clave ajena; sin él
falla con `SQLITE_CONSTRAINT` y `tipoResultado` se calcula igual en memoria); la
relectura con `obtenerDatosDeclaracion` devuelve los mismos valores salvo que
los ceros vuelven como `0.00` (columnas `DOUBLE`) donde la entidad nueva tiene
`0`. `modificarDeclaracion` copia 39 a `cabecera.resultado` y fija
`tipoResultado` «3» (a ingresar) en todos los casos ejecutados.

## 3. Incógnitas del inventario

| Nº | Incógnita | Estado | Evidencia |
| --- | --- | --- | --- |
| 1 | Relleno de `BFADAT.txt` | **Resuelta** | 14 líneas en `base-telematico`, longitudes 67/20/153/176/24/25 y CRLF (`\r\n`) con ISO-8859-1. `R01` = `R01`+`110`+`2026`+`1T` en 25 posiciones alineado a la izquierda con blancos+`C`+`BILBAO` en 15+`15`+`Abril` en 10+`2026`. `R02` = `R02`+17 blancos con la cabecera recién creada (`complementaria` nulo: `COMPLEM`, `APLAZAM` y `DEUDA` en blanco) y `R02S`+16 blancos con `complementaria=S`; qué valor escribe la interfaz de BILA al desmarcar la casilla (nulo o `N`) no se ha observado. `R04` en blanco. `R05` = NIF+nombre completo «PRUEBA GOMEZ ANA» (apellidos y nombre) y el domicilio en blanco. `P00N0`: `P00N0`+partida en 4 con ceros+`+`+valor en 14 con ceros a la izquierda. `P00IM`: partida en 4+`+`+céntimos en 15 con ceros a la izquierda (`+000000000200000` = 2 000,00). Solo partidas con valor. `RA3` = `RA3`+nombre de entidad en 25+`ES`+`91`+`2100`+`0418`+`45`+`0200051332`. |
| 2 | Registro host `PDF110` | **Resuelta con matiz** | `BFAPDF.txt` tiene **4 862** posiciones, no 4 465: los campos numéricos `NE+`/`NNE+` viajan envueltos en marcadores: `*&+00000045000#` para `PDF_RESULTADO` (11 posiciones + 4 de marcador) y `*@+0001#`/`*@+00000200000#` para cada `PAR_00nn_NUM`/`VAL` (céntimos con signo, los vacíos `*@+9999#*@+99999999999#`). 55·7+3·4 = 397 posiciones extra. El mismo registro va como `SUBREG` en `<DATOS>` del XML **con los marcadores**. En papel (`base-papel`) los marcadores se sustituyen por blancos (`F02…  &+00000045000  …`) y `TIPO_ENTRADA` es `F`; en telemático `R`. `CLAVE_TRIB` `1110101`, `EJER_PREIMP` `09`, cuenta en blanco sin domiciliación, `INTERNET` en la caja solo en telemático. |
| 3 | Contenido del `.110` | **Resuelta** | ZIP con una sola entrada `bila-110_110.tmp` (nombre del fichero con `_110.tmp`), idéntica byte a byte a `BFANET.txt`. XML como describe el inventario: `RC` con solo `HASH`, `R0` (`PROC` H, `EJER`, `MOD`, `PERIODO` 1 carácter `1`/`F`, `FCREAC`/`HCREAC`, `ORIGEN` `YVM11019`/`YVM11119`, `VERSIONORIGEN` `V5101`, `VERSION` `510103`, `VER_PREIMP_ORIG` `V1.1.3 1-2018`, `ENTORNO` P, `ORIGEN_DECLARACION` PL, `SISTEMA_OPERATIVO` L, `VERSION_PLATAFORMA` 010162), `RD`/`DECLAR`/`RI` vacío/`RP` con 69 `CMP`, `DATOS` con el `PDF110` y `IMPRESOS` con `DOC:`/`PAG:`/`CAM:` de la hoja NET (`YT11021C`). Importes en `<CMP>` con punto de millar y coma decimal (`2.000,00`, `450,00`); contribuyentes sin formato (`3`); partidas vacías como `<CMP … />`; `IDIOMA` `B`; `SELLOHOJA` `BFA M53K933M5` (aleatorio); `RDO` 3, `FP` 1 sin cuenta / 2 con cuenta, `IMPORTETOTAL` `450,00`. Los marcadores `($0001$…$)` solo aparecen en `IMPRESOS` (`CAM:`). Aceptación en Sede: fuera de alcance. |
| 4 | Pantalla: máximos y `ret == cant` | **Parcial** | `ret == cant` bloquea en pantalla y pasa en el módulo (`ret-igual-cant`). Los máximos de `TextImporte` dependen del FXML/`PANTALLAS` y no se ejecutan sin interfaz: sigue **no probado**. |
| 5 | 39 con complementaria | **Resuelta** | `complementaria`: 39 = 36 = 450,00; solo cambian `R02`, `COMPLEM`, `DEC_COMPLEMENTARIA` y el `CMP`. Ninguna clase pide el importe anterior. |
| 6 | Mensajes huérfanos | **No resuelta** | Ningún caso emitió 007-011, 063-079, 100, 124, 207, 212, 213. |
| 7 | `R01.PERIODO` en 25 posiciones | **Resuelta** | Viaja `1T`/`2M` alineado a la izquierda con blancos; el módulo lo lee tal cual (`Declaracion.PERIODO` = `1T`), `PERIODO_PDF`/`XML_COD_PERIODO` = `1`/`F`, `IMP_LIT_PERIODO` «Lehen. hiruhilekoa / 1º Trimestre» / «Otsaila / Febrero». |
| 8 | 70 frente a 100 en colectiva | **No resuelta** | El ensayo construye una sola declaración; no se ha probado colectiva. |
| 9 | Determinismo | **Resuelta** | Tres ejecuciones completas (pase previo, final con manifiestos fijados y `--vigente`) dieron `BFADAT.txt`, `BFAPDF.txt`, incidencias, errores de pantalla y avisos idénticos byte a byte en todos los casos (once en el pase previo, trece después). Entre ellas cambian `FCREAC`, `HCREAC`, `HASH`, `SELLOHOJA`/`SELLO`, `DOC: FECHA/HORA`, `PDF_FEC_INGRESO_*`, `CB_BMP_JUSTIFICANTE` y `CB_BMP_DATOS_CONTABLES` (llevan fecha, hora y un «aleatorio» de un solo dígito: `get8RandomDigits` devuelve un dígito) y los PDF. Son deterministas `BFADAT.txt`, `BFAPAR.txt` (salvo rutas), el `RP` del XML menos `SELLOHOJA`, el `PDF110` (no lleva fecha de ejecución), `CB_BMP_IDENTIFICACION` (`900167502412345678ZPRUE`), los errores y los avisos. |
| 10 | Fecha de los códigos de barras | **Resuelta** | `anyo+mes+dia` entra como texto (`2026ABRIL15`) en `getOrderNum`, que hace MD5 de NIF+fecha+hora+aleatorio y toma 8 dígitos: la longitud no depende del formato. Longitudes 23/24/55 cumplidas: `900167502412345678ZPRUE`, `90017750240`+`110`+`3`+8 dígitos+control, `9053975024`+cert. corto+`000000045000`+`110`+`26`+NIF+`1T`+`PRUE`. El módulo valida la fecha con `obtenerNumMesDesdeDescMes`, que exige el nombre del mes en castellano o euskera (`Abril`/`Apirila`); un mes numérico produciría `028.AVI` y vaciaría la fecha. |
| 11 | `HASH` en Linux | **Resuelta** | `hash-xml.tsv`: el `HASH` del XML se reproduce recalculando `updateHash` (y `updateHashV2`, que coincide en estos tamaños) sobre el cuerpo sin `<ENVIO>` ni `<RC>`. Con nombre ASCII las cuatro variantes coinciden (el XML tiene `º` en «1º Trimestre», pero el intermedio pasa por `convertirUTF2ANSI`). Con `nombre-acentos` solo coincide el recálculo con intermedio **UTF-8** (`8CD9AE20…` en la ejecución final); el de ISO-8859-1 (`76974732…`, lo que haría Windows) difiere. El fichero final es siempre ISO-8859-1 (`Ñ` = `D1`). Un generador Go que quiera el mismo `HASH` que BILA en Linux/macOS debe hashear el cuerpo codificado en UTF-8; en Windows, en ISO-8859-1. |

Hallazgos nuevos no previstos en el inventario:

- `imprimirHojasInternas=S` en `BFAPAR.txt` hace que la plataforma busque por
  reflexión `imprimirHojasInternas(FicheroParametrosEntrada, ObjPresentacionModImp)`
  en el módulo; el del 110 no lo define y falla con `NoSuchMethodException`.
  El 110 no tiene hojas internas; el verificador no usa esa marca.
- `validarAccionDeclaracion` con la acción `nuevaDeclaracion` lanza
  `NullPointerException` fuera de la interfaz (observado; la causa, deducida
  del código, es `anadirAListaErrores=true`, que añade el error a la lista de
  pantalla); con `PresentarDeclaracion` devuelve el `DatosAviso` sin tocarla.
- La plataforma normaliza el nombre al componerlo (`setNombreCompleto`): quita
  tildes y mantiene la Ñ; el apellido va antes del nombre.
- `imprimirHojasInternas` no existe en el 110 y `Administracion` no cambia los
  documentos en papel.
- En borrador el módulo imprime `HOJA_PDF` (vacío) y `PAPEL_IMPRESO_INT`, no
  genera host ni XML (sí `BFAEAN.txt`) y `BFAERR.txt` añade `119 MEN Creación
  del fichero PDF`. En papel imprime `PAPEL_IMPRESO_ADM` y `PAPEL_IMPRESO_INT` (dos
  páginas) y sí genera `BFAPDF.txt` y `BFAEAN.txt`.
- El módulo devuelve las incidencias como textos («Falta Dato Obligatorio.
  Partida 7»), no como códigos; los códigos van en `BFAERR.txt`
  (`000001 095 GRV …`, `000000 125 GRV …`).
- `R0.VERSION_PLATAFORMA` es `010162` (la 1.1.62 registrada en
  `TBN4_INSTALACION`) y `VER_PREIMP_ORIG` sale de `VERSION_PA_DES`
  (`V1.1.3 1-2018`), que lee la versión instalada del paquete al cargar la
  clase: ese registro debe existir antes de tocar `net.bizkaia.yt19110d.*`.

## 4. Lo determinista como `testdata`

`modelos/modelo110/testdata/laboratorio/<caso>/` conserva `BFADAT.txt`,
`incidencias.txt`, `errores-pantalla.txt` y `aviso-accion.txt` de los catorce
casos y `BFAPDF.txt` de los que llegan a generar host; el verificador los
compara en cada ejecución. `casos.json` registra las entradas y marcas.
Como muestra, no como golden, se guardan `BFANET-muestra.txt` de
`base-telematico` y `con-cuenta` (llevan fecha, hora, sello y hash),
`BFAEAN-muestra.txt` y `BFAPAR-programa.txt` de `base-telematico`. Los PDF no se
guardan: 1 página NET en telemático (26 866 bytes en la ejecución final), 2 en
papel (159 700; 161 080 y 160 701 en pases anteriores) y 1 borrador con marca
de agua (44 081); su contraste futuro debe ser por campos (`valores-*.json`,
`RIM-*.txt`), como en IVA.

Huellas SHA-256 de `BFADAT.txt` por caso (iguales en la ejecución fijada y en
la vigente; el verificador exige además igualdad con `testdata/modelo110`):

| Caso | SHA-256 |
| --- | --- |
| `base-telematico`, `base-borrador`, `base-papel`, `papel-administracion` | `7178e916f17dee7e8b0dedb10963ef24f5b666042288416b6cdd61e6352a219f` |
| `base-euskera` | `9193f7f53b2cf0e0156185a73a37cf6ff09d5ea9fc6ded049749dc1e54b95671` |
| `ret-igual-cant` | `926d439ea83240cc766e3663350d1371ccfd2c2c047b25609f532f9eddc275ea` |
| `ret-sin-contribuyentes` | `e767b18c45cf528db30020bc929369655ea81952bf3fe263578addf76dd559df` |
| `con-cuenta` | `df75b459a1d1bd269de3ac57c4eb54bbee5fd0e3d2c82ed117ea1ed905edd26b` |
| `mensual-2m`, `mensual-2m-gran-empresa`, `mensual-2m-papel` | `97a0b130cc517350f7073ba66f19f77d399a525da558128ba1488c8d4f25e8f1` |
| `complementaria` | `ce4bfb73636af7ce57b8dd648989cb30218ec5eab430caa395354b6beb457740` |
| `nombre-acentos` | `75128529bbc5d9a75d366331689f7545f0a797604225977d322fa33026580bf1` |

Un pase intermedio con `cabecera.complementaria=N` fijado por el ensayo dio
`R02N` y otras huellas; el verificador lo detectó al comparar con el `testdata`
regenerado, lo que acredita que la comparación funciona.

## 5. Límites

No se ha ejecutado la interfaz JavaFX (máximos de `TextImporte`), ni colectivas,
ni `N4MI.jar` como proceso con su comprobación de instalación, ni la Sede. El
hash de instalación de paquetes de `ProcesadorParametros` no interviene. El
ensayo registra `N4BILA` 1.1.62 y `YT19110D` 1.1.3 en `TBN4_INSTALACION` a mano.
El paquete Go `modelos/modelo110` todavía no existe: esta nota es su oráculo,
no su contraste. El modo `--vigente` del verificador se ejecutó una vez en un
directorio nuevo; no hay job de CI para el 110.
