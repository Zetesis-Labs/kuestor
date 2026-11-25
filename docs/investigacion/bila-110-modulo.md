# BILA-02: inventario técnico del módulo oficial 110/111 (paquete YT19110D 1.1.3)

Inspección estática del 26/10/2026. **Solo lectura**: se han leído las fuentes `.java` que el propio JAR incluye, su SQLite, el catálogo `InstalacionModelos.sqlite` y los descompilados parciales de la plataforma (`N4LI`, `N4LM`); no se ha ejecutado el módulo, ni generado un fichero, ni presentado nada. Cada afirmación lleva una de tres marcas: **observado** (texto de código o fila de tabla, con clase.método o tabla citados), **deducido** (inferencia a partir de lo observado) o **no probado** (solo lo resuelve el laboratorio). No contiene datos de ningún obligado.

## 0. Procedencia y versiones

| Fichero | Identidad | Observado |
| --- | --- | --- |
| `YT19110D.jar` (233 762 bytes) | SHA-256 `8b3dda7e0c9c4efb1e626612e9b69926116d7470ac7de626a9d46927c28cee66`; MD5 `3b36728d54fbe6b73acf10bf934ebfb3` | El MD5 coincide con `PAQUETE.HASH` y el tamaño con `PAQUETE.TAMANO` del catálogo (versión 1.1.3, publicada 17/12/2024, ruta `/MOD_110`, `VERSION_PLATAFORMA_REQUERIDA` 1.1.52, `PRESENTACION_FICHERO_MAX` 70). |
| `modeloYT19110D.sqlite` | SHA-256 `90a4b9ebb158b70784b85b2790f5aa88bad162b3e4c8c070bce1b6d4044ef59d` | Idéntico byte a byte al que viaja dentro del JAR (`cmp`). |
| `InstalacionModelos.sqlite` | SHA-256 `2f98f6cc3eb054c586be424e3286e54f67fd7e2ade2384f05a12730dd9fe5868` | El mismo catálogo del 25/10/2026 usado para 349 e IVA. |

Observado en `HISTORICO_PAQUETES`: las versiones 1.1.2 (18/12/2023) y 1.1.3 (17/12/2024) tienen **el mismo hash** `3b36728d…`; la «adaptación al ejercicio 2025» que anuncia `PAQUETE.CAMBIOS` es solo de catálogo, los bytes no cambiaron. Las notas de cambios acumuladas dicen: 1.0.1 (2018) «Adaptación 2019. Cambio normativa», 1.1.0 (21/07/2022) «hoja resumen de la presentación actualizada; validación de 100 presentaciones a 70», y «adaptación al ejercicio N» en el resto.

El JAR trae 13 `.java` (exportados con `exportJavaFiles=true` en `YT19110D.jardesc`), los `.class`, `PantallaDeclaracion.fxml`, `messages_es/eu.properties` (las mismas claves en ambos; el `diff` de claves solo difiere en líneas en blanco), la plantilla `YTM11019.PDF` (20 páginas, título interno `YTM11021`, creada 16/06/2022) y la SQLite. `.classpath` apunta a JavaSE-1.8 y a una user library `BILA`. Dentro del código los autores identifican las clases como «modelo 110 para el ejercicio 2014» y los comentarios `@see` citan todavía `yt16110d`: el módulo es una evolución del paquete anterior `YT16110D` (2016-2018).

## 1. Estructura del módulo

Todo el paquete es `net.bizkaia.yt19110d`. La plataforma lo abre por reflexión a partir de los nombres de clase que guarda `ConstantesModelo` (`DECLARACION_NEGOCIO_IMP`, `DECLARACION_YT19110D_BD_IMP`, `PAQUETE_PANTALLA_YT19110D`).

| Clase | Qué hace (observado) | Qué delega en la plataforma N4 |
| --- | --- | --- |
| `vista.ModeloYT19110D extends n4li.entidades.Modelo` | Punto de entrada. El constructor copia id/ejercicio/modelo/periodo de la `CabeceraDeclaracion` a la `DeclaracionModelo` y llama a `CargaInicial.mostrarPantalla(PAQUETE_PANTALLA_YT19110D, …)`. `migrarBD()` devuelve `true` sin hacer nada. Los tres ganchos de importación de formato oficial (`configuracionValidacionGestorImpresion`, `validaImportacionFormatoOficial`, `importarDeclaracionesFormatoOficial`) devuelven `null`/`false`; `importarBDEjercicioAnteriorAccess` devuelve `null`; `obtenerSentenciasRecuperacionAccess` solo reenvía a `GestorBDNegocioImp.selectGenerica` sobre la SQLite del modelo. | Toda la navegación, la lista de cabeceras y la pantalla de selección de modelo. |
| `entidades.DeclaracionModelo extends n4li.entidades.Declaracion` | POJO con 12 conceptos × (`int` contribuyentes, `BigDecimalBila` cantidades, `BigDecimalBila` retenciones), tres totales, `impIngresarRetenciones` y un `String complementaria`. Solo getters/setters. | `BigDecimalBila` (aritmética decimal de `N4LI`), `Declarante`. |
| `utils.ConstantesModelo extends ConstantesModeloDef` | Nombres de BD (`modeloYT19110D.sqlite` estática en la carpeta de bases de datos; `modeloYT19110DUsuario.sqlite` en la carpeta local/red), el `CREATE TABLE IF NOT EXISTS TBN4_DECLARACION_MODELO` de la BD de usuario, nombres de columnas, claves de error de pantalla, constantes de periodo (`PERIODO_MENSUAL="M"`, `PERIODO_TRIMESTRAL="T"`), `FAMILIA_YT="110/111"`, `MODELO_110/111`, URL de ayuda y versiones XML/PDF (`XML_VALOR_VERSION="010001"`, `VALOR_XML_ORIGEN="YVM"`). Sobrescribe `getTablasBDPlataformaModelo()` → `TBN4_DECLARANTE_DE_YT` (la tabla de datos específicos de declarante: `MARCA_USO_FAMILIA`, `GRAN_EMPRESA`, `NO_GRAN_EMPRESA`, creada por `ConstantesLib.CREATE_TABLA_DATOS_ESPECIFICOS_YT`). | `CargaInicial.getCarpetaBasesDatos()`, exportación de BD de usuario. |
| `negocio.NegocioFactory`, `persistencia.BDFactory` | Fábricas por `Class.forName` + `newInstance`. | — |
| `negocio.interfaces.IDeclaracionModeloNegocio` e `impl.DeclaracionModeloNegocioImp implements IDeclaracionNegocio, IDeclaracionModeloNegocio` | Lógica de negocio: CRUD (`crearTablasModeloUsuario`, `obtenerDatosDeclaracion`, `grabarDeclaracion`, `duplicarDeclaracion`, `modificarDeclaracion`, `eliminarDeclaracion`), validación de pantalla (`validarObjeto`, `validacionesGenericas`, `comprobarPantallaVacia`, `validacionesFilas`, `gestionErrores`, `validarDeclaracion`), volcado/carga del formulario, `calculosPantalla`, `actualizarModeloFamilia`, `validarAccionDeclaracion` (gran empresa vs periodo), `presentarDeclaracion` y `generarFicheroDatos`. | `IGestorBDNegocio` (SQL generado desde `TABLAS_MODELO`), `IGestorPantallasNegocio` (binding pantalla↔objeto desde la tabla `PANTALLAS`, validación genérica), `IGestorErroresNegocio`, `IGestorFicherosPANegocio` de `N4LM` (registros posicionales), `MetodosComunes.generarFicheroParametros` y la ejecución de `N4MI.jar` como proceso aparte. |
| `persistencia.interfaces.IDeclaracionBD` e `impl.DeclaracionBDImp extends n4lm.persistencia.DeclaracionBDMod implements IDeclaracionBDModImp` | Solo pasa el nombre de su SQLite y de sus tablas `MI_*` a los métodos heredados (definición de registros de entrada, PDF, XML, objetos, grupos, páginas, decimales). `obtenerHashDefNodosArbol()` devuelve `null`. | Toda la lectura de las tablas `MI_*`. |
| `vista.pantallaDeclaracion.PantallaDeclaracion extends Pantalla` | Carga el FXML, inicializa componentes desde `PANTALLAS`, pone el foco en `textoTrabajoContribuyentes`, `grabarDeclaracion` (volcar → validar → `gestionErrores` → `modificarDeclaracion`), `lostFocus` (volcar → `calculosPantalla` → cargar), `mostrarPantallaOpcionesPresentacion`, `imprimirBorrador` (`IOpcionesPresentacionNegocio.imprimirBorrador`), `abrirWebAyuda`, `abrirAcercaDe`. | Pantalla de declarante, de selección de modelo y de opciones de presentación (donde se recogen IBAN, aplazamiento, reconocimiento de deuda, fecha y lugar). |
| `vista.pantallaDeclaracion.PantallaDeclaracionControlador` | Controlador JavaFX: 40 `TextImporte` (36 editables = 12 conceptos × 3, más los 3 totales y el importe a ingresar, deshabilitados en el FXML), 6 `TextFieldBila` de cabecera deshabilitados, botones Aceptar/Cancelar/Presentar/Generar borrador/Modificar declarante/Modificar, ayuda y «Acerca de». No hay check de complementaria en la pantalla: la casilla vive en la cabecera de la plataforma. | Componentes `TextImporte`, `ButtonBila`. |
| `impresion.ConstantesModImpModelo` | Constantes del módulo de impresión: `EJERCICIO_PREIMPRESO=2018`, `EJERCICIO_PREIMPRESO_HOST="09"`, claves de totales (`TOTAL_NUM`, `TOTAL_CANT`, `TOTAL_RET`), partida 39, ids de grupo (1 retenciones, 2 abonadas, 3 contribuyentes), nombres de las tablas `MI_*`, plantillas de registros `CAM:`/`PAG:`/`DOC:` para los impresos, `getPeriodosValidos(modelo)` (1T-4T para 110, 1M-12M para 111). | `ConstantesModImp.getVersionInstaladaPaquete`. |
| `impresion.ModuloImpresionModelo extends n4lm.modulos.ModuloImpresionFichOficialesSimples` | La parte específica del módulo de impresión (se ejecuta dentro de `N4MI.jar`, en otro proceso): `incializaModulo` (objetos `Otros`, `Declaracion`, `Declarante`, `Xmlimp`, `TablaPartidasOUT55`; copias administración e interesado; registros host necesarios; exige alguna partida con valor), `procesar` (comprueba que la extensión del fichero de Internet sea `.110`/`.111`, error 208), validaciones (`validarObjDeclaracionDECLARACION`, `validarObjDeclaracionOTROS`, `validaNoCumpleRequeridoCondicionadoOtros`, `realizaValidacionesGrupo`, `validarEjercicioModeloPeriodoValorYParametros`), cálculos previos (`realizaCalculosPreviosPorpiosModelo` → `calculosPreviosDeclaracion`, `calculosPreviosOtros`, `generaCodigosBarras`, `calculosPreviosXMLIMP`), `adaptaValoresSegunTipoDoc`, `getValorMaximoPartida()=999999999.99`, `tranformarPeriodoParaPresentacion` (su única llamada está comentada: código muerto). | Parseo del `BFADAT.txt`, registros host `PDF110`, XML BizkaiBai, impresión PDF con plantilla, códigos de barras, IBAN, sello, carátulas: todo en `ModuloImpresionFichOficialesSimples`, `ModuloImpresion`, `GestorFicherosModImpNegocioImp`, `GestorFicherosBizkaiBaiNegocioImp`, `ImpresionMetodosComunes`. |

Deducido: el reparto es el mismo que en 303/390 (programa de ayuda en el proceso BILA, módulo de impresión en `N4MI.jar` alimentado por `BFAPAR.txt`+`BFADAT.txt`), pero aquí el módulo específico es mínimo: 13 ficheros y unas 5 200 líneas de Java contando comentarios y getters, sin ninguna clase de cálculo, frente a los 150 ficheros de cálculo del IVA.

## 2. Modelo de datos de la declaración

### 2.1 Fuentes de la definición

- `OBJETOS` (68 filas): propiedades Java por objeto con `TIPO_DATO` de plataforma, `PARTIDA`, `ADMITE_NEGATIVO`, `OBLIGATORIO`, `NOMBRE_CAMPO_ERROR`, `TIPO_REG_MI`. Para `DeclaracionModelo`: 13 `NUMERICO6` (`P00N0`) y 27 `IMPORTE11` (`P00IM`); `ADMITE_NEGATIVO=0` y `OBLIGATORIO=0` en todas (observado).
- `TIPOS_PRIMITIVOS` de `plataforma.sqlite` (dentro de `N4BD.jar`): `IMPORTE11` = 9 enteros + 2 decimales; `NUMERICO6` = 6 enteros, 0 decimales (observado).
- `MI_OBJETOS` (300 filas) para el módulo de impresión: objeto `Declaracion` con las 40 partidas, `EJERCICIO`, `PERIODO`, `IDIOMA`, `SELLO`, datos de cuenta (`ENTIDAD`, `SUCURSAL`, `DC`, `CUENTA`, `IBAN_0..6`, `IBAN_PAIS`, `IBAN_DC`, `IBAN_NOM_ENTIDAD`); `Declarante` (19 campos de identidad y domicilio); `Otros` (fecha/lugar, marcas, literales, códigos de barras, campos `PDF_*`, campos `CP_*` de carta de pago); `Xmlimp` (35 campos del XML/carátula); `TablaPartidasOUT55` (110 filas: `PAR_0001_NUM`…`PAR_0055_VAL`). En **todas** las partidas `DECIMALES=0`, `ADMITE_NEG` y `OBLIGATORIO` vacíos, `SUBPARTIDA=0` (observado).
- `MI_GRUPOS`/`MI_OBJETOS_GRUPOS`: grupo 1 = las 12 partidas `_RET`, grupo 2 = las 12 `_CANT`, grupo 3 = las 12 `_NUM` (36 filas). Los totales no pertenecen a ningún grupo.
- `TABLAS_MODELO` (41 filas): mapeo propiedad ↔ columna de `TBN4_DECLARACION_MODELO` para la consulta `DATOS_DECLARACION_MODELO`. **La columna `COMPLEMENTARIA` existe en el `CREATE` pero no está en `TABLAS_MODELO`** (observado): el campo `complementaria` de `DeclaracionModelo` nunca se lee ni escribe; la marca real es `CabeceraDeclaracion.complementaria` de la plataforma (`OBJETOS` la declara como `BOOLEAN` y `MI_FORMATO_ENTRADA.R02.COMPLEM` la toma de ahí).

### 2.2 Tabla de partidas

Columnas: partida; concepto (texto de `messages_es.properties`/`DES_CAS`); propiedad Java y columna SQLite de usuario; campo `MI_OBJETOS` (objeto `Declaracion`); tipo de pantalla (`OBJETOS` → `TIPOS_PRIMITIVOS`); tipo MI (`MI_OBJETOS.TIPO_DATO`/`NUM`); grupo; registro `BFADAT`; nombre en `MI_FORMATO_XML` (`RP`, tipo/longitud). Signo y obligatoriedad son comunes: `ADMITE_NEGATIVO=0`, `OBLIGATORIO=0`, `DECIMALES` de MI 0 (observado); el signo solo lo tratan las validaciones del apartado 3.

| Partida | Concepto | Propiedad / columna | Campo MI | Pantalla | MI | Grupo | BFADAT | XML |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 01 | Rendimientos del trabajo (trabajo o servicios prestados en Bizkaia) – nº contribuyentes | `impTrabajoContribuyentes` / `IMPTRABAJOCONTRIBUYENTES` | `RENDIM_PROC_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM001` CUR 14 |
| 02 | Retribuciones de personas administradoras y miembros de Consejos (domicilio fiscal en Bizkaia) – nº | `impConsejerosContribuyentes` / `IMPCONSEJEROSCONTRIBUYENTES` | `RETRIB_MIEMBROS_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM002` |
| 03 | Ídem de entidades que tributan en proporción al volumen de operaciones – nº | `impConsejerosVOContribuyentes` / `IMPCONSEJEROSVOCONTRIBUYENTES` | `RETRIB_PERSONAS_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM003` |
| 04 | Trabajo en periodos inferiores al año, temporada o circunstanciales – nº | `impTemporadaContribuyentes` / `IMPTEMPORADACONTRIBUYENTES` | `RENDIM_TRAB_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM004` |
| 05 | Prestaciones por desempleo – nº | `impDesempleoContribuyentes` / `IMPDESEMPLEOCONTRIBUYENTES` | `PRESTACIONES_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM005` |
| 06 | Pensiones y haberes pasivos – nº | `impPensionesContribuyentes` / `IMPPENSIONESCONTRIBUYENTES` | `PENSIONES_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM006` |
| 07 | Actividades profesionales, artísticas, deportivas, comisionistas, agentes – nº | `impActArtisticasContribuyentes` / `IMPACTARTISTICASCONTRIBUYENTES` | `RENDIM_SATISF_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM007` |
| 50 | Actividades económicas en estimación objetiva (signos, índices o módulos) – nº | `impActEconomicasContribuyentes` / `IMPACTECONOMICASCONTRIBUYENTES` | `RENDIM_ACT_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM050` (orden 425, entre 07 y 08) |
| 08 | Actividades agrícolas, ganaderas y forestales – nº | `impActAgricolasContribuyentes` / `IMPACTAGRICOLASCONTRIBUYENTES` | `RETENCIONES_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM008` |
| 09 | Retribuciones en especie – nº | `impEspecieContribuyentes` / `IMPESPECIECONTRIBUYENTES` | `RETRIB_ESPECIE_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM009` (tipo `COD`) |
| 10 | Premios – nº | `impPremiosContribuyentes` / `IMPPREMIOSCONTRIBUYENTES` | `PREMIOS_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM010` |
| 11 | Otros rendimientos no comprendidos – nº | `impOtrosRendimientosContribuyentes` / `IMPOTROSCONTRIBUYENTES` | `RENDIM_NO_COMP_NUM` | `NUMERICO6` | `ENTERO` 9 | 3 | `P00N0` | `NUM011` |
| 34 | Total nº contribuyentes | `impTotalesContribuyentes` / `IMPTOTALESCONTRIBUYENTES` | `TOTAL_NUM` | `NUMERICO6` (deshabilitado) | `ENTERO` 9 | — | `P00N0` | `NUM034` |
| 12 | Trabajo – cantidades abonadas | `impTrabajoCantAbonadas` / `IMPTRABAJOCANTABONADAS` | `RENDIM_PROC_CANT` | `IMPORTE11` (9+2) | `IMPORTE` 11 | 2 | `P00IM` | `PART012` CUR 14 |
| 13 | Consejeros – cantidades | `impConsejerosCantAbonadas` / `IMPCONSEJEROSCANTABONADAS` | `RETRIB_MIEMBROS_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART013` |
| 14 | Consejeros V.O. – cantidades | `impConsejerosVOCantAbonadas` / `IMPCONSEJEROSVOCANTABONADAS` | `RETRIB_PERSONAS_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART014` |
| 15 | Temporada – cantidades | `impTemporadaCantAbonadas` / `IMPTEMPORADACANTABONADAS` | `RENDIM_TRAB_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART015` |
| 16 | Desempleo – cantidades | `impDesempleoCantAbonadas` / `IMPDESEMPLEOCANTABONADAS` | `PRESTACIONES_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART016` |
| 17 | Pensiones – cantidades | `impPensionesCantAbonadas` / `IMPPENSIONESCANTABONADAS` | `PENSIONES_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART017` |
| 18 | Profesionales/artistas/deportistas/comisionistas – cantidades | `impActArtisticasCantAbonadas` / `IMPACTARTISTICASCANTABONADAS` | `RENDIM_SATISF_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART018` (tipo `COD`) |
| 51 | Estimación objetiva – cantidades | `impActEconomicasCantAbonadas` / `IMPACTECONOMICASCANTABONADAS` | `RENDIM_ACT_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART051` (orden 545) |
| 19 | Agrícolas – cantidades | `impActAgricolasCantAbonadas` / `IMPACTAGRICOLASCANTABONADAS` | `RETENCIONES_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART019` |
| 20 | Especie – cantidades | `impEspecieCantAbonadas` / `IMPESPECIECANTABONADAS` | `RETRIB_ESPECIE_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART020` |
| 21 | Premios – cantidades | `impPremiosCantAbonadas` / `IMPPREMIOSCANTABONADAS` | `PREMIOS_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART021` |
| 22 | Otros – cantidades | `impOtrosRendimientosCantAbonadas` / `IMPOTROSCANTABONADAS` | `RENDIM_NO_COMP_CANT` | `IMPORTE11` | `IMPORTE` 11 | 2 | `P00IM` | `PART022` |
| 35 | Total cantidades abonadas | `impTotalesCantAbonadas` / `IMPTOTALESCANTABONADAS` | `TOTAL_CANT` | `IMPORTE11` (deshabilitado) | `IMPORTE` 11 | — | `P00IM` | `PART035` |
| 23 | Trabajo – retenciones | `impTrabajoRetenciones` / `IMPTRABAJORETENCIONES` | `RENDIM_PROC_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART023` |
| 24 | Consejeros – retenciones | `impConsejerosRetenciones` / `IMPCONSEJEROSRETENCIONES` | `RETRIB_MIEMBROS_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART024` |
| 25 | Consejeros V.O. – retenciones | `impConsejerosVORetenciones` / `IMPCONSEJEROSVORETENCIONES` | `RETRIB_PERSONAS_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART025` |
| 26 | Temporada – retenciones | `impTemporadaRetenciones` / `IMPTEMPORADARETENCIONES` | `RENDIM_TRAB_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART026` |
| 27 | Desempleo – retenciones | `impDesempleoRetenciones` / `IMPDESEMPLEORETENCIONES` | `PRESTACIONES_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART027` (tipo `COD`) |
| 28 | Pensiones – retenciones | `impPensionesRetenciones` / `IMPPENSIONESRETENCIONES` | `PENSIONES_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART028` |
| 29 | Profesionales… – retenciones | `impActArtisticasRetenciones` / `IMPACTARTISTICASRETENCIONES` | `RENDIM_SATISF_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART029` |
| 52 | Estimación objetiva – retenciones | `impActEconomicasRetenciones` / `IMPACTECONOMICASRETENCIONES` | `RENDIM_ACT_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART052` (orden 665) |
| 30 | Agrícolas – retenciones | `impActAgricolasRetenciones` / `IMPACTAGRICOLASRETENCIONES` | `RETENCIONES_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART030` |
| 31 | Especie – retenciones | `impEspecieRetenciones` / `IMPESPECIERETENCIONES` | `RETRIB_ESPECIE_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART031` |
| 32 | Premios – retenciones | `impPremiosRetenciones` / `IMPPREMIOSRETENCIONES` | `PREMIOS_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART032` |
| 33 | Otros – retenciones | `impOtrosRendimientosRetenciones` / `IMPOTROSRETENCIONES` | `RENDIM_NO_COMP_RET` | `IMPORTE11` | `IMPORTE` 11 | 1 | `P00IM` | `PART033` |
| 36 | Total retenciones | `impTotalesRetenciones` / `IMPTOTALESRETENCIONES` | `TOTAL_RET` | `IMPORTE11` (deshabilitado) | `IMPORTE` 11 | — | `P00IM` | `PART036` |
| 39 | Deuda tributaria / importe total a ingresar | `impIngresarRetenciones` / `IMPINGRESAR` | `DEUDA_TRIB` | `IMPORTE11` (deshabilitado) | `IMPORTE` 11 | — | `P00IM` | `PART039` |

Observaciones sobre nombres (observado):

- El campo MI de la fila agrícola (08/19/30) se llama `RETENCIONES_NUM/CANT/RET`, y el de profesionales (07/18/29) `RENDIM_SATISF_*`; los nombres Java (`impActAgricolas*`, `impActArtisticas*`) son los que corresponden al concepto. En el impreso (página 1 de la plantilla) la fila 07 se titula «Rendimientos de actividades profesionales» y la 08 «Rendimientos de actividades agrícolas, ganaderas y forestales».
- `OBJETOS.NOMBRE_CAMPO_ERROR` de las tres partidas de especie (09/20/31) apunta a `PantallaDeclaracion.actividadesAgricolas`, y el de pensiones a `PantallaDeclaracion.pensiones`, clave que no existe en el `.properties` (la real es `pensionesHaberesPasivos`). Solo afecta al texto de los errores genéricos de la plataforma (importe máximo), no a los de `validacionesFilas`, que usan las claves correctas.
- Partidas 37, 38 y 40-49 no existen en ninguna tabla. La casilla «40 Declaración complementaria» que imprime la hoja NET (página 11 de la plantilla) no es una partida: se alimenta de `Otros.COMPLEM`.
- `NUM009`, `PART018` y `PART027` llevan `TIPO_DATO=COD` en `MI_FORMATO_XML` en vez de `CUR`; `ImpresionMetodosComunes.formateaValorPresentacionXML` trata `COD`, `CUR` y `STR` igual, así que no tiene efecto (deducido a partir del código de la plataforma).

### 2.3 Relación con `TablaPartidasOUT55`

Observado en `ModuloImpresionFichOficialesSimples.calculaRegistrosHost`: tras los cálculos previos se toman solo las partidas **con valor** (`getlistaPartidas(true)`), se vuelcan de 55 en 55 en `PAR_00nn_NUM` (`ENTERO` 4, defecto `9999`) y `PAR_00nn_VAL` (`IMPORTE` 11, defecto `+99999999999`), y por cada bloque se genera un registro host `PDF110` (apartado 4.3) que se escribe en `BFAPDF.txt` y se incluye como `SUBREG` en la sección `DATOS` del XML. Con 40 partidas como máximo, el 110 nunca necesita más de un bloque (deducido). `calculaRegistrosHost` no se ejecuta en modo borrador.

## 3. Cálculos y validaciones

### 3.1 Cálculo de totales (programa de ayuda)

`DeclaracionModeloNegocioImp.calculosPantalla` (observado), llamado en cada `lostFocus` y en la carga:

- `34 = Σ(01,02,03,04,05,06,07,50,08,09,10,11)` como `int`.
- `35 = Σ` de las 12 cantidades y `36 = Σ` de las 12 retenciones con `BigDecimalUtils.sumarBigDecimals`.
- `39 = 36` **incondicionalmente**. No existe resta por complementaria, ni ingreso anterior, ni ninguna otra partida que altere la deuda.

`modificarDeclaracion` copia 39 a `CabeceraDeclaracion.resultado` y fija `tipoResultado` a `TIPO_RESULTADO_CERO` ("1") si es cero o `TIPO_RESULTADO_INGRESAR` ("3") si es mayor que cero; no contempla negativo (observado).

### 3.2 Validaciones de pantalla (`validarObjeto`, al Aceptar/Presentar/Modificar)

1. `validacionesGenericas` → `GestorPantallasNegocioImp.validacionGenerica` con las propiedades de `SELECT_GESTOR_ERRORES_MODELOS` (`PANTALLAS` ⋈ `OBJETOS` ⋈ `TIPOS_PRIMITIVOS`). Como `OBLIGATORIO=0` y no hay `ID_VALIDACION`, solo se aplica la rama de tipos `IMPORTE`: máximo `999999999,99` (9+2 de `IMPORTE11`) con error `error.campoImporteErroneoMax`; el mínimo negativo solo se comprueba si `ADMITE_NEGATIVO`, que es 0 (observado en la plataforma). A `NUMERICO6` no se le aplica máximo en esta rama; el límite de 6 dígitos lo impone el componente `TextImporte.comprobarCaracteres` (vacía el campo si la parte entera supera `enteros`), y el signo «-» se rechaza porque `puedeContenerSigno` es `false` por defecto (observado en `TextImporte`; **no probado** cómo inicializa `PANTALLAS` esos atributos para cada campo).
2. `comprobarPantallaVacia`: recorre por reflexión todos los getters `BigDecimalBila` y los `int` cuyo nombre contiene `Contribuyentes`; si todos son cero, error `ERROR_CUMPLIMENTAR_FILA` → «Debe introducir información en al menos un concepto». Nota: incluye los totales y 39 en el recuento (deducido, sin efecto práctico).
3. `validacionesFilas` (12 bloques idénticos, uno por concepto, observado con `grep -c`): para cada fila (`num`, `cant`, `ret`), en este orden excluyente:
   - `num > 0 && cant == 0` → `error.cantidadesAbonadasVacio` («Si introduce el número de contribuyentes, debe indicar las cantidades abonadas: <concepto>»), campo marcado `…CantAbonadas`.
   - `num == 0 && cant > 0` → `error.numeroContribuyentesVacio`.
   - `num == 0 && cant == 0 && ret > 0` → `error.cantAbonNumContribVacio`.
   - `ret != 0 && cant != 0 && ret >= cant` (`esMayorIgual`) → `error.retenMayorCantAbonadas` («La retención introducida debe ser inferior a la cantidad abonada: <concepto>»).
   Solo se ejecuta si no hubo errores previos. No hay regla de porcentaje de retención, ni de coherencia entre filas.
4. `gestionErrores` pinta los errores en pantalla y abre el pop-up de la plataforma; `grabarDeclaracion` solo persiste si la lista queda vacía.

### 3.3 Validaciones de acción (`validarAccionDeclaracion`)

Observado: al crear/modificar desde la selección de modelo, si el declarante tiene `MARCA_USO_FAMILIA` del 110/111 en `TBN4_DECLARANTE_DE_YT`, se cruza `GRAN_EMPRESA` con el periodo: gran empresa + periodo con «T» → `aviso.declaracionTrimestralGranEmpresa`; no gran empresa + periodo con «M» → `aviso.declaracionMensualNoGranEmpresa`. Sin marca de uso → `aviso.informarDatosModeloDeclarantes` con botón para ir al declarante. Los tres son bloqueantes (`setEsBloqueante(true)`).

### 3.4 Validaciones del módulo de impresión (proceso `N4MI`)

Orden observado en `ModuloImpresionModelo.validarObjDeclaracion`: `validarObjDeclaracionDECLARANTE` (plataforma: NIF y nombre obligatorios, 095; coherencia nombre/NIF 010/012/013) → `validarObjDeclaracionDECLARACION` → `validarObjDeclaracionOTROS`. Antes, `ModuloImpresionFichOficialesSimples.validaImportePartidas` aplica `157.GRV` a cualquier partida mayor que `getValorMaximoPartida()` (= `999999999.99`).

| Código | Texto (`messages_es.properties` del módulo o de `N4LM`) | Regla observada y método |
| --- | --- | --- |
| 004.GRV | El ejercicio y/o período fiscal está fuera del rango válido (N4LM) | `EJERCICIO` ∉ `getInfoPaquete().getejercicios()` (lista cargada del catálogo, apartado 5). `validarObjDeclaracionDECLARACION`. |
| 006.GRV | El periodo de la declaración es incorrecto | `PERIODO` ∉ `getPeriodosValidos(modelo)`: 1T-4T si 110, 1M-12M si 111. |
| 073.GRV | La deuda tributaria (partida 39) debe ser positiva | 39 < 0. |
| 095.GRV | Falta dato obligatorio (N4LM) | `EJERCICIO` o `PERIODO` vacíos o cero; `MODELO` vacío (OTROS); por fila, `validaNoCumpleRequeridoCondicionadoOtros(num,cant,ret)`: si `ret` tiene valor exige `num` y `cant`; si solo `cant`, exige `num`; si cualquiera de los tres tiene valor exige `num` y `cant`. Mensaje «… Partida nn». |
| 153/154/155.GRV | El nº total de contribuyentes / total de cantidades / total de retenciones no se ajusta a los detalles | `comprobarTotal` (plataforma): `TOTAL_NUM ≠ Σ grupo 3`, `TOTAL_CANT ≠ Σ grupo 2`, `TOTAL_RET ≠ Σ grupo 1`. |
| 156.GRV | La deuda tributaria no se corresponde con los datos de la declaración | `39 ≠ Σ grupo 1` (`obtenerTotalGrupo`). |
| 211.GRV | Importe de la deuda demasiado grande para presentar por BizkaiBai y con carta de pago | Solo telemático sin cuenta (`compruebaCuentaEsVacia`): `39 > 99999999.99` (`ConstantesLib.VALOR_MAXIMO_COMPONENTES_8_MAS_2`). Con cuenta o en papel, en su lugar `157.GRV` si `39 > 999999999.99`. |
| 214.GRV | Debe teclearse información en al menos una fila | `TOTAL_NUM`, `TOTAL_CANT` y `TOTAL_RET` todos vacíos o cero. |
| 005.GRV | El modelo de la declaración incorrecto (110,111) | `Otros.MODELO` ∉ {110,111}. `validarObjDeclaracionOTROS`. |
| 014.GRV | El modelo 111 (Grandes Empresas) sólo puede presentarse telemáticamente por Internet | modelo 111 y no telemático. |
| 203.GRV | Las declaraciones a transmitir por Internet no deben llevar Aplazamiento ni Rec. Deuda (N4LM) | telemático y (`DEUDA`=X o `APLAZAM`=X). |
| 026.AVI / 028.AVI | Lugar y fecha de impresión incompleta / fecha incorrecta (N4LM) | `DIA`, `MES`, `ANYO`, `LOCALIDAD` vacíos o fecha inválida. Avisos, no bloquean. |
| 027.GRV / 917.GRV | Datos bancarios incorrectos / Domiciliación IBAN incompleta (N4LM) | `validaYGestionaIBAN` (plataforma): `validarCuenta(entidad, sucursal, dc, cuenta)` y, si hay `IBAN_DC` o `IBAN_NOM_ENTIDAD`, el IBAN recompuesto debe coincidir con el generado para ES. |
| 208.GRV | Nombre del fichero de Internet incorrecto. La extensión debe coincidir con el modelo | `procesar`: extensión `.110`/`.111`. |
| 908.GRV | El modelo/ejercicio/periodo no coincide con el fichero de parámetros (N4LM) | `validarEjercicioModeloPeriodoValorYParametros`; admite el periodo con «0» delante. |
| 108/109/110/200.GRV, 971.GRV | Mismo ejercicio/periodo/modelo en el fichero; declarante repetido; «no podrá exceder de 70» | `realizaValidacionesGrupo`, solo telemático. El umbral es `MAXIMO_DECLARACIONES_70`; la constante `_100` y el comentario «163.GRV» quedaron sin uso. |

Códigos que el módulo emite (observado buscando en sus 13 fuentes tanto las constantes `ERROR_GRV_nnn`/`ERROR_AVI_nnn` como los literales `"nnn.XXX"`): 004, 005, 006, 014, 073, 095, 125, 153, 154, 155, 156, 157, 203, 208, 211, 214, 908, 971, 026.AVI, 028.AVI y los mensajes 122.MEN, 122.EUMEN, 123.MEN, 202.MEN. Los demás códigos del `.properties` no tienen emisor en el módulo: 007, 008, 009, 010, 011, 063, 067, 068, 074, 075, 076, 079, 100, 124, 207, 212, 213 (GRV/AVI) y 120, 121, 126, 180-191, 201, 206, 209 (MEN). Varios son claramente del IVA (régimen simplificado, ingreso a cuenta): herencia de una plantilla común. Algunos los emite o usa la plataforma (010 en `validarObjDeclaracionDECLARANTE`; 180-191 son los nombres bilingües de mes que, deducido, consume `ImpresionMetodosComunes.obtenerNumMesDesdeDescMes`); el resto, **no probado**.

Asimetrías pantalla ↔ módulo de impresión (deducido de las dos listas):

- La pantalla bloquea `ret >= cant`; el MI no tiene esa regla. Un fichero `BFADAT` con `ret == cant` solo lo frena la pantalla.
- La pantalla exige `cant` si hay `num`; el MI no (solo exige `num` y `cant` cuando hay valor en alguno de los tres, lo que en la práctica cubre el caso).
- Tres máximos distintos: `999999999,99` en pantalla (`IMPORTE11`) y en MI (`157`), `99999999,99` para deuda telemática sin cuenta (`211`); contribuyentes: 6 dígitos en pantalla, 9 en `MI_OBJETOS`, 14 en el XML.

### 3.5 Complementaria, aplazamiento, reconocimiento de deuda, forma de pago, IBAN

- **Complementaria**: marca `CabeceraDeclaracion.complementaria` (plataforma) → `R02.COMPLEM` → `Otros.COMPLEM`; `calculosComunesR02` (plataforma) convierte «S» en «X»; `calculosPreviosOtros` vacía cualquier valor distinto de «X», fija `DEC_COMPLEMENTARIA` = «COMPLEMENTARIA» (`valorComplementaria` de N4LM) para imprimirlo en las páginas papel, y `COMPLEM` se imprime en la casilla 40 de la hoja NET. **No altera ningún cálculo** (observado). El catálogo marca `PERMITE_COMPLEMENTARIA=1` y `PERMITE_SUSTITUTIVA=0`.
- **Aplazamiento / reconocimiento de deuda**: `DatosPresentacion.aplazamiento`/`deuda` (pantalla de opciones de presentación de la plataforma) → `R02.APLAZAM`/`DEUDA` → `Otros`; «S» → «X»; literal `IMP_LIT_APLA_DEUDA` = «SOL.APLAZAMIEN.» o «RECONOC. DEUDA» (si ambas, gana aplazamiento). Prohibidas en telemático (203), luego solo aplican a papel. Catálogo: `SOLICITUD_APLAZAMIENTO=1`, `RECONOCIMIENTO_DEUDA=1`.
- **Forma de pago y domiciliación** (`calculosPreviosXMLIMP`): con cuenta válida, `XML_FORMA_PAGO` = IBAN con guiones y `XML_FP` = «2» (ingresar) o «3» (resto); sin cuenta, `XML_FP` = «1» e `XML_FORMA_PAGO` = «Ordain-gutuna/Carta de pago» (`202.MEN`) si es a ingresar, «3» y vacío si no. `XML_RDO_XML` = «3» ingresar / «2» resto; `XML_TIPO_RESULTADO` = «I» o vacío; `PDF_TIPO_OPERACION` = «3»/«1»; `PDF_TIPO_ENTRADA` = R (Internet+ingresar), F (impreso+ingresar), D (resto); `DOMIC` = «1» solo si telemático con cuenta. `RA3` solo se escribe si `numCuenta` no está vacío (`generarFicheroDatos`).
- **IBAN**: `calculosPreviosDeclaracion` compone el código IBAN (`generarIBANSeparadoEnCampos`) si falta `IBAN_PAIS`/`IBAN_DC`, y reparte `IBAN_0..6` para imprimirlo en la hoja NET (11021/11121). `PIE_PAG` = cuenta en formato IBAN con guiones si hay datos bancarios.
- **Carta de pago**: en `MI_OBJETOS.Otros` existen `CP_EMISORA`, `CP_IDENTIFICACION`, `CP_CONCEP`, `CP_TOTAL`, `CP_NUM_CONT`, `CP_CONTROL`, `CP_PER_DES/HAS`, pero ninguna aparece en `MI_FORMATO_PDF`, `MI_FORMATO_XML`, `MI_DEFIMP_CAMPOS` ni en el código del módulo (observado). La única «carta de pago» efectiva es el literal de `XML_FORMA_PAGO` y el recuadro «Justificante de ingreso / Carta de pago» preimpreso en la página papel, sin campos mapeados.

## 4. Formatos de salida

### 4.1 Flujo (observado en `presentarDeclaracion` y `generarFicheroDatos`)

1. El programa de ayuda escribe `BFADAT.txt` (ISO-8859-1) en la carpeta MI: por declaración `R01`, `R02`, `RA3` (si hay cuenta), `R04`, `R05` y una línea `P00N0`/`P00IM` por partida **con valor distinto de cero** (`GestorFicherosPANegocioImp.generarPartidasFichDatosPA` salta las vacías).
2. `MetodosComunes.generarFicheroParametros` escribe `BFAPAR.txt` (`FicheroDatos`, `FicheroErrores`, `BFA=S`, `Idioma` C/E, `FicheroPDF`, `FicheroInternet`, `Modelo`, `Ejercicio`, `Periodo`, `imprimirBorrador`, …) y se lanza `java … N4MI.jar BFAPAR.txt`; se considera error si `BFAERR.txt` contiene `GRV` o no aparece el PDF.
3. En `N4MI`, `ModuloImpresionFichOficialesSimples.procesaEImprime`: parsea `BFADAT` con `MI_FORMATO_ENTRADA`, valida, calcula, genera registros host (`PDF110`), imprime con la plantilla y, si es telemático, genera el fichero de Internet y las carátulas.

### 4.2 `MI_FORMATO_ENTRADA` (87 filas): contrato del `BFADAT.txt`, no importación

`IMPORTABLE` está vacío en las 87 filas y `ModeloYT19110D` no implementa la importación (observado): coherente con `IMPORTABLE_FORMATO_OFICIAL=0`. Es el diseño interno de intercambio entre el programa de ayuda y el módulo de impresión. Registros que el 110 usa (longitudes = suma de `LONGITUD`):

| Registro | Longitud | Campos (orden, longitud) | Origen (`OBJETO_PA.PROPIEDAD_PA`) |
| --- | --- | --- | --- |
| `R01` | 67 | `TIPO_REG` 3, `MODELO` 3, `EJERCICIO` 4, `PERIODO` 25, `IDIOMA` 1, `LOCALIDAD` 15, `DIA` 2, `MES` 10, `ANYO` 4 | `CabeceraDeclaracion.idModelo/idEjercicio/idPeriodo`, `DatosPresentacion.idioma/localidad/dia/mes/anyo`. `VAL_DEF` de ejercicio «2017» y observación «Por definir» en periodo: restos sin efecto aparente. |
| `R02` | 20 | `TIPO_REG` 3, `COMPLEM` 1, `APLAZAM` 1, `DEUDA` 1, `FILLER` 14 | `CabeceraDeclaracion.complementaria`, `DatosPresentacion.aplazamiento/deuda`. |
| `RA3` | 52 | `TIPO_REG` 3, `IBAN_NOM_ENTIDAD` 25, `IBAN_PAIS` 2 (defecto ES), `IBAN_DC` 2, entidad 4, sucursal 4, dc 2, cuenta 10 | `DatosPresentacion.nomEntidad/ibanPais/ibanDC/entidad/sucursal/dc/numCuenta`. |
| `R04` | 153 | `TIPO_REG` 3, `REFERENCIA` 10, `PIE_PAG` 100, `EMPRESA` 40 | `DatosPresentacion.referencia/piePag/empresa`. |
| `R05` | 176 | `TIPO_REG` 3, `NIF` 9, `NOMBRE` 40 y 16 campos de domicilio sin origen PA (siglas, calle, portal, letra, escalera, piso, mano, teléfono, fax, provincia, municipio, CP, país) | `Declarante.nif/nombreCompleto`; el domicilio queda en blanco (deducido: no hay `OBJETO_PA`). |
| `P00N0` | 24 | `TIPO_REG` 5, `PARTIDA` 4, `SIGNO` 1, `VALOR` 14 | `ObjetoPartidaPA`: signo «+»/«-», valor entero. |
| `P00IM` | 25 | `TIPO_REG` 5, `PARTIDA` 4, `SIGNO` 1, `VALOR` 15 | `ObjetoPartidaPA`: signo «+»/«-», valor = `BigDecimalBila.toString()` con `.replace(".", "").replace("-", "0")` (observado): se quita el punto decimal (deducido: céntimos) y un eventual signo negativo se sustituye por un «0» delante del valor, sin efecto práctico porque la pantalla no admite negativos. |

Los demás tipos (`P00D2/D3/P2/P3/TX/EP/FE/MR`) están definidos pero ningún campo del 110 los usa (`OBJETOS.TIPO_REG_MI` solo contiene `P00N0` y `P00IM`). El relleno y la alineación de cada campo los hace `obtenerRegistroPosicionesPA` de la plataforma, no descompilado: **no probado**.

### 4.3 `MI_FORMATO_PDF` (194 filas): registro host `PDF110`

Un único `TIPO_REG=PDF110` de **4 465 posiciones**, compartido por 110 y 111 (el modelo viaja en `Otros.MODELO`, el `VAL_DEF` «110» solo aplica si faltara). Composición (observado): cabecera fija (`TIPO_ENTRADA`, `TIPO_REGISTRO` «02», `MODELO`, `NIF` 9, `NOMBRE` 40, `MONEDA` «E», `IND_CINTA` «H», `EJERCICIO` 4, `PERIODO` 1 (`PERIODO_PDF`), `RESULTADO` `NNE+` 11 (`PDF_RESULTADO`, partida 39 sin separadores), `TIPO_OPER`, `CLAVE_TRIB` «1110101» (dos veces), caja, `MODELO_GF`/`PERIODO_GF`/`EJERCICIO_GF`, cuenta bancaria, domicilio en blanco, `IDIOMA`, `DOMIC`, `DAT_PDF`, `ETIQ`, `ORIG_GRAB`, `ORIG_PDF`, `LEIDO_PDF`, `TIPO_PRES` «1», `VERSION`/`SUBVERSION`, `SOL_APLAZ`, `REC_DDA`, `COMPL`), 55 pares `PAR_00nn_NUM` (`NE+` 4) / `PAR_00nn_VAL` (`NE+-` 12), `CENSO` «0», epígrafe en blanco, `MON_PF` «E», rellenos y `EJER_PREIMP` («09»). Cómo `formateaValorHost` codifica un `IMPORTE` con `DECIMALES=0` en 12 posiciones `NE+-` (presumiblemente signo + céntimos, como hace `PDF_RESULTADO`) queda **deducido**: la implementación de `GestorFicherosNegocioImp.formateaValorHost` no está en el descompilado disponible.

### 4.4 `MI_FORMATO_XML` (110 filas): fichero telemático

Observado en `GestorFicherosBizkaiBaiNegocioImp.obtenerRegistrosXML` y `GestorFicherosModImpNegocioImp.generarTag`: el fichero **no es posicional**; cada fila produce `<NOMBRE>valor</NOMBRE>` (o `<NOMBRE />` si `VALOR=V` y sin objeto), y `LONGITUD` es solo informativa. Estructura resultante:

```
<ENVIO>
  <RC> HASH, NENVIO, FRECP, HRECP, FPROC, NIFP, DISP, NOMP, EMAILP, TELEFONOP, IDIOMA </RC>   (todos vacíos salvo HASH)
  <R0> PROC=H, EJER, MOD, PERIODO (1 carácter), FCREAC, HCREAC, ORIGEN, VERSIONORIGEN, LEUSK, LCAST, VERSION, VER_PREIMP_ORIG,
       ENTORNO (D/S/P), ORIGEN_DECLARACION (PL/EE), SISTEMA_OPERATIVO (W/M/L), VERSION_PLATAFORMA </R0>
  <RD NUMERO='n'>
    <DECLAR NAME='i'> <RI> RHOST, SELLO, SECUENCIA </RI>
      <RP> 69 <CMP ID='…' IMP='S|N' PRC='S|N'>valor</CMP> en el orden de ORDEN (las filas con GENERABLE=N se saltan) </RP>
    </DECLAR> …
  </RD>
  <DATOS> <REG NAME='i'> <SUBREG ORDEN='j'>registro PDF110</SUBREG> </REG> … </DATOS>
  <IMPRESOS> <REG NAME='i'> <SUBREG ORDEN='j'>DOC:/PAG:/CAM: …</SUBREG> </REG> … </IMPRESOS>
</ENVIO>
```

`HASH` se calcula con la clave `"BIZKAIKO FORU ALDUNDIA"` rellenada a 64 (`FileUtils.updateHash`) sobre un fichero intermedio que `obtenerRegistrosXML` escribe en ISO-8859-1 si el sistema es Windows y en UTF-8 en caso contrario (y pasa por `convertirUTF2ANSI`). De las 84 filas `RP` de la tabla, `generaRegistroRP` **salta las 15 con `GENERABLE=N`** (`NIFP`, `NOMP`, `TELEFONOP`, `EMAILP`, `FECHAENVIO`, `HORAENVIO`, `NUMENVIO`, `SELLO`, `NUMLIQ`, `NOMENTIDAD`, `EJER`, `PERIODO`, `MOD`, `SUBMODELO`, `CLAVE`; órdenes 820-950), de modo que el `<RP>` lleva 69 `<CMP>`: `NIFD`, `NOMD`, 11 campos de domicilio vacíos (`VALOR=V`, órdenes 240-340), `COMPLEMENTARIA`, `NUM001…NUM007`, `NUM050`, `NUM008…NUM011`, `NUM034`, `PART012…PART018`, `PART051`, `PART019…PART022`, `PART035`, `PART023…PART029`, `PART052`, `PART030…PART033`, `PART036`, `PART039`, `IDIOMA` (B), `SELLOHOJA`, `CODENTIDAD`, `SUCURSAL`, `DC`, `CUENTA`, `IBAN_1…IBAN_6`, `RDO`, `FP`, `IMPORTETOTAL`. Los marcadores `($0001$FECHA_ENVIO$)` que `calculosPreviosXMLIMP` asigna a los campos de carátula (`getValorCampoCaratula`) solo sirven para la hoja NET (`CARATULA=11021,11121`), no viajan en el XML (observado). `IMP=S` y `PRC=S` en las partidas. Importes en el `RP` con `formatearSalida2decimales` (coma decimal, deducido de `fullFormatAmount` con `Locale.ITALIAN`). El fichero final `.110` es un **ZIP** (`FileUtils.compress`) que contiene el XML escrito en `_110.tmp` siempre con `ConstantesLib.DEFAULT_ENCODING` = ISO-8859-1 (`generaFicheroSalidaTelematica`, observado); copia en `BFANET.zip` y el texto en `BFANET.txt`; se rechaza si supera 2 000 KB (`106.GRV`). **No probado** el contenido real de un envío ni si el `HASH` calculado en Linux/macOS (UTF-8 intermedio) coincide con el de Windows.

`VERSION` del `R0` = `getVersionMIXML()` (major+50, minor, revision, 6 cifras) y `VERSIONORIGEN` = «V»+major+50+minor; `ConstantesModelo.XML_VALOR_VERSION="010001"` está definida pero su uso está comentado (observado).

### 4.5 Impresos (`MI_DEFIMP_*`, `MI_FORMATO_PDF` y plantilla)

`MI_DEFIMP_MODELO`: «Modelo 110 2019» y «Modelo 111 2019». Plantilla única `YTM11019.PDF` para ambos, 20 páginas: impares castellano, pares euskera (`NUM_HOJA_EN_PLANTILLA_CAS/EUS`).

| Página | Documento (`MI_DEFIMP_DOC_PAG`) | Contenido observado en la plantilla y campos de `MI_DEFIMP_CAMPOS` |
| --- | --- | --- |
| 11001 (hojas 1-2) | `PAPEL_IMPRESO_INT` 110 | Impreso papel «ejemplar para el interesado»: cabecera, NIF, nombre, ejercicio, periodo «Trimestral / Nº Trimestre», las 40 partidas (`N`), lugar/día/mes/año, `SELLO`, `VERSION`, `REFERENCIA`, literales complementaria y aplazamiento/deuda, dos códigos de barras (`CB_BMP_IDENTIFICACION`, `CB_BMP_JUSTIFICANTE`) con sus textos, `EJEMPLAR`, `PIE_PAG`. Recuadro «Justificante de ingreso – Carta de pago» preimpreso sin campos. |
| 11005 (9-10) | `PAPEL_IMPRESO_ADM` 110 | «Hoja para Administración» (`ADM=S`): solo la partida 39, «Talón de cargo», tres códigos de barras (añade `CB_BMP_DATOS_CONTABLES`) y `EJEMPLAR_ADMIN_EUS`. |
| 11021 (11-12) | `NET_IMPRESO` 110 | Hoja de la presentación telemática: `COMPLEM` en casilla 40, bloque presentador (`NIFP`, `NOMP`, `EMAILP`, `TELEFONOP`), las 40 partidas (tipo `$`), domiciliación `IBAN_1..6` + `NOMENT`, `FENVIO`, `HENVIO`, `NENVIO`, `SELLO`, `NUMLIQ`, `XML_SELLOHOJA`, `PERIODO` y `XML_EJERCICIO` de carátula. |
| 11002 / 11003 / 11004 (3-8) | `NET_INS_IND`, `NET_INS_COL` 110 | «Hoja informativa no válida como justificante», individual y colectiva, y «Lista de declaraciones» (lista `Listado_Internet`, 50 líneas por página) con `XML_FIC_NOM`, `XML_FIC_FECHA`, `XML_FIC_TAM`, `XML_NUM_DEC`, `XML_RESULTADO`, `XML_FORMA_PAGO`, `PDF_VERSION_COMPLETA`. |
| 11121, 11102-11104 (13-20) | 111: `NET_IMPRESO`, `NET_INS_IND`, `NET_INS_COL` | Equivalentes del 111 («Grandes Empresas», «Deuda tributaria a ingresar»). **No hay páginas papel para el 111** (coherente con `PERMITE_IMPRESOS=0`, `PERMITE_BORRADOR=0` y el error 014). |

Los `WMF` preimpresos citados en `FIC_CAS/EUS` (`YT110nnC.WMF`) y la ruta `C:\BFA\MOD_110\XXXX\MODIMP\_WMF` de `TEMPLATE_REG_PAG` son herencia del módulo Visual Basic; la impresión real usa la plantilla PDF con las coordenadas `PX/PY` (deducido). Las copias para interesado y administración las añade la plataforma (`anadirCopiasInteresado`), y el borrador lleva marca de agua según `VERSION_APP_REVISION` y sufijo `_ZIRRIBORROA` en el nombre.

**Códigos de barras** (`generaCodigosBarras`): observado que se generan tres cadenas (`listaEAN`, fichero `BFAEAN.txt`) cuyas longitudes deben ser exactamente 23 / 24 / 55 (si no, el MI lanza excepción), con prefijos `90`+`016`+`75024`+NIF+anagrama de 4 (`getIdentifNum`), `90`+`017`+`75024`+`0`+certificado corto (`getLongCertifNum`) y `90`+`539`+`75024`+certificado corto+importe 39 rellenado a 12 dígitos sin separadores+modelo+ejercicio `AA`+NIF+dos primeros caracteres del periodo+anagrama (`getAccountantData`). El certificado corto sale de `getShortCertifNum(modelo, nif, fecha, hora, 8 dígitos aleatorios)`, **no leído**: el argumento `fecha` es `ANYO+MES+DIA` de `Otros`, donde `MES` es un texto de 10 (nombre del mes; `180-191.MEN` «Urtarrila / Enero»), así que su formato real y cómo lo normaliza `getShortCertifNum` quedan como incógnita; la simbología (EAN-128 u otra) tampoco consta en el código leído: los dibuja la plataforma. Al llevar fecha, hora y aleatorio, **dos ejecuciones no producen el mismo PDF** (deducido): el laboratorio debe comparar campos, no bytes. Lo mismo vale para `SELLO` (`ModuloImpresion.getSello`: fecha/hora + 3 caracteres aleatorios).

Qué es común con 303/390 y qué específico del 110 (deducido de la jerarquía de clases): común todo lo de `ModuloImpresionFichOficialesSimples`/`ModuloImpresion` (parseo, IBAN, totales por grupo, host, XML BizkaiBai, PDF, carátulas, sello, borrador); específico del 110 solo `ModuloImpresionModelo` (reglas 005/006/014/073/095 por fila/153-156/203/211/214/971, `PDF_*`/`XML_*` derivados, códigos de barras con la partida 39, periodo 1-4/E-D) y las tablas `MI_*` de su SQLite.

## 5. Periodos y ejercicios

- **Periodo** (observado): la cabecera guarda `idPeriodo` como `1T…4T` (catálogo `CODIGOS_PERIODOS` código `T` para el 110) o `1M…12M` (código `M` para el 111). `grabarDeclaracion`, `duplicarDeclaracion` y `actualizarModeloFamilia` fijan `idModelo=111` si `idPeriodo` contiene «M» y `110` en caso contrario, con `familia=110/111`. El módulo de impresión quita un «0» inicial del periodo (`realizaCalculosPreviosPorpiosModelo`), valida contra `getPeriodosValidos`, obtiene la descripción de `TBN4_PERIODO` de `plataforma.sqlite` («1º Trimestre» / «Lehen. hiruhilekoa», …) para `IMP_LIT_PERIODO` y `XML_PERIODO`, y `PERIODO_PDF`/`XML_COD_PERIODO` = `obtenerPeriodoPDF`: `1T→1 … 4T→4`, `1M→E, 2M→F, 3M→M, 4M→B, 5M→Y, 6M→J, 7M→U, 8M→G, 9M→S, 10M→O, 11M→N, 12M→D`, `0A→0`. En el `R01` del `BFADAT` el periodo viaja en 25 posiciones.
- **Ejercicios** (observado): el módulo **no tiene lista propia**. `004.GRV` compara con `getInfoPaquete().getejercicios()`, que `ListaInfoPaquetesNegocioImp.cargarListaInfoPaquetes` llena desde las filas `MODELO` del catálogo cuyo `PAQUETE` es `YT19110D`. En el catálogo del 25/10/2026 el paquete está asignado a 110 y 111 para **2019, 2020, 2021, 2022, 2023, 2024, 2025 y 2026** (Ids 172-173, 202-203, 230-231, 263-264, 311-312, 341-342, 379-380, 417-418), con `EJERCICIO_PRESENTACION` igual al ejercicio; 2016-2018 van a `YT16110D`. Las etiquetas «2019» de `MI_DEFIMP_*`, `EJERCICIO_PREIMPRESO=2018` y `EJERCICIO_PREIMPRESO_HOST="09"` son metadatos de impresión, no límites. `PDF_EJERCICIO_GF` son las dos últimas cifras del ejercicio.
- Flags de catálogo relevantes para 2025/2026 (observado, iguales en ambos años): `IMPORTABLE_FORMATO_OFICIAL=0`, `IMPORTABLE_EJER_ANTERIOR=1`, `DUPLICABLE=1`, `GESTIONA_PAGOS=1`, `PERMITE_COLECTIVA=1`, `PERMITE_ENVIO_DIRECTO=1`, `PERMITE_ENVIO_DIRECTO_COL=0`, `PERMITE_TELEMATICA=1`, `PERMITE_SOPORTE=0`, `PERMITE_SUSTITUTIVA=0`, `PRECISA_PRESENTADOR_*=0`, `NO_RECUPERA_BILA=1`; `PERMITE_IMPRESOS`/`PERMITE_BORRADOR` 1 en el 110 y 0 en el 111. `CODIGO_BFANET_ORIGEN` `YVM11019`/`YVM11119`, `CODIGO_BFANET_IMPRESOS` `YTM11019`.

## 6. Incógnitas que solo resuelve el laboratorio y primer caso sintético

Incógnitas (no probado):

1. Relleno exacto de `BFADAT.txt`: alineación/ceros de `R01…R05`, codificación del `VALOR` en `P00IM` (¿céntimos sin punto?, ¿relleno a la izquierda?), y si `R05` lleva el domicilio en blanco.
2. Registro host `PDF110`: cómo `formateaValorHost` escribe `NE+-` 12 e `IMPORTE` con `DECIMALES=0`; longitud real de 4 465.
3. XML `.110`: confirmar que es un ZIP con un solo XML, el formato de los importes en `<CMP>`, el orden real y los marcadores de carátula; y, aparte, su aceptación en la Sede (fuera del alcance de este inventario).
4. Pantalla: máximos efectivos de `TextImporte` (`enteros`/`fraccion` que `PANTALLAS`/`TIPOS_PRIMITIVOS` fijan a cada campo), si `NUMERICO6` admite más de 6 dígitos por teclado, y el comportamiento con `ret == cant` (pantalla bloquea; MI no).
5. Qué pasa con 39 cuando la declaración es complementaria (el código no resta nada: confirmar que BILA no pide el importe de la declaración anterior en otra pantalla de plataforma).
6. Mensajes huérfanos (apartado 3.4): si alguna clase de plataforma los emite para el 110.
7. Qué dato real toma `R01.PERIODO` en 25 posiciones y cómo lo reinterpreta `N4MI` (`tranformarPeriodoParaPresentacion` está muerto).
8. `971.GRV` dice 70 pero las constantes conservan 100: cuál manda si el laboratorio prueba una colectiva.
9. Determinismo: códigos de barras y sello incluyen hora y aleatorios; hay que fijar qué campos del PDF y del XML se comparan.
10. Formato real de `DIA`/`MES`/`ANYO` en `R01` (el mes es un literal de 10) y cómo `getShortCertifNum` construye la fecha del código de barras; si la longitud no cuadra, el MI aborta con excepción.
11. Reproducibilidad del `HASH` del XML entre Windows (intermedio ISO-8859-1) y Linux/macOS (intermedio UTF-8) con acentos en el nombre del declarante.

Propuesta de primer caso sintético (sin datos de ningún obligado; NIF y nombre de prueba inventados que superen `validaNombreSegunNIF`):

- Cabecera: modelo 110, ejercicio 2026, periodo `1T`, no complementaria, declarante no gran empresa con `MARCA_USO_FAMILIA`.
- Fila 07 (profesionales): 2 contribuyentes, cantidades 1 000,00, retenciones 150,00.
- Fila 01 (trabajo): 1 contribuyente, cantidades 2 000,00, retenciones 300,00.
- Resto vacío; sin cuenta bancaria (carta de pago), sin aplazamiento ni reconocimiento de deuda.

Esperado por el código (deducido de `calculosPantalla` y de los formatos; verificar en laboratorio):

- Pantalla: 34 = 3, 35 = 3 000,00, 36 = 450,00, 39 = 450,00; `tipoResultado` «3».
- `BFADAT.txt`: 14 líneas: `R01` (110, 2026, 1T, idioma, lugar/fecha), `R02` (marcas en blanco), `R04`, `R05` (NIF, nombre), tres `P00N0` (+1, +7 con valor 2, +34 con 3) y siete `P00IM` (+12 → 200000, +18 → 100000, +23 → 30000, +29 → 15000, +35 → 300000, +36 → 45000, +39 → 45000); sin `RA3`; ninguna línea para las partidas a cero.
- MI: sin errores graves; avisos 026/028 solo si no se informa lugar y fecha; `PDF_TIPO_ENTRADA` F (impreso) o R (telemático), `XML_FP` «1» y `XML_FORMA_PAGO` «Ordain-gutuna/Carta de pago» en telemático; un bloque `TablaPartidasOUT55` con 10 pares y el resto en `9999`/`+99999999999`.
- Variantes inmediatas: (a) ret = cant en una fila (pantalla debe bloquear); (b) ret > 0 sin contribuyentes (pantalla y MI, mensajes 095 «Partida 7»); (c) la misma declaración con cuenta (aparece `RA3`, `DOMIC`=1, `XML_FP`=2, IBAN en la hoja NET); (d) periodo `2M` con el mismo declarante (aviso de gran empresa y, si se fuerza, 014 en papel).

## Límites

No se ha trazado el bytecode de la plataforma más allá de los descompilados ya disponibles (`GestorFicherosNegocioImp.formateaValorHost` y `obtenerRegistroPosicionesPA` quedan sin leer), ni se ha ejecutado ninguna clase. Este inventario identifica contratos y puntos de contraste; **no adopta el módulo como norma fiscal** ni acredita que la Sede acepte el fichero generado. Si el catálogo cambia (el hash de 1.1.3 es el mismo desde 2023), repetir la comprobación de hashes antes de reutilizar estos resultados.
