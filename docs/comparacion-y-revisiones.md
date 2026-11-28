# Comparación del IVA y revisiones

R05 añadió el desglose informativo de compras, gastos y bienes de inversión al 303/390. Al regenerar el archivo se comparan también los ejercicios históricos. Cada casilla y cada subtotal podían generar un aviso propio: su número no equivale a facturas erróneas ni a obligaciones nuevas.

UI-02 distingue:

| Evidencia | Cómo se muestra |
| --- | --- |
| Dos importes comparables en casillas de liquidación | Diferencia numérica; se conserva la prioridad del cálculo y el resultado se contrasta aparte. |
| Dos importes comparables en el desglose informativo | Revisión del desglose; no se clasifica como grave por defecto. |
| Importe calculado no cero, sin importe extraído del documento | Comparación pendiente, sin diferencia numérica inventada. No se sabe solo por la extracción si estaba vacío, no era aplicable o no pudo leerse. |
| Importe declarado explícito cero | Es un valor comparable, distinto de la ausencia. |
| Cálculo fuera de alcance o incompleto | Limitación visible; no se afirma que el resultado está comprobado. |

«Resultado igual» solo se refiere al resultado comparado: puede acompañarse de casillas distintas o pendientes. No significa que todas las operaciones sean correctas ni que Hacienda haya validado la declaración. «Sin tratar» describe una decisión pendiente, no una gravedad, y no se pinta en rojo por ese motivo. Aceptar una revisión conserva los importes y su diferencia.

Las familias que pueden agruparse se extraen de las tablas del modelo: compras, gastos y bienes de inversión, con sus subtotales. Se mantienen separados ejercicios, períodos, códigos e impactos; si no hay familia acreditada, el elemento sigue independiente. El grupo se despliega para consultar cada casilla, fuente, anotación y tratamiento. El contador indica también cuántas comprobaciones contiene y si abarca todos los años.

## Clasificación y límites

No se cambia la clasificación de una operación para hacerla coincidir con un PDF presentado. Las [reglas oficiales 303 v1.0.3](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas_borrador_303_cas_v1.0.3.pdf) incluyen expresamente la marca R en gastos. La [versión 1.0.4](https://www.batuz.eus/fitxategiak/batuz/lroe/reglas%20_borrador_303_cas_v1.0.4.pdf) mantiene la regla según marca y concepto; las [validaciones del LROE v1.0.13](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_validaciones_errores_v1_0_13.pdf) prohíben concepto con I/R y lo exigen con N. La prueba sintética de R sin concepto conserva las cuotas y su clasificación.

El cambio afecta al contraste, la gravedad y la interfaz, no a los importes calculados ni a documentos presentados. No realiza envíos fiscales. Las revisiones existentes conservan su clave y huella; los nuevos metadatos no las aceptan ni resuelven automáticamente.
