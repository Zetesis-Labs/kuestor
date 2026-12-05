---
status: accepted
fecha: 2026-12-05
---

# Manuales para agentes como skills del MCP, y retirada de las lecturas que cubre `calcular`

Toda la guía que recibe un agente viaja en las instrucciones del servidor y en las descripciones de las herramientas, y el agente la carga entera al conectarse: unos 82 KB con la de `calcular`. Los recorridos que cruzan varias herramientas (dar de alta una factura recibida, corregir el libro, llevar un 303 de la preparación al cierre) estaban repartidos entre esas descripciones y `docs/mcp.md`, que el agente no ve. Al evaluar `calcular` con datos reales (05/12/2026), los fallos vinieron de reglas que estaban enterradas: el cuarto trimestre del IVA en Bizkaia, agrupar clientes por nombre y no por NIF, sumar solo las bases con IVA.

La extensión de skills de MCP (`io.modelcontextprotocol/skills`, SEP-2640, final desde el 13/09/2026) deja que un servidor ofrezca skills: un `SKILL.md` con su nombre y descripción y ficheros de apoyo, servidos como recursos. El cliente carga al principio solo el nombre y la descripción de cada una y lee el resto cuando la tarea lo pide. Claude Code la admite en beta desde la versión 2.1.331. Claude en la web y en Claude Desktop no la documentan.

El ADR 0024 dejó las lecturas sueltas «hasta medir». La medición está hecha: con solo `calcular`, 11 de 12 preguntas sobre la demostración y 9 de 10 con los datos reales del primer titular.

Decidimos:

- **Manuales por tarea, servidos como skills.** Siete: `ponerse-al-dia`, `calcular` (con un fichero de ejemplos), `factura-recibida`, `gasto-sin-factura`, `correcciones-lroe`, `iva-bizkaia` y `modelo-349`. Viven en `internal/plataforma/web/manuales/<nombre>/`, van embebidos en el binario y se sirven estáticos: cada instalación ofrece los de su versión, con la huella y el tamaño de cada fichero calculados al arrancar.
- **Cada rol, lo suyo.** Un manual que enseña a escribir declara en su frontmatter `metadata.rol` (`colaborador` o `titular`) y se ofrece con la misma regla que las herramientas que escriben. El rol de lectura recibe `ponerse-al-dia`, `calcular` e `iva-bizkaia`.
- **Solo suman.** Las descripciones de las herramientas no se recortan: para Claude en la web y en Claude Desktop siguen siendo la única guía. Un manual lleva lo que no cabe en una descripción: el orden de las llamadas, ejemplos y las trampas conocidas.
- **Lo que citan existe.** En un manual, una herramienta va entre comillas latinas («nombre») y un campo o un valor, entre acentos graves. Una prueba comprueba que toda herramienta y toda función de `calcular` citadas existen, y otra ejecuta cada programa de los manuales sobre la demostración.
- **Se retiran `indice`, `leer_dato`, `calendario` y `expedientes`.** Lo mismo sale de `calcular`: `kuestor.leer` hace la misma lectura que `leer_dato` (`datos/indice.json` incluido), `kuestor.vencimientos` es el calendario y `kuestor.expedientes` los expedientes. Para cubrirlas del todo, la colección de expedientes gana los siete campos que perdía (versión vigente y la que cuenta, si el cálculo actual difiere, corrección pendiente, avisos aceptados, estado derivado y fecha de la decisión) y aparece `kuestor.hoy()`, la fecha del servidor que usan sus estados.
- **Se quedan las demás lecturas.** Las que dan la huella, la clave o la revisión que pide una escritura (`configuracion_fiscal`, `expediente_detalle`, `iva_preparacion`, `modelo349`, `facturas_recibidas`, `lroe_facturas_anotadas`, `lroe_gastos_sin_factura`, `lroe_bienes`), las que no tienen colección (`sesion`, `cola_de_revision`, `lroe_pendientes`, `lroe_envios`, `lroe_envio`, `iva_borrador_oficial`) y las descargas.
- **SDK fijado en un commit.** El soporte de la extensión está en la rama principal de `github.com/modelcontextprotocol/go-sdk` desde el 27/11/2026 y no en la v1.9.0. Se fija el commit `e3114cb` (04/12/2026) hasta que una versión lo incluya.

## Alternativas descartadas

- **Esperar a la versión del SDK** (prevista para enero o febrero de 2027). Los manuales ayudan ya en Claude Code, que es donde se usa Kuestor con agentes; el coste es adaptar el código si la API cambia antes de publicarse.
- **Recortar ya las descripciones.** Aligeraría el contexto en Claude Code, pero dejaría sin guía a Claude en la web y en Claude Desktop. Se revisa cuando lo admitan.
- **Manuales dinámicos por obligado.** El manifiesto de una skill dinámica no lleva huellas, el cliente puede rechazarla y la aprobación de Claude Code se ata a las huellas. Un manual no lleva datos de ningún obligado.
- **Retirar también las lecturas que alimentan escrituras.** Habría que llevar a las colecciones las huellas y revisiones de cada pantalla, que cambian con cada guardado; el agente tendría que releer por `calcular` antes de cada escritura sin ganar nada.

## Consecuencias

- Un agente que llamaba a las cuatro herramientas retiradas recibe un error porque ya no existen, y tiene que pasar por `calcular`. Los consumidores del contrato que las nombran (el catálogo de Cursus y las reglas de su pasarela) se actualizan aparte.
- Un cambio en una herramienta o en una función de `calcular` puede dejar un manual desfasado: la prueba de citas lo detecta si se renombra o se retira algo, no si cambia su sentido. Al cambiar un recorrido, se revisa su manual.
- Claude Code pide aprobar cada manual la primera vez, y otra vez cuando cambian sus ficheros; cada versión de Kuestor que toque un manual pide una nueva aprobación.
- Claude Code limita las skills de un servidor a 100, con 100 KB por fichero de texto y 400 KB por skill. La carga de los manuales falla si uno se pasa, y las pruebas con ella.
- El SDK fijado trae también lo de la v1.9.0 sobre la v1.8.0. Al salir la versión con skills, se cambia el commit por la versión y se revisa si cambió la API de `extensions/skills`.
