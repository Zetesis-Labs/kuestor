# Paquete 110/111: estado por capacidad

Matriz de cierre de `modelos/modelo110` respecto al módulo oficial `YT19110D`
1.1.3 para el ejercicio 2026, conforme al [ADR 0015](adr/0015-paquetes-de-modelos-independientes-de-kuestor.md).
La evidencia procede del [inventario estático](investigacion/bila-110-modulo.md)
y del [laboratorio](investigacion/bila-110-laboratorio.md) (catorce casos sintéticos
ejecutados con las clases originales). «Contrastado» significa igualdad byte a
byte con la salida Java o reproducción exacta de sus mensajes; «implementado por
fuente» significa que la regla está leída en el código original pero ningún caso
del laboratorio la ejercita todavía.

| Capacidad | Estado el 26/10/2026 | Evidencia | Pendiente |
| --- | --- | --- | --- |
| Modelo de datos: doce filas, totales, deuda, cabecera, cuenta, marcas | Implementado | `modelo.go`; partidas y campos del `MI_OBJETOS` | — |
| Cálculo (`calculosPantalla`: 34/35/36, 39 = 36, tipo de resultado) | Contrastado | 14 casos, incluidos retención igual a cantidad y complementaria | — |
| Validación de pantalla (máximos, fila vacía, cuatro reglas por fila, castellano y euskera) | Contrastado en 2 casos; resto por fuente | `errores-pantalla.txt` de `ret-igual-cant` y `ret-sin-contribuyentes` | Máximos efectivos de `TextImporte` (solo con interfaz JavaFX) |
| Validación de acción (gran empresa y periodo, datos específicos) | Contrastado en 2 casos; resto por fuente | `aviso-accion.txt` de `mensual-2m` y `mensual-2m-gran-empresa`, también desde un `BFADAT` leído con los datos específicos aportados aparte | — |
| Validación del módulo de impresión (004, 006, 073, 095, 153-157, 211, 214, 026/028, 005, 014, 203, 125) | Contrastado en 4 casos; resto por fuente | `incidencias.txt` de `ret-sin-contribuyentes`, `mensual-2m-papel`; casos limpios; `fecha-incorrecta` (028 con día, mes y año vaciados en host, RIM, XML y PDF, localidad conservada) | IBAN inválido (027/917) lo hace la plataforma |
| Fichero de datos `BFADAT` (generación y lectura) | Contrastado | 14 casos byte a byte; relectura equivalente; la lectura no deduce los datos específicos del declarante, que el fichero no lleva | — |
| Registro host `PDF110` | Contrastado | 10 casos byte a byte (los que llegan al módulo) | — |
| RIM de `NET_IMPRESO` | Contrastado | 9 casos telemáticos línea a línea | — |
| XML telemático y ZIP `.110`/`.111` | Contrastado | 9 casos: XML byte a byte en test y `formatos110`; ZIP byte a byte en `formatos110` | — |
| Huella del XML | Contrastado | Igual a la declarada por el módulo en los 9 casos, con y sin eñe | — |
| Documentos PDF (`NET_INS_IND` telemática, `PAPEL_IMPRESO_ADM`/`INT`, `HOJA_PDF` y papel de borrador con marca de agua) | Contrastado por texto y posición | 12 PDF del laboratorio palabra a palabra con tolerancia de 0,02 pt; plantilla `YTM11019.PDF` por huella, extraída del JAR y fuera del repositorio; tests con la etiqueta `laboratorio`, que `verificar-paquete110.sh` y el job ejecutan siempre y que la suite normal no compila | — |
| Intercambio JSON propio | Implementado | `intercambio_test.go` | — |
| Lectura de un XML o ZIP del módulo | Contrastado | `LeerPresentacion` regenera idénticos los 9 telemáticos del laboratorio (test) y, en `formatos110`, el XML y el ZIP que produce el JAR vigente; rechaza lo que no regenera igual | — |
| Ejercicios | 2026 contrastado; 2019-2025 señalados como no contrastados | catálogo `MODELO` | Contrastar otro ejercicio cuando haya motivo |

Fuera del alcance del paquete, por diseño: la pantalla de declarante de BILA
(datos específicos de la familia), la comprobación de hashes de instalación y
la pantalla de progreso de `N4MI`, el envío y la firma, y la aceptación por la
Sede.

Aplazado por decisión del titular el 03/11/2026, porque Kuestor no lo usa en
ninguna pantalla: la presentación colectiva (reglas 108, 109, 110, 200 y 971
con su tope de declarantes, XML, ZIP, lectura y hoja `NET_INS_COL`) y el papel
(aplazamiento y reconocimiento de deuda, RIM de los documentos de papel y
borrador, códigos de barras Code 128, que hoy quedan en blanco, y papel y
borrador en euskera). Se retoma si Kuestor llega a presentar por varios
obligados o a presentar en papel.

## Laboratorio y CI

`scripts/bila/verificar-paquete110.sh` ejecuta los catorce casos con las clases
originales, compara lo determinista con `modelos/modelo110/testdata/laboratorio/`
y después contrasta el paquete Go con `scripts/bila/formatos110`. El job
`BILA · 110/2026` repite el recorrido con el JAR vigente del catálogo. Caso que
falta para dar el paquete por completo en su alcance: una fila con retención y
cantidades a cero en cada concepto.
