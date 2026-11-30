# Pruebas de Kuestor

La suite local comprueba código, panel, PostgreSQL y RustFS sin credenciales fiscales ni envíos al LROE. El contrato fiscal y los recorridos de envíos del navegador se ejecutan manualmente contra el **sandbox oficial** de Bizkaia, con certificado FNMT e identidad habilitada. El 349 y la entrada de facturas recibidas tienen además recorridos locales sin conexión fiscal. Ninguna de estas ejecuciones usa la instancia de `.trabajo/`.

## IVA 303/390 y borrador oficial (R05/R06)

El núcleo del IVA se verifica con casos independientes para casillas, signos, períodos y operaciones fuera del alcance documentado en la [matriz fiscal](investigacion/r05-matriz-iva.md). Un cálculo marcado `incompleta` sigue siendo parcial aunque se puedan mostrar importes. La comparación del borrador usa los importes en céntimos del cálculo guardado al **solicitar**, preservando el valor anterior si luego cambia el LROE. Los campos oficiales ausentes quedan sin dato; no se convierten en cero.

El recorrido integrado de PostgreSQL/S3 comprueba que la intención y su autor están guardados antes de contactar con el servicio, y que el original se restaura en un árbol vacío sin red. Un fallo de persistencia impide el POST; los roles lector y colaborador no pueden accionar el servicio. Los errores B3_00014/15, los intentos perdidos y su resolución tienen pruebas de transición y conservación de hechos.

El cliente del [borrador oficial](borradores-iva.md) tiene pruebas locales con respuestas fijas para petición, GZIP, validación de identidad, errores y conservación de los originales. El recorrido aislado `panel/e2e-local/borrador-iva.spec.ts` comprueba solicitud → pendiente → recogida → comparación, porcentaje en vez de euros, recuperación documentada de una solicitud sin respuesta sin repetirla, consulta sin acciones del lector y borrado de la contraseña tras un error. Se ejecutó con `pnpm exec playwright test --config playwright.local.config.ts e2e-local/borrador-iva.spec.ts` dentro del devcontainer: **4/4 aprobados**. El build y el lint del panel también pasaron allí.

No se ha ensayado este cliente contra Bizkaia. El sandbox publicado para el LROE no acredita un sandbox para los borradores de IVA; la documentación consultada solo describe el servicio de producción, sujeto a plazo, anotaciones y límite de solicitudes. La aceptación remota de R06 requiere una instrucción del titular y un período real admisible o la confirmación de un canal de pruebas específico. Las pruebas locales no acreditan presentación del 303/390 ni paridad fiscal completa.

## Instancia vacía

El acceso de agentes por MCP (ADR 0023) tiene tres capas de pruebas. Las de `internal/plataforma/acceso/oauth_test.go` cubren el registro de clientes, la firma de su identificador, la validación de la solicitud y el canje del código con PKCE. `TestUnAgenteSeAutorizaConLaEntradaDelPanelYActuaComoEsaPersona` (`internal/plataforma/web`) recorre en SQLite y PostgreSQL metadatos, registro, autorización desde el panel, canje, `/mcp` como esa persona y la retirada; comprueba también que la sesión del agente no abre el panel, que la cookie del panel no vale como token y que una vuelta ajena se rechaza. `TestLosAgentesDeEsteEquipoEntranPorElPuenteLocal` hace lo mismo con el puente del escritorio. `panel/e2e-local/agentes.spec.ts` comprueba la pantalla de autorización, con sesión, sin ella y con un cliente que el servidor ya no reconoce.

`TestUnaInstanciaVaciaSeUsaDePrincipioAFin` (`internal/plataforma/web`) da de alta un obligado sin archivo previo, entra como titular, lee `/salud`, el inicio, el calendario, los expedientes, la cola y el índice de `datos/`, sube las tres exportaciones del LROE por `POST /ficheros/subir`, importa y lee el libro y el IVA que salen de ellas, sincronizados con la base. Es la prueba de que el producto no depende del archivo del primer titular. El panel abierto sobre un obligado sin ejercicios lo recorren, con el servidor simulado, las dos pruebas «una instancia sin ejercicios trae el primer libro…» de `panel/e2e-local/navegacion-ui01.spec.ts`: las exportaciones de la sede y el certificado.

## Alta limpia y otro ejercicio (R13/R16)

`scripts/alta-limpia.sh`, desde el anfitrión con el devcontainer en marcha, construye la imagen del repositorio y la lanza contra una base y un cubo recién creados en el PostgreSQL y el RustFS del devcontainer (las credenciales se leen del contenedor `app`). No copia datos de referencia ni llama a Hacienda. `KUESTOR_ALTA_EJERCICIO` elige el ejercicio; por defecto es 2026. Un valor que no sea un año de cuatro cifras se rechaza antes de crear recursos.

El recorrido crea un obligado sintético, un titular y un usuario de lectura por CLI; entra por `/acceso/entrar`, comprueba que no haya ejercicios ni obligaciones heredadas y configura el 303 trimestral y el 390 anual desde el año elegido. Sube tres exportaciones LROE generadas por el guion e importa. Comprueba que el índice contenga únicamente ese ejercicio, que las dos anotaciones conserven sus fechas y que el 303 del 1T tenga cuota devengada de 105,00 €, deducible de 210,00 € y resultado de −105,00 €, también en su expediente. El alta en ese ejercicio acredita que no hay saldo previo; no se acepta un cálculo marcado incompleto. El calendario conserva el 303 del 1T y el 390 anual sin períodos anteriores al alta.

También comprueba que el rol de lectura recibe 403 al importar o configurar, que cambiar la contraseña invalida la anterior y permite entrar con la nueva, que la importación deja registro y que `estructurar -check` pasa. Después elimina el contenedor y crea otro sin volumen de trabajo: vuelve a entrar y exige las mismas obligaciones, calendario, índice, fechas, cuotas y expediente desde PostgreSQL/S3, con `estructurar -check` nuevamente limpio.

Para repetir los dos ejercicios, secuencialmente y reutilizando la misma imagen:

```bash
./scripts/alta-limpia.sh
KUESTOR_ALTA_EJERCICIO=2025 KUESTOR_ALTA_IMAGEN=kuestor:alta-limpia ./scripts/alta-limpia.sh
```

Evidencia del 25/10/2026: ambos recorridos, 2025 y 2026, PASS con la misma imagen construida desde el repositorio (`sha256:a438d9af47e969296aea35363119ef5c82d45042d9f81496aa8cc11541a091a5`), antes y después de reconstruir la caché. No hicieron falta cambios en el motor fiscal. Los plazos sin calendario oficial cargado siguen siendo provisionales; el ensayo comprueba la coherencia del ejercicio y no acredita los días inhábiles de 2025 ni amplía la matriz fiscal soportada.

Al terminar borra la base y el contenedor; el cubo sintético queda en el RustFS de pruebas. `KUESTOR_ALTA_CONSERVAR=1` conserva también la base, el contenedor y las contraseñas temporales para inspeccionarlos.

## Suite local sin servicio fiscal

Desde la raíz del repositorio:

```bash
docker compose -f .devcontainer/compose.pruebas.yaml up -d --build
docker compose -f .devcontainer/compose.pruebas.yaml exec app bash -lc 'cd /workspace/panel && pnpm install --frozen-lockfile'
KUESTOR_TEST_CONTENEDOR=kuestor_pruebas-app-1 ./scripts/probar-local.sh
docker compose -f .devcontainer/compose.pruebas.yaml down --volumes
```

`kuestor_pruebas` crea una base `kuestor_test` y un RustFS separados del devcontainer habitual. `probar-local.sh` comprueba dependencias y servicios, ejecuta las pruebas Go locales, las regresiones del cargador de credenciales, los modelos del panel, lint y build. Falla si se omite una prueba local requerida; excluye expresamente el contrato remoto. `.github/workflows/pruebas.yaml` ejecuta esta suite y el recorrido local del 349 con Chromium. El workflow no recibe certificado, contraseña ni identidad fiscal. Conserva los informes JSON y logs en grupos de los registros descargables del job; no consume la cuota de artefactos de la cuenta.

Para ejecutar ese recorrido después del build, dentro del devcontainer: `cd /workspace/panel && pnpm exec playwright install chromium && pnpm test:ui`. `e2e-local/modelo349.spec.ts` usa respuestas fijas de la API del panel para verificar revisión de devengo, guardado y rechazo de una descarga por conflicto. No implementa un servidor fiscal, no calcula expectativas tributarias y no cuenta como aceptación de Hacienda; el núcleo, HTTP y contrato remoto verifican los datos por separado.

## Historias del panel

`pnpm historias:build && pnpm test:historias`, dentro del devcontainer y con Chromium instalado, compila el Storybook y abre cada historia: falla si alguna se queda cargando, muestra un error de carga o pide al servidor simulado algo que la instancia de demostración no tiene. El workflow de pruebas lo ejecuta después del recorrido local. No comprueba cifras: las respuestas son las que dio el producto cuando se capturó la instancia ([docs/historias.md](historias.md)).

## Hacienda simulada e instancia de demostración

`internal/pruebas/hacienda` simula en memoria la consulta y la presentación del LROE. Sus pruebas usan el producto como oráculo: siembran un libro, lo sincronizan con `lroeapi.SincronizarEn`, preparan altas, modificaciones y anulaciones con el código real, las envían a pruebas y al real y exigen que la verificación posterior no encuentre diferencias. `internal/pruebas/demo` monta sobre ese simulador una instancia completa y comprueba su estado final (certificado, libro, envíos en cada estado, declaraciones, borrador oficial, 349), que dos arranques dan las mismas respuestas y que nada sale a la red. Necesitan PostgreSQL y RustFS y corren con la suite local. No acreditan nada ante Batuz: para eso sigue estando el contrato con el entorno oficial de pruebas.

## Contrato y navegador contra el sandbox oficial

La [guía del contrato remoto](testing-remoto.md) describe los requisitos, las operaciones 2.2 y el tratamiento de envíos ambiguos. Tras configurar el `.env` privado y arrancar el devcontainer habitual, ejecutar desde la raíz:

```bash
./scripts/probar-lroe-remoto.sh
./scripts/probar-vertical.sh
```

El primer script ejecuta el contrato Go por HTTPS contra presentación y consulta **de pruebas**. El segundo ejecuta antes la suite local, inicia `kuestor-sandbox`, sirve el panel y ejecuta Playwright con el mismo destino oficial; usa PostgreSQL y RustFS de pruebas. El panel solo permite ensayos en el sandbox, nunca la fase real. Ambos leen el `.env` local mediante `scripts/entorno-lroe.py` y tienen una variante interna `--contenedor`. La ejecución remota requiere conectividad, certificado y obligado habilitados. No se lanza en CI.

Para reproducirlo con infraestructura aislada, levantar primero `kuestor_pruebas` como en la sección anterior e instalar Chromium en su servicio `app`. Lanzar entonces ambos scripts con `KUESTOR_TEST_CONTENEDOR=kuestor_pruebas-app-1`. El wrapper usa `kuestor_devcontainer-app-1` por defecto; en ese caso la base `kuestor_test` debe existir previamente. El `.env` de la raíz se lee desde el volumen del repositorio, sin declararlo como `env_file` de Compose.

El `.env` de la raíz está ignorado por Git y debe tener permisos `0600`: el cargador rechaza permisos más abiertos. Por petición expresa del titular contiene `KUESTOR_TEST_LROE_CONTRASENA` en texto; el cargador crea un fichero temporal `0600` para el test, no exporta la contraseña al proceso hijo y retira el fichero al terminar. No se muestra su contenido ni se guardan credenciales en GitHub. Playwright no graba trazas, vídeo ni capturas de estas pruebas, ya que las peticiones contienen la contraseña del certificado. Las peticiones XML, acuses y consultas se conservan solo en `KUESTOR_TEST_LROE_ARTEFACTOS`, un directorio privado para reconciliar resultados ambiguos.

## Alcance y límites

R02 añade pruebas de corrección de importes 2.1 desde el editor, traslado AN0/A00 entre ejercicios, anulación 2.2 y lotes con importes por registro. Las pruebas locales verifican solapes entre actuaciones, recuperación de preparaciones parciales, selección de rechazos, permisos y persistencia PostgreSQL/S3 sin caché. Los contratos remotos ejecutan las nuevas funciones de preparación contra Bizkaia y consultan/importan su resultado. Playwright prueba los formularios, los bloqueos y los resultados parciales en una instancia aislada. El ensayo de traslado detectó y corrigió una colisión de identidad al importar la misma factura anulada en origen y activa en destino; hay regresión que conserva ambas y mantiene el rechazo de duplicados dentro del mismo año.

Los manifiestos de `internal/pruebas/casos/` separan importes oficiales de identidades, fechas y decisiones sintéticas. Las peticiones generadas se validan con los XSD fijados y se contrastan con expectativas independientes. La aceptación y la consulta posterior del sandbox acreditan esos intercambios, no la corrección de una liquidación de IVA o IRPF. El panel ofrece el alta inicial 2.1 desde PDF; el alta de bienes 3.1 sigue cubierta por el contrato Go, sin flujo de panel completo.

La antigua vertical local con servidor LROE simulado se retira. Los recorridos de navegador aplicables se han escrito para el sandbox oficial: ajuste 2.1, cuota 2.2 y permiso del lector. La suite local recupera la cobertura determinista de fallos a través de las interfaces públicas, con respuestas puntuales y PostgreSQL/S3 reales; no reconstruye un servidor fiscal.

- `internal/lroeapi/resiliencia_test.go`: un ensayo con anotaciones incorrectas, aceptadas con errores o ausentes no autoriza el envío real; una respuesta perdida o un fallo al guardar el acuse/hecho no permite duplicar al releer el expediente. Las pruebas existentes cubren rechazo, parcialidad y cambio externo antes del envío.
- `internal/plataforma/web/web_vertical_test.go`: fallo de S3 o PostgreSQL después del acuse, recuperación desde el árbol, persistencia posterior y lectura con caché vacía; dos peticiones concurrentes solo presentan una vez; lector y otro obligado no pueden enviar; un original no se puede sustituir por HTTP ni tras reiniciar. El conector devuelve un acuse fijo y la consulta posterior falla deliberadamente. Estos casos prueban la recuperación y los permisos del producto, no la aceptación fiscal.
- `internal/pruebas/integracion/ingresos_test.go`: consulta, conservación, importación y cálculo del ingreso 1.1 activo en el segundo trimestre de 2022 (base 26 €, IVA 5,46 €), exclusión del ingreso anulado y repetición sin duplicados. Parte del XML oficial de consulta, que contiene dos anulados: cambia explícitamente el estado de uno solo en memoria. Es una respuesta local derivada, no una factura emitida ni aceptada por el sandbox; el fichero oficial y sus firmas no se modifican ni se presentan.
- `internal/pruebas/fiscal/periodos_test.go`: contrasta el resultado IVA 303 de 2.850 € y la cuota íntegra general previa de IRPF 2024 de 10.633,20 € con dos ejemplos resueltos independientes de Bizkaia. Sus hipótesis y límites están en [validación fiscal de períodos](investigacion/validacion-fiscal-periodo.md). Son casos distintos y no validan una declaración anual completa.

Las pruebas locales del sandbox verifican que la fase real se rechaza antes de llegar al producto sin invocar su conector fiscal. Las del cargador comprueban permisos y retirada del fichero temporal tanto si el proceso hijo termina bien como si falla.

Los fallos inducidos locales no cuentan como contratos aprobados por Hacienda; no se provocan en el servicio oficial.

Una indisponibilidad del sandbox, un envío sin respuesta o una limpieza incompleta dejan la ejecución **incompleta o fallida**, nunca aprobada. No se repite un alta ambigua sin consultar y reconciliar su clave.

## Validación realizada

El 24/10/2026 pasaron los tres contratos Go 2.1, 2.2 y bien 3.1 → factura 2.1 → ajuste contra el sandbox oficial. También pasaron los tres recorridos de navegador con `kuestor-sandbox` (3/3, 9,1 s): ajuste 2.1, cuota 2.2 y permiso del lector. Sus evidencias quedaron en directorios privados de artefactos; la ejecución final del navegador está en `tmp/lroe-oficial/navegador-PDqbwv`. Durante los ensayos se corrigió una sincronización que registraba el servicio de producción al consultar el sandbox; la ejecución final conserva el destino de pruebas y separa la deduplicación por destino. La validación completa posterior a esta corrección pasó: 307 pruebas Go locales, 158 pruebas del panel, lint, compilación y `go vet` en los paquetes afectados. Los tres contratos remotos se excluyen expresamente de esa ejecución local y tienen su ejecución oficial separada ya aprobada. La ampliación posterior añade los casos de resiliencia, persistencia y contraste fiscal descritos arriba. Ha detectado y corregido otro fallo: antes bastaba la cabecera global «Correcto» del ensayo para habilitar un envío; ahora también se exige una respuesta correcta por cada anotación, sin ausencias ni duplicados.

La revisión del conjunto también corrigió la preparación de anulaciones 2.2 desde registros no vigentes, un acuse XML ilegible tratado como éxito y un pánico al construir la cola con una fecha de presentación sin hora. Cada corrección incorpora una prueba de regresión que reprodujo el fallo.

La validación final de esta ampliación, en el Compose aislado `kuestor_pruebas`, pasó con 328 pruebas Go locales, 158 del panel y 3 del cargador Python; lint, compilación, `go vet ./cmd/... ./internal/...` y `go test -race` de LROE, web, tratamientos y sandbox también pasaron. Los tres contratos Go remotos se omiten expresamente en CI. Sus resultados oficiales y los tres recorridos de navegador constan arriba y se obtuvieron en una ejecución separada con certificado.

La ampliación siguiente añade exactamente tres casos: ajuste de importes 2.1, abono recibido 2.1 e ingreso 1.1 activo importado sin duplicación. Los dos primeros pasaron con certificado contra el sandbox oficial, incluidas consulta, importación y cálculo de su contribución al 303; el tercero pasó localmente con una respuesta explícitamente adaptada del ejemplo oficial. No detectaron nuevos errores. La suite local completa en el devcontainer pasó con **329 pruebas Go**, **158 del panel** y **3 Python**, sin omisiones locales; los cinco contratos remotos se omiten expresamente. Lint, compilación, `go vet` completo y la prueba de ingreso con `-race` también pasaron. No se repitieron los recorridos de navegador en esta ampliación, que no cambia el panel.

## Cuatro casos y preparación del 349

La ampliación posterior añade los cuatro comportamientos solicitados, con [fuentes y adaptaciones explícitas](investigacion/lroe-cuatro-casos-bizkaia.md):

| Caso | Recorrido comprobado | Resultado |
| --- | --- | --- |
| Compra intracomunitaria | Alta y consulta oficial 2.1 → importación → 303 y borrador 349 | Base 1.000 €, IVA devengado y deducible 210 €, resultado 0 €; 349 A por 1.000 €. El 390 se contrasta localmente. |
| Actividad exenta, IVA no deducible | Alta y consulta oficial 2.1 → importación → 303 | Conserva 210 € soportados, no deduce IVA; el libro conserva IRPF 1.210 €. |
| Comida con cliente, IRPF distinto de base | Alta y consulta oficial 2.1 → importación → 303 | Base 300 €, total 330 €, IRPF 165 €, IVA deducible 0 €. Comprueba conservación del campo IRPF, no una liquidación anual. |
| Anticipo y factura final | Consulta local 1.1 adaptada → importación → IVA trimestral y anual | 1T: 7.000 €/1.470 €; 2T: resto 3.000 €/630 €; anual 10.000 €/2.100 €, sin duplicar el anticipo. Las fechas y el resto son sintéticos; el anticipo y su IVA proceden del ejemplo oficial. |

La compra intracomunitaria **detectó un fallo**: Kuestor deducía 210 € como IVA interior sin añadir su IVA devengado, produciendo −210 € en lugar de 0 €. Se corrigen 303 17/18/26 y 390 40/41/63 para F1 con clave 09 exclusiva, NIF-IVA, 21 % y deducción completa. Los casos 09 fuera de ese alcance se excluyen de la deducción interior y muestran cálculo incompleto, también en el 390. Una regresión con deducción parcial y abono evita que vuelvan a entrar en 24/60.

El [349](modelo349.md) añade pruebas de agrupación sin sumar IVA a la base, devengo explícito, mensual/trimestral/bimestre, formato del operador y posiciones del TXT. La revisión encontró y cerró riesgos de clasificación interior como intracomunitaria, mezcla de claves, identidad con país separado, servicios XI, decisiones desfasadas y sobrescritura desde otra pestaña. Los contratos HTTP comprueban persistencia y bloqueos; el navegador local recorre la revisión, guardado y descarga rechazada por conflicto.

Validación del 24/10/2026: **343 pruebas Go principales (366 contando subcasos), 158 del panel, 3 Python y 1 recorrido local de navegador** aprobados. PostgreSQL/S3, lint, compilación, `go vet` completo y `-race` en núcleo fiscal, servidor e integración pasaron. Los ocho contratos remotos se excluyen de la suite local; los tres nuevos tienen ejecución oficial separada aprobada. No se presentaron modelos 303, 390 ni 349.

## VIES, ROI y detección de posibles intracomunitarias

El 24/10/2026 se amplió el 349 con consulta VIES explícita, revisión censal documentada por período y gastos con indicios comunitarios fuera de la clave 09. La suite verifica que estos últimos no suman bases ni se clasifican automáticamente; incluye servicios con deducción cero, proveedor con NIF español y país UE, identidades discrepantes, XI, facturas españolas, identificadores OSS de terceros países, anulados y gastos sin factura.

Los contratos HTTP del panel comprueban conservación de la revisión ROI por período, procedencia del perfil sin convertirlo en alta histórica, consulta del declarante a partir de la identidad activa, rechazo de operadores ajenos al libro y peticiones sin cabecera del panel, huellas desfasadas, persistencia de la evidencia VIES y separación entre no válido y no disponible. Un identificador francés ambiguo no se envía como alemán. El recorrido Playwright guarda ROI, consulta VIES con fallo temporal, muestra el NIF español efectivamente consultado para un proveedor con país IE y mantiene los gastos dudosos fuera de la clasificación A/I.

Validación: `bash scripts/probar-local.sh` pasó con **356 pruebas Go principales (389 con subcasos), 158 pruebas del panel y 3 Python**, incluyendo PostgreSQL/S3, lint y compilación. El recorrido local de navegador, `go vet ./...` y `-race` en intracomunitarias, servidor y VIES también pasaron. El nuevo contrato oficial de VIES se ejecutó por separado: tres respuestas con números ficticios documentados (válido, no válido y servicio no disponible). No se consultaron NIF de la instancia ni se enviaron declaraciones. La suite local fuerza `KUESTOR_TEST_VIES=0`; el contrato remoto vive en `internal/pruebas/remoto` y no forma parte de su aceptación local.

## Entrada de facturas recibidas (R01)

El 25/10/2026 se completó el recorrido de **Libro → Facturas recibidas**. Las pruebas comprueban conservación del PDF y borrador, importes independientes (incluido IVA deducible cero e IRPF distinto de base), revisión desfasada, duplicados por documento e identidad, exportaciones CSV antiguas sin subcapítulo, preparación idempotente, recuperación de la ficha inmutable, retirada y nueva revisión, huella alterada y permisos. La prueba HTTP con PostgreSQL/S3 recupera PDF, datos y expediente con una caché vacía. El enlace documental se prueba con dos proveedores que tienen el mismo número, y excluye las preparaciones retiradas.

El recorrido local `e2e-local/recibidas.spec.ts` usa respuestas de la API del panel y comprueba que un conflicto de revisión no pierde los importes escritos ni permite preparar la revisión pendiente. No simula Hacienda. Se ejecuta en CI junto al recorrido del 349.

El recorrido oficial añadido a `e2e/lroe-vertical.spec.ts` sube un PDF sintético con los importes del caso KA-01716 adaptado (1.000 € de base, 210 € de IVA, 1.210 € de total), guarda y reabre la revisión, prepara el alta y la ensaya con certificado. Comprueba aceptación y verificación por consulta, sincroniza el libro del sandbox y reinicia la caché antes de comprobar el PDF original y su enlace a una única anotación. La fecha, serie y número son de prueba; el PDF no es un documento oficial proporcionado por Hacienda.

Validación: **373 pruebas Go principales (406 con subcasos), 162 del panel, 3 Python y 2 recorridos locales de navegador**, con PostgreSQL/S3, lint, build y `go vet`. La comprobación `-race` de LROE, servidor, web y estructurador también pasó. Los tres recorridos oficiales existentes pasaron; el nuevo pasó en su ejecución final en 4,0 s, con evidencia privada en `tmp/lroe-oficial/navegador-b7XYFY`. No se enviaron datos a producción ni declaraciones tributarias.

La revisión y las pruebas detectaron y corrigieron bloqueos entre copias del mismo PDF, omisiones al buscar duplicados en CSV antiguos, pérdida del borrador tras retirar una preparación, asociación documental de expedientes retirados y etiquetas inaccesibles del formulario. Dos intentos iniciales del nuevo navegador se detuvieron en esas etiquetas, antes de enviar su factura al sandbox. El ensayo final sí completó el envío oficial.

Para ejecutar solo ese recorrido remoto, conservando los mismos requisitos y aislamiento: `KUESTOR_E2E_FILTRO='incorpora un PDF' ./scripts/probar-vertical.sh`. Sin filtro se ejecutan los cuatro recorridos; el script mantiene la suite local previa.

## Corrección de fechas en facturas recibidas

El recorrido oficial de ajustes 2.1 comprueba también una corrección de recepción y operación del 2T al 1T. La factura sintética conserva los importes del caso KA-01716 adaptado y usa fechas del año anterior completo: expedición el 15 de enero y recepción/operación inicialmente el 15 de abril. El panel guarda ambas fechas corregidas al 15 de enero con motivo, recupera el ajuste tras recargar, prepara y ensaya la modificación y consulta el resultado oficial.

La prueba exige una sola anotación, identidad e importes intactos, fechas corregidas en la consulta, 210 € más deducibles en el 1T y 210 € menos en el 2T, totales anuales iguales y estado aplicado después de reconstruir la caché. También conserva la comprobación anterior del cambio de concepto de gasto. No modifica declaraciones presentadas ni datos de la instancia personal.

La validación local de esta ampliación pasó con **379 pruebas Go principales (422 con subcasos), 166 del panel, 3 Python y 2 recorridos locales de navegador**, además de lint, compilación, `go vet` y comprobaciones `-race`. Cubre validación de fechas y motivo, conservación de identidad e importes, persistencia y ciclo de ajuste pendiente a aplicado.

Validación del 25/10/2026: el recorrido de fechas pasó en 6,3 s, con evidencia privada en `tmp/lroe-oficial/navegador-BZKG0q`. Los otros tres recorridos oficiales pasaron en la ejecución anterior, `tmp/lroe-oficial/navegador-CI07AG`. En esa primera ejecución la modificación ya había sido aceptada y verificada; falló una aserción del test que esperaba `fecha_iva` explícita cuando coincide con la fecha de expedición y el contrato la omite. La aserción corregida comprueba la fecha efectiva y las dos fechas originales consultadas. No hubo envíos a producción. Filtro del recorrido: `KUESTOR_E2E_FILTRO='corrige fechas' ./scripts/probar-vertical.sh`.

## Envíos con resultado incierto (R03)

El titular puede consultar desde el panel un expediente sin respuesta. Las pruebas locales cubren comparación exacta, datos ausentes o distintos, estados incorrectos, páginas incompletas/duplicadas, entorno e identidad incorrectos, huellas alteradas e historial de consultas. Incluyen altas/modificaciones 2.1 y altas/modificaciones/anulaciones 2.2; la conciliación 3.1 reutiliza el comparador de altas existente. La ausencia de una anotación no acredita su anulación.

La integración HTTP con PostgreSQL y S3 induce una respuesta perdida, falla al guardar la primera consulta, vuelve a consultar y reconstruye la caché. Conserva las dos consultas, sus XML y el intento original sin acuse; acredita una sola llamada de presentación y bloquea el reenvío después del reinicio. Lector y colaborador no pueden conciliar. El recorrido local del navegador muestra error temporal, diferencias, confirmación e historial sin ofrecer un nuevo envío.

Validación del 25/10/2026: **394 pruebas Go principales (467 con subcasos), 166 del panel, 3 Python y 3 recorridos locales de navegador**, con PostgreSQL/S3, lint, compilación y `go vet ./...`. También pasó `-race` en LROE, núcleo LROE, servidor y web. El nuevo [contrato oficial](testing-remoto.md#recuperación-de-un-envío-sin-acuse-r03) pasó por separado en 2,02 s: alta 2.1 real de sandbox, pérdida de acuse simulada y dos consultas oficiales, sin reenvío. No se hicieron llamadas a producción.

La prueba de consulta parcial detectó durante el desarrollo una confirmación indebida con paginación incompleta; se corrigió validando cabeceras, número de páginas y total de registros antes de conservar una conciliación. `confirmado_por_consulta` acredita coincidencia con el libro consultado; no reconstruye un acuse ni identifica qué presentación produjo ese estado.

La revisión final añadió una regresión con dos subcasos (2.1 y 3.1): una respuesta que declara no tener registros pero contiene anotaciones no puede confirmar el envío. Ambos reprodujeron el fallo y pasan con la corrección; después se repitieron el paquete LROE completo y las pruebas de conciliación con `-race`.

## Anulación individual de facturas recibidas 2.1 (R02)

La preparación parte de una anotación vigente del libro y conserva motivo, identidad y huella de la revisión. Las pruebas cubren origen desfasado, anotación anulada, consulta de otro obligado, doble preparación y recuperación de una preparación interrumpida sin sustituir originales. La verificación y la conciliación exigen estado Anulado explícito y rechazan una consulta con claves duplicadas. El envío real mantiene su consulta previa para impedir anular una factura que haya cambiado desde la preparación.

El contrato HTTP verifica que preparar no conecta con Hacienda y que la semilla nunca se envía al real. La integración con PostgreSQL/S3 prepara, reinicia con caché vacía y recupera ambos expedientes, petición XML, motivo y PDF original, con acceso aislado por obligado y lector sin permiso de preparación. El recorrido local del panel comprueba conflicto 409 con motivo conservado, revisión actualizada, preparación sin envío y acceso a los expedientes.

Validación del 25/10/2026: suite completa con **405 pruebas Go principales (480 con subcasos), 166 del panel, 3 Python y 4 recorridos locales de navegador**, PostgreSQL/S3, lint, compilación y `go vet`. El contrato oficial `TestContratoRemotoAnulacion21` pasó por separado en 5,00 s: alta sintética, anulación AN0 aceptada, consulta e importación Anulado, IVA deducible del caso de 210 € a 0 € y originales intactos. [Fuentes y evidencia](investigacion/anulacion-facturas-recibidas.md). No se enviaron datos a producción.

La revisión detectó y corrigió el bloqueo al reintentar después de crear solo la semilla y la posible verificación falsa al colapsar filas duplicadas de una consulta. Ambos tienen regresiones.

Tras las correcciones finales pasaron las diez pruebas directas de anulación, los paquetes LROE completos con `-race`, y las comprobaciones de concurrencia de servidor y web. Se repitieron `go vet`, compilación y el recorrido del panel después de añadir los enlaces directos a ambos expedientes.

## Modificación 2.2 desde el registro consultado (R02)

Se modifica únicamente el importe IRPF de una anotación vigente del 2.2. Las pruebas comprueban que M00 conserva identidad y XML opcional, exige motivo y huella vigente, rechaza importes inválidos o sin cambio, prepara sin conectar con Hacienda y conserva semilla y modificación tras reconstruir la caché desde PostgreSQL/S3. El lector no prepara y otro obligado no accede a los expedientes.

El panel conserva importe y motivo tras un conflicto, muestra la revisión actualizada y enlaza ambos expedientes. Los nuevos expedientes 2.2 copiados del libro requieren ensayo correcto y verificado; el índice expone este requisito para que el panel coincida con el servidor. Los expedientes 2.2 históricos sin base de consulta conservan su flujo anterior.

Suite completa del 25/10/2026: **416 pruebas Go principales (493 con subcasos), 167 del panel y 3 Python**, PostgreSQL/S3, lint y compilación aprobados. Los cinco recorridos locales de navegador pasaron después de actualizar la aserción del motivo de anulación a la etiqueta compartida «Motivo». También pasaron `go vet` y `-race` en núcleo LROE, motor, servidor y web. Tras las correcciones de revisión se repitieron todas las pruebas Go sin omisiones locales, `go vet`, compilación y los cinco recorridos del panel.

El [nuevo contrato oficial](testing-remoto.md#modificación-individual-de-un-gasto-sin-factura-22) pasó por separado en 5,84 s. Consulta e importación mantienen una sola anotación de la misma clave, con importe 371,52 € y sin IVA; la petición y el acuse del alta permanecen intactos. No se modificaron datos de producción.

La revisión cerró tres riesgos con regresiones: consultas incompletas o ajenas que podían superar el control previo, habilitación del botón real antes de la verificación requerida y bloqueo de una segunda corrección tras resolver la primera. Se prueban también recuperación de preparación parcial, identidad y campos opcionales intactos e importes numéricamente iguales aunque difiera su escritura.

## Bienes: cierre R04

El ciclo del capítulo 3 se prueba en las interfaces públicas del núcleo, preparación/revisión del motor, HTTP, PostgreSQL/S3 y navegador aislado. Se comprueban conservación de opcionales, identidad y huellas, dependencia de un alta del mismo ejercicio, separación entre ejercicios, bloqueo de actuaciones relacionadas, preflight con consultas nuevas y recuperación de una preparación parcial sin duplicar originales. Las reglas de IVA se contrastan con importes con signo en 303 28/30 y 390 65/66, excluyendo anulados y aceptados con errores y distinguiendo el período de baja del cierre anual.

La suite final de R04 pasó con **463 pruebas Go principales (556 contando subcasos)**, sin omisiones locales, **168 pruebas de modelos del panel**, **9 recorridos de navegador**, lint, compilación, `go vet`, tres pruebas Python y `-race` en motor/núcleo fiscal. Los contratos oficiales se ejecutan aparte: [investigación y resultados R04](investigacion/r04-bienes-ciclo.md). La prueba de persistencia conserva el expediente y el motivo tras recrear la caché, sin iniciar envíos.

Los ensayos y la revisión encontraron tres huecos de producto: las regularizaciones no alimentaban sus casillas del IVA y una consulta que solo cambiaba campos opcionales del bien podía descartarse como idéntica; además, la importación podía colapsar altas del mismo bien de ejercicios distintos y perder su estado o amortización anual. También confirmaron que la continuidad anual requiere incorporar el alta 3.1 al nuevo ejercicio; no se permite usar directamente un alta de otro año como padre de la regularización.


## Expediente de declaración R09

Las pruebas conservan una versión aceptada, el documento preparado y cada hecho posterior sin sustituir los originales. El recorrido HTTP usa un PDF sintético válido que pasa por `pdftotext`: preparación → carga de justificante con declaración anexa → contraste de ambos papeles con el mismo PDF. Otro NIF, período o importe queda pendiente; un campo ausente no se convierte en cero. También se prueban el total 349 con notación española, registros contradictorios y límites/cancelación del extractor.

La persistencia usa PostgreSQL y RustFS reales del devcontainer, con datos sintéticos: roles de lectura, colaborador y titular; PDF, versiones y hechos idénticos tras rematerializar; bloqueo de inyección por la subida genérica a rutas del expediente. Las correcciones mantienen la presentación anterior hasta verificar la nueva y aportar la resolución cuando se exige; los pagos históricos siguen registrándose tras la sustitución. Un PDF alterado o una segunda presentación efectiva sin vínculo se rechazan sin corromper el expediente. Calendario y listado leen la presentación efectiva; en un intento discrepante muestran la cifra observada del documento.

Validación local: 643 casos Go contando subcasos, sin omisiones locales, `go vet`, compilación, 168 pruebas del panel, lint y 16 recorridos de navegador aislado (tres de R09). Tres pruebas Python y `-race` en almacenamiento, núcleo, extracción y servidor. Los contratos remotos LROE/VIES se excluyen expresamente: R09 no inicia presentaciones fiscales ni valida la importación del TXT en BILA/Sede.

## Worker de GitHub Actions

El workflow `Pruebas de Kuestor` corre en el runner propio `herschel-runners` de Zetesis-Labs; un PR abierto desde un fork no lo ejecuta. Resuelve Docker Compose en el runner y, si falta, descarga la versión fijada en el workflow. Cada ejecución usa un proyecto Compose distinto; al terminar retira sus contenedores y volúmenes y devuelve al runner la propiedad del workspace. Los servicios y las pruebas siguen ejecutándose en el devcontainer aislado, sin credenciales fiscales.

## Perfil y calendario (R10)

Las pruebas locales del bloque usan núcleo puro, HTTP y PostgreSQL/RustFS, más navegador aislado. Cubren conservación de campos heredados y configuración inicial, rechazo de ediciones desfasadas, permisos, historial alterado, sincronización de originales antes de la referencia vigente y recuperación tras fallo de almacenamiento. El guardado se contrasta con los lectores del calendario, ROI 349 y cálculo; los errores de recálculo no producen un éxito ficticio. La agenda comprueba transiciones mensual/trimestral/truncada, solapes futuros, calendarios aportados y plazos especiales. Los fixtures de navegador comprueban el contrato exacto del POST y la navegación entre períodos del mismo año. No requieren certificado ni llaman a servicios fiscales.

## Navegación por tareas (UI-01)

Las pruebas de rutas conservan ejercicio y elemento al redirigir los enlaces anteriores de perfil, antecedentes y documentos. El navegador aislado recorre las seis entradas principales, comprueba menú móvil y teclado, vuelta entre secciones, búsqueda del libro conservada y períodos seleccionados de 349 e IVA. También comprueba que un documento abierto desde el buscador aparece aunque lo excluyan los filtros conservados. Los formularios de configuración mantienen sus pruebas de guardado, permisos y conflictos desde el acceso directo nuevo.

Se reprodujeron antes de corregirlos la pérdida del filtro del libro, la pérdida de los períodos seleccionados, el menú que no cerraba con Escape y el documento enlazado oculto. Las capturas de aceptación técnica se inspeccionaron a 1440×1000 y 390×844 con datos sintéticos. Estas comprobaciones no llaman a Hacienda ni sustituyen la aceptación del titular sobre la claridad de la interfaz.

Validación final UI-01 en devcontainer: **172 pruebas del panel y 28 recorridos locales de navegador**, lint y compilación correctos.

## Comparación y revisiones comprensibles (UI-02)

El contraste prueba la diferencia entre cero explícito y ausencia de importe, la gravedad del desglose informativo por modelo (incluidas casillas con el mismo número y distinto significado en 303/390), el resultado pendiente, y la conservación de códigos, claves y huellas. La cola recibe impacto y familia fiscal solo cuando están acreditados. Los expedientes no llaman diferencia numérica a una comparación sin dato.

El panel prueba la separación entre igualdad del resultado, diferencias de casillas y datos pendientes; un aviso sin importe no hace incompleto un cálculo por sí solo. Aceptar no altera cifras. La agrupación exige misma familia/modelo/período/código/impacto, conserva acciones individuales y no mezcla casos sin vínculo. El resumen anual del 390 muestra el importe anual, distinto del 4T. Navegador: apertura del detalle, cifras negativas neutras, estados desconocidos/incompletos y tratamiento de una casilla dentro del grupo, con errores conservados.

Validación en devcontainer: suite Go completa con PostgreSQL/S3, `go vet`, compilación; **184 pruebas del panel y 31 recorridos de navegador**, lint y build. Tras añadir la familia explícita se repitieron los paquetes Go afectados y la compilación. Capturas sintéticas de Inicio, IVA y Revisiones inspeccionadas en escritorio y móvil. La prueba visual no llama al servidor personal ni a Hacienda.


## Fichas de facturas e impuestos (UI-03 y UI-04)

La ficha de factura prueba búsqueda en un ejercicio distinto al de expedición, identidad separada de anotación y factura 2.1, consulta unívoca, PDF y edición persistente al cambiar pestaña, guardado local y preparación con una sola factura preseleccionada. Los estados del historial distinguen ensayo, retirada, falta de respuesta, aceptación con errores y comprobación por registro. Una recarga fallida tras guardar retira el editor obsoleto; el PDF permanece accesible. Las revisiones se cargan al abrir su pestaña.

La ficha del impuesto prueba cifras actuales separadas de versiones conservadas, preferencia por la versión vigente frente a una corrección pendiente más reciente, persistencia de selección y fichero al cambiar apartado, resultado anual 390 distinto del trimestral, 349 mensual, documentos legados y anteriores del período sin mezclarlos con otro, y modelos sin cálculo integrado que no consultan el motor de IVA. La comprobación móvil mide que las pestañas no se superponen al contenido.

Validación final en devcontainer: **191 pruebas del panel y 41 recorridos de navegador**, lint y compilación. Después del último ajuste de disposición móvil se repitieron los 7 recorridos de fichas de impuestos. Capturas sintéticas inspeccionadas en escritorio y móvil; el panel local se publica como copia congelada del build probado. UI-03/UI-04 no cambian el motor fiscal ni realizan envíos externos. La aceptación global del titular permanece en UI-05.

El primer CI de UI-03/UI-04 detectó una carrera en la medición móvil: las fuentes terminaban de cargar entre dos lecturas de geometría. Se reprodujo sin capturas (2 fallos de 3 ejecuciones) y se corrigió esperando las fuentes y midiendo ambos elementos en el mismo frame, sin tolerancias ni retirar la comprobación. Cinco ejecuciones consecutivas del recorrido pasan tras el ajuste.

### Integración completa del 349/2026

La suite local también recorre operaciones adicionales, rectificaciones y sustitutivas; guarda versiones con TXT/JSON/.349/PDF y contrasta documentos a través del lector PDF real. Los importes publicados por Bizkaia y los campos sintéticos añadidos están identificados en [R08: ejemplos oficiales](investigacion/r08-ejemplos349.md). La prueba PostgreSQL/S3 vacía la caché, recupera todos los originales y comprueba permisos y aislamiento. Se cubren cambios sin guardar, decisiones heredadas, fuentes ausentes, diferencias de un céntimo y estabilidad de huellas frente al orden de avisos o disponibilidad técnica del PDF. El navegador usa fixtures HTTP y el laboratorio Java sigue siendo una comprobación separada de reglas/formatos. No se llama al servicio fiscal en la suite local.

El devcontainer incorpora la plantilla oficial fijada del borrador; debe reconstruirse al incorporar esta ampliación. La prueba de PDF exige ese recurso y `pdftotext`, no omite silenciosamente esa cobertura.

## Bibliotecas IVA y oráculo BILA

`modelos/modelo303` y `modelos/modelo390` prueban cálculo, TXT de Sede y
XML/ZIP individual y colectivo fuera del producto. Sus fixtures incluyen los
ejemplos públicos de Sede de 2022 y adaptaciones explícitas al ejercicio del
JAR. El [laboratorio](../scripts/bila/README-iva.md) ejecuta el Java original
con declaraciones persistidas y contrasta el ZIP completo, sin copiar su
payload a la salida Go. Fechas, horas y sello son entradas explícitas.

Los jobs `BILA · 303` y `BILA · 390` descargan el catálogo y módulo vigentes,
comparan el corpus Java de cálculos y los XML/ZIP con Go. Fallan si cambia
el original; no actualizan automáticamente los esperados ni usan artifacts
de Actions. La evidencia de versión y hashes se conserva en los logs.

El job `BILA · 110/2026` ejecuta el laboratorio del 110 y después
`go test -tags laboratorio` de `modelos/modelo110` y
`modelos/internal/impresioniva` con los resultados recién generados
(`KUESTOR_LAB110_RESULTADOS`). Los tests de esa etiqueta necesitan la plantilla
oficial y los PDF del módulo, que no están en el repositorio, y fallan si les
falta algo; la suite local no los compila, así que no hay omisiones que
excluir.

El job `Catálogo BILA` (`bila-catalogo.yaml`) comprueba el día 1 de cada mes
que el catálogo oficial sigue asignando a cada modelo y ejercicio contrastado
el mismo paquete, versión y MD5 y que no ha publicado un ejercicio posterior;
si cambia algo, falla, avisa al Alertmanager central y abre o comenta un issue
`bila-catalogo` ([detalle](../scripts/bila/README.md#vigilancia-del-catálogo)).

La [matriz](plan-paquetes-iva.md) delimita la cobertura: estos contrastes no
acreditan equivalencia integral, integración con el motor antiguo ni
aceptación de Sede. Los contratos remotos permanecen separados.

## Detector de carreras y `modelos/` (26/10/2026)

`go test -race` activa `checkptr`, y el zlib transpilado de `modernc.org/libz` que usa `modelos/internal/deflatebila` para reproducir el DEFLATE de Java lo hace abortar con `checkptr: pointer arithmetic result points to invalid allocation` en todo paquete que importe `modelos/` (desde el 349 del 26/10/2026 eso incluye `internal/servidor`). Reservar el flujo con `libc.Xcalloc` no lo evita: la aritmética está dentro de `libz`. Por eso `scripts/probar-local.sh` ejecuta el detector con `-gcflags=all=-d=checkptr=0` sobre `internal/nucleo/...` e `internal/expedientedeclaracion/...`, además de `gofmt -l` y `go vet` sobre todo el árbol; cualquier otra pasada con `-race` necesita ese mismo flag.
