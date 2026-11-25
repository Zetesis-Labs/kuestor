# Event sourcing en Kuestor: exploración

Exploración del 25/10/2026, a petición del titular. No es una decisión: si se adopta algo de lo que sigue, irá a un ADR 0014 con estado `propuesto`. El 25/10/2026 por la mañana se había dejado escrito en `SESSION.md` y en `docs/plan-interfaz.md` que no se acordaba una migración global a event sourcing; lo que ha cambiado desde entonces es el diagnóstico del PR 13: la cola tenía 117 elementos de los que dos importaban, seis aceptaciones se desfasaron al cambiar un criterio y el titular dice que no siente tener el control. La pregunta que vale la pena es si una arquitectura de hechos arregla *eso*, no si es una arquitectura mejor en abstracto.

## Qué significaría aquí

Event sourcing: la fuente de verdad es una secuencia ordenada de hechos que no se modifican ni se borran; el estado que se consulta se deriva de ella y se puede volver a derivar con otro código. Dos funciones puras bastan para describirlo: `Decidir(estado, orden) → hechos` y `Aplicar(estado, hecho) → estado`. Todo lo demás (dónde se guarda la secuencia, cómo se proyecta, cómo se sirve) es cáscara.

## Lo que ya es así

`docs/modelo-de-datos.md` separa tres clases de datos, y dos de ellas ya cumplen la definición:

- **Originales** (240 MB en la instancia viva): un fichero por huella SHA-256, nunca se sustituye ni se da de baja (ADR 0009 lo hace cumplir en la base). Son los hechos que llegan de fuera: lo que contestó el LROE, lo que dice un PDF de la sede, lo que mandó Holded.
- **Derivados** (`datos/`, 2,1 MB): se regeneran enteros con el código en marcha (`servidor.Regenerar`) y `kuestor estructurar -check` comprueba que la regeneración reproduce lo servido. Es exactamente un *replay* con prueba de aceptación. `revision.Revisar(Entradas) Revision` y `expedientes.Componer` son proyecciones puras.

Y dentro de la tercera clase, las **decisiones del titular**, ya hay seis almacenes de hechos escritos a mano, cada uno con su forma:

| Dónde | Forma | Orden | Actor | Qué se juzgó |
| --- | --- | --- | --- | --- |
| `originales/lroe/envios/<carpeta>/` (ADR 0009) | Un fichero por hecho, `O_EXCL`, estado deducido al leer | Momento en el nombre | No en el hecho (`Intento` no lleva usuario; quién pulsó lo sabe la sesión de la plataforma) | La petición XML, por huella |
| `originales/declaraciones/<modelo>/<ej>/<per>/<versión>/` (R09) | Versión inmutable con `Hechos []HechoDeclaracion` y documentos por huella | Momento | Sí | `Instantanea` por huella |
| `originales/configuracion-fiscal/<huella>.json` (ADR 0011) | Cadena de versiones completas, puntero mutable en `asistencia/` | Cadena | Sí | La versión anterior, por huella |
| `asistencia/historial/confirmaciones-<fecha>.json` | Un fichero por día con los hechos de ese día | Día | No | Texto libre |
| `asistencia/tratamientos.json` | Estado actual + `Historial []Paso` embebido, reescritura del fichero entero | Fecha (día) | No | `Huella` de dieciséis caracteres del fondo |
| `asistencia/expedientes.json` (ADR 0013) | Estado actual + `Historial []Cambio` embebido, reescritura del fichero entero | Fecha (día) | No | `ResultadoLibro` en céntimos |

Más `asistencia/modelo349.json` con su historial de descartes y `perfil-fiscal.json` heredado con vigencias. Seis formas distintas de decir «esto no se borra» y cuatro formas distintas de decir «esto se decidió sobre aquellas cifras».

## Lo que no es así

1. **Las dos decisiones más frecuentes son instantáneas.** Tratamientos y cierres de expediente guardan el estado actual y meten el historial dentro; cada POST lee el JSON entero, lo modifica y lo reescribe. El historial sobrevive, pero el fichero es una proyección que se cree fuente.
2. **La proyección a tablas borra e inserta.** `instancia.ProyectarDecisiones` hace `delete … where obligado_id` y vuelve a insertar tratamientos, reglas y confirmaciones en cada sincronización. La tabla `tratamiento` no sabe qué cambió ni cuándo ni quién; el `historial` va como JSONB opaco con fecha a resolución de día.
3. **No hay orden global ni actor.** `servidor` fecha tratamientos y cierres con `now().Format("2006-01-02")`: un tratamiento de las 10:00 y un cierre de las 10:05 del mismo día no se pueden ordenar entre sí; ninguno dice quién lo hizo, aunque la plataforma ya distingue titular, colaborador y lectura (ADR 0004) y la sesión conoce al usuario.
4. **El desfase es control de concurrencia optimista hecho cuatro veces.** La `huella` del tratamiento, el `ResultadoLibro` del cierre, la `huella_actual` de la versión preparada y la huella leída de la configuración fiscal son la misma idea (la decisión vale mientras no cambie lo que se juzgó) con cuatro implementaciones y cuatro formas de avisar. El paso de huellas v1 a v2 del PR 13 (`ActualizarHuellas`, y el fallo de `Regenerar` que no veía los avisos cubiertos por un cierre) es el coste de tener esa idea repartida.
5. **La dirección de escritura va del árbol a la base.** ADR 0008: la cáscara escribe en el árbol y la plataforma sincroniza hacia PostgreSQL y S3. Para originales de 240 MB es lo razonable. Para 232 K de decisiones significa que la base, que es la que sabe de usuarios y transacciones, se entera la última.

## Qué le resolvería al titular y qué no

**No resuelve** la duda «¿calcula bien?». El cálculo es puro, tiene tests y `estructurar -check`; lo que le falta es explicarse en pantalla («Ver el cálculo», fuentes de cada casilla), que es trabajo de interfaz. Tampoco quita los avisos que vienen de PDF ilegibles o de declaraciones antiguas con errores reales: esos son hechos de fuera.

**Sí resuelve** la otra mitad de «no tengo el control»:

- *Procedencia de las decisiones.* «¿Por qué ya no me pide decidir sobre el 1T de 2024?» → «Porque el 25/10/2026 a las 14:02 cerraste el expediente con la nota “revisado, lo declarado vale” cuando el libro daba −72,15 €». Hoy esa frase se puede componer, pero cada tipo de decisión la compone a su manera.
- *Desfase coherente.* Una sola regla, en un solo sitio, de qué invalida una decisión y cómo se avisa; un cambio de criterio del cálculo se migra una vez, no por tipo de decisión.
- *Reversibilidad.* «Deshacer lo de esta tarde» es filtrar hechos y volver a proyectar, no editar JSON.
- *Multiusuario de verdad.* Cuando entre un colaborador (ADR 0002 y 0004 lo dan por hecho), cada hecho lleva quién, y el orden lo da la base, no el reloj del árbol.
- *Pruebas más baratas.* Un escenario es una lista de hechos; el estado esperado, el resultado de aplicarlos. Hoy los tests de `servidor` montan árboles de ficheros.

## Opciones

### A. Seguir como hasta ahora

El modelo de tres clases funciona, `estructurar -check` protege los derivados y los originales ya son inmutables. El coste es el de siempre: cada decisión nueva (el 349 fue la última) inventa su historial y su desfase, y `ProyectarDecisiones` seguirá borrando e insertando. Es una opción válida si lo que viene es interfaz (UI-05) y no nuevas clases de decisión.

### B. Event sourcing global

Reescribir la cáscara para que todo —originales, consultas al LROE, derivados— sea una secuencia de eventos con proyecciones. Descartado: son unas 50.000 líneas de Go cuya mitad (`lroeapi`, `servidor`, `estructurar`) trabaja sobre un árbol que ya es contenido inmutable por huella; el LROE es un sistema externo que se *consulta*, no un flujo propio de eventos; y el beneficio para el titular es nulo frente a C. Es la tentación de empezar de cero con otro nombre.

### C. Un solo registro de hechos del titular (recomendada si se hace algo)

Reducir el alcance a la tercera clase: **las decisiones del titular son hechos en un único registro ordenado**, y los JSON de `asistencia/` pasan a ser proyecciones hacia el árbol para que la cáscara siga leyéndolos sin enterarse.

- **El hecho**, un struct en `nucleo`: `secuencia` (por obligado), `momento`, `actor`, `tipo` (`tratamiento_registrado`, `expediente_cerrado`, `expediente_reabierto`, `regla_definida`, `configuracion_publicada`, `envio_preparado`, `envio_realizado`, …), `objeto` y `clave` del elemento, `juzgado` (la huella del derivado o del original sobre el que se decidió) y un cuerpo con los importes como texto, nunca en coma flotante.
- **En `nucleo`**, dos funciones puras por clase de decisión y una común: `Decidir(estado, orden) ([]Hecho, error)` valida y produce hechos; `Aplicar(estado, hecho) estado` los pliega; `Vigente(hecho, derivadoActual) bool` es *la* regla de desfase, una sola. `revision.Entradas` y `expedientes.Componer` reciben el estado plegado, como hoy reciben los `Archivo`.
- **El seam: `RegistroHechos`**, una interfaz pequeña (`Anotar(hechos) error`, `Desde(secuencia) ([]Hecho, error)`) que `servidor` recibe inyectada en vez de crearla. Hoy la información de un hecho está partida: la huella y el `ResultadoLibro` los calcula `servidor`, que corre sobre el árbol sin conocer la base (ADR 0008), y el usuario y la transacción los tiene `plataforma/web`, que llama a `SincronizarConocidos` tras cada escritura. La interfaz es lo que junta las dos mitades sin meter SQL en `servidor`.
- **Dos adaptadores, y por eso el seam es real.** `web` lo implementa con una tabla `hecho` en PostgreSQL, append-only, con `obligado_id`, `usuario_id` de la sesión y secuencia por obligado; el rol de la aplicación solo tiene `INSERT` y `SELECT` sobre ella (o un disparador rechaza `UPDATE` y `DELETE`). Las órdenes que corren sin base (`servir-raiz`, `kuestor lroe enviar` dentro del contenedor, `estructurar -check`) lo implementan con ficheros `O_EXCL` en `asistencia/hechos/<secuencia>-<tipo>.json`, como el ADR 0009; al arrancar el servidor se suben como cualquier fichero y se anotan en la tabla con `origen: arbol`. Los tests usan el de ficheros o uno en memoria.
- **La cáscara** (`servidor`) cambia en los POST: en vez de leer-modificar-escribir `asistencia/x.json`, pide hechos a `Decidir`, los anota en el registro y después proyecta el estado plegado al JSON del árbol. La regla «la escritura responde solo después de sincronizar» se mantiene; cambia el orden: primero el hecho, luego el árbol.
- **Las seis formas de hoy** convergen sin prisa: los envíos del LROE y las versiones de declaración ya son hechos con documento por huella en S3, solo les falta anotarse en el registro; las confirmaciones diarias son hechos tal cual; configuración fiscal es una cadena cuyo puntero mutable pasa a ser «el último hecho `configuracion_publicada`».

Prueba de borrado (`codebase-design`): si se quita el registro, reaparecen las seis implementaciones de historial, las cuatro de desfase y el borrar-e-insertar. Si se quita cualquiera de las seis actuales, no desaparece complejidad: se mueve a otra. Es un seam real, no hipotético, y tiene dos adaptadores desde el primer día porque ya hay dos modos de ejecución.

Encaje con los ADR vigentes: no toca el 0007 (las reglas siguen puras y sin SQL), prolonga el 0009 y el 0011 (que ya son esto para su clase) y matiza el 0008 solo en la dirección de escritura de las decisiones; los originales y los derivados siguen el camino árbol → base.

### D. Solo el adaptador de ficheros

Hacer C con el adaptador de ficheros `O_EXCL` y sin tabla, al menos de momento. Es más barato y coherente con «el árbol es caché» porque los hechos se sincronizan como cualquier fichero. Pierde el orden global entre procesos y el actor fiable: la secuencia la daría el servidor único por obligado, que hoy existe pero que ADR 0002 quiere dejar de exigir. Vale como primer adaptador si no se quiere tocar la base todavía; el de la base llega cuando entre el segundo usuario.

## Camino incremental para C

Cada paso deja la prueba de aceptación vigente en verde (`estructurar -check`, suites de Go y del panel) y ninguno exige tocar `nucleo/modelos`, `declaraciones` ni el cálculo.

1. **Registro en sombra.** El struct `Hecho` y la interfaz `RegistroHechos` en `nucleo`; el adaptador de la base en `web` con su migración goose; el de ficheros para las órdenes sin base. Los POST actuales de `tratar`, `tratar-bloque`, `expedientes/decidir` y `decidir-bloque` siguen escribiendo el JSON como hoy y, además, anotan el hecho. Un test de integración pliega los hechos y comprueba que reproduce `asistencia/tratamientos.json` y `expedientes.json` byte a byte con `jsonorden`. El panel no cambia. Carga inicial de la instancia viva: no por `kuestor migrar`, que se niega sobre un obligado con ficheros; por `servidor.Regenerar`, como el paso de huellas v1 a v2, que sintetiza hechos desde los `historial` existentes con `momento` a resolución de día y `origen: migrado` la primera vez que arranca sin registro.
2. **El JSON pasa a ser proyección.** `Decidir`/`Aplicar` en `nucleo/tratamientos` y `nucleo/expedientes`; los POST escriben solo el hecho y proyectan el JSON desde el estado plegado. `ProyectarDecisiones` deja de borrar e insertar tratamientos: la tabla `tratamiento` se convierte en vista o desaparece. Aquí se unifica la regla de desfase y `ActualizarHuellas` pasa a ser «recalcular `juzgado` de cada hecho con el criterio vigente», una vez.
3. **Los hechos que ya existen entran en el registro.** Envíos del LROE, versiones de declaración, confirmaciones y configuración fiscal añaden su fila `hecho` al escribir su fichero (que sigue en S3 por huella). Sin cambiar su forma en disco: solo ganan orden y actor.
4. **El panel lee hechos.** Una ruta `GET /archivo/hechos?objeto=…&clave=…` da la historia de un elemento con quién y cuándo, y la ficha del expediente y la revisión sencilla la enseñan en la segunda capa («Detalle»). Es el paso que el titular ve.

El paso 1 es el que decide: es pequeño, no rompe nada y, si el plegado no reproduce los JSON, se sabe antes de haber movido ninguna responsabilidad.

## Lo que se descarta y por qué

- **Event sourcing global** (B): coste de reescritura sin beneficio para el titular.
- **Instantáneas (snapshots) del estado plegado:** 232 K de decisiones se pliegan en milisegundos; añadirlas sería optimizar lo que no pesa.
- **Un *framework* o un *event store* aparte:** una tabla append-only en el PostgreSQL que ya existe, con una secuencia por obligado y un rol que solo inserta y lee, es todo lo que hace falta. Otra pieza de infraestructura iría contra el ADR 0002.
- **Eventos para los derivados o para las consultas al LROE:** ya son inmutables por huella o regenerables; convertirlos en eventos sería un segundo nombre para lo mismo.

## Qué queda en manos del titular

Si la prioridad sigue siendo la interfaz (UI-05) y no van a entrar decisiones nuevas, la opción A no tiene coste. Si se quiere que «qué asumí, cuándo y sobre qué cifras» sea una pregunta con una sola respuesta en todo el producto, el paso 1 de C es la forma barata de comprobar que la idea aguanta antes de comprometerse: una interfaz con dos adaptadores, cuatro POST que anotan y un test de replay.
