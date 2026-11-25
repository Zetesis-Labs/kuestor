# Contrato remoto del LROE 140

`scripts/probar-lroe-remoto.sh` ejecuta el contrato Go contra los endpoints **de pruebas** de Bizkaia; `scripts/probar-vertical.sh` añade el recorrido del panel con `kuestor-sandbox` y Playwright. Ninguno cambia la URL a producción. Sin requisitos completos, los scripts deben fallar antes de presentar. Una ejecución omitida o incompleta no acredita el contrato.

## Identidad y configuración privada

Se necesita certificado FNMT válido para el sandbox LROE 140 y un obligado de pruebas habilitado para ese certificado. El contrato Go admite la identidad habilitada para representación; el entorno actual del navegador exige que el NIF del certificado coincida con el del obligado. El certificado se indica mediante una ruta visible dentro del devcontainer; si está en `tmp/` del árbol de trabajo, esa ruta permanece ignorada por Git.

El `.env` de la raíz del repositorio está ignorado por Git y debe tener permisos `0600`. Contiene estas variables para las ejecuciones manuales:

| Variable | Uso |
| --- | --- |
| `KUESTOR_TEST_LROE_REMOTO` | `1` para habilitar explícitamente el sandbox oficial. |
| `KUESTOR_TEST_LROE_CERTIFICADO` | Ruta al PKCS#12 dentro del contenedor, por ejemplo `/workspace/tmp/acceso-lroe/certificado.p12`. |
| `KUESTOR_TEST_LROE_CONTRASENA` | Contraseña del certificado. Se guarda en este `.env` local por petición expresa del titular. |
| `KUESTOR_TEST_LROE_NIF` | NIF del obligado habilitado. |
| `KUESTOR_TEST_LROE_NOMBRE` | Nombre del obligado. |
| `KUESTOR_TEST_LROE_APELLIDO1` | Primer apellido. |
| `KUESTOR_TEST_LROE_APELLIDO2` | Segundo apellido. |
| `KUESTOR_TEST_LROE_ARTEFACTOS` | Directorio privado y persistente para una carpeta por ejecución. |

`scripts/entorno-lroe.py` rechaza un `.env` con permisos más abiertos que `0600`, lo carga sin mostrar la contraseña y genera un fichero temporal `0600` para el test, que retira al terminar. La contraseña no se exporta al proceso hijo. No se versionan el `.env`, el PKCS#12 ni los artefactos. Tampoco se trasladan a secretos de GitHub: el workflow de PR y `main` solo ejecuta la suite local. Los caminos de certificado y artefactos se interpretan dentro del contenedor.

Tras arrancar el devcontainer habitual y disponer de salida HTTPS a los dominios oficiales de pruebas:

```bash
./scripts/probar-lroe-remoto.sh
./scripts/probar-vertical.sh
```

Los scripts host no necesitan argumentos. `--contenedor` es una variante interna usada por el cargador. Las pruebas de navegador desactivan trazas, vídeo y capturas para que una contraseña enviada desde el panel no quede en ficheros de diagnóstico.

El wrapper usa `kuestor_devcontainer-app-1` por defecto, siempre con una base `kuestor_test` ya creada. Para una infraestructura aislada y reproducible, levantar `.devcontainer/compose.pruebas.yaml`, instalar Chromium en su servicio `app` y ejecutar los scripts con `KUESTOR_TEST_CONTENEDOR=kuestor_pruebas-app-1`. El `.env` permanece en la raíz montada, sin pasarse como `env_file` de Compose.

## Operaciones y recuperación

El contrato 2.2 usa una cuota sin factura de 371,51 €, epígrafe 164500, concepto 64201, una fecha del último día del mes anterior y una línea aleatoria. Antes de darla de alta comprueba que la clave no esté ocupada. Después consulta, modifica a 371,52 €, consulta de nuevo, anula y confirma `Anulado`. Comprueba el estado global y el de cada anotación. Si falla tras un alta aceptada, intenta anularla y conserva la evidencia. La limpieza no equivale a vaciar el libro.

Si una presentación queda sin respuesta, **puede haber sido anotada**. El test debe informar NIF, ejercicio, clave y ruta de artefactos. Antes de repetirla, consultar esa clave en el sandbox y reconciliar su estado; si existe, corregirla o anularla por las operaciones admitidas. Si falla la limpieza, el resultado sigue siendo `FAIL`. Las páginas de consulta, peticiones y acuses se guardan con permisos privados en `KUESTOR_TEST_LROE_ARTEFACTOS` para esta revisión, sin contraseña. El tiempo máximo de una petición HTTP es el de `lroeapi.Espera` (dos minutos).

El contrato 2.1 da de alta una factura de material de oficina basada en KA-01716 y contrasta base de 1.000 €, IVA soportado de 210 € y total de 1.210 € con la consulta posterior. El contrato encadenado basado en KA-01732 da de alta un bien 3.1, después su factura 2.1 (3.000 € más IVA de 630 €) y modifica su cuota deducible de 630 € a 315 €. Usa referencias y números únicos por ejecución y conserva sus identificadores; esos bienes y facturas **no se anulan automáticamente** en el sandbox. No comprueba la amortización publicada, cuya cifra plantea una discrepancia de redondeo. Su ejecución se informa por caso; una caída del sandbox no se registra como aprobado.

Dos contratos adicionales recorren los importes hasta el cálculo de Kuestor. El ajuste 2.1 parte de base 1.000 €, IVA 210 € y total 1.210 €, importa la factura y modifica esos importes a 800 €, 168 € y 968 €; vuelve a sincronizar e importar en la misma instancia y exige una única anotación actualizada. El abono recibido R1 por diferencias referencia su factura original y lleva base −200 €, IVA −42 € y total −242 €. Ambos comprueban consulta oficial, registros importados y una contribución deducible de 168 € en la casilla 30 del 303. Ese cálculo utiliza exclusivamente las anotaciones identificadas del caso, no todo el libro compartido del sandbox. Los importes son expectativas sintéticas derivadas de operaciones admitidas; no se presentan como un nuevo ejercicio resuelto oficial. Sus facturas y abonos tampoco se anulan automáticamente.

El navegador tiene tres recorridos implementados. Primero, `kuestor-sandbox` crea una factura 2.1 adaptada; el titular ensaya desde el panel su ajuste de concepto del IRPF, consulta el libro y comprueba que «Aplicado» persiste tras reconstruir la caché. Segundo, elige para una cuota 2.2 el primer día libre entre el 1 y el 28 del mes anterior, con línea 1, epígrafe 164500, concepto 64201 e importe 371,51 €; el titular la ensaya y comprueba su anotación posterior. Esa cuota **permanece en el sandbox**, a diferencia de la cuota del contrato Go 2.2, que se anula al terminar; su clave se conserva en los artefactos. Tercero, un usuario de lectura intenta ensayar un expediente y el panel lo rechaza por permisos. `kuestor-sandbox` rechaza cualquier solicitud de envío en fase real. La factura sembrada tampoco se anula automáticamente; su número se conserva en los artefactos.

Ni la aceptación XML ni la consulta posterior demuestran por sí solas una liquidación fiscal correcta.

Los contratos R02 usan las funciones de producto, no XML manual como sustituto del recorrido: `PrepararLote` modifica dos gastos 2.2 con importes distintos y después los anula; otro lote modifica base, tipo, cuota y total 2.1 y contrasta su contribución al 303. `PrepararAnulacionGastoSinFactura` conserva opcionales y comprueba Anulado. `PrepararTrasladoGasto` ejecuta AN0 de origen y A00 de destino con la misma identidad, confirma ambos estados y exige deducción cero en el origen y una sola cuota en el destino. Las identidades de estas ejecuciones son sintéticas. El ensayo exploratorio independiente acredita que M00 interejercicio recibe B4_2000108; la aplicación usa el flujo de dos expedientes del [ADR 0012](adr/0012-traslado-entre-ejercicios-con-dos-expedientes.md).

Tres contratos basados en los casos 1, 5 y 6 del manual LROE recorren ahora la factura 2.1 hasta su importación. La actividad exenta conserva base 1.000 €, IVA soportado 210 €, deducible 0 € e IRPF 1.210 €. La comida con cliente conserva base 300 €, IVA 30 €, deducible 0 € e IRPF 165 €, bajo las condiciones del ejemplo. Ambos comprueban que el 303 no deduce la cuota soportada; el campo IRPF se verifica en el libro, sin afirmar que exista una liquidación IRPF completa. La compra intracomunitaria conserva NIF-IVA y clave 09: base 1.000 €, IVA español 210 €, casillas 303 17/18/26 y resultado neto 0 €. La misma anotación importada prepara un 349 de clave A y base 1.000 € con devengo confirmado explícitamente. No se presenta el 349. Identidad, serie, número y fechas están adaptados al sandbox y sus altas no se anulan automáticamente. Fuentes: [cuatro casos](investigacion/lroe-cuatro-casos-bizkaia.md).

## Estado de la ejecución

El 24/10/2026 pasaron los tres contratos Go del sandbox oficial: cuota 2.2, material de oficina 2.1 y bien 3.1 → factura 2.1 → ajuste. También pasaron los tres recorridos de navegador (3/3, 9,1 s): ajuste 2.1, cuota 2.2 y rechazo del usuario de lectura. Sus peticiones, respuestas, consultas e identificadores se conservaron en carpetas privadas de artefactos; la ejecución final del navegador está en `tmp/lroe-oficial/navegador-PDqbwv`. Esta ejecución se hizo tras corregir la metadata de destino de las consultas del sandbox. La validación local completa posterior a ese cambio pasó: 307 pruebas Go, 158 del panel, lint y compilación; `go vet` también pasó en los paquetes afectados.

La ampliación del 24/10/2026 también pasó contra el sandbox oficial: `TestContratoRemotoCorreccionImportes21` (4,62 s) y `TestContratoRemotoAbono21` (3,24 s). La primera importó antes y después del ajuste, verificando que 1.210 €/1.000 €/210 € se sustituyen por 968 €/800 €/168 € sin duplicar la factura. La segunda conservó los signos del abono −242 €/−200 €/−42 € en el libro importado y comprobó una deducción neta de 168 € para original más abono. Ambas usan el importador y el simulador 303 del producto. No detectaron nuevos fallos. El log privado está en `tmp/lroe-oficial/importes-20261024.log` y cada escenario conserva sus identificadores y acuses en su carpeta privada. Quedan cinco contratos Go remotos; esta ampliación ejecutó solo los dos nuevos para evitar repetir altas innecesarias.

La siguiente ampliación del mismo día pasó con certificado: actividad exenta (3,04 s), comida con IRPF parcial (2,44 s) y adquisición intracomunitaria (2,24 s). Tras añadir la preparación 349 desde la anotación realmente importada, se volvió a ejecutar únicamente el contrato intracomunitario: PASS (2,71 s). Logs privados: `tmp/lroe-oficial/deducibilidad-20261024.log`, `intracomunitaria-20261024.log` e `intracomunitaria-349-20261024.log` en ese mismo directorio. Quedan **ocho contratos Go remotos**, todos con ejecución oficial documentada, aunque no se repitieron los anteriores en esta ampliación. El anticipo se comprueba localmente con una consulta 1.1 adaptada: no se emitió ni presentó una factura TicketBAI de anticipo.

## VIES oficial, sin certificado

`KUESTOR_TEST_VIES=1 go test ./internal/pruebas/remoto -run TestContratoOficialVIES -count=1 -v`, dentro del devcontainer, consulta únicamente el servicio oficial **de pruebas** de VIES. Los números ficticios 100, 200 y 300, documentados en su WSDL, comprueban válido, no válido y servicio no disponible. Pasaron los tres el 24/10/2026. Este contrato no utiliza la identidad del obligado, no necesita certificado y no envía nada al LROE ni presenta un modelo. Las fuentes y el contrato están en [VIES](investigacion/vies.md).

La comprobación con un proveedor real se ejecuta por separado: `KUESTOR_TEST_VIES_REAL=1 KUESTOR_TEST_VIES_PROVEEDOR=/ruta/privada/proveedor.json go test ./internal/pruebas/remoto -run TestContratoVIESProveedorReal -count=1 -v`. El JSON contiene `pais` y `nif_iva`; no se añade a Git. Se puede guardar la evidencia mediante `KUESTOR_TEST_VIES_RESULTADO=/ruta/privada/resultado.json`. Esta prueba exige una respuesta válida; indisponibilidad o respuesta negativa hacen fallar la ejecución. Pasó el 24/10/2026 con un proveedor autorizado del titular. La suite local fuerza `KUESTOR_TEST_VIES_REAL=0` para no consultar proveedores durante CI.

## Recuperación de un envío sin acuse (R03)

`TestContratoRemotoConciliacion` presenta una factura 2.1 de identidad única en el sandbox oficial. Conserva el acuse de control fuera del expediente y crea un intento sin respuesta para simular su pérdida; el corte de red es simulado, la presentación y las dos consultas posteriores son oficiales. Comprueba coincidencia, huellas e historial, mantiene intacto el intento `SinRespuesta` y demuestra que intentar reenviarlo no llama al conector. No crea un justificante de presentación a partir de la consulta.

Ejecución del 25/10/2026: aprobada en 2,02 s. Evidencia privada en `tmp/lroe-oficial/lroe-ciclo-3896029538`. La anotación de prueba se conserva para poder auditarla; no se ha llamado a producción. Este contrato se omite expresamente en la suite local.

## Anulación de una factura recibida 2.1

`TestContratoRemotoAnulacion21` crea una factura sintética única en el sandbox y prepara su anulación desde la consulta oficial. Presenta AN0, exige acuse correcto por registro y consulta posterior con esa identidad en Anulado; después importa y verifica que la factura deja de aportar 210 € al IVA deducible, conservando los originales del alta. Pasó el 25/10/2026 en 5,00 s. Evidencia privada: `tmp/lroe-oficial/lroe-ciclo-310082962/`. [Contrato y fuentes](investigacion/anulacion-facturas-recibidas.md). No llama a producción.

## Modificación individual de un gasto sin factura 2.2

`TestContratoRemotoModificacion22` crea un gasto sintético único y prepara M00 desde la consulta del sandbox. Cambia el importe IRPF de 371,51 € a 371,52 €, exige acuse y verificación, consulta la misma identidad una sola vez e importa sin duplicar ni aportar IVA. Conserva petición y acuse originales del alta. Pasó el 25/10/2026 en 5,84 s; evidencia privada en `tmp/lroe-oficial/lroe-ciclo-485003328/`. [Fuentes y límites](investigacion/modificacion-gastos-sin-factura.md). No se llamó a producción.

## Capítulo 3: R04

Los contratos `r04_bienes31_test.go` y `r04_bienes324_test.go` recorren A00 → consulta → M00 → consulta → AN0 → consulta para altas 3.1, mejoras 3.2, bajas 3.3 y regularizaciones 3.4. Usan expedientes de producto, referencias sintéticas únicas y el sandbox oficial; las peticiones y los acuses completos permanecen en evidencia privada. Las etapas verifican resultados por registro y estado posterior, preservación de opcionales e importes con signo. La continuidad anual se contrasta mediante alta explícita 3.1 en el ejercicio destino con los datos anuales revisados.

El 25/10/2026 pasaron estos ciclos. Los resultados, las fuentes, los límites de los ejemplos y el fallo de sincronización detectado se detallan en [R04: contratos de bienes](investigacion/r04-bienes-ciclo.md). No se ha enviado ninguna de estas anotaciones a producción.
