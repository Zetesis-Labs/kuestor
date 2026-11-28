# Modelo de datos de Kuestor

Diseño del 22/10/2026 para pasar el archivo de JSON en disco a PostgreSQL y un almacén de objetos S3. Decisiones en `docs/adr/`. Este documento es el mapa de tablas; el SQL y las migraciones nacerán en el repositorio del producto.

## Estado a 22/10/2026 (ADR 0008)

Existen como tablas: `usuario`, `identidad` (sin uso aún), `obligado`, `pertenencia`, `sesion`, `secreto`, `fichero` (todo fichero de la instancia con su clase y huella; sustituye por ahora a `original` y `consulta_lroe`), `tratamiento`, `regla_recurrente` y `confirmacion` (proyectadas desde los JSON de `asistencia/` en cada sincronización). Siguen siendo ficheros, materializados por obligado: todos los derivados (`anotacion_lroe`, `documento`, `modelo_recompuesto`, `documento_nas`), `hecho_perfil`, `catalogo_documento` (`asistencia/catalogo-documentos.json`), `criterio`, `obligacion` (`asistencia/obligaciones.json`), las decisiones sobre expedientes (`asistencia/expedientes.json`) y los expedientes del LROE (la carpeta de hechos de cada uno, ADR 0009). `vencimiento`, `expediente_preparacion` y `acto_administrativo` se calculan al servir (`nucleo/calendario`, `nucleo/expedientes`) y aún no se persisten salvo la decisión del titular.

## Tres clases de datos

Desde el 24/10/2026, las decisiones del modelo 349 se conservan por obligado en `asistencia/modelo349.json`: clasificación A/I, devengo y fuente, huella de la anotación, confirmaciones del período, contacto e historial de descartes. El borrador y el TXT se calculan al solicitarse desde el LROE actual; no constituyen una presentación ni requieren nuevas tablas. Véase [modelo 349](modelo349.md).

El eje no es «JSON a JSONB», sino qué se puede recomputar y qué no.

| Clase | Qué es | Dónde vive | Copia de seguridad |
| --- | --- | --- | --- |
| **Original** | Documento o respuesta tal como llegó: PDF, CSV, XML, JSON de la API | Objeto en S3 con la huella SHA-256 como clave; fila `original` | Sí: irreemplazable |
| **Decisión del titular** | Lo que una persona afirmó, marcó o configuró: perfil, confirmaciones, tratamientos, reglas, catálogo manual, estado de cada expediente | Tablas propias | Sí: irreemplazable |
| **Derivado** | Todo lo que hoy está en `datos/`: registros, anotaciones con sus facturas enlazadas, modelos recompuestos, cola | Tablas regenerables desde las dos clases anteriores | No: se regenera |

Reglas transversales:

- Toda tabla lleva `obligado_id`; ninguna consulta cruza obligados. Las políticas de fila de PostgreSQL son la segunda barrera.
- Importes en `NUMERIC(14,2)` con su signo de origen; fechas en `DATE`; momentos en `TIMESTAMPTZ`.
- `JSONB` solo para bloques que el archivo ya trata como opacos y el panel pinta tal cual: `campos_origen`, casillas, avisos, cifras de un expediente.
- Identidad natural donde existe (huella del original, clave de la anotación del LROE por subcapítulo, identificador de Holded) con una clave sustituta para las relaciones.
- Nada se borra: los estados cambian y el historial se conserva en tablas `_historial` o en filas nuevas.

## Identidad y acceso

| Tabla | Campos | Nota |
| --- | --- | --- |
| `usuario` | id, identificador externo, correo, nombre, creado_el | El proveedor de identidad queda abierto (ADR 0004) |
| `obligado` | id, nif, nombre, territorio (`bizkaia`), régimen, creado_el | La unidad de aislamiento (ADR 0004) |
| `pertenencia` | usuario_id, obligado_id, rol (`titular`, `colaborador`, `lectura`), desde | Solo `titular` acciona envíos y presentaciones |
| `secreto` | obligado_id, clase (`holded_api_key`, `certificado_p12`), cifrado, clave_de_cifrado_id, actualizado_el | Cifrado con clave externa a la base (ADR 0006); la contraseña del certificado entra solo si el titular la guarda, y no se materializa en el árbol (ADR 0017) |

## Originales

| Tabla | Campos | Hoy en |
| --- | --- | --- |
| `original` | id, obligado_id, sha256 (única por obligado), clave_objeto, nombre, tipo, bytes, procedencia (`holded_api`, `lroe_servicio`, `lroe_csv`, `sede`, `nas`, `lote_facturas`, `subida`, `envio_lroe`), momento, metadatos | `datos/fuentes.json`, `inventarios/` |
| `importacion` | id, obligado_id, momento, originales_nuevos, cambios en el LROE | `inventarios/importaciones.json`, `datos/importaciones/` |
| `consulta_lroe` | id, obligado_id, ejercicio, subcapitulo, momento, original_id | Cada carpeta de `originales/lroe/servicio/` |

## Decisiones del titular

| Tabla | Campos | Hoy en |
| --- | --- | --- |
| `hecho_perfil` | obligado_id, clave, valor, vigente_desde, vigente_hasta, fuente (original_id o confirmacion_id) | `asistencia/perfil-fiscal.json` |
| `confirmacion` | id, obligado_id, usuario_id, fecha, hecho, origen | `asistencia/historial/confirmaciones-*.json` |
| `tratamiento` | obligado_id, objeto (`aviso`, `justificante`, `numero`, `factura`, `anotacion`, `falta`, `presentacion`; los `discrepancia` anteriores al 23/10/2026 quedan resueltos), clave, huella (desde la versión 2 del fichero, del fondo del elemento), estado, nota, usuario_id, actualizado_el; más `tratamiento_historial` | `asistencia/tratamientos.json` |
| `regla_recurrente` | id, obligado_id, descripcion, subcapitulo, epigrafe, concepto, importe, periodicidad, dia, primer_mes, ultimo_mes; más `regla_excepcion` (mes, importe o nulo) | `asistencia/recurrentes.json` |
| `catalogo_documento` | obligado_id, original_id, modelo, ejercicio, periodo, estado_documento, observaciones | Las tablas de `internal/extraccion/catalogo.go`, que salen del código |
| `criterio` | obligado_id, clave, texto, fuentes, fecha | `analisis/criterios/*.md` |
| `obligacion` | obligado_id, modelo (`303`, `390`, `100`, `110`, `190`, `349`…), periodicidad, desde, hasta, fuente | La situación censal; alimenta el calendario |

## Derivados

| Tabla | Campos | Hoy en |
| --- | --- | --- |
| `anotacion_lroe` | obligado_id, consulta_lroe_id, subcapitulo, clave natural, estado, fecha, serie, numero, contraparte, importes, campos_origen | `datos/ejercicios/<año>/lroe.json`; las vigentes son las de la última consulta de cada ejercicio y subcapítulo, porque el LROE se consulta por subcapítulo |
| `documento` | obligado_id, original_id, clase (`declaracion`, `justificante`, `borrador`, `administrativo`, `otro`), modelo, ejercicio, periodo, casillas, validacion | `datos/ejercicios/<año>/documentos.json`, `extracciones/bizkaia/casillas/` |
| `modelo_recompuesto` | obligado_id, modelo, ejercicio, periodo, casillas (con los ids que las componen), documento_declarado_id, diferencias, avisos | `simulacion_303` y `simulacion_390` de `iva.json` |
| `documento_nas` | obligado_id, original_id, carpeta, clasificacion | `datos/documentos-nas.json` |

La **cola de trabajo** y las **anotaciones esperadas** no son tablas: son consultas que el núcleo calcula sobre derivados y tratamientos, como hoy `tratamientos.Cola` y `recurrentes.Esperadas`.

## Presentaciones

Es la parte nueva: lo que convierte a Kuestor en fuente de verdad de qué toca, qué está preparado, qué se presentó y con qué justificante.

| Tabla | Campos | Clase |
| --- | --- | --- |
| `vencimiento` | obligado_id, modelo, ejercicio, periodo, plazo_inicio, plazo_fin | Derivado de `obligacion` y del calendario oficial |
| `expediente_preparacion` | id, obligado_id, modelo, ejercicio, periodo, estado (`abierto`, `preparado`, `presentado`, `verificado`), cifras, borrador_oficial_original_id, fichero_original_id, justificante_documento_id, usuario_id, momentos | Decisión del titular en estado y vínculos; `cifras` se recalcula |
| `expediente_lroe` | id, obligado_id, nombre, momento, subcapitulo, operacion, ejercicio, esquema, peticion_original_id, estado | Hoy la carpeta de `originales/lroe/envios/`: `envio.json` y `peticion.xml`, escritos una vez (ADR 0009) |
| `intento_lroe` | expediente_lroe_id, momento, servicio (`pruebas`, `real`), tipo, codigo, mensaje, identificativo, respuesta_original_id, usuario_id | Un expediente real solo tiene un intento real. Hoy `<momento>-<servicio>.json` con su respuesta y su verificación en la carpeta |
| `registro_expediente_lroe` | expediente_lroe_id, clave, titulo, estado, codigo, descripcion | El resultado por anotación |
| `acto_administrativo` | obligado_id, modelo, ejercicio, periodo, clase (`liquidacion_provisional`, `requerimiento`, `resolucion`…), fecha, saldo, original_id | Decisión documental: lo que hoy sostiene el saldo reconocido de `asistencia/estado-fiscal.json` |

Una `presentación verificada` (término del glosario) es un `expediente_preparacion` en estado `verificado`: su justificante es un `documento` de clase `justificante` cuyo modelo, periodo, importe y registro cuadran con las `cifras` preparadas.

## Primer vertical: el migrador

`kuestor migrar <raíz del archivo>` lee este repositorio y:

1. Sube cada fichero de `originales/`, `facturas-*/` y `originales/lroe/envios/` al almacén de objetos por su huella y crea su fila `original`.
2. Carga las decisiones del titular con el obligado creado a partir del perfil: `perfil-fiscal.json` en `hecho_perfil`, `historial/` en `confirmacion`, `tratamientos.json`, `recurrentes.json`, el catálogo de `catalogo.go` en `catalogo_documento`, `periodos/*.json` en `expediente_preparacion` y `estado-fiscal.json` en `acto_administrativo` y en el estado de los expedientes ya presentados.
3. Ejecuta la misma estructuración de hoy contra la base y rellena los derivados.

Prueba de aceptación: cada ruta JSON que hoy sirve `archivo servir` desde `datos/` la sirve el producto desde la base con el mismo contenido, byte a byte gracias a `jsonorden`, y el panel funciona sin cambios. Con esa paridad, el devcontainer (PostgreSQL, MinIO, Go 1.26, pnpm) queda como entorno de referencia y `datos/` deja de regenerarse en este repositorio.

## Preguntas abiertas

- Nombre y ubicación del repositorio del producto (supuesto: `~/Developer/kuestor`).
- Proveedor de identidad: Keycloak de la casa, correo con enlace, u otro; el modelo solo exige un identificador estable.
- Almacén de objetos de producción y política de retención; en desarrollo, MinIO.
- Si el calendario oficial de plazos se mantiene como tabla editable por obligado o como datos del producto por territorio.
