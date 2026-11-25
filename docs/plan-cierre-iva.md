# Cierre de los paquetes IVA y sustitución del motor

El titular confirma el 26/10/2026 que los seis bloques siguientes deben
completarse en el PR #28. El PR permanece en borrador; que pase el corpus
inicial de 23 ZIP y 114 resultados no cierra la equivalencia funcional.

## PR #28: bibliotecas independientes

1. Inventario por regla de los validadores Java aplicables a 303/2026 y
   390/2025; errores y avisos separados, contexto explícito y casos originales
   positivos/negativos. Sin reglas fiscales omitidas por no usarse en Kuestor.
2. Ramas del cálculo: redondeos, negativos, manuales, regímenes, deuda,
   compensación y devolución, con resultados independientes de Java.
3. Modalidades originales, cuentas de pago/devolución y documentos. El
   fraccionamiento concursal se distingue de aplazar el pago. Las capacidades
   inexistentes o inaccesibles en esa versión se acreditan con fuente/ensayo.
4. Lectura, escritura y conservación de la declaración completa: soporte
   interno del módulo, TXT de Sede, XML/ZIP e intercambio propio versionado.
   Rechazar corrupción y pérdida de datos, conservar ausencia frente a cero.
5. PDF desde Go sobre plantillas oficiales verificadas: comparar texto y
   posiciones con Java y revisar imágenes renderizadas, para las modalidades
   aplicables. Los registros RIM por sí solos no cierran este bloque.
6. Casillas manuales individuales con fuente y motivo, y antecedentes 303
   tipados para el 390. Estas extensiones de la interfaz tienen pruebas
   propias y no se atribuyen al comportamiento original de Java.

Los ejercicios/versiones se delimitan por catálogo; 390/2026 no estaba
publicado al iniciar el trabajo. La aceptación externa se comprueba aparte.
La plataforma Java, su base, instalador, firma y transporte quedan fuera según
ADR 0015; ello no excluye los formatos ni documentos de cada modelo.

## PR apilado: integración en Kuestor

Después del cierre anterior, abrir una rama y PR con base en la rama del #28.
El paquete pasa a ser el núcleo del cálculo de cada modelo; Kuestor conserva
la adaptación del libro, las decisiones, permisos, fuentes, expediente y
actuaciones externas. Retirar implementación anterior que quede sustituida,
sin mantener dos motores fiscales activos.

Antes de borrar o trasladar un test, registrar el comportamiento y su prueba
de destino. Mantener los casos oficiales, regresiones de importes/períodos,
alertas, conservación de originales, PostgreSQL/S3 y navegador. Las pruebas
del adaptador comprueban selección y traducción de datos; las reglas fiscales
viven en el paquete y no se vuelven a implementar dentro de los tests.

Ambos PR requieren revisión de código/errores/cobertura y CI verde, incluido
el contraste de módulos vigentes y la suite general. No se fusionan
automáticamente ni se realizan presentaciones fiscales con este encargo.

## Criterio transversal de pruebas de cada modelo

El flujo acordado incluye **calcular → guardar → recuperar → recalcular →
exportar**. El contraste binario de exportación no sustituye este recorrido.
Cada formato debe declarar qué conserva y qué normaliza; el intercambio
propio debe conservar presencia frente a cero, valores manuales, procedencia
y antecedentes. Los formatos BILA no inventan hechos externos que no contienen.

Para cada capacidad nueva o corrección se comprueban, según su efecto:

- Paridad de la salida frente al Java original con entradas comunes; ZIP
  completo por bytes y PDF por contenido y disposición.
- Recuperación de originales y nuevo cálculo con el contexto explícito
  correspondiente, conservando las cuotas acreditadas cuando ese es el modo.
- Estado de edición completo guardado y recuperado sin perder decisiones,
  incluidas casillas manuales y pagos desconocidos.
- Rechazo de corrupción, duplicados y contradicciones; una lectura no puede
  elegir silenciosamente entre dos importes incompatibles.
- Independencia entre borrador, declaración preparada y versión exportada:
  editar un resultado no cambia sus fuentes ni instantáneas anteriores.

Una regresión necesita su caso concreto, no aumentar el número de pruebas
sin identificar el comportamiento que protege. Este criterio se aplica a
303/390 y a las próximas extracciones; no afirma que todas las combinaciones
de modelos futuros estén ya comprobadas.
