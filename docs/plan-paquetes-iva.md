# Extracción de los paquetes IVA 303 y 390

Estado: los seis bloques de biblioteca están implementados y revisados en el PR #28. La integración de preparación y documentos en Kuestor está en una rama apilada; pasan la suite local con PostgreSQL/S3 y las 47 pruebas de navegador. Los checks del PR acreditan la revisión concreta contrastada en CI. La cobertura por regla está inventariada y no afirma exhaustividad combinatoria ni aceptación por Sede.
Decisión aplicable: [ADR 0015](adr/0015-paquetes-de-modelos-independientes-de-kuestor.md).

## Estado y evidencia por capacidad

El PR #28 completa seis bloques acordados en el [plan de cierre](plan-cierre-iva.md).
El flujo normal de Kuestor ya usa los paquetes para la liquidación y tiene una
preparación documental en la rama apilada. El CI y la aceptación externa se
verifican por separado.

| Capacidad | Implementación y evidencia | Cierre pendiente |
| --- | --- | --- |
| Cálculo y validación 303 | Reglas, perfiles explícitos, cálculo manual, 1.350 observaciones adicionales de cálculo y 634 observaciones de validación Java. [Inventario por regla](investigacion/303-reglas-completas.md). | CI integral del conjunto. |
| Cálculo y validación 390 | Cálculo anual, prorratas, caja, grupo, resultados, perfiles y validación de F01. [Inventario por regla y clase](investigacion/390-reglas-completas.md). | CI integral del conjunto; el inventario distingue las ramas contrastadas de las implementadas por fuente. |
| Presentaciones | 43 casos originales: 22 del 303 y 21 del 390; XML/ZIP completos y lectura/regeneración iguales, incluidas complementarias, euskera, colectivos de 51, cuenta de pago/devolución y fechas concursales. 25 rechazos. | CI íntegro sobre la revisión final. |
| PDF | 43 carátulas y cuatro borradores de papel, texto y disposición contrastados con Java; composición de documentos desde Go. Plantillas originales verificadas por SHA-256 y esquema extraído de su SQLite. | CI integral; revisión visual completada. No se promete identidad binaria de PDF. |
| Lectores y estado | TXT Sede, XML/ZIP, BFADAT completo y proyección tipada; intercambio Go versionado para datos propios, ausencia/cero y procedencia. | CI integral; regresiones de incoherencias y conservación incluidas. |
| Interfaz completa | Casillas manuales con referencia/motivo y antecedentes 303 por período para el 390: resultado, ingreso, devolución y saldo separados. | CI integral; son extensiones Go, no capacidades atribuidas al Java. |

Los 114 cálculos del primer corpus se conservan. Las observaciones adicionales
no se presentan como prueba exhaustiva de todas las combinaciones: el cierre
requiere cubrir las ramas del inventario y sus efectos observables.

`Validar` comprueba estructura y catálogo; `EvaluarFiscal` devuelve errores y
avisos y acepta contexto censal/de presentación explícito. El atajo
`ValidarFiscal` devuelve solo errores con contexto vacío. Los generadores
reproducen el paso de exportación Java y no ejecutan por sí solos la
validación fiscal integral. Esa separación evita confundir un fichero
representable con una declaración fiscalmente validada.

### Conservación y diferencias intencionadas

- El intercambio propio preserva el estado completo de edición. BFADAT y
  XML/ZIP conservan sus registros originales, pero sus proyecciones no pueden
  reconstruir procedencias o antecedentes que el formato Java no contiene.
  Java omite determinadas partidas cero al generar BFADAT y normaliza
  porcentajes al imprimir: no se atribuye reversibilidad del estado editor a
  esos formatos.
- El 390 imprime siete prorratas completas y la descripción de la octava;
  incluye nueve en XML. Go rechaza exportar más de nueve en vez de perderlas
  silenciosamente como Java. El soporte nativo y el intercambio completo
  permiten conservarlas.
- Se comprueban límites, cardinalidad, registros duplicados y corrupción antes
  de proyectar una declaración. Los bytes recibidos se conservan aparte del
  estado tipado.
- Un NIF vacío en impresión 390 provoca errores 095/125 y después un
  `NullPointerException` en el original. El laboratorio comprueba ese fallo;
  Go devuelve los errores sin replicar el crash.
- Los PDF reproducen plantillas, texto, campos, paginación y posiciones.
  Metadatos y estructura interna pueden diferir: la paridad de bytes se
  exige al XML/ZIP completo, no al PDF.

## Versión y evidencia

El oráculo inicial es `YB25BEZD.jar` 1.1.1, SHA-256
`18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`.
El catálogo consultado el 25/10/2026 asigna ese módulo al **303/2026**
(periodos `MT_SIN4T`) y al **390/2025** (periodo `A`, presentación en
2026). No acredita 390/2026. El [inventario](investigacion/bila-modulos-349-iva.md)
y el [laboratorio](../scripts/bila/README.md) identifican las fuentes y sus
límites. A los seis cálculos iniciales de `EnsayoIVA.java` se añade el
[laboratorio completo](../scripts/bila/README-iva.md): declaraciones persistidas,
exportación e impresión originales y comparación Go–Java de BFANET y ZIP
individual/colectivo. Las pruebas incluyen los ejemplos públicos de Sede de
2022 adaptados explícitamente; el 303 tiene un recorrido de rechazo por
totales omitidos y otro con preparación mediante las clases originales.

El alcance de **cada paquete** es la funcionalidad del módulo Java aplicable
al modelo y ejercicio fijados por el catálogo: entradas, cálculos,
validaciones, rechazos y salidas accesibles. La integración en Kuestor y la
importación en Sede se cierran aparte. No se elimina del inventario una
capacidad porque Kuestor aún no tenga datos para ella.

## Adaptador de Kuestor y cobertura de producto

| Área | Ya existe en Go | Pendiente para equivalencia |
| --- | --- | --- |
| Libro y períodos | `internal/nucleo/modelos` selecciona anotaciones, fechas, clasificación, signos, cuotas y referencias. Los mappers convierten la simulación en declaración y rechazan totales informativos irrepresentables. | La selección LROE sigue limitada por la [matriz fiscal](investigacion/r05-matriz-iva.md); una operación fuera de alcance marca la simulación incompleta. |
| 303 | `modelo303.Preparar` calcula la declaración a partir de las casillas representables y conserva las cuotas registradas; la preparación del producto recoge régimen general, actividad, fuente, opción de resultado y manuales. | La UI no captura todas las familias y modalidades de la biblioteca; no convierte un cálculo parcial del libro en declaración completa. La casilla 44 de hidrocarburos no se recompone desde LROE. |
| 390 | `modelo390.Preparar` calcula el anual; antecedentes por período distinguen resultado, pago, devolución y saldo. La preparación acredita ingresos de hechos del expediente y exige fuente para 99/100 cuando faltan constancias. | La UI no incorpora todas las familias anuales, ni deduce pagos/devoluciones de los resultados. 390/2026 no está acreditado por el catálogo usado. |
| Contraste declarado | `Comparar` recibe `jsonorden.Object` y clasifica ausencias, diferencias y avisos para Kuestor. | Conservar la comparación de expediente en el adaptador. El paquete valida su declaración sin importar `jsonorden` ni presumir que una casilla ausente vale cero. |
| Borrador oficial | `internal/nucleo/borradoriva` conoce esquemas JSON HTTP; `internal/ivaborrador` hace solicitudes, recogida y guarda originales. | Mantener este canal en Kuestor. No confundir el JSON de solicitud/recogida con el fichero telemático o con el TXT de importación de Sede. |
| Formatos y documentos | Los paquetes generan TXT Sede, RIM y XML/ZIP BILA individual/colectivo. La preparación de régimen general conecta `.303`/`.390`, intercambio JSON y PDF de papel al expediente. | Exponer en el producto las demás modalidades y formatos de la biblioteca según sus propios datos y decisiones. El TXT Sede es otro contrato y su versión 2022 no prueba cobertura de todas las casillas actuales. |

Las pruebas existentes de `internal/nucleo/modelos` protegen la matriz parcial
del libro; **no** son un oráculo Java. El contraste de los paquetes vive
por separado en `modelos/` y `scripts/bila/`. El adaptador mantiene la
selección de anotaciones y cuotas registradas; las liquidaciones las hacen
`modelo303.Preparar` y `modelo390.Preparar`. Una simulación incompleta bloquea
la exportación. La [matriz de integración](investigacion/integracion-iva-cobertura.md)
distingue las capacidades del paquete de las conectadas al expediente.

## Seam e interfaz de los paquetes

La seam pública vive en `modelos/modelo303` y `modelos/modelo390`. Cada
paquete recibe una **declaración del modelo**, con identidad, ejercicio,
periodo o modalidad, partidas y antecedentes explícitos. Un importe es
`Centimos int64`, con presencia separada de cero y operaciones que devuelven
error al desbordar; porcentajes y redondeos se expresan sin coma flotante.
La interfaz conserva cuotas manuales por bloques mediante
`DevengoManual` e `InformacionManual`, y por casilla con `Manuales` y su
`Procedencia`. Los dependientes se calculan con el valor efectivo. Los resultados incluyen
partidas calculadas, incidencias estructuradas y artefactos reproducibles.

La interfaz inicial a contrastar en el laboratorio es: `Preparar(Declaracion)
(Declaracion, error)`, `Validar(Declaracion) []Incidencia`,
`GenerarPresentacion(Declaracion, nombre, idioma, ContextoDocumento) (Presentacion, error)` y
lectores/generadores de **cada formato constatado**. `ContextoDocumento`
incluye fecha, hora, sello, nombre y cualquier metadato externo que el Java
introduzca; jamás se consulta el reloj implícitamente para una salida que se
pretenda comparar por bytes. Los nombres finales y campos se cierran al
observar un caso completo en Java, antes de escribir tests de paquete.

El 390 recibe `Antecedente303` por período con resultado declarado, importe
ingresado/devuelto, saldo y procedencia. La ausencia de constancia de un pago
no se sustituye por el resultado declarado; los saldos sucesivos no se suman.
No depende de `modelo303.Simulacion` ni de tipos de expediente. Se permite
una dependencia entre paquetes **solo si** el ensayo muestra una regla
compartida estable; no se anticipa un motor IVA genérico. Los dos paquetes
deben funcionar sin `internal/` de Kuestor, PostgreSQL, S3, LROE, BILA o Java.

El adaptador vive en `internal/nucleo/modelos`: lee anotaciones, conserva sus
cuotas y fuentes, y construye la declaración de cada paquete. El servidor
añade identidad y decisiones revisadas, vuelve a preparar la declaración y
guarda el resultado en la instantánea del expediente. La preparación general
se describe en [su guía](preparacion-iva.md). `internal/ivaborrador` conserva
por separado HTTP, originales y estado del servicio oficial de borradores;
no es el generador de `.303` o `.390`. Las fuentes de saldo y las decisiones
del titular permanecen en Kuestor. Interpretar campos y estados concretos del
LROE pertenece al adaptador.

## Trabajo y criterios de cierre

1. Construir una matriz **por modelo y ejercicio** desde el SQLite y el JAR:
   todas las partidas y tipos, clases de cálculo, validaciones, modalidades,
   formatos, PDF y plantillas; indicar para cada fila si está solo documentada,
   observada, ejecutada y contrastada. Una etiqueta de clase o una tabla no
   acredita que el recorrido funcione.
2. Ejecutar en Java casos sintéticos persistidos de 303/2026 y 390/2025:
   interior, soportada distinta de deducible, intracomunitaria, inversión,
   rectificaciones, saldo, resultados positivos/negativos/cero, casilla 44,
   prorrata, información anual y rechazos. Conservar entradas y salidas fuera
   del repo y fixtures sintéticos de resultado dentro de cada paquete.
3. Cerrar la seam pública y escribir una prueba por comportamiento observable;
   implementar en cortes verticales. Comparar importes céntimo a céntimo y
   diferencias de ausencia/presencia. Para salidas binarias deterministas,
   comparar bytes del archivo completo, incluso ZIP, cabeceras, orden y
   compresión; fijar explícitamente metadatos variables. PDF requiere
   comprobación de contenido y disposición además del contenedor si la ruta
   Java lo produce. Ni parsear nuestra propia salida ni comparar únicamente
   el XML descomprimido basta.
4. Completar el recorrido calcular → guardar → recuperar → recalcular → exportar
   conforme al [criterio transversal](plan-cierre-iva.md#criterio-transversal-de-pruebas-de-cada-modelo),
   con conservación de decisiones y rechazos de entradas incoherentes. Completar
   todas las filas de la matriz del módulo aplicable. Documentar
   cualquier divergencia intencional con fundamento y caso. Ejecutar las
   pruebas Go **en el devcontainer**; el laboratorio Java conserva identidad
   de imagen y artefactos. El paquete no se declara terminado con un wrapper
   del cálculo actual ni con los seis ensayos aislados.
5. Integrar mediante el adaptador y verificar expedientes y panel por
   separado. Importar el TXT en Sede, si se ensaya, requiere comprobar antes
   que no sustituya datos de un borrador existente. La paridad local con Java
   no acredita aceptación o presentación oficial.

Fuentes de contraste: [plan BILA](plan-bila.md), [contratos de importación
IVA](investigacion/bila-contratos-iva.md), [inventario del módulo
IVA](investigacion/bila-modulos-349-iva.md) y
[comparación BILA/Sede](investigacion/bila-frente-a-sede-iva.md).
