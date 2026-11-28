# Integración del cálculo IVA en Kuestor

## Adaptador del libro

`internal/nucleo/modelos` conserva selección de anotaciones, fechas de devengo
y deducción, clasificación por operación y tipo, signos de rectificativas,
cuotas registradas, deducibilidad y referencias a registros. La liquidación
303 y 390 la realizan `modelo303.Preparar` y `modelo390.Preparar`.
No se conserva un segundo cálculo de totales de devengo/deducción, atribución,
compensación o resultado en el adaptador.

Los mappers públicos `Declaracion303DesdeSimulacion` y
`Declaracion390DesdeSimulacion` devuelven declaraciones preparadas con el
ejercicio real, sin identidad ni hechos de perfil inferidos. El 390 usa período
`0A`; la clave del expediente sigue siendo `ANUAL`. `DevengoManual` e
`InformacionManual` conservan las cuotas de origen, incluidas diferencias de
redondeo y deducibilidad parcial. No se crean decisiones `Manuales` ficticias.

El cálculo parcial no certifica compatibilidad documental histórica. Un 390
calculado para 2026 sigue siendo de 2026 y no se convierte en 2025 para superar
la validación de exportación. La biblioteca y sus catálogos delimitan los
formatos disponibles.

Los totales informativos 98/99/100 y 190/191/192 del libro permanecen en la
simulación. La declaración del paquete reconstruye los totales de sus filas.
Cuando difieren, la simulación queda incompleta con
`informacion_sin_desglosar`; no se fuerza una declaración contradictoria ni se
pierden los totales de origen. Los mappers públicos rechazan explícitamente esa pérdida; el cálculo interno
de simulación conserva el diagnóstico y los totales de origen.

La entrada histórica `Simular390(..., resultadosDeclarados, ...)` sigue
produciendo una **propuesta** de la casilla 99 desde resultados positivos. No
acredita pagos y no crea `Antecedentes303`. El orquestador debe aportar hechos
de ingresos y devoluciones con procedencia antes de aceptar la exportación.

## Cobertura conservada

No se retiran ni debilitan tests anteriores. Se mantienen:

- `internal/nucleo/modelos/modelos_test.go`: fuentes por casilla, anulados,
  rectificativas ordinarias/concurso/sustitución, compensación, bienes,
  deducibilidad parcial, tipos temporales, intracomunitarias, inversión,
  importaciones, desgloses y limitaciones de cobertura.
- `comparar_impacto_test.go`: ausencias, diferencias informativas, arrastres,
  agrupación y unidades de porcentajes.
- Tests de fechas y períodos del adaptador y ejemplos publicados DFB en
  `internal/pruebas/fiscal`.
- Pruebas remotas de importes, deducibilidad, intracomunitarias y bienes R04:
  siguen atravesando el mismo contrato `Simular303/390`.

`adaptador_iva_test.go` añade año real, período anual, rechazo de importe
ilegible, cuotas registradas distintas de base por tipo, propuesta sin pago
acreditado y el ciclo libro → declaración → intercambio → recuperación →
preparación. Comprueba también igualdad de los totales informativos cuando las
operaciones están completamente clasificadas. Las pruebas Java de los
paquetes conservan la responsabilidad de verificar las fórmulas fiscales.

Las casillas anuales 99/110 se identifican mediante `CasillasPropuestas`.
`Comparar` no convierte su desviación en una diferencia acreditada: conserva
la cifra observada y señala comparación pendiente, con un único aviso de baja
gravedad. Las demás casillas siguen comparándose. El orquestador no puede
inferir cuadre del resultado anual ni del cuarto trimestre mientras persista
ese metadato. Las cifras propuestas permanecen disponibles para la revisión;
la exportación debe sustituirlas por antecedentes acreditados o decisiones
manuales documentadas antes de preparar la versión aceptada.

El resumen del cuarto trimestre usa `comparacion_pendiente` cuando las cifras
cuadrarían pero el resultado anual sigue propuesto: no hay 390 presentado o
el presentado no declara la casilla 99. Con un 390 presentado que declara la
99 (y la 100), `modelos.ConIngresosDeclarados` toma esos importes de la propia
declaración, contrasta la 110 con el libro y el cuarto trimestre vuelve a
«cuadra»; la 99 sigue propuesta, porque el libro no acredita pagos. Si la
lectura del PDF da valores contradictorios para la 99 o la 100, la 110 sigue
propuesta y el trimestre pendiente, en cualquier orden de las lecturas; una
100 ausente tampoco se toma como cero: el resultado sigue propuesto con el
aviso `devoluciones_no_leidas`, distinto de una 100 declarada a cero. Conserva las diferencias reales de bases y
cuotas. Si el alcance fiscal comienza en el cuarto trimestre y no
existe ningún 303 anterior en el archivo, no hay antecedentes trimestrales
exigibles: la propuesta99 cero queda determinada por ese alcance. Se conserva
la regresión del céntimo de redondeo. La antigua prueba que infería cuadre
anual de resultados303 cero pasa a exigir comparación pendiente, conservando
las cifras de regularización y la discrepancia del primer trimestre.

El panel reconoce el metadato opcional, conserva las cifras observadas y
propuestas, y evita rotularlas como igualdad o diferencia. El aviso
`comparacion_propuesta_pendiente` está excluido de la cola de revisión;
no exige tratar una ausencia como discrepancia. Hay regresiones de Go para
el estado y la cola, y de panel para filas, resumen y texto del resultado.

## Preparación y expediente

El flujo normal usa los mappers públicos para convertir la simulación del
libro en una declaración del paquete. `GET/POST /archivo/modelos/iva` conserva
por modelo, ejercicio y período la revisión del régimen general, actividad,
fuente, opción de resultado, cuenta y casillas manuales con referencia y motivo
en `asistencia/modelos-iva.json`. La identidad procede del obligado activo; no
se toma del formulario. Una huella impide sobrescribir otra edición. Una fecha
de alta enviada como `AAAA-MM-DD` se convierte al formato del perfil fiscal
solo al evaluar la declaración.

La preparación combina esas decisiones con el cálculo del libro y, en el 390,
con antecedentes 303 por período. Solo un pago confirmado en la versión
vigente acredita un ingreso; `no_procede` acredita cero. La cifra propuesta
desde resultados anteriores no acredita pagos ni devoluciones. Si faltan
constancias, las casillas 99 y 100 requieren una decisión manual documentada.
Los avisos y errores de esta revisión quedan en la preparación del período.

Con preparación exportable, el expediente guarda juntos una instantánea
versionada, el fichero telemático `.303` o `.390`, su intercambio JSON y un
PDF de papel marcado como borrador. Los documentos se calculan antes de
publicar la versión y se guardan en un único directorio; una escritura local
fallida no deja una versión parcial. Un cambio posterior del libro, identidad,
actividad, cuenta, manuales o antecedentes no reescribe los documentos; la
huella de los datos relevantes permite mostrar que la versión difiere. Una
preparación insuficiente puede guardarse sin esos tres documentos y queda
señalada como incompleta. Un ejercicio fuera del catálogo también se guarda
sin ellos y con aviso expreso, pero conserva el estado completo o incompleto
del cálculo; la documentación presentada aún puede verificarse.

La recuperación se prueba también a través del servidor de producto con
PostgreSQL y S3: se prepara un 303 sintético, se guardan las decisiones y los
tres documentos, y se arranca con la caché vacía. Se comprueba igualdad de
bytes de la preparación y de cada documento entre el árbol recuperado, la
base y el almacén de objetos. La prueba no utiliza datos del titular ni hace
presentaciones fiscales.

El producto solo habilita esta exportación con el catálogo contrastado:
303/2026 para `1T`–`3T` y 390/2025 para `ANUAL`. Las bibliotecas soportan
otras modalidades y formatos que esta preparación de régimen general todavía
no ofrece. No hay ensayo de aceptación de estos ficheros en Sede ni
presentación automática. [Uso y límites](../preparacion-iva.md).

## Traslado de la comprobación documental

Se elimina `declaraciones.Evaluate` y su intérprete de fórmulas; las relaciones
se calculan mediante los paquetes preservando los operandos observados.
Las tres observaciones de `TestFormulaConPorcentaje` tienen estos destinos:

- −54,60 × 100 % = −54,60:
  `modelo303.TestComprobarCasillasObservadas303ConservaPorcentajeNegativoAnterior`.
- Porcentaje88 ausente: no evaluar96:
  `modelo390.TestComprobarCasillasObservadas390PorcentajeAusenteOIncierto`.
- 2.985,60 − 1.940,10 = 1.045,50:
  `modelo390.TestComprobarCasillasObservadas390ConservaRestaDocumentalAnterior`.

La auditoría aritmética no aplica la modalidad de grupo para poner el resultado
observado a cero, ni sustituye un porcentaje observado por el perfil fiscal.
Las pruebas específicas conservan la regla textual y sus operandos; las
transformaciones de preparación fiscal mantienen sus pruebas independientes.

El contraste con el borrador oficial (`borradoriva.Comparar`) respeta igualmente
`CasillasPropuestas`: mantiene ambos importes y devuelve
`comparacion_pendiente`, sin diferencia numérica. La regresión prueba una
propuesta que coincide, otra que difiere y una cuota devengada realmente
distinta; solo esta última sigue siendo discrepancia. El panel rotula ese
estado como «Pagos por comprobar».
