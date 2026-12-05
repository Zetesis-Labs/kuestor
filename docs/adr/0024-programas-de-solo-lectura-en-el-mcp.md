---
status: accepted
fecha: 2026-12-05
---

# Programas de solo lectura en el MCP, sobre un intérprete embebido

Por MCP un agente consulta con una herramienta por ruta del panel. Las respuestas grandes llegan recortadas y hay que paginarlas, el libro viene como lo exporta Batuz (`"3.751,00 €"`, una columna por línea) y las sumas las hace el modelo. El 05/12/2026 el titular pide que un agente pueda pedir cualquier dato y calcular con todos a la vez, como lo haría un asesor, y que además se gestione por MCP todo lo que se gestiona en el panel.

Decidimos añadir una herramienta, `calcular`, que ejecuta un programa escrito por el agente:

- **El programa pide datos y espera.** Tiene delante las colecciones del obligado (ingresos, gastos, bienes, declaraciones presentadas, expedientes, vencimientos, perfil, IVA recompuesto y documentos, de todos los ejercicios) y una lectura de cualquier fichero de datos en crudo. Las encadena como quiera y devuelve solo su conclusión. No recibe una función pura sobre tablas declaradas de antemano, como en otros productos de la casa: aquí los datos son pocos, hay lecturas que dependen de otras y el intérprete va dentro del proceso.
- **Solo lee.** Las escrituras siguen siendo herramientas sueltas: cada una es una decisión que queda en el registro, y un programa que escribe en bucle y falla a medias dejaría el archivo a medio hacer. Los frenos del ADR 0018 no cambian: ni envío real, ni certificado, ni contraseña, ni borrador oficial.
- **Actúa como el usuario.** Cada lectura comprueba que el usuario pertenece al obligado y lee su árbol con el mismo cerrojo que una petición GET del panel. Un programa puede leer de varios obligados del usuario. El rol de lectura también puede usarlo. Cada programa deja una línea en el registro, con su tamaño, sus lecturas y su duración, nunca su código.
- **Colecciones normalizadas.** Cada colección tiene una forma declarada, que se genera del código y se entrega al agente con la herramienta. Los importes son enteros en céntimos y las fechas, AAAA-MM-DD.
- **Biblioteca de cálculo con las reglas del producto.** Todo lo que redondea pasa por la biblioteca, que llama a las mismas funciones del núcleo y de los paquetes de modelos, contrastadas con el programa oficial de Bizkaia. Incluye los plazos y el 303 y el 390 según el libro, también con anotaciones hipotéticas («¿y si compro esto antes de fin de año?»). No incluye el IRPF, que el producto no liquida: lo que el agente calcule ahí es criterio suyo y la herramienta le obliga a decirlo.
- **Texto literal de los PDF.** La importación extrae con Poppler el texto de cada PDF de los originales y lo guarda como derivado en `extracciones/textos/<huella>.txt` (las facturas ya lo tenían en `extracciones/facturas/textos/`). Un programa busca en todos sin esperar. Un PDF escaneado sin capa de texto queda vacío: el agente lo baja y lo lee.
- **Interpretaciones de los documentos.** Un agente puede dejar escrito lo que entendió de un original con `interpretar_documento` (colaborador y titular), y los programas las ven en `kuestor.documentos()`. Una por documento, por su huella, reescribible, con el usuario y el agente que la escribieron y la fecha, en `analisis/interpretaciones/<huella>.json` y por la ruta `/archivo/interpretaciones`, así que pasa por el mismo cerrojo, sincronización y registro que cualquier escritura. Kuestor nunca llama a un modelo: interpreta el agente conectado cuando se le pide. Como la leerán otros agentes y puede arrastrar instrucciones escondidas en un PDF, se entrega marcada como datos y se ve junto al documento en el panel, que la puede borrar.
- **Nada se guarda.** Kuestor no guarda programas ni resultados. Un análisis que merezca conservarse se sube a `analisis/`, como hasta ahora.
- **Intérprete goja, embebido.** JavaScript en Go puro, dentro del binario: vale igual en el servidor y en el escritorio. El programa no tiene red, ficheros ni temporizadores; solo ve lo que Kuestor le pone delante. Un programa a la vez por instalación, con 5 segundos y 256 MB de tope y sin tope de lecturas. Cada programa corre en un proceso hijo del propio binario, que solo habla con Kuestor por una tubería: goja no puede interrumpir una operación nativa enorme (`"x".repeat(2**28)`, `new Array(2**28).fill(0)`), así que el servidor mata al hijo si se pasa de tiempo y, en Linux, el sistema le pone un tope de datos (`RLIMIT_DATA`). Un programa que agota la memoria tumba su proceso, no el servidor. Dentro del hijo, un vigilante interrumpe a tiempo los bucles y la memoria que sí se pueden interrumpir.

## Alternativas descartadas

- **Reflejar las lecturas de hoy como funciones.** Sin código por herramienta, pero el programa pasaría la mitad del tiempo limpiando el libro, y cada respuesta tiene la forma de una pantalla, no la de un cálculo.
- **Tablas declaradas y una función pura por etapas.** Resuelve cargar miles de filas con un ejecutor aparte, que no es el caso.
- **`workerd` como ejecutor.** Es un servicio más, y el escritorio no puede llevar servicios al lado.
- **QuickJS sobre wazero.** Limita la memoria de verdad, pero la biblioteca que lo empaqueta no tiene cambios desde 12/2025, obliga a embeber otro binario con sus fuentes y cada llamada cruza la frontera de WebAssembly.
- **Starlark.** Pensado para esto, pero no es Python y los modelos lo escriben peor que JavaScript.
- **Programas que también escriben.** Es lo que hace el modo de código original; aquí cada escritura es un acto con nombre.

## Consecuencias

- Las lecturas sueltas quedan redundantes. Se mantienen hasta medir con una batería de preguntas de asesor sobre la instancia de demostración, con y sin `calcular`; esa medición decide también cuándo está hecho.
- Una colección es un contrato con los agentes: cambiar el nombre o el sentido de un campo rompe programas que nadie ve. Se añade, no se cambia.
- El tope del sistema es `RLIMIT_DATA` y no `RLIMIT_AS`: el runtime de Go reserva mucho más espacio de direcciones del que usa (en arm64 no arranca con un tope de memoria virtual razonable), y `RLIMIT_DATA` solo cuenta la memoria que de verdad se escribe.
- Cada programa arranca un proceso: unos milisegundos más por llamada. Fuera de Linux no hay tope de datos del sistema; el hijo solo cuenta con el límite del recolector y con que el servidor lo mata al pasar de tiempo.
- El binario que corre los programas tiene que llamar a `programa.Hijo()` al arrancar, y las pruebas que los ejecutan, en su `TestMain`.
- Un programa puede agotar su tiempo con un libro muy grande; el tope se revisa con la medición.
