# Reglas del 303 en YB25BEZD 1.1.1

Alcance: declaración general 303/2026. La fuente es el Java descompilado de `net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion303`, `ValidacionesDeclaracion` y `validaciones.comun.ValidacionesComunes`. El ensayo reproducible es `scripts/bila/EnsayoValidaciones303.java`; su salida congelada está en `modelos/modelo303/testdata/validaciones303-java.csv`. La comparación Go usa la API pública `EvaluarFiscal` en `validacion_test.go`. Hay 558 entradas Java y 635 filas CSV (634 observaciones sin cabecera). Los casos `limites_*` comparan exclusivamente los rechazos de límite del método original; los demás conservan el contraste de errores y avisos de la familia. Cada entrada invoca una familia pública de validación con una entidad nueva; las entradas de `declaracion*` invocan el método agregado `validarDeclaracion303`. `telematicaModeloDuplicadoComunUnico` y `telematicaTresFamiliasComunes` agregan validaciones de la cabecera después de `validarDeclaracion303` y comparan el multiconjunto completo: los errores propios 303 se duplican; los límites comunes de devengo, deducción y otros datos aparecen una sola vez. Los errores estructurales de `Validar` tampoco se duplican. Se cotejan todos los códigos de cada familia; la igualdad exacta de conteos se exige para las familias 303, salvo devolución, que suma la regla de cuenta del método agregado. La familia `perfil` contrasta textos localizados y multiplicidad exacta de errores y avisos.

## Contrato y límites

`Validar` controla forma y claves del 303; `Preparar` calcula y respeta la procedencia por casilla. `EvaluarFiscal` devuelve rechazos y avisos separados. `ValidarFiscal` devuelve solo rechazos con contexto vacío. El contexto contiene hechos que BILA obtiene de otras tablas o del flujo de presentación: cuenta de devolución, deuda tributaria, resumen y tipo de presentación. `DeudaTributaria` representa `DeclaracionModelo303.totDeuda`, que no es `total`/casilla 43: son propiedades Java distintas. No se infiere una cuenta de devolución de un IBAN de pago.

La validación fiscal de BILA tiene dos rutas: las familias de importes del modelo y la ficha del declarante (`ValidacionesDeclaracion.validar`). Esta última consulta actividades, epígrafes, fechas, régimen, concurso y cuentas persistidas. El llamante la proporciona mediante `ContextoValidacionFiscal.Perfil`; un contexto sin Perfil conserva el contrato anterior y no evalúa esas reglas. Las fechas y marcas del fraccionamiento concursal pertenecen a `Declaracion.Fraccionamiento`; el perfil aporta la situación de concurso y fecha de auto. La generación de ZIP/RIM se prueba aparte; esta matriz no afirma paridad de aceptación de la aplicación de escritorio con todos los perfiles de declarante.

## Matriz por método Java

| Método Java | Reglas aplicables y destino Go | Evidencia Java | Estado |
| --- | --- | --- | --- |
| `ValidacionesDeclaracion303.validarIvaDeducible` | Límite absoluto de regularización provisional 29 | `deducibleFuera` | Cubierto |
| `validarOtrosDatos` | Hidrocarburos 44 solo con el régimen declarado | `hidrocarburosSinRegimen`, `hidrocarburosConRegimen` | Cubierto |
| `validarOpsEspecificas` | Límite absoluto de operaciones 104–109 | `operacionesFuera`, `operacionesLimite`, `operacionesSegundaFuera` | Cubierto; 104–109 con límite admitido y ambos signos fuera de límite |
| `validarProrrataEspecial` | Marcas 188/189 mutuamente excluyentes; solo RDM; aviso fuera de diciembre y sufijo `.resumen` | Cinco casos `prorrata*` | Cubierto |
| `validarCriterioCaja` | Campos 200–203 condicionados por régimen y marca 187; aviso de par vacío o cuota mayor que base; límites | Ocho casos `caja*` | Cubierto por rama; límites 200–203 y valores negativos contrastados |
| `validarInfoAdicional` | Base y cuota presentes por par, tipo y signo, deducible no mayor que soportada, sumatorio, prorrata 103, importes | Casos `informacion*`, `infoBaseSinCuota_*`, `infoCuotaSinBase_*`, `infoTipoFuera_*`, `infoSigno_*`, `deducibleMayor_*`, `deducibleNegativa_*` | Las 11 tasas tienen casos de presencia, tipo y signo; las 15 parejas tienen casos positivos y negativos; límites de cada importe contrastados |
| `validarResultado` | 38–43 no negativos, límites, RDM, complementaria y avisos | Casos `resultado*` | Cubierto por rama; presentación múltiple difiere del método aislado en `tipoRes` |
| `validarDeclaracion303` | Suma las siete familias; exige cuenta cuando `totDeuda=0` y devolución positiva; puede añadir aviso telemático | `declaracionDevolverSinCuenta`, `declaracionDevolverConDeuda`, `telematica*` | Cuenta y aviso telemático cubiertos con hechos explícitos de contexto |
| `ValidacionesDeclaracion.validarIvaDevengado` | Bases/cuotas, tipo, signo, límite y aviso de tipo 5 % no vigente | Casos `comunDevengo*`, `devengoBaseSinCuota_*`, `devengoCuotaSinBase_*`, `devengoTipoFuera_*`, `devengoSigno_*` | Ocho tasas con casos de presencia, tipo y signo; límites por casilla, incluidos ISP y AIB, contrastados |
| `ValidacionesDeclaracion.validarIvaDeducible` | Límite y avisos de AIB sin deducción o deducción mayor que devengo | `comunDeducibleSinDevengo`, `comunDeducibleMayor` | Cubierto por rama |
| `ValidacionesDeclaracion.validarOtrosDatos` | Porcentaje Bizkaia 32: 0–100, dos decimales, marca de tributación cero; compensación 34 no negativa y límites | Casos `comunOtros*` | Cubierto por rama |
| `ValidacionesDeclaracion.validar` | Régimen y período, actividad principal, epígrafes y fechas, concurso y fraccionamiento concursal | 51 casos `perfil*` con `PerfilFiscalDeclarante`, incluidos Prev/Post, mes/trimestre frente a auto y cada inicial de NIF jurídico aplicable | Modelado con hechos externos. La rama interna de módulos simplificados depende del catálogo de epígrafes de BILA y se rechaza como régimen incompatible con 303 |
| `ValidacionesDeclaracion.validarDeclaranteTelematico` | Aviso para NIF jurídico en condiciones de presentación telemática | `telematicaNIF_*`, `telematicaRDM`, `telematicaGranEmpresa`, `telematicaErrorDuplicado` | Letras de NIF y ambas exclusiones contrastadas |

Los métodos privados de `ValidacionesDeclaracion303` se alcanzan mediante las familias públicas anteriores. Las rutas para modelos 310/322/353/390/391 de `ValidacionesDeclaracion` no se aplican al 303 general.

## Inventario del cálculo

`calculos/modelo303` contiene 62 clases `Calcular*` y la clase de coordinación `CalculosDeclaracionModelo303`. `Preparar` concentra las operaciones monetarias en céntimos enteros y devuelve error ante desbordamiento; BILA utiliza `BigDecimalBila` sin ese límite. El corpus compartido `scripts/bila/testdata/iva-calculos-java.csv` tiene 114 salidas de modelos 303 y 390. Para no alterar ese corpus, `scripts/bila/EnsayoCalculos303Bordes.java` ejecuta 18 declaraciones adicionales y congela 1.350 salidas Java en `modelos/modelo303/testdata/calculos303-bordes-java.csv`. `TestBordesCalculo303ContraJava` compara todas con `Preparar` público.

| Clases Java | Nº | Destino en `Preparar` | Evidencia |
| --- | ---: | --- | --- |
| `ivadevengado/CalcularRgCuota*`, `CalcularReCuota*` | 8 | Cuotas 04, 111, 06, 08, 10, 12, 14, 16 a tipos 4/5/10/21 y 0,5/1,4/5,2/1,75 | Casos `303tipos` del corpus compartido y redondeos positivos/negativos del corpus nuevo |
| `ivadevengado/CalcularTotalCuotaDev303` | 1 | 23 suma las cuotas, ISP, AIB y otros devengos | Todos los casos con actividad; desbordamiento probado en Go |
| `ivadeducible/CalcularTotalDeducir303` | 1 | 30 suma 24–29 | Corpus compartido y `resultadoNegativo*` |
| `otrosdatos/CalcularDifDevengadoDeducible303`, `CalcularPorcentajeBizkaia303`, `CalcularCuotaBizk303` | 3 | 31, 32, 33; 33 aplica porcentaje de tres decimales a 31+45 | `territorioFraccionNegativa`, `territorioCero`, casos de prorrata del corpus compartido |
| `resultado/CalcularTotalCuotaResultado303`, `CalcularSinActividad303`, `CalcularCompensarDevolverIngresar303`, `CalcularIngresadoAnt303`, `CalcularDevueltoAnt303`, `CalcularTotalDeuda303` | 6 | 36, tipo S/Z/C/D/I, 38–43; deuda complementaria distingue ingreso, devolución, compensación y cero | `complementaria*`, `resultadoNegativo*`, `manualDevengo` y corpus compartido |
| `resultado/CalcularAutoliquidadcion303`, `CalcularTipoDeclaracion303` | 2 | Sin importe: sincronizan `autComp` con cabecera y texto/ID del tipo de declaración | `PrepararEstado303`: sincronización explícita y textos ES/EU originales; 22 observaciones en `calculos303-estado-java.csv` junto al resumen de información adicional |
| `criteriocaja/CalcularSujPas303`, `CalcularBiSujPas303`, `CalcularCtSujPas303` | 3 | Marca 186; 200/201 se ponen a cero cuando no rige criterio de caja | `criterioCajaSinRegimen`, `criterioCajaConRegimen` |
| `infoadicional/CalcularBcCuota*`, `CalcularGsCuota*`, `CalcularBiCuota*` | 22 | Cuotas soportadas/deducibles de las 11 tasas en 50–94 | `informacionTodasTasas`, `informacionBordes`, `informacionManualGlobal`; 45 casillas individuales por caso |
| `infoadicional/Calcular*TotalBase`, `Calcular*TotalCuotaSopor`, `Calcular*TotalCuotaDedu` | 12 | Totales por grupo 65–67, 80–82, 95–97 y globales 98–100 | Mismos casos con los 12 totales cotejados |
| `infoadicional/CalcularPorcentProrrata303`, `CalcularPorProrrEnt303` | 2 | Prorrata 103 y porcentaje entero de impresión | Corpus compartido con 34,567 % y marca de prorrata |
| `infoadicional/CalcularIABaseImpResumen303`, `CalcularIACuotaResumen303` | 2 | Copian 98 y 100 a propiedades de cabecera para el resumen; no hay casilla fiscal nueva | `PrepararEstado303`: copia de 98/100 contrastada con las clases originales en el oráculo de estado |

La procedencia `Manuales` por casilla es una extensión Go: conserva el valor declarado y recalcula descendientes desde ese valor. Los tests cubren una cadena 30→31→33→36→38, los totales 51→66→99, idempotencia y desbordamientos de devengo y deuda. `DevengoManual` e `InformacionManual` globales sí proceden de BILA y tienen contraste Java. El ensayo Java usa tipos fijos del catálogo 303/2026; variaciones históricas de tipos y la interfaz de edición del escritorio quedan fuera de este módulo anual.

## Casos de borde observados

- `ValidacionesComunes.validarTipo` rechaza únicamente cuando la diferencia absoluta entre cuota declarada y calculada **supera 1 €** y el tipo efectivo sale de la banda configurada. Una cuota de 4,11 € sobre 100 € no se rechaza; 10 € sobre 100 € sí. El signo opuesto da el error de signo, sin segundo error de tipo cuando el valor absoluto del tipo cae dentro de banda.
- En `validarInfoAdicional`, una base sin cuota o una cuota sin base en cualquier tasa impide ejecutar las comprobaciones de tipo y signo de todas las tasas de esa familia. `informacionPresenciaBloqueaTipo` y `informacionPresenciaBloqueaSigno` verifican la puerta global.
- En el método agregado, un rechazo de las familias anteriores (deducción 29, operaciones, hidrocarburos, prorrata o criterio de caja) también inhibe tipo y signo de información adicional. El caso `declaracionErrorPrevioBloqueaTipo` contrasta esta ruta.
- Los avisos Java llevan prefijo `AVISO_AC_`; se devuelven en `ResultadoValidacionFiscal.Avisos`. `ValidarFiscal` no los trata como rechazos. En el 303, el signo contrario entre base y cuota del recargo 0,5 % es un aviso; los demás pares ensayados producen rechazo.
- El límite de importe de `ValidacionesComunes` es 9.999.999.999.999,99 €. Para devolver, compensar y total se aplica además el límite de 999.999.999,99 €.
- El límite de base/cuota en filas con partida devuelve `error.importe.limiteSup.partida`; otros importes usan `error.importe.limiteSup`. El oráculo confirmó la distinción en casillas 03, 50, 104 y 31.
- `validarResultado(..., validacionMultiple=true)` omite `validarTipoResNoVacio`; el método aislado con `false` sí lo ejecuta. La API de evaluación sigue la agregación del modelo, no la comprobación de una pestaña aislada.
- La rama telemática agrega a la lista Java **la misma lista** devuelta por `validarDeclaranteTelematico`; por ello duplica cada incidencia 303 previa y el aviso nuevo. `EvaluarFiscal` reproduce esa multiplicidad en esta rama. La validación de Perfil proviene de otro método y conserva una sola copia. Se comprobó con NIF jurídico y un error de límite previo.
- Las marcas globales `DevengoManual` e `InformacionManual` siguen la semántica anterior. `Manuales` es extensión pública por casilla para preservar valor y fuente; el Java original no tiene ese mapa.

## Recorridos completos y límites de alcance

- El oráculo de límites recorre 100 propiedades de información adicional,
  devengado, ISP/AIB, caja, operaciones y resultado: límite admitido y un
  céntimo fuera con ambos signos. Añade los cuatro bordes positivo/negativo
  del límite particular de nueve dígitos de compensación, devolución y total,
  y caja con importes negativos. Se contrastan las reglas de límite de la
  familia correspondiente, sin confundirlas con otras incidencias del caso.
- `Preparar` rechaza partidas desconocidas, tipos de casilla incorrectos e
  importes ausentes con valor. Devuelve textos y mapas independientes del
  borrador. Los recorridos de intercambio y BFADAT comprueban que guardar y
  recuperar no altere las cuotas al recalcular en el modo explícito.
- `Manuales` no existe en Java: es una extensión Go con pruebas de cadena de
  cálculo, procedencia, idempotencia y recuperación. No se presenta como una
  función original que pueda contrastarse uno a uno.
- Los regímenes simplificado y de grupo no son declaraciones del 303 general:
  el perfil los rechaza con el código original. El catálogo de actividades de
  módulos y su conciliación con pantallas 310/391 pertenecen a esos modelos.
  `ActividadesSimplificadasValidas` es un hecho externo explícito; no es una
  consulta implícita a BILA. Tres casos adicionales prueban que el error de
  actividad simplificada no se añade si ya falla la actividad principal
  (sección incompatible con NIF, alta posterior o baja con dos alternativas),
  conforme a la puerta de validación original.
- No se atribuye compatibilidad de presentación a ejercicios anteriores ni a
  todas las combinaciones posibles. La aceptación por Sede y la integración
  en Kuestor siguen siendo comprobaciones distintas de este paquete.
