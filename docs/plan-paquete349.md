# Paquete Go del 349: contrato y cierre independiente

[ADR 0015](adr/0015-paquetes-de-modelos-independientes-de-kuestor.md), 26/10/2026.
`modelos/modelo349` implementa la biblioteca del 349 de Bizkaia para **2026**.
Paquete completado y contrastado en el PR #27. La integración en Kuestor,
las pantallas y la aceptación por Sede se entregan por separado.

## Referencia y límite

Referencia: **YB20349D 1.1.5**, SHA-256
`65af392c91c62b7ee7f3c6bfe8a625e5cc4cd85ca9580f23440901015a7d2572`.
Se fija también la plataforma N4BILA 1.1.62 y LIBS 1.0.1 en el laboratorio.
El catálogo asigna el módulo a 2025/2026; la biblioteca declara 2026 y rechaza
los demás ejercicios de declaración. Las rectificaciones reciben su ejercicio
previo y aplican las reglas históricas correspondientes.

La biblioteca posee datos, cálculos, validaciones, lectura, generación y
documentos. Recibe el declarante y las operaciones, sin tipos internos de Kuestor.
No consulta LROE, VIES o ROI; no usa SQL, S3, sesión, Java ni red. La instalación,
la interfaz y la base de datos de BILA son infraestructura de referencia y no
forman parte de la biblioteca. Importar archivos Access de instalaciones antiguas
es una migración de esa plataforma, no una dependencia del paquete.

## Matriz de implementación y contraste

| Bloque | Implementación | Evidencia |
| --- | --- | --- |
| Datos y dinero | Declaración propia, importes en céntimos, ausencia explícita, totales calculados con error ante desbordamiento/capacidad | Pruebas públicas de totales, ausencias, cambio de datos y límites monetarios |
| Diez claves | A/E/H/I/M/S/T/R/D/C, con datos y controles del sustituto de C | Las diez claves ejecutadas en `OperacionNegocioImp`; casos negativos por país/clave/sustituto |
| Períodos | Mensuales, trimestrales y bimestrales truncados, marca de cambio; anual rechazado para 2026 | Catálogo original, importador y comparaciones de períodos ejecutadas en Java |
| Rectificaciones | Importe, otros datos y ambas marcas; períodos anteriores, cuatro años, base cero de anulación, baja/alta de datos | Reglas Java directas, formatos y pruebas Go; una rectificación de otros datos genera dos registros |
| Modalidad | Ordinaria y sustitutiva | Marca del formato original; los trece ceros de reserva no son un número de declaración anterior |
| Identificación | NIF del declarante, nombre según tipo, NIF-IVA por país, representantes y contacto | Fixtures de 52 respuestas comunitarias, cinco NIF españoles y nombres; fórmulas FR/NL/LV específicas y validadores N4LI |
| Integridad de entrada | País/clave/identidad, pertenencia de registros, cifras y contadores estrictos, duplicados, límites | Casos de rechazo Go y resultados del original; no se acepta un resultado Java solo por `isResultado=true` |
| Soporte | Lectura/generación individual y colectiva, representantes, Latin-1, edición y conservación de campos técnicos | Registros originales Java de 500/300/400 bytes; importador acepta el soporte A/I de la biblioteca y rechaza el negativo |
| HOST e intercambio | HOST 1/2/9 para salidas; JSON propio versionado para guardar la declaración completa | HOST contrastado con salidas originales; JSON preserva ausencias y antecedentes, sin atribuirle compatibilidad BILA |
| Telemático | BFANET, RIM, ZIP, hash y lectura; metadatos de generación explícitos | BFANET, RIM y ZIP completo idénticos al original en el corpus de presentación: individual C/E, colectiva, rectificaciones y ejemplos oficiales adaptados; metadatos originales explícitos. [Contraste binario](investigacion/bila-349-zip.md) |
| Documentos | Plantilla oficial externa con huella verificada; borrador y carátulas | Borradores individuales de tres páginas y colectivos de cinco; carátulas C/E y RIM originales, rechazo 908.GRV; inspección visual Go |

El detalle de reglas, métodos de referencia, nombres de pruebas y distinciones
entre comprobación estática y ejecución está en
[reglas del núcleo](investigacion/bila-349-reglas-go.md) y
[documentos](investigacion/bila-349-documentos-go.md).
Una muestra de NIF no demuestra matemáticamente todas las posibles entradas;
no se confunde esa limitación con una consulta censal o VIES.

## Documentos aplicables en 2026

La plantilla `YB34920.pdf` tiene doce páginas, alternando castellano y euskera.
Las siete denominaciones del catálogo no son siete canales de presentación.

- Borrador: `PAPEL_IMPRESO_DECLAR`, `HOJA_PDF` y `SOPORTE`, tres páginas;
  Java deja vacías las áreas de códigos del borrador y marca su falta de validez.
  En colectivo genera un par de hojas por declarante y un soporte común.
- Telemática: `NET_IMPRESO` genera los registros RIM de datos; `NET_INS_IND`
  y `NET_INS_COL` son carátulas de fichero para presentación individual/colectiva.
  Una carátula de fichero no es un justificante de aceptación de Sede.
- Papel final: el módulo rechaza el canal sin fichero Internet desde 2021
  con **908.GRV**, tanto individual como colectivo. No se habilita en Go para
  2026 solo porque existan la plantilla o `PAPEL_IMPRESO_PRESEN` en el catálogo.

El codificador PDF417 se investigó y contrastó como componente histórico:
Java y Go se decodifican con ZXing y reconstruyen el mismo HOST/control BFA
comprimido, con segmentación macro. No convierte el papel en canal válido de
2026 y no es una dependencia del fichero telemático.

## Uso y reproducción

[API y ejemplo](../modelos/modelo349/README.md).
`GenerarPresentacion` prepara, valida y deriva el formato y los registros de
impresión a partir de la declaración; el consumidor aporta fecha, hora y sello
local de generación. No necesita construir XML, cadenas adicionales ni RIM.
El sello local del módulo no es el sello de aceptación de Sede. Los marcadores
que completa Sede se conservan en el formato.

```sh
# Suite normal dentro del devcontainer: sin BILA ni servicios externos
go test ./modelos/...

# Ensayos de contraste originales, en el anfitrión con Docker
bash scripts/bila/verificar-paquete349.sh ~/.cache/kuestor/bila-lab
```

El laboratorio verifica hashes y ejecuta Java 8 oficial sin red. Conserva fuera
del repositorio los JAR, SQLite, plantilla y resultados PDF. Los fixtures
versionados contienen casos sintéticos y adaptaciones documentadas de ejemplos
publicados por Bizkaia, con las salidas del Java original.
La suite de CI incluye `./modelos/...`.

## Cierre y continuación

El paquete 349/2026 queda implementado, revisado y contrastado para la matriz
anterior. La suite normal cubre dinero, identidad, integridad y formatos; el
laboratorio reproduce los casos contra el módulo original. Las diferencias
intencionadas y el alcance de cada comprobación están documentados.
La integración pendiente no impide cerrar una biblioteca; una carátula o un TXT
aceptado tampoco bastan para cerrarla. La prueba de guardado/reapertura de BILA
pertenece al laboratorio de plataforma BILA-01, no a la persistencia del paquete.

En el mismo PR #27, R08 adapta el LROE, amplía los datos y recorridos del panel
y vincula sus salidas al expediente. Sustituye la implementación A/I anterior
sin hacer que la biblioteca importe Kuestor; la [matriz del producto](modelo349.md)
distingue los recorridos integrados de las capacidades solo disponibles en la biblioteca. La aceptación externa
en Sede se verifica aparte; no se ha presentado ninguna declaración de prueba.

## Regresión frente a publicaciones de BILA

Cada paquete de modelo debe incorporar dos contrastes: la suite local compara
sus salidas completas contra muestras capturadas del Java de referencia, y
GitHub Actions descarga el módulo oficial vigente y ejecuta los mismos casos
frente a Go. Un cambio de versión o formato debe quedar visible; no se regeneran
los resultados esperados automáticamente ni se normalizan diferencias del ZIP.

La primera matriz es la del 349. Los paquetes 303/390 y posteriormente 110/190
incorporarán su propio generador de casos y su comparación al implementarse;
no se anuncia cobertura Java–Go de paquetes que todavía no existen. Los casos
oficiales preservan cifras y resultados publicados y documentan las identidades,
fechas o campos sintéticos necesarios para ejecutarlos.
