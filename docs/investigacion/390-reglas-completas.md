# Inventario de reglas del 390/2025

Fuente ejecutable fijada: `YB25BEZD.jar` versión 1.1.1, SHA-256
`18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`.
El inventario procede de `net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion390`,
`ValidacionesDeclaracion`, `ValidacionesComunes` y `ValidacionesFacturas390` del
JAR, y de `TIPOS_IMPOSITIVOS_GENERALES` de la base del módulo. El JAR y la
base permanecen en la caché local del laboratorio: este documento no los
redistribuye. El oráculo reproducible del repositorio es
[`EnsayoValidaciones390.java`](../../scripts/bila/EnsayoValidaciones390.java),
con [salida fijada](../../scripts/bila/testdata/validaciones390-java.csv).

## Alcance de la validación

`Validar` comprueba estructura y catálogo. `EvaluarFiscal` devuelve errores
críticos y avisos, con contexto de presentación. `ValidarFiscal` envuelve
`EvaluarFiscal` con contexto vacío y devuelve solo errores: no equivale a la
validación integral de BILA. Los rangos F01 se revisan al pasar
`ComprobarFacturas: true`; otros hechos de presentación se aportan en el
contexto. Esta separación refleja el flujo Java que invoca declaración,
validaciones comunes y facturas por vías distintas.

Las columnas de estado son **C** (rama contrastada con una entrada y una
salida Java), **I** (implementada por lectura de fuente pero sin caso directo
para todos los límites), **P** (parcial), **E** (consulta al estado persistido
Java aún no proyectada). Un estado C no
significa cobertura exhaustiva de todas las combinaciones. Las llamadas
orquestadoras heredan el estado de sus reglas, no son reglas adicionales.

## Cada método de `ValidacionesDeclaracion390`

### Declaración y devengado

| Línea JAR | Método | Estado |
| ---: | --- | :---: |
| 167 | `validarDeclaracion390` | I |
| 187 | `validarIvaDevengado` | C |
| 205 | `validarImporteNoVigente` | C |
| 234 | `cargarTiposImpositivosGeneralesIvaDevengado` | I |
| 247 | `validarBasesConValorIvaDeven` | C |
| 255 | `validarCuotasConValorIvaDeven` | C |
| 263 | `validarCuotasCalculadasIvaDeven` | C |
| 281 | `validarSignoBasesCuotasIvaDeven` | C |
| 289 | `validarLimiteImportesIvaDeven` | C |

### Deducción y territorios

| Línea JAR | Método | Estado |
| ---: | --- | :---: |
| 302 | `validarIvaDeducible` | I |
| 314 | `validarOpsIntragrupoVacios` | C |
| 343 | `validarLimiteImportesIvaDedu` | I |
| 353 | `validarDevengadoNoVacio` | I |
| 363 | `validarDeducibleMayor` | I |
| 371 | `validarOtrosDatos` | C |
| 385 | `validarVolumenOperacionesTotal` | C |
| 391 | `validarPorcentajesVolumenes` | C |
| 433 | `validarPorcentajeTotal` | C |
| 446 | `validarLimiteImportesOtrosDatos` | C |
| 467 | `validarImportesNoNegativosOtrosDatos` | C |
| 485 | `validarPorBizVacio` | I |
| 491 | `validarPorBizConValor` | I |

### Prorrata y criterio de caja

| Línea JAR | Método | Estado |
| ---: | --- | :---: |
| 497 | `validarProrrataEspecial` | I |
| 505 | `validacionSoloUno` | C |
| 511 | `validarCriterioCaja` | C |
| 521 | `validarLimiteImportesCriterioCAja` | C |
| 528 | `validarCamposDestinatarios` | C |
| 534 | `validarCuotaDestinatarioMenorBase` | I |
| 542 | `validarCamposDestinatariosInformados` | I |
| 550 | `validarCamposDestinatariosVacios` | I |
| 561 | `validarCamposSujetosPasivos` | C |
| 566 | `validarCuotaSujetoPasivoMenorBase` | I |
| 572 | `validarCamposSujetosPasivosVacios` | I |

### Operaciones e información adicional

| Línea JAR | Método | Estado |
| ---: | --- | :---: |
| 581 | `validarOpsEspecificas` | C |
| 591 | `validarVoTot` | C |
| 625 | `validarImportesNoNegativosOpsEspecificas` | C |
| 647 | `validarLimiteImportesOpsEspecificas` | C |
| 669 | `validarInfoAdicional` | I |
| 688 | `validarPrGeneralEspecial` | I |
| 697 | `validarProrratasSiMarcados` | C |
| 709 | `validarProrratasSiEspecial` | C |
| 716 | `validarNoProrratasSiNoEspecial` | C |
| 723 | `validarProrratasSiGeneral` | C |
| 730 | `validarNoProrratasSiNoGeneral` | C |
| 737 | `comprobarExisteTipoProrrata` | C |
| 746 | `consultarProrratas` | C |
| 755 | `validarVaciosSinAct` | C |
| 766 | `validarExistencias` | C |
| 772 | `cargarTiposImpositivosGeneralesInfoAdicional` | I |
| 785 | `validarCuotasCalculadas` | C |
| 813 | `validarSignoBasesCuotas` | C |
| 828 | `validarCuotasConValor` | C |
| 840 | `validarBasesConValor` | C |
| 855 | `validarLimiteImportesInfoAdicional` | C |
| 918 | `validarCuotasDeducibles` | C |
| 923 | `validarCuotaDeducibleMayorIgualSoportada` | C |
| 939 | `validarCuotasDeduciblesMenoresIgualesSoportadas` | I |
| 955 | `validarCuotaDeducibleMayorIgualSoportada` | C |
| 963 | `validarCuotaDeducibleMenorIgualSoportada` | C |
| 971 | `validarPorcentajeProrrata` | C |
| 977 | `validarPorcentajeProrrataVacio` | I |
| 983 | `validarPorcentajeProrrataInformado` | I |
| 991 | `validarPorcentajeProrrataRangoCeroCien` | I |
| 995 | `validarTotalCuotaDeducible` | C |
| 1001 | `validarTotalCuotaDeducibleInformado` | I |
| 1007 | `validarTotalCuotaDeducibleSumatorio` | I |
| 1016 | `validarTotalCuotaDeducibleSumatorio2` | I |

### Resultado y presentación

| Línea JAR | Método | Estado |
| ---: | --- | :---: |
| 1025 | `validarResultado` | C |
| 1042 | `validarLimiteResultado` | C |
| 1048 | `validarADevolver` | C |
| 1054 | `validarComplementariaTotalDeuda` | C |
| 1060 | `validarMrRdmGr` | I |
| 1065 | `validarMrRdmGr_Grupo` | I |
| 1071 | `validarMrRdmGr_RegDevmensual` | I |
| 1077 | `validarImportesNoNegativosResultado` | C |
| 1086 | `validarLimiteImportesResultado` | C |
| 1093 | `avisoTipoResCompensar` | C |
| 1101 | `validarTipoResNoVacio` | C |
| 1107 | `validarComplementariaDevolver` | I |
| 1115 | `validarImporteNoNegativo` | I |
| 1121 | `validarAdevTotDtPresentacion390` | C |

## Validaciones comunes y F01

`ValidacionesDeclaracion.validarIvaDevengado` aporta tipos RG 4/5/10/21 y
RE 0,5/1,4/5,2/1,75, signos, base/cuota presentes y límites. El cálculo
esperado tolera una diferencia de hasta **1,00 €** antes de aplicar los
límites de tipo. El registro `TIPOS_IMPOSITIVOS_GENERALES` del JAR fija, por
ejemplo, 1,4 % en 1,391–1,409 % y 0,5 % en 0,49–0,51 %.
`ValidacionesDeclaracion.validarIvaDeducible` añade el aviso de adquisiciones
sin deducción y el de deducción mayor que cuota. Se ensayan ambos y los ocho pares comunes con base, cuota, signo y límite
superior. La modificación de límites inferiores por ejercicio se implementa
según la fuente; faltan combinaciones simultáneas de varios pares y ejercicios.

`ValidacionesFacturas390.validarFactura` es una llamada separada. Hay casos
Java y Go de series ausentes/duplicadas/largas, huecos entre filas, rango
invertido, falta de emitidas/recibidas, marca de inexistencia y ausencia de
actividad. `ComprobarFacturas` hace explícito que el llamador desea esa
comprobación. `Validar` también impide datos que no caben en F01.

## Límites y trabajo pendiente verificable

- El CSV contiene 242 escenarios y contrasta ramas concretas de territorios, caja, prorrata, tipos,
  signos, importes, resultado, facturas y presentación. No es una prueba
  exhaustiva de todas las combinaciones de los 81 métodos del inventario.
- `consultarProrratas` lee `DATOS_PRORRATAS` por identificador de declaración.
  Ocho casos Java con filas persistidas contrastan las marcas G/E con
  `Declaracion.Prorratas`, incluidos cero registros. Las cuatro ramas de
  `CalcularProrratasAviso390` se contrastan en el ensayo de estado; el flujo
  interactivo de aceptación de avisos no tiene réplica en la API fiscal.
- Las reglas de límites superiores (10¹³−0,01 €, salvo resultados
  con 9 dígitos enteros) se ensayan en devengado, caja, territorios,
  operaciones, información adicional, pares comunes y resultado. Las casillas 213–215 de
  operaciones quedan exentas en la fuente Java, incluso con valor negativo
  o superior al límite. Combinaciones simultáneas adicionales siguen
  requiriendo más oráculo. Un valor válido para `int64` no prueba que BILA lo
  admita en un campo concreto.
- `ValidacionesDeclaracion390.validarDeclaracion390` exige estado de
  declarante y presentación. El `addAll` Java duplica la lista previa en
  presentación tipo 1, incluso con NIF físico o gran empresa: se contrastan
  avisos telemáticos y el aviso previo `511S.AVI` en esos tres perfiles.
- `Antecedentes303` y las casillas 99/100 son un adaptador explícito Go: el
  cálculo Java `CalcularIngresadoAnt390` limpia un valor según modalidad, no
  suma las declaraciones 303. La proyección no infiere pagos de resultados
  ni modifica 97/115/116.
- ZIP/XML bit a bit de los casos fijados prueba exportación, no aceptación
  fiscal por Sede. El PDF, las modalidades y las demás reglas de cálculo
  tienen verificaciones independientes en este repositorio.

## Inventario de las clases de cálculo 390

Las 92 clases Java bajo `calculos/modelo390` incluyen 90 cálculos y dos
orquestadores. **C** significa invocación directa en los ensayos Java públicos
`EnsayoIVACalculos` o `EnsayoCalculos390Bordes`, con alguna salida contrastada;
**P** requiere contraste de rama propio. La prueba de bordes contiene 18 entradas
de declaración con 16 salidas cada una, seis bordes de porcentaje de prorrata y
cuatro escenarios de información adicional con 38 salidas cada uno
(446 observaciones Java), incluidos signos, redondeo de céntimos, deuda y
complementaria. Otras 47 observaciones cubren el estado y resumen de las diez
clases restantes. [CSV de bordes](../../scripts/bila/testdata/calculos390-bordes-java.csv)
y [CSV de estado](../../scripts/bila/testdata/calculos390-estado-java.csv).

| Grupo | Clase Java | Estado |
| --- | --- | :---: |
| `criteriocaja` | `CalcularBiSujPas390` | C |
| `criteriocaja` | `CalcularCtSujPas390` | C |
| `criteriocaja` | `CalcularSujPas390` | C |
| `facturas` | `CalcularTextoFacturasResumen390` | C |
| `facturas` | `EmitidasInicio06390` | C |
| `facturas` | `ExistenFacturasEmitidas390` | C |
| `facturas` | `ExistenFacturasRecibidas390` | C |
| `facturas` | `MarcaNoExisten390` | C |
| `facturas` | `RecibidasInicio06390` | C |
| `infoadicional` | `CalcularBcCuotaDedu1390` | C |
| `infoadicional` | `CalcularBcCuotaDedu2390` | C |
| `infoadicional` | `CalcularBcCuotaDedu3390` | C |
| `infoadicional` | `CalcularBcCuotaDedu5390` | C |
| `infoadicional` | `CalcularBcCuotaSopor1390` | C |
| `infoadicional` | `CalcularBcCuotaSopor2390` | C |
| `infoadicional` | `CalcularBcCuotaSopor3390` | C |
| `infoadicional` | `CalcularBcCuotaSopor5390` | C |
| `infoadicional` | `CalcularBcTotalBase390` | C |
| `infoadicional` | `CalcularBcTotalCuotaDedu390` | C |
| `infoadicional` | `CalcularBcTotalCuotaSopor390` | C |
| `infoadicional` | `CalcularBiCuotaDedu1390` | C |
| `infoadicional` | `CalcularBiCuotaDedu2390` | C |
| `infoadicional` | `CalcularBiCuotaDedu3390` | C |
| `infoadicional` | `CalcularBiCuotaDedu5390` | C |
| `infoadicional` | `CalcularBiCuotaSopor1390` | C |
| `infoadicional` | `CalcularBiCuotaSopor2390` | C |
| `infoadicional` | `CalcularBiCuotaSopor3390` | C |
| `infoadicional` | `CalcularBiCuotaSopor5390` | C |
| `infoadicional` | `CalcularBiTotalBase390` | C |
| `infoadicional` | `CalcularBiTotalCuotaDedu390` | C |
| `infoadicional` | `CalcularBiTotalCuotaSopor390` | C |
| `infoadicional` | `CalcularExistencias390` | C |
| `infoadicional` | `CalcularGsCuotaDedu1390` | C |
| `infoadicional` | `CalcularGsCuotaDedu2390` | C |
| `infoadicional` | `CalcularGsCuotaDedu3390` | C |
| `infoadicional` | `CalcularGsCuotaDedu5390` | C |
| `infoadicional` | `CalcularGsCuotaSopor1390` | C |
| `infoadicional` | `CalcularGsCuotaSopor2390` | C |
| `infoadicional` | `CalcularGsCuotaSopor3390` | C |
| `infoadicional` | `CalcularGsCuotaSopor5390` | C |
| `infoadicional` | `CalcularGsTotalBase390` | C |
| `infoadicional` | `CalcularGsTotalCuotaDedu390` | C |
| `infoadicional` | `CalcularGsTotalCuotaSopor390` | C |
| `infoadicional` | `CalcularIABaseImpResumen390` | C |
| `infoadicional` | `CalcularIACuotaResumen390` | C |
| `infoadicional` | `CalcularPorcentProrrata390` | C |
| `infoadicional` | `CalcularPorcentajeDetalleProrrata390` | C |
| `infoadicional` | `CalcularProrratas390` | C |
| `infoadicional` | `CalcularProrratasAviso390` | C |
| `infoadicional` | `CalcularTotalBase390` | C |
| `infoadicional` | `CalcularTotalCuotaDedu390` | C |
| `infoadicional` | `CalcularTotalCuotaSopor390` | C |
| `ivadeducible` | `CalcularTotalDeducir390` | C |
| `ivadevengado` | `CalcularOiBase1390` | C |
| `ivadevengado` | `CalcularOiBase2390` | C |
| `ivadevengado` | `CalcularOiBase3390` | C |
| `ivadevengado` | `CalcularOiBase5390` | C |
| `ivadevengado` | `CalcularOiCuota1390` | C |
| `ivadevengado` | `CalcularOiCuota2390` | C |
| `ivadevengado` | `CalcularOiCuota3390` | C |
| `ivadevengado` | `CalcularOiCuota5390` | C |
| `ivadevengado` | `CalcularReCuota1390` | C |
| `ivadevengado` | `CalcularReCuota2390` | C |
| `ivadevengado` | `CalcularReCuota3390` | C |
| `ivadevengado` | `CalcularReCuota4390` | C |
| `ivadevengado` | `CalcularReCuota5390` | C |
| `ivadevengado` | `CalcularRgCuota1390` | C |
| `ivadevengado` | `CalcularRgCuota2390` | C |
| `ivadevengado` | `CalcularRgCuota3390` | C |
| `ivadevengado` | `CalcularRgCuota5390` | C |
| `ivadevengado` | `CalcularTotalCuotaDev390` | C |
| `modelo390` | `CalculosDeclaracionModelo390` | C |
| `modelo390` | `CalculosProrratasModelo390` | C |
| `opsespec` | `CalcularTextoSubvencionesResumen390` | C |
| `opsespec` | `CalcularTotalVolumen390` | C |
| `opsespec` | `CalcularVolOperacionesResumen390` | C |
| `otrosdatos` | `CalcularCuotaBizk390` | C |
| `otrosdatos` | `CalcularDevolucionesDfb390` | C |
| `otrosdatos` | `CalcularDifCuotas390` | C |
| `otrosdatos` | `CalcularDifDevengadoDeducible390` | C |
| `otrosdatos` | `CalcularIngresosDfb390` | C |
| `otrosdatos` | `CalcularPorcentajeBizkaia390` | C |
| `otrosdatos` | `CalcularTotalPorcentaje390` | C |
| `otrosdatos` | `CalcularTotalVolOperaciones390` | C |
| `resultado` | `CalcularAutoliquidadcion390` | C |
| `resultado` | `CalcularCompensarDevolverIngresar390` | C |
| `resultado` | `CalcularDevueltoAnt390` | C |
| `resultado` | `CalcularIngresadoAnt390` | C |
| `resultado` | `CalcularSinActividad390` | C |
| `resultado` | `CalcularTipoDeclaracion390` | C |
| `resultado` | `CalcularTotalCuotaResultado390` | C |
| `resultado` | `CalcularTotalDeuda390` | C |

Las 92 clases tienen al menos una rama observada contra Java; C no implica
cobertura exhaustiva de sus combinaciones. Los cálculos
manuales por casilla son una extensión de interfaz Go: al fijar una cuota se
conserva su procedencia y los dependientes se calculan con el valor efectivo.
El oráculo Java contrasta el modo global `devenManual`; el nuevo mapa manual
por casilla tiene pruebas independientes y no pretende ser el mismo mecanismo.
