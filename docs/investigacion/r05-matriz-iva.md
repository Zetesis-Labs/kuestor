# R05: matriz del cálculo propuesto de IVA

Revisión de fuentes oficiales y código del 25/10/2026. Alcance de producto: persona física, régimen general trimestral, tributación íntegra en Bizkaia. El resultado sigue siendo una propuesta: `incompleta: false` significa que no se ha detectado una limitación de esta matriz, no que Hacienda haya comprobado la cobertura documental, el censo o la presentación.

## Fuentes y criterio temporal

Las fuentes de cálculo son las [reglas del borrador 303 v1.0.4](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas%20_borrador_303_cas_v1.0.4.pdf) y las [reglas del borrador 390 v1.0.3](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas_borrador_390_cas_v1.0.3.pdf), ambas de febrero de 2026. Se consultaron los PDF oficiales y se contrastaron sus tablas de selección, operaciones y versiones. El segundo PDF se descargó directamente del servidor oficial tras agotarse el lector web. No se utiliza el modelo de la AEAT como sustituto del de Bizkaia.

Las reglas actuales seleccionan la clave 09 del LROE para 17/18/26; su tabla incluye bienes y servicios. Por ello el cálculo del borrador no reutiliza la distinción A/I del 349. Las [instrucciones antiguas del 303](https://www.bizkaia.eus/fitxategiak/05/ogasuna/ereduak/Argitaratu/303EurCasInst.pdf) describen servicios comunitarios en 19/20: esa descripción no sustituye a las reglas actuales de generación desde el LROE. Se conserva la discrepancia documental para contrastar con el borrador oficial de R06.

Las ventas ordinarias usan operación y, subsidiariamente, expedición; las rectificativas emitidas, expedición. En intracomunitarias e inversión, la deducibilidad íntegra permite el criterio de neutralidad: recepción u operación posterior. Con deducción parcial, el devengo usa operación/expedición y la deducción recepción/operación posterior. Son períodos distintos, incluso entre ejercicios. `Simular303Periodo` recibe las anotaciones disponibles completas y filtra cada efecto por separado.

## Matriz implementada

| Operación o dato | Tratamiento del cálculo local |
| --- | --- |
| Ventas sujetas no exentas, desglose factura, bienes o servicios | 0/4/5/10/21 %; 2/7,5 % se agrupan con 4/10 según las tablas. Conserva bases, cuotas y signos anotados; no certifica que el tipo aplicado fuera legalmente procedente. |
| Rectificativas emitidas generales | 303:21/22; 390:44/45. Sustitución: importe nuevo menos rectificado. |
| Emitidas R2/R3, concurso e incobrables | 46/47 en ambos modelos; afectan al total devengado. |
| Compras interiores | Deducción registrada en 24/60, sin recalcular porcentaje de afectación ni prorrata. |
| Adquisiciones con clave 09 | NIF-IVA, tipos F1/F3/F4/F6, sin recargo/simplificado ni marcas incompatibles. 17/18/26 y 40/41/63; múltiples tipos, cuota parcial, signos negativos y sustituciones. Combinaciones ambiguas de claves quedan pendientes. |
| Inversión del sujeto pasivo recibida | Factura ordinaria de régimen general con marca S: 19/20 y deducción24; anual42/43/60. Una factura mixta conserva solo las líneas S en devengo. Rectificativas de ISP quedan pendientes. |
| Importaciones | F5/LC con clave01 y marcas N: deducción25/62. No crea IVA devengado interior ni interpreta liquidaciones aduaneras ausentes. |
| Sustitución recibida | Resta base y cuota rectificadas; la deducción sigue la cuota rectificada de la regla publicada. |
| Información soportada | Compras, gastos e inversión por concepto IRPF y marca I del 2.1; tipos4/5/10/21 y otros. Desgloses30350–97 y112–120; anuales134–198 y227–229, con totales. F2 y líneas sin cuota quedan fuera. La marcaI dudosa conserva aviso de revisión. |
| Bienes 3.3/3.4 | Regularizaciones firmadas en28/65, según el período ya fijado por R04. |
| Saldo anterior | Casilla112 documentada del390 previo →34 inicial y97 anual. Se descuenta una sola vez del anual. Desconocido no equivale a cero acreditado. |
| Arrastres dentro del año | Prima el303 presentado; si no existe, usa propuesta anterior identificada. La solicitud de devolución39 no se arrastra como compensación. |
| Anual | Suma todos los tipos y efectos;99 utiliza resultados positivos de303 presentados1T–3T. Si faltan, avisa y marca incompleto. 200 corresponde a régimen general: no se presenta como volumen total218. |

## Exclusiones que requieren revisión

Criterio de caja y cobros/pagos 5.x; cálculo o regularización de prorrata; tributación compartida, devolución mensual y devoluciones practicadas; REAGP, recargo, simplificado, grupos y demás regímenes especiales; ventas exentas/no sujetas o con inversión; rectificativas recibidas R2/R3 e ISP; combinaciones de claves o marcas sin selección inequívoca. No se inventan los datos censales ni los importes que esas situaciones necesitan.

Las operaciones detectadas fuera del alcance se excluyen de liquidación y desglose, conservan referencia al registro y aviso con fuente oficial, y propagan `incompleta` al anual. También se detectan marcas de caja/prorrata y tributación territorial en declaraciones comparadas. Una condición no presente en las fuentes disponibles puede no detectarse: la ausencia del aviso no sustituye la revisión del perfil fiscal. El contexto permite declarar expresamente un régimen no soportado.

Los registros no correctos y las emitidas que sustituyen simplificadas no se seleccionan. Si existen presentaciones del mismo rango con casillas incompatibles, no se deduce vigencia por nombre ni por orden de archivo: se conservan sus referencias, se marca incompleta y no se utiliza el resultado ambiguo como saldo del período siguiente. Las diferencias de casillas son comparaciones aritméticas, no una recomendación automática de rectificar. La tolerancia de dos céntimos es una clasificación del producto, no una tolerancia jurídica.

## Evidencia de aceptación

Pruebas públicas de `modelos` y `declaraciones`, ejecutadas dentro del devcontainer con `GOFLAGS=-buildvcs=false`, cubren los cortes anteriores con resultados literales: ventas multitarifa; intra parcial y abono; separación marzo/abril; ISP/importación; sustitución recibida; concurso; tipos temporales; desglose compras/gastos/inversión; saldo previo y devolución; prorrata detectada; falta de resultados303 y coherencia entre resumen y casillas. Los cortes nuevos se observaron fallar antes de implementar su comportamiento.

No son pruebas de presentación, ni acreditan igualdad contra un borrador calculado por Hacienda. Ese contraste pertenece a R06. Se mantienen las anotaciones, decisiones y justificantes como fuentes separadas del derivado regenerable.
