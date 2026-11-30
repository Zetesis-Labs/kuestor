# Aplicación de escritorio

La cáscara Tauri de `escritorio/` abre el panel de Kuestor en Windows y macOS. El selector ofrece una instancia **en este equipo** o la dirección HTTPS de una instalación existente. El modo remoto usa la base y el servidor de la instalación elegida. El modo local arranca el ejecutable Go empaquetado y abre su dirección `127.0.0.1`; cuando se cierra la ventana, se cierra su entrada estándar y se espera hasta 35 segundos para que termine con orden; después, si está activada, se hace la copia automática. Al crear una instalación local se puede elegir cifrar la base de datos; la clave queda en el llavero del sistema y los documentos se guardan aparte.

## Entrar en un servidor con una llave de seguridad

Al pulsar «Entrar con» en la ventana remota, Kuestor abre el proveedor de identidad en el navegador habitual del equipo. Allí se utiliza la YubiKey. Al terminar, la ventana de Kuestor recupera el foco y muestra el panel. Se puede cerrar la pestaña del navegador.

La instalación remota debe admitir la entrada de escritorio. La dirección de retorno registrada en Keycloak sigue siendo `https://<servidor>/acceso/oidc/vuelta`. Tras verificar la identidad, el servidor devuelve al equipo un código breve de un solo uso. Solo la ventana que inició el acceso dispone del verificador necesario para canjearlo por su sesión. La ventana de escritorio escucha durante la identificación en un puerto temporal de `127.0.0.1`. Mientras dura la identificación, el puerto, el estado y el reto de la ventana viajan en la cookie del navegador, firmados por el servidor y con su caducidad: un intento que no termina no ocupa nada en el servidor, así que nadie puede agotar la entrada de los demás. El servidor solo guarda en memoria, durante un minuto, los códigos de quien ya se identificó. La firma usa una clave del proceso: al reiniciar el servidor, una identificación a medias hay que empezarla de nuevo.

## Copias de seguridad

La primera pantalla ofrece, con la instancia cerrada, «Hacer copia ahora», «Copia automática» y «Restaurar una copia». La copia es la misma que la del servidor ([ADR 0022](adr/0022-copia-portable-entre-servidor-y-escritorio.md)): un fichero `.age` cifrado con una contraseña de al menos 10 caracteres, que lleva la base, los documentos y el certificado. Se restaura en otro equipo o en un servidor, y una copia del servidor se restaura aquí.

- **Copia automática.** Se elige una carpeta, mejor en otro disco o en una carpeta sincronizada, y una contraseña, que queda en el llavero del sistema. Al cerrar la ventana, después de parar el servidor local, se hace una copia si todavía no hay ninguna de ese día (`kuestor-automatica-AAAAMMDD-HHMMSS.age`) y se borran las automáticas más antiguas para dejar cinco. Las copias hechas a mano no se tocan. Si falla, o si no pudo borrar las antiguas, el motivo queda en el registro de la ventana y la primera pantalla lo muestra la siguiente vez; también avisa cuando la última copia automática tiene más de una semana.
- **Restaurar.** Se elige la copia, se escribe su contraseña y se decide si cifrar la base nueva. Si en el equipo ya hay una instalación, se aparta entera a una carpeta hermana `<carpeta de datos>.anterior-AAAAMMDD-HHMMSS` y la ventana dice dónde quedó; si la restauración falla, vuelve a su sitio. Se entra con el correo y la contraseña que se usaban donde se hizo la copia.

## Agentes en este equipo

En Conexiones › Agentes, «Permitir agentes en este equipo» abre una sesión de agente «Este equipo» para quien está en la ventana y deja su token, con el puerto de este arranque, en `mcp-local.json` de la carpeta de datos (0600). Cada arranque renueva la sesión y apunta el puerto nuevo; si la sesión ya no existe, quita el fichero. El cliente MCP lanza `kuestor mcp -datos <carpeta de datos>` (el panel muestra la orden exacta para Claude Desktop y Claude Code), que pasa la entrada y la salida estándar a `/mcp` del servidor local. «Dejar de permitirlos» retira la sesión y quita el fichero. Aquí no hay OAuth: el servidor solo escucha en `127.0.0.1` y Claude conecta los MCP remotos desde la nube (ADR 0023).

## Registro de la ventana

La ventana anota en `kuestor.log`, dentro de la carpeta de registros de la aplicación (`~/Library/Logs/<identificador>/` en macOS, `%LOCALAPPDATA%\<identificador>\logs\` en Windows), lo que falla en la entrada con el proveedor, un apagado del servidor local que no termina bien y el resultado de cada copia automática. Nunca anota códigos, verificadores ni estados. Pasado 1 MB, el registro se aparta a `kuestor.log.1`.

## Contrato con `kuestor servir`

- La cáscara ejecuta `kuestor servir -escritorio` y añade `-cifrar-base` solo si se eligió al crear una instancia nueva. `KUESTOR_DATOS_ESCRITORIO` apunta a la carpeta de datos de la aplicación y `KUESTOR_PANEL` al recurso `panel/` del paquete. Pasa asimismo las rutas de las tres plantillas oficiales mediante `KUESTOR_PLANTILLA_349`, `KUESTOR_PLANTILLA_IVA_303` y `KUESTOR_PLANTILLA_IVA_390`.
- Mantiene abierto stdin durante la sesión. EOF inicia el apagado ordenado; solo tras 35 segundos sin salida se termina el proceso. El servidor sale con código 1 si no termina a tiempo las peticiones en curso o el cierre del árbol de trabajo; la ventana anota en su registro cualquier salida que no sea 0, o el cierre a la fuerza, y entonces sale ella también con código 1.
- La **primera línea** de stdout debe ser `http://127.0.0.1:<puerto>/` o la misma URL con `#alta-local=<token>`. Se rechaza cualquier otra dirección. El servidor debe haber enlazado el puerto antes de emitir la línea.
- stderr y el resto de stdout se drenan para no bloquear el proceso. No se muestran al contenido web.
- El servidor garantiza una única instancia local por carpeta mediante un bloqueo de fichero.
- Las copias usan `kuestor copia <orden> -escritorio` con el mismo `KUESTOR_DATOS_ESCRITORIO`: `estado`, `crear -destino`, `configurar -carpeta | -desactivar`, `restaurar -origen [-cifrar-base]`, `automatica` y `anotar-fallo`, con la que la cáscara deja anotado el motivo cuando la copia automática no llega a terminar (no arranca, se pasa de 30 minutos o el servidor no se detuvo bien). La contraseña, o el motivo, llega en la primera línea de stdin y la respuesta es una línea JSON en stdout; si falla, `{"error": "…"}` y código 1. Los diálogos para elegir fichero o carpeta los abre la cáscara con `tauri-plugin-dialog`; el contenido web no recibe permisos de ficheros.

## Empaquetado

La selección de instancia es la entrada `panel/selector.html`, hecha con React y los controles shadcn/ui del panel. El panel de trabajo también sale de `panel/dist` y lo sirve el ejecutable Go. [Tauri exige un sidecar con sufijo de plataforma](https://v2.tauri.app/develop/sidecar/) y [permite añadir el panel como recurso](https://v2.tauri.app/develop/resources/). El guion `pnpm preparar <target-triple>` genera el panel, descarga o comprueba las plantillas y compila el sidecar con `-tags kuestor_escritorio` para el objetivo indicado:

| Objetivo | Paquete Tauri |
| --- | --- |
| `aarch64-apple-darwin` | `.app` / `.dmg` |
| `x86_64-apple-darwin` | `.app` / `.dmg` |
| `x86_64-pc-windows-msvc` | NSIS o MSI |

En una máquina o contenedor apropiado **para ese sistema**:

```sh
cd escritorio
pnpm install --frozen-lockfile
pnpm preparar <target-triple>
pnpm tauri build --target <target-triple>
```

El guion fija `GOOS`, `GOARCH` y `CGO_ENABLED=0` para el sidecar. Usa Python 3 para preparar las plantillas y verifica sus huellas antes de copiarlas. El hook `beforeBuildCommand` de Tauri solo verifica que los recursos existen y tienen contenido; no compila Go ni el panel en el anfitrión. El paquete incluye `LICENSE` de Kuestor, avisos de `third_party/licencias/`, PDF417, Poppler y FreeType bajo `licencias/`. La distribución Tauri de cada sistema debe ejecutarse en su sistema (macOS para `.app`/`.dmg`, Windows para el instalador). Cada versión que crea release-please construye los instaladores de los tres objetivos en runners de GitHub y los adjunta a la versión, junto a las fuentes de Poppler (`.github/workflows/escritorio.yaml`); no se firman ni se notarizan. Para adjuntarlos a una versión ya creada se lanza ese flujo a mano con su etiqueta; sin etiqueta construye la rama elegida y deja los instaladores como artefactos del flujo, para ensayar un cambio antes de publicarlo. Hay que comprobar antes las dependencias de escritorio indicadas por [Tauri](https://v2.tauri.app/start/prerequisites/) y que el binario Go completo compila para el objetivo elegido.

## Aislamiento y comprobaciones

La ventana `selector` es la única que recibe una capacidad Tauri. Además, cada comando comprueba que lo llamó esa ventana desde su página local. La ventana `contenido` tiene otra etiqueta y ninguna capacidad: ni el panel local ni una web remota reciben permisos de shell o archivos. Tauri aplica el contexto de origen a IPC tras navegar a una URL remota; no se concede ninguna capacidad `remote` ([autoridad en tiempo de ejecución](https://v2.tauri.app/security/runtime-authority/), [comportamiento de navegación](https://docs.rs/tauri/latest/tauri/webview/struct.Webview.html#method.navigate)). La dirección remota se limita a HTTPS sin credenciales en la URL.

En Apple Silicon se verificó que la aplicación arranca en el selector sin iniciar el servidor. Una prueba con WebKit en macOS ejecutó el servidor y el panel del paquete, creó una base cifrada, dio de alta al titular e importó tres CSV sintéticos. Después de cerrar el servidor mediante EOF y volver a entrar con la clave del Llavero, comprobó los dos registros del libro, las cuotas de IVA y el CSV original. El servidor completó el recorrido sin peticiones HTTP externas. La instancia solo consulta Holded cuando su propio titular ha configurado esa conexión. En Chromium se probaron la elección de cifrado y el envío de la dirección remota al comando Tauri.

En la prueba interactiva en Apple Silicon se usó un identificador de aplicación exclusivo de pruebas. Desde el selector nativo se abrió la instancia local con cifrado y se comprobó que el servidor hijo escuchaba en el bucle local. Tauri guardó la base en una carpeta propia de Application Support y accedió al Llavero de inicio de sesión. Cambiar `HOME` o `CFFIXED_USER_HOME` para abrir la ventana puede hacer que macOS busque un llavero inexistente y ofrezca restablecerlo. Se debe cancelar ese aviso.

Se generaron aplicaciones para los dos tipos de Mac con firma ad hoc. Por decisión del titular las pruebas de ejecución de macOS se hacen en Apple Silicon. El paquete Intel queda sin prueba de ejecución. En la ventana nativa de Apple Silicon se importaron los tres CSV sintéticos. Al pulsar el botón rojo terminaron la aplicación y el servidor local, y se liberó el puerto. Al reabrir la instancia se mantuvo la sesión, se recuperó el ejercicio 2026 con el mismo resultado del primer trimestre (−105,00 €) y los tres CSV figuraban en Documentos → Datos y fuentes → Fuentes registradas. En modo remoto, el selector abrió por HTTPS la pantalla de acceso de una instancia desplegada. Se comprobó que el proceso Tauri seguía activo sin iniciar el servidor Go local. En la prueba de acceso con Keycloak y una YubiKey, el proveedor mostró «Passkey Error» antes del retorno al panel. Con el cambio de acceso, el paquete de Apple Silicon abrió el navegador habitual y volvió al panel «Primer ejercicio» de un titular sintético en una instancia HTTPS con proveedor OIDC simulado. Frente al servidor 0.7.1 mostró el aviso de actualización. La comprobación con la YubiKey física en Teller requiere actualizar ese servidor. Quedan pendientes la firma con Developer ID y la notarización para distribución pública. La versión para pruebas de Windows se describe a continuación.

## Windows x64

Se generó un instalador NSIS x64 con la compilación cruzada GNU en un contenedor Linux y se inspeccionó que contiene la cáscara Tauri, el ejecutable Go, `WebView2Loader.dll`, el panel, las plantillas y las licencias. La [compilación cruzada NSIS de Tauri](https://v2.tauri.app/distribute/windows-installer/#build-windows-apps-on-linux-and-macos) es experimental; Tauri documenta MSVC como objetivo oficialmente soportado. El instalador está sin firma y aún no se ha ejecutado en Windows. La compilación y la inspección del paquete no prueban que funcione el alta ni la reapertura en ese sistema.

El equipo de destino necesita [Microsoft Edge WebView2 Runtime](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution); Tauri usa por defecto un instalador que lo descarga si falta ([opciones de WebView2](https://v2.tauri.app/distribute/windows-installer/#webview2-installation-options)). Además, la DLL Windows x64 incrustada por Turso importa `VCRUNTIME140.dll`: se necesita [Microsoft Visual C++ Redistributable v14 x64](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist/) instalado en el equipo. No se incluye ese redistribuible en el paquete; [Microsoft condiciona su distribución a la licencia de Visual Studio](https://learn.microsoft.com/en-us/cpp/windows/redistributing-visual-cpp-files). Si Turso no puede cargar su DLL, Kuestor devuelve un error de arranque con este requisito en lugar de un panic del controlador.
