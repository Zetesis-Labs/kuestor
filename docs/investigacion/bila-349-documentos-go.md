# Documentos del modelo 349 en BILA 1.1.5

## Alcance comprobado para el ejercicio 2026

Se ejecutó `YB20349D.jar` 1.1.5 con sus dependencias originales en el laboratorio
sin red. Las entradas y salidas de contraste son sintéticas y viven bajo
`/Users/ruben/.cache/kuestor/bila-lab/`; los binarios del proveedor no se
incorporan al repositorio.

| Recorrido | Resultado del módulo original | Salida Go |
| --- | --- | --- |
| Borrador en papel individual | PDF de tres páginas: `PAPEL_IMPRESO_DECLAR`, `HOJA_PDF`, `SOPORTE`; marca de borrador | `GenerarImpresoPDF` compone tres páginas sobre la plantilla original recibida como bytes. |
| Borrador en papel colectivo | PDF de cinco páginas para dos declarantes: dos pares `PAPEL_IMPRESO_DECLAR`/`HOJA_PDF` y una hoja `SOPORTE` con los totales del presentador. | `GenerarImpresoColectivoPDF` conserva orden y totales del lote. |
| Papel final 2026 | Rechazo `908.GRV` al no aportar fichero telemático. La rama de papel presentador final queda fuera del recorrido 2026. | Error explícito `908.GRV`; no se ofrece como impreso final. |
| Telemática individual castellano | Carátula `NET_INS_IND`, un documento `NET_IMPRESO` de 18 líneas RIM emitido dos veces, BFANET y ZIP `.349`. | `GenerarDocumentoPDF` para la carátula informativa y `GenerarRegistrosImpresion` para RIM. XML y ZIP corresponden a los módulos de formatos. |
| Telemática individual euskera | Página 6 de la plantilla (`NET_INS_IND`), `YB34921E` página 12 en RIM. | Idioma `E` en ambas funciones; campos dinámicos traducidos y renderizados. |
| Telemática colectiva, dos declarantes | Carátula `NET_INS_COL`, tres `REG` de impresión en BFANET (presentador y dos declarantes); el módulo invoca cada RIM dos veces. | `LotePresentacion`, `GenerarCaratulaColectivaPDF` y `GenerarRegistrosImpresionColectivo` devuelven tres documentos RIM. |
| Sustitutiva con rectificación por importe | `NET_INS_IND` y 21 líneas RIM con marca sustitutiva, número/base de rectificaciones, también comprobado en euskera. | Los 21 registros RIM castellanos coinciden con el original; la modalidad euskera se renderiza con `Ordezkoa`. |

La carátula telemática incluye expresamente «Hoja Informativa no válida como
justificante de presentación» en la plantilla. Ni su PDF ni los RIM acreditan
un envío aceptado por la sede. Los campos de envío, sello de aceptación y liquidación deben
venir de la presentación real. El sello local de impresión se aporta al
generador y no acredita esa aceptación. Los RIM contienen marcadores como
`($0001$NUM_LIQUIDACION$)` para el sistema que efectúa la presentación.

## Plantilla y composición

`DocumentoPDF.Plantilla` recibe los bytes externos de `YB34920.pdf`. Se
comprueba SHA-256
`ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e`.
La plantilla del proveedor tiene doce páginas: pares castellano/euskera de
papel declarante, hoja de códigos, carátula telemática, soporte, papel
presentador y hoja `NET_IMPRESO`. El paquete Go no contiene la plantilla, ni
necesita Java, base de datos, Kuestor o servicios de red en ejecución.

Los campos se componen con los datos de la declaración y con
`ContextoDocumento` (metadatos de fichero, sello de generación, firma o presentación), siempre
aportado por el consumidor. Los importes del modelo se expresan como céntimos;
los números de punto flotante sólo intervienen en geometría PDF. La ruta RIM
preserva los marcadores de sede. Los documentos PDF informativos emplean las
páginas de la plantilla, con superposición de texto; una plantilla distinta se
rechaza por huella.

## Evidencia reproducible

- Ensayo Java: `scripts/bila/EnsayoPDF349.java`, ejecutado mediante
  `laboratorio.py --ensayo EnsayoPDF349 --salida /resultados` dentro de la imagen
  offline `kuestor-bila-lab:inicial`. Los ficheros `BFADAT.txt`, marcadores
  `telematico`, `sin-borrador` y `euskera` fijan el caso.
- Directorios de resultados externos: `resultados-pdf-borrador`,
  `resultados-pdf-historico`, `resultados-pdf-traza`,
  `resultados-pdf-colectivo`, `resultados-pdf-colectivo-borrador`,
  `resultados-pdf-euskera`, `resultados-pdf-rect-sust` y
  `resultados-pdf-rect-sust-euskera` bajo el caché citado arriba. Contienen PDF,
  `BFAINFO.txt`, `BFANET.txt` y `RIM-*.txt` cuando corresponden.
- El caso colectivo terminó con `errores=[]`, PDF válido, tres `REG` en
  `<IMPRESOS>` de BFANET y tres RIM distintos de 18 líneas. Los tres RIM Go
  coinciden línea por línea con `RIM-01..03-NET_IMPRESO.txt` tras decodificar
  Latin-1 del original. En el individual, el RIM de 18 líneas y BFANET de
  8981 bytes se compararon con igualdad exacta. El caso sustitutivo con
  rectificación terminó con `errores=[]` y 21/21 líneas RIM iguales.
- `scripts/bila/documentos349/main.go` genera PDFs Go y casos de entrada
  sintéticos a partir del BFADAT individual y la plantilla externos. Sus
  argumentos son `plantilla`, `directorio-salida`, `BFADAT.txt`, `.349`, fecha
  `DD/MM/AAAA` y, opcionalmente, un `.349` colectivo. Las variables
  `BILA_RIM_FECHA`, `BILA_RIM_HORA`, `BILA_RIM_SELLO` y sus equivalentes
  `BILA_RECT_RIM_*` fijan los RIM para comparar con capturas Java.
- Se renderizó la carátula colectiva Go con Poppler (`pdftoppm`) y se verificó
  visualmente la posición de periodo, tipo, presentador y contadores frente al
  PDF original. También se extrajo el texto de las carátulas castellana y
  euskera con `pdftotext -layout`. Los archivos renderizados permanecen en el
  caché externo.

Prueba normal en el devcontainer:

```sh
docker exec -w /workspace/.worktrees/plan-bila kuestor_devcontainer-app-1 go test ./modelos/modelo349 -count=1
```

El oráculo original se ejecuta en el laboratorio aislado. Las pruebas Go
normales no dependen de la plantilla ni de los binarios externos y verifican
errores de contexto, selección de modalidad y estructura RIM observada.

## Diferencias detectadas al ampliar el contraste

La generación desde datos Go incluye el registro 8 de contacto/representante.
En la ruta externa `BFA=N`, el módulo original añade la marca de origen `2`
cuando procesa ese registro; un soporte anterior sin registro 8 conserva el
espacio. La fachada Go deriva la marca del soporte efectivamente generado.
La captura sintética de `testdata/bfanet-individual.xml` procede de la ejecución
Java del 26/10/2026, 00:01:10, con registro 8; no se ha retocado su contenido.

Las rectificaciones en `DATOS` del BFANET conservan tipo de registro `2`.
El tipo `9` pertenece al HOST empleado en PDF417 y no se reutiliza en el
fichero telemático. El contraste de la sustitutiva con rectificación detectó
esta diferencia y dejó una prueba de regresión específica.

BILA toma por separado el instante de los registros de impresión y el del
fichero. El contraste de rectificaciones de otros datos observó una diferencia
de un segundo: RIM 00:06:15 frente a R0 00:06:14. `ContextoDocumento` admite
`FechaCreacionFichero` y `HoraCreacionFichero` opcionales para preservar ese hecho;
si se omiten, ambos usan el instante explícito de generación. El comparador
conserva los dos valores originales y no elimina ni tolera diferencias en el
XML. La captura de este caso constituye otro fixture de la suite normal.
