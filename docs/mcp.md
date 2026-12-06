# Acceso por MCP

Kuestor se puede operar desde un agente por MCP (ADR 0018 y 0023). El agente actúa como una persona con su usuario y su rol: ve y hace lo mismo que esa persona en el panel, salvo lo que el producto reserva al titular delante de la pantalla.

## Cómo se conecta un agente

Hay tres formas, y en todas el agente actúa como una persona con su usuario de Kuestor (ADR 0018 y 0023):

1. **Servidor con dirección pública** (`KUESTOR_URL_PUBLICA`). Kuestor hace de servidor de autorización OAuth de su propio MCP: publica sus metadatos (RFC 9728 y 8414), admite el registro dinámico de clientes y el flujo de código con PKCE. En el cliente (Claude, Claude Code, Cursor…) se añade como conector MCP la dirección `<KUESTOR_URL_PUBLICA>/mcp`. El cliente abre el navegador: la persona entra en el panel como siempre, con su contraseña o con el proveedor OIDC si lo hay, y decide si se lo permite. No hace falta Keycloak ni ninguna pieza más. Claude en la web y en su aplicación conecta los MCP remotos desde la nube de Anthropic: el servidor tiene que ser accesible desde internet y con HTTPS. Claude Code y Cursor conectan desde el equipo.
2. **Pasarela con el proveedor OIDC** (además de lo anterior). Con `KUESTOR_OIDC_EMISOR` (ADR 0016), `KUESTOR_MCP_AUDIENCIA` (la audiencia que llevan los tokens para Kuestor) y `KUESTOR_MCP_SOLICITANTES` (los clientes del proveedor que pueden pedirlos, separados por comas), `/mcp` acepta también los tokens que una pasarela canjea por uno con la audiencia de Kuestor (RFC 8693). Kuestor rechaza cualquiera que no lleve su audiencia como única, que no haya pedido un solicitante de la lista, que no sea de acceso o que esté caducado. La identidad se reconoce por emisor y sujeto; la primera vez se vincula al usuario con el mismo correo, solo si el token lo trae verificado.
3. **Aplicación de escritorio.** En Conexiones › Agentes, «Permitir agentes en este equipo». El panel muestra el bloque para Claude Desktop y la orden para Claude Code: lanzan `kuestor mcp -datos <carpeta de datos>`, que pasa la entrada y la salida estándar al MCP de la ventana abierta. Con la ventana cerrada, el puente contesta que hay que abrir Kuestor.

Cada autorización abre una **sesión de agente**: caduca tras 30 días sin usarse y se retira en Conexiones › Agentes o, desde un agente, con `agentes_retirar`. Un agente ve y retira solo los agentes de su usuario, sea cual sea su rol; autorizar uno nuevo siempre pasa por el navegador. Cambiar la contraseña de un usuario cierra también las de sus agentes. Una sesión de agente no abre el panel, y una sesión del panel no vale como token. No hay claves de API.

Para que un agente consulte el LROE o ensaye envíos, el titular guarda la contraseña del certificado en el panel (LROE › «Guardar la contraseña cifrada en Kuestor», ADR 0017). Por MCP no se acepta como argumento.

## Qué se puede hacer

| Para | Herramientas |
| --- | --- |
| Situarse | `sesion`, `cola_de_revision`, `configuracion_fiscal`; lo que vence y en qué punto está cada declaración, con `calcular` |
| Tus agentes | `agentes`, `agentes_retirar` |
| Calcular con todos los datos | `calcular` |
| Leer datos y originales | `calcular` (`kuestor.leer` para cualquier JSON del archivo), `pedir_descarga`, `interpretar_documento` (deja escrito lo que dice un documento) |
| Revisar | `tratar_elementos` |
| Incorporar ficheros | `pedir_subida`, `subir_texto`, `importar` |
| Facturas recibidas | `facturas_recibidas`, `factura_recibida_guardar`, `factura_recibida_preparar` |
| Mantener el libro | `lroe_sincronizar`, `lroe_pendientes`, `lroe_facturas_anotadas`, `lroe_ajustar_factura`, `lroe_gastos_sin_factura`, `lroe_bienes`, `lroe_preparar_pendientes`, `lroe_preparar_gasto_sin_factura`, `lroe_preparar_ajustes`, `lroe_preparar_anulacion`, `lroe_preparar_modificacion_gasto`, `lroe_preparar_traslado`, `lroe_preparar_lote`, `lroe_preparar_bien` |
| Expedientes de envío | `lroe_envios`, `lroe_envio`, `lroe_ensayar_envio`, `lroe_conciliar_envio`, `lroe_retirar` |
| Declaraciones | `expediente_detalle`, `iva_preparacion`, `iva_preparacion_guardar`, `modelo349`, `modelo349_guardar`, `modelo349_comprobar_vies`, `modelo349_pedir_descarga`, `expediente_preparar_version`, `pedir_subida_documento_expediente`, `pedir_descarga_documento_expediente`, `expediente_registrar_presentacion`, `expediente_registrar_pago`, `expediente_registrar_resolucion`, `expedientes_decidir`, `iva_borrador_oficial` |
| Perfil y obligaciones | `configuracion_fiscal_guardar` |

El rol de lectura solo ve las consultas. Colaborador y titular ven también las escrituras; las que el producto reserva al titular (`expedientes_decidir`, los registros de presentación, pago y resolución, `configuracion_fiscal_guardar`, `lroe_ensayar_envio`, `lroe_conciliar_envio`) solo las ve el titular. Cada herramienta llama a la misma ruta que el panel: mismas comprobaciones, misma sincronización antes de responder y misma línea en el registro, con `mcp <herramienta> de <correo>` delante.

## Programas: `calcular`

`calcular` ejecuta un programa en JavaScript que escribe el agente (ADR 0024). Es para lo que pide recorrer o cruzar muchos datos: sumas por trimestre o por proveedor, comparar el libro con lo declarado, buscar en el texto de las facturas o ver cómo cambiaría el IVA con un gasto que aún no existe. Solo lee; para cambiar algo están las demás herramientas.

El programa pide datos y espera la respuesta (`await`), encadena lo que necesite y devuelve solo su conclusión:

```js
const gastos = await kuestor.gastos({ ejercicio: 2026 });
const porProveedor = Object.groupBy(gastos.filter(g => g.computa), g => g.proveedor?.nombre ?? "sin proveedor");
return Object.entries(porProveedor)
  .map(([nombre, lista]) => ({ nombre, deducible: lista.flatMap(g => g.lineas).reduce((s, l) => s + l.cuota_deducible, 0) }))
  .sort((a, b) => b.deducible - a.deducible)
  .slice(0, 5)
  .map(p => ({ ...p, deducible: calc.euros(p.deducible) }));
```

- **Texto de los PDF**: `kuestor.documentos()` dice de cada PDF si su texto está extraído, vacío (escaneado), fallido o pendiente. Se extrae al importar, así que un PDF subido después queda pendiente hasta la siguiente importación. `kuestor.texto` da el texto de uno extraído y `null` de los demás, para que un programa que recorre muchos no se pare en uno ilegible.
- **Interpretaciones**: un agente deja escrito lo que entendió de un documento con `interpretar_documento` (qué es, de quién, fechas, importes, a qué anotación corresponde). Hay una por documento; la siguiente la sustituye. Los programas la ven en `kuestor.documentos()` y el titular, junto al documento en el panel, donde la puede borrar. No es una fuente ni acredita nada.
- **Datos** (`kuestor.*`): ingresos, gastos y bienes de todos los ejercicios, el IVA recompuesto por trimestre con lo declarado, las declaraciones presentadas con sus casillas, los expedientes, los vencimientos, el perfil, los documentos, el texto literal de cada PDF, la fecha del servidor y cualquier fichero de `datos/`, `asistencia/` o `analisis/` en crudo. Cada función admite el NIF del obligado; el rol que cuenta es el que el usuario tenga en él.
- **Importes en céntimos**, enteros. Lo que redondea pasa por `calc` (`cuota`, `redondear`, `centimos`, `euros`, `trimestre`, `plazo`), que usa las reglas de los modelos: al céntimo, con las mitades alejándose de cero.
- **Simulación**: `kuestor.simular({ejercicio, anotaciones})` repite el cálculo del IVA del ejercicio con ingresos o gastos que no existen. No toca el libro ni guarda nada.
- **Sin IRPF**: Kuestor no liquida el IRPF. Los importes de IRPF son los anotados; lo que el agente calcule ahí es criterio suyo y tiene que decirlo.
- **Límites**: un programa a la vez, 5 segundos y 256 MB; sin red, ficheros ni temporizadores. Cada programa corre en un proceso aparte que se mata si se pasa: un programa desbocado no tumba el servidor. La respuesta tiene el mismo tope que las demás herramientas. Kuestor no guarda ni el programa ni su resultado y deja una línea en el registro con su tamaño, sus lecturas y su duración.

La descripción de la herramienta lleva la lista de funciones y la forma de cada dato, generada de los tipos del código.

## Qué no se puede

- Enviar al LROE real ni presentar nada: `lroe_ensayar_envio` solo usa el entorno de pruebas de Batuz, y el servidor rechaza un envío real que llegue por MCP. El envío real lo acciona el titular en el panel, tras un ensayo correcto y verificado.
- Subir o cambiar el certificado, guardar o borrar su contraseña.
- Solicitar o recoger el borrador oficial del IVA.
- Crear usuarios u obligados (`kuestor usuarios`, `kuestor obligados`).

## Ficheros

Un modelo no puede pasar un PDF como argumento. `pedir_subida` (y `pedir_subida_documento_expediente`) devuelve una dirección de un solo uso, válida 10 minutos y ligada al usuario, al obligado y al destino; el agente envía el fichero con `curl -T <fichero> "<dirección>"`. `pedir_descarga` hace lo mismo para bajar un original. Las direcciones viven en la memoria del proceso: un reinicio las invalida. Los textos pequeños (notas, análisis, JSON de `asistencia/` sin herramienta propia como `recurrentes.json`) van con `subir_texto`.

## Respuestas grandes

Las consultas admiten `campo` (un camino como `elementos` o `versiones.0.estado`), `contiene`, `desde` y `limite`. Una respuesta que no cabe se sustituye por un esbozo de su forma para elegir qué pedir.

## Manuales para agentes

Kuestor ofrece por MCP, como skills (ADR 0025), un manual por tarea: `ponerse-al-dia`, `calcular` (con ejemplos de programas), `calificar-gastos`, `factura-recibida`, `gasto-sin-factura`, `correcciones-lroe`, `iva-bizkaia` y `modelo-349`. `calificar-gastos` es el criterio fiscal de Bizkaia para anotar o revisar un gasto (IVA deducible, proveedores extranjeros, bienes, concepto, fechas, rectificativas), y los de factura recibida, gasto sin factura y correcciones remiten a él. El cliente carga al principio solo el nombre y la descripción de cada uno y lee el resto cuando la tarea lo pide. Cada rol recibe los de lo que puede hacer: el de lectura, `ponerse-al-dia`, `calcular`, `calificar-gastos` e `iva-bizkaia`.

Claude Code los carga desde la versión 2.1.331 (en beta) y los ofrece como `kuestor:<manual>`; la primera vez, y cuando cambian sus ficheros, pide aprobarlos. Claude en la web y en Claude Desktop no cargan skills de un servidor MCP: para ellos la guía sigue en las descripciones de las herramientas.

Los manuales están en [`internal/plataforma/web/manuales/`](../internal/plataforma/web/manuales/): ahí están también, paso a paso, los recorridos de una factura recibida y de un gasto sin factura (para personas, [gastos sin factura puntuales](gastos-sin-factura-puntuales.md)). Al escribir uno, una herramienta va entre comillas latinas («nombre») y un campo o un valor, entre acentos graves: las pruebas comprueban que lo citado existe y ejecutan cada programa sobre la demostración.

## Lo que sigue en la terminal

El alta de varios bienes o de varias facturas sin PDF desde un fichero (`kuestor lroe bienes`, `kuestor lroe altas`), `kuestor verificar` y `kuestor estructurar -check` no tienen ruta ni herramienta. Por MCP los bienes y las facturas se dan de alta de uno en uno.
