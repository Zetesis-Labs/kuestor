# Suite vertical de Kuestor basada en casos oficiales

Investigación del 24/10/2026, anterior a la implementación; no es un ADR. La propuesta de vertical local con LROE simulado se retiró al optar por el sandbox oficial. Los tres contratos Go 2.1, 2.2 y 3.1 → 2.1 y los tres recorridos de navegador aplicables pasaron allí. El alcance y la ejecución actuales constan en la [guía de pruebas](../testing.md). Esta investigación complementa el [inventario de fuentes oficiales](lroe-fuentes-oficiales-pruebas.md) y conserva las alternativas consideradas.

## Recomendación

Usar casos resueltos de Hacienda como referencia independiente de los resultados. Reproducir cada operación desde el panel hasta la consulta posterior del LROE, la persistencia y la reconstrucción de la instancia. Mantener el resultado esperado separado del código que calcula el resultado de Kuestor.

Hay ejemplos oficiales por actividad y pequeños recorridos que enlazan varias operaciones. No se ha localizado un único dataset descargable de un obligado y ejercicio completo, con documentos, anotaciones y liquidaciones resueltas. La [colección DFB por actividades](https://dfb.microsoftcrmportals.com/es-ES/ogasuna/batuz/informacionporactividades/) y su [itinerario de profesional con IVA](https://dfb.microsoftcrmportals.com/es-ES/ARTICULO/?CODE=KA-01699) son el punto de partida más cercano. Unir varios ejemplos sería una elaboración de Kuestor, con procedencia explícita para cada parte.

## Casos candidatos

| Caso oficial | Datos y recorrido publicados | Aplicación propuesta |
| --- | --- | --- |
| [Material de oficina, KA-01716](https://dfb.microsoftcrmportals.com/es-ES/Articulo/?Code=KA-01716) | Base 1.000 €, IVA soportado 210 €, total 1.210 €, expedición y recepción el 28 de febrero; explica la anotación del gasto. | Primera vertical 2.1: captura, XML, envío, consulta y visualización. Fijar expresamente régimen y deducibilidad; no deducir la cuota deducible solo del IVA soportado. |
| [Mobiliario de oficina, KA-01732](https://dfb.microsoftcrmportals.com/es-ES/Articulo/?Code=KA-01732) | Compra de 3.000 € más IVA del 21 %, alta previa del bien, factura vinculada y tratamiento posterior de amortización según régimen IRPF. | Caso con dependencias 3.1 → 2.1; ampliación posterior a amortización en régimen normal. |
| [Factura profesional con retención, KA-01681](https://dfb.microsoftcrmportals.com/es-ES/ARTICULO/?CODE=KA-01681) | Arquitecto: base 19.000 €, IVA 21 %, retención 15 %. | Lectura de ingresos, desglose y enlace al documento. Kuestor no emite TicketBAI: la anotación de ingreso entra como fuente externa de prueba. |

El mobiliario es especialmente útil por conectar capítulos. Antes de convertir su amortización en un resultado fijo hay una discrepancia que resolver: la página publica 298,35 € a partir de `(3.000 × 242 / 365) × 15 %`; redondear normalmente esa expresión a céntimos da 298,36 €. Además, el ejemplo usa fechas de 2024 y divisor 365. Conservar el valor publicado y registrar la duda, sin ajustar el código para reproducirlo ni sustituir silenciosamente la fuente. Esta observación es una comprobación aritmética, no un dictamen sobre el criterio fiscal aplicable.

Para gastos sin factura, el inventario complementario identifica el caso 9 del manual oficial (cuota de autónomos). Sus fechas y actividad no deben mezclarse automáticamente con los anteriores. Si se compone un trimestre ficticio, el manifiesto debe explicar las adaptaciones y los totales serán resultados derivados revisados, no una liquidación publicada por Hacienda.

## Qué existe en el repositorio

Inspección estática, sin ejecutar las suites en esta investigación:

| Evidencia local | Cobertura existente y límite |
| --- | --- |
| `internal/nucleo/lroe/*_test.go` y `esquemas/` | Escritura y lectura XML, validaciones y fixtures. Algunos tests se saltan si no existe `xmllint`. |
| `internal/lroeapi/envios_test.go`, `gastos_test.go`, `ajustes_test.go` | Ensayo previo, igualdad de petición, verificación, cambios externos, retiro, persistencia de intentos y envío sin respuesta. Sustituyen el envío por funciones de prueba. |
| `internal/servidor/lroe_escritura_test.go`, `lroe_gastos_test.go` | Peticiones HTTP al handler y transiciones del expediente; conectores y partes de regeneración/importación sustituidos. No ejecutan un navegador. |
| `internal/plataforma/web/web_test.go:TestFlujoCompleto` | Sesión, permisos, ficheros, PostgreSQL, S3 y materialización. Sustituye la regeneración y no encadena el ciclo fiscal LROE. Se salta sin variables `KUESTOR_TEST_*`. |
| `panel/src/lib/*.test.ts`, `panel/package.json` | Vitest sobre modelos y utilidades del panel. No se encontró configuración de automatización de navegador ni directorio `.github`. |

Es una base aprovechable, pero la existencia de estas piezas no demuestra el recorrido completo ni que todas las integraciones se ejecuten en una validación habitual.

## El recorrido que debe demostrar la suite

1. Crear instancia y obligado ficticios aislados, con usuario titular y usuario de lectura; entrar desde un navegador.
2. Introducir la operación oficial por las funciones disponibles del producto y adjuntar un documento de prueba si el flujo lo requiere. Un PDF reconstruido por nosotros se identifica como sintético.
3. Preparar el expediente y validar el XML con los XSD fijados. Comparar campos e importes con una expectativa revisada que cite la fuente.
4. Ensayar/presentar en el destino del escenario; comprobar tanto el resultado global como el de cada anotación.
5. Consultar el mismo destino y verificar la anotación efectiva, incluido estado, identidad, fechas, céntimos y referencia del bien cuando corresponda.
6. Ejecutar importación y regeneración reales; comprobar en el panel el estado del expediente, los ajustes aplicados y los importes del período.
7. Reiniciar con un árbol de trabajo nuevo y el mismo PostgreSQL/S3. Comprobar que petición, respuestas, verificaciones y documentos siguen disponibles con la misma huella, y que no se produce otro envío.

Para modificación o anulación, partir de un alta conocida y verificar el resultado de cada transición. Esos pasos añadidos son escenarios nuestros basados en el contrato oficial. Si un paso aún no existe en el panel, registrarlo como hueco de producto: una llamada directa a una función no cuenta como prueba de ese recorrido en navegador.

## Dos ejecuciones complementarias

**Vertical local obligatoria:** navegador y servidor Kuestor con PostgreSQL, S3, regeneración y transporte HTTP reales; un servidor fiscal local controlado responde con fixtures. Debe comprobar GZIP, cabeceras y XML, mantener el estado mínimo de altas/cambios/anulaciones y devolver consultas coherentes. Las respuestas para casos felices proceden de ejemplos oficiales o capturas identificadas del sandbox. Los fallos inducidos se marcan como sintéticos. No copiar las reglas fiscales de Kuestor al simulador: la expectativa independiente es lo que permite detectar errores compartidos.

**Contrato remoto con el sandbox oficial:** repetir un conjunto reducido con certificado e interesado habilitados, usando presentación y consulta de pruebas. Probar autenticación, aceptación y lectura posterior. Identificadores únicos por ejecución, registro de claves creadas y limpieza mediante operaciones admitidas, sin asumir que se puede vaciar el libro. Una indisponibilidad del servicio se informa como ejecución incompleta; nunca como un caso aprobado. No se ha comprobado una política de reinicio o retención del sandbox.

La aceptación del XML y la coincidencia de la consulta no acreditan por sí solas la corrección de una liquidación de IVA/IRPF. Para esas salidas hacen falta ejemplos fiscales resueltos del ejercicio y régimen correspondiente. No se ha acreditado aquí que el sandbox LROE ofrezca también borradores fiscales de prueba.

## Adaptación necesaria en Kuestor

Actualmente `lroeapi.Conectar` consulta producción. `serveLroeSend` elige pruebas con un booleano, verifica allí y retorna; el recorrido posterior de sincronización/importación se ejecuta en la rama del envío real (`internal/servidor/lroe_escritura.go`). `internal/plataforma/web` construye el handler heredado sin exponer la configuración privada `lroeConfig` usada por los tests.

Propuesta de diseño: una configuración de destino que agrupe presentación y consulta, conectada desde la composición de la instancia hasta el transporte. Reutilizar los puntos de sustitución existentes en vez de añadir mocks en cada capa. Diferenciar destino fiscal y fase del expediente: no cambiar simplemente la URL de la rama «real» para que un resultado de sandbox quede etiquetado como presentación real. La vertical local podrá recorrer ambas fases mediante destinos simulados separados; la remota necesitará sincronizar los datos de pruebas en su instancia aislada.

Toda ejecución automática debe quedar limitada a destinos locales o al sandbox, con comprobación del destino efectivo y sin credenciales de producción. Esto hace verificable que el escenario no puede modificar un libro real. Mantener los invariantes del [ADR 0009](../adr/0009-expediente-de-envio-como-hechos-que-no-se-modifican.md) y el alcance de [ADR 0010](../adr/0010-solo-el-lroe-y-de-holded-solo-el-pdf-emitido.md).

## Fallos prioritarios y cierre

Además del caso correcto: respuesta parcial; aceptación con errores; rechazo; caída después de registrar la anotación y antes de recibir respuesta; fallo de consulta posterior; caída de S3/BD al conservar el expediente; doble clic y reinicio; modificación externa entre ensayo y envío; lector intentando presentar; cruce de datos entre obligados.

El criterio de éxito es observable: una anotación como máximo cuando corresponde, ninguna aceptación inferida de HTTP 200, discrepancias visibles, originales intactos y estado reconstruible. En el trabajo de integración obligatorio, la ausencia de BD/S3/`xmllint` debe fallar al preparar el entorno, evitando que una suite verde oculte saltos.

Implementar primero un caso 2.1 trazable, después la dependencia bien → factura y el 2.2, y finalmente combinarlos en una actividad ficticia coherente. Cada caso declara fuente y versión, datos de entrada, transformaciones, resultados oficiales, resultados derivados, capturas del sandbox y requisitos de ejecución. Mantener escenarios independientes para que un fallo temprano no oculte el resto.

Al redactar esta investigación no se había implementado código, ejecutado pruebas, enviado operaciones fiscales ni solicitado identidades. El estado posterior de la suite consta en la [guía de pruebas](../testing.md). La eventual solicitud a DFB debería preguntar por identidad de pruebas y, por separado, por un caso integral resuelto de LROE-140 con libro e informes esperados.
