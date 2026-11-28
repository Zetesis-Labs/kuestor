# Acceso por MCP

Kuestor se puede operar desde un agente por MCP (ADR 0018). El agente actúa como una persona con su usuario y su rol: ve y hace lo mismo que esa persona en el panel, salvo lo que el producto reserva al titular delante de la pantalla.

## Qué hace falta

1. Un proveedor OIDC ya configurado para el panel (`KUESTOR_OIDC_EMISOR`, ADR 0016) y un usuario de Kuestor para cada persona, con su pertenencia y su rol (`kuestor usuarios crear`). El proveedor nunca crea usuarios.
2. En el servidor, `KUESTOR_MCP_AUDIENCIA` (la audiencia que llevan los tokens para Kuestor), `KUESTOR_MCP_SOLICITANTES` (los clientes del proveedor que pueden pedirlos, separados por comas) y `KUESTOR_URL_PUBLICA`. Con eso existe `POST /mcp`.
3. Una pasarela delante que autentique al cliente y canjee su token por uno con la audiencia de Kuestor (intercambio de tokens del RFC 8693). Kuestor rechaza cualquier token que no lleve su audiencia como única, que no haya pedido un solicitante de la lista, que no sea de acceso o que esté caducado. No hay claves de API.
4. Para que un agente consulte el LROE o ensaye envíos, el titular guarda la contraseña del certificado en el panel (LROE › «Guardar la contraseña cifrada en Kuestor», ADR 0017). Por MCP no se acepta como argumento.

La identidad se reconoce por emisor y sujeto. La primera vez se vincula al usuario con el mismo correo, solo si el token lo trae verificado; quien ya entró en el panel con el proveedor está vinculado.

## Qué se puede hacer

| Para | Herramientas |
| --- | --- |
| Situarse | `sesion`, `calendario`, `cola_de_revision`, `expedientes`, `indice`, `configuracion_fiscal` |
| Leer datos y originales | `leer_dato`, `pedir_descarga` |
| Revisar | `tratar_elementos` |
| Incorporar ficheros | `pedir_subida`, `subir_texto`, `importar` |
| Facturas recibidas | `facturas_recibidas`, `factura_recibida_guardar`, `factura_recibida_preparar` |
| Mantener el libro | `lroe_sincronizar`, `lroe_pendientes`, `lroe_facturas_anotadas`, `lroe_ajustar_factura`, `lroe_gastos_sin_factura`, `lroe_bienes`, `lroe_preparar_pendientes`, `lroe_preparar_gasto_sin_factura`, `lroe_preparar_ajustes`, `lroe_preparar_anulacion`, `lroe_preparar_modificacion_gasto`, `lroe_preparar_traslado`, `lroe_preparar_lote`, `lroe_preparar_bien` |
| Expedientes de envío | `lroe_envios`, `lroe_envio`, `lroe_ensayar_envio`, `lroe_conciliar_envio`, `lroe_retirar` |
| Declaraciones | `expediente_detalle`, `iva_preparacion`, `iva_preparacion_guardar`, `modelo349`, `modelo349_guardar`, `modelo349_comprobar_vies`, `modelo349_pedir_descarga`, `expediente_preparar_version`, `pedir_subida_documento_expediente`, `pedir_descarga_documento_expediente`, `expediente_registrar_presentacion`, `expediente_registrar_pago`, `expediente_registrar_resolucion`, `expedientes_decidir`, `iva_borrador_oficial` |
| Perfil y obligaciones | `configuracion_fiscal_guardar` |

El rol de lectura solo ve las consultas. Colaborador y titular ven también las escrituras; las que el producto reserva al titular (`expedientes_decidir`, los registros de presentación, pago y resolución, `configuracion_fiscal_guardar`, `lroe_ensayar_envio`, `lroe_conciliar_envio`) solo las ve el titular. Cada herramienta llama a la misma ruta que el panel: mismas comprobaciones, misma sincronización antes de responder y misma línea en el registro, con `mcp <herramienta> de <correo>` delante.

## Qué no se puede

- Enviar al LROE real ni presentar nada: `lroe_ensayar_envio` solo usa el entorno de pruebas de Batuz, y el servidor rechaza un envío real que llegue por MCP. El envío real lo acciona el titular en el panel, tras un ensayo correcto y verificado.
- Subir o cambiar el certificado, guardar o borrar su contraseña.
- Solicitar o recoger el borrador oficial del IVA.
- Crear usuarios u obligados (`kuestor usuarios`, `kuestor obligados`).

## Ficheros

Un modelo no puede pasar un PDF como argumento. `pedir_subida` (y `pedir_subida_documento_expediente`) devuelve una dirección de un solo uso, válida 10 minutos y ligada al usuario, al obligado y al destino; el agente envía el fichero con `curl -T <fichero> "<dirección>"`. `pedir_descarga` hace lo mismo para bajar un original. Las direcciones viven en la memoria del proceso: un reinicio las invalida. Los textos pequeños (notas, análisis, JSON de `asistencia/` sin herramienta propia como `recurrentes.json`) van con `subir_texto`.

## Respuestas grandes

Las consultas admiten `campo` (un camino como `elementos` o `versiones.0.estado`), `contiene`, `desde` y `limite`. Una respuesta que no cabe se sustituye por un esbozo de su forma para elegir qué pedir.

## Recorrido de una factura recibida

1. `pedir_subida` con destino `originales/facturas-recibidas/<nombre>.pdf` y `curl -T` del PDF: la respuesta trae `ruta` y `sha256`.
2. `factura_recibida_guardar` con los datos leídos del documento (se puede copiar la calificación de otra factura del proveedor con `lroe_facturas_anotadas`): devuelve la `revision`.
3. `factura_recibida_preparar` con esa `revision`: valida con las reglas de Batuz y el esquema oficial y devuelve la carpeta del expediente.
4. `lroe_ensayar_envio` con esa carpeta: ensayo en pruebas y verificación.
5. El titular abre el expediente en el panel y pulsa el envío real. Después, `lroe_sincronizar`.

## Recorrido de un gasto sin factura

1. `pedir_subida` con destino `originales/gastos-sin-factura/<nombre>` (PDF, PNG o JPEG) y `curl -T` de cada justificante: el resguardo de la compra, el cargo del pago o un recibí.
2. `lroe_preparar_gasto_sin_factura` con el ejercicio, la descripción, el gasto (fecha de operación, epígrafe, concepto e importe) y la ruta y el `sha256` de cada justificante. Sin `linea`, Kuestor usa la primera libre.
3. `lroe_ensayar_envio` con la carpeta devuelta. El envío real lo hace el titular en el panel. Guía: [gastos sin factura puntuales](gastos-sin-factura-puntuales.md).

## Lo que sigue en la terminal

El alta de varios bienes o de varias facturas sin PDF desde un fichero (`kuestor lroe bienes`, `kuestor lroe altas`), `kuestor verificar` y `kuestor estructurar -check` no tienen ruta ni herramienta. Por MCP los bienes y las facturas se dan de alta de uno en uno.
