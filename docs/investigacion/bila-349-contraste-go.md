# 349: primer contraste del exportador Go con el módulo Java original

Ensayo del 26/10/2026. El TXT se genera mediante `intracomunitarias.Preparar` y
`intracomunitarias.Exportar`, se lee con el parser original de BILA y se pasa
al validador del módulo 349. **No se guarda la declaración en BILA ni se abre
su interfaz; no se accede a Sede ni se presenta nada.** Todos los datos del caso
son sintéticos y no se consultan en VIES.

## Artefactos y recorrido

- Módulo oficial [YB20349D.jar](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_349/YB20349D.jar), versión 1.1.5, SHA-256 `65af392c91c62b7ee7f3c6bfe8a625e5cc4cd85ca9580f23440901015a7d2572`.
- Catálogo y dependencias fijados en los manifiestos de `scripts/bila/`.
- Imagen ejecutada: `sha256:0c57dbda4b75b90f3d392ffeb2e297ba7e62d0cd62b0b5f3fd7c778fa5bdec8f`.
- TXT generado: SHA-256 `411ff440ff71be318c656058d83092a0d8b0b4b74b6097701853ff36084966b6`.
- Ejercicio/período: 2026/02; el módulo representa febrero internamente como `2M`.

El laboratorio usa las SQLite de plataforma y modelo extraídas de los JAR y
el catálogo oficial. Las APIs de BILA crean sus tablas de usuario en un árbol
temporal. Se registra únicamente el paquete instalado y su versión para cargar
`InfoModelo`; no se insertan declaraciones ni resultados calculados por Kuestor.
La ejecución Java no tiene red y los originales están montados en solo lectura.

El recorrido original llamado es `GestorFicherosImportacionNegocioImp`:
`inicializar`, `identificaTipoRegistro`, `parseaRegistro`, `adaptaKeysObjetoPA`;
después `ImportacionFormatoOficialNegocioImp.validaImportacionFormatoOficial`.
Las comprobaciones leen las entidades `DeclaracionCompleta349` que devuelve.
No se llama a `importarDeclaracionesFormatoOficial`, que guarda los datos.

## Resultado del caso

Tres facturas del mismo proveedor francés: compras A de 100,01 y 49,99 euros,
y servicio I de 20,02 euros. Go agrupa las compras por operador y clave antes
de exportar. El TXT contiene cabecera y dos registros de operación.

BILA devuelve tres registros aceptados, cero rechazados, una declaración y
ningún error de validación. Se comprueban identidad sintética del declarante,
nombre normalizado, contacto/teléfono, ejercicio, período, operador, claves y
bases: **A 150,00; I 20,02; total 170,02**. No se pierden los céntimos ni se
fusionan bienes y servicios del mismo operador.

## Diferencia detectada y corrección en Go

El primer identificador ficticio, `FR12345678901`, pasaba la comprobación de
formato de Go, pero BILA devuelve «NIF del operador intracomunitario erróneo».
El caso admitido usa `FR11123456782`. Son identificadores de prueba; la aceptación
local no acredita que estén asignados ni dados de alta en operaciones comunitarias.

En `ValidacionPaisIntracomunitario349.validarFrancia`, el módulo comprueba nueve
dígitos de SIREN no cero después de la clave. Para clave numérica, exige que sea
igual a `(SIREN * 100 + 12) % 97`. En el caso rechazado resulta 15, no 12; en el
admitido resulta 11. Esta rama no aplica Luhn. La [fuente del Ministerio francés](https://www.economie.gouv.fr/cedef/numero-tva-intracommunautaire)
confirma la estructura de clave más nueve dígitos de SIREN; la fórmula concreta
se atribuye aquí al módulo BILA inspeccionado y ejecutado.

Se añade esa comprobación acotada al núcleo Go, utilizada al preparar y exportar.
Antes del cambio, el test de regresión falla porque admite la clave errónea,
letras en el SIREN y SIREN cero. Después pasa. Cinco vectores se comprueban tanto
en la API original Java como en el exportador público Go:

| NIF sintético | BILA y Go |
| --- | --- |
| FR11123456782 | Admitido |
| FR15345678901 | Admitido; demuestra que no se añade Luhn |
| FR12345678901 | Rechazado: clave numérica |
| FRAB12CD34EF5 | Rechazado: SIREN con letras |
| FR12000000000 | Rechazado: SIREN cero |

La comprobación de claves francesas alfanuméricas sigue siendo estructural en
Go: su control específico de BILA no se ha trasladado. No se declara paridad de
todas las validaciones de Francia ni de otros países. VIES y la revisión ROI
siguen siendo comprobaciones independientes.

El negativo cambia únicamente el NIF-IVA de las dos operaciones en el TXT
aceptado. El parser admite la estructura y el validador devuelve dos errores.
**`isResultado()` puede ser `true` aun con errores:** el ensayo exige además
que la lista de errores esté vacía y que las entidades coincidan con el caso.

## Lo que queda abierto

Este resultado acredita un contraste de lectura y validación local para el
caso A/I mensual descrito. Quedan guardar/reabrir en BILA, salida documental,
otros períodos y supuestos del alcance, y aceptación por Sede. BILA-01 y
BILA-03 no se cierran con este ensayo parcial. Instrucciones reproducibles en
[el laboratorio](../../scripts/bila/README.md).
