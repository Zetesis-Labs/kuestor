# Preparar el modelo 349 de Bizkaia

En **Impuestos → Intracomunitarias · 349**, Kuestor prepara el 349 del obligado activo con el paquete independiente `modelos/modelo349`. La generación nueva está contrastada para **2026, YB20349D 1.1.5**. Los expedientes históricos conservan sus documentos; no se promete regeneración fiscal de otros ejercicios.

## Recorrido

1. Elegir mes o trimestre y confirmar la periodicidad; el segundo mes permite un bimestre truncado. El umbral trimestral depende de entregas y prestaciones, no de las compras.
2. Indicar contacto y teléfono. La identidad del declarante viene del obligado activo. Confirmar declaración ordinaria no presentada o elegir sustitutiva, identificando la declaración anterior y el motivo.
3. Revisar el libro: compras A/I con clave LROE 09 exclusiva y entregas/prestaciones E/S/T/M/H. Cada clasificación confirma operador, mes de devengo y documento que lo respalda. La fecha de recepción del LROE no decide automáticamente el devengo del 349. M es entrega posterior a importación exenta; H es la realizada por representante fiscal.
4. Abrir **Operaciones adicionales y rectificaciones** cuando falten hechos en el libro. Se admiten las diez claves A/E/I/S/T/M/H/R/D/C, incluido el destinatario sustituto de C. Cada entrada tiene identificador y fuente; no debe repetir una operación ya recogida en el libro.
5. Para una rectificación anterior, indicar período original, operación y base anteriores, datos y base corregidos, tipo de cambio y fuente. Un abono del libro se vincula a esa rectificación: se comprueba identidad, período y diferencia de importes. El importe rectificado es la nueva base, no el importe negativo de la devolución.
6. Guardar, revisar los totales y resolver los bloqueos. Se pueden guardar datos incompletos para continuar más tarde; descargar y conservar una versión preparada requieren que la revisión esté completa. El servidor rechaza también las descargas que intenten usar decisiones sin guardar.
7. Descargar el formato necesario o ir a **Ficha del período** para conservar una versión con sus documentos. La declaración y el justificante se incorporan después a esa ficha. Preparar o descargar no presenta nada ante Hacienda.

## Salidas y capacidades

| Capacidad | Paquete independiente | Integración Kuestor |
| --- | --- | --- |
| Diez claves, sustituto C, rectificaciones y sustitutiva | Implementado y contrastado con Java | Formulario, revisión, guardado por período y versión del expediente |
| Mes, trimestre, bimestre truncado | Implementado | Selector y confirmaciones; devengo explícito |
| TXT de soporte | Lee y genera | Descarga y original en expediente; ISO-8859-1/CRLF, registros 1/2 y adicional 8 del perfil actual |
| Fichero telemático `.349` | BFANET, RIM y ZIP contrastados | Generación individual y conservación; sello local de borrador, sin envío ni justificante |
| JSON de intercambio | Lee y genera declaración completa | Descarga y conservación como documento preparado; no es un fichero oficial ni un importador de decisiones de Kuestor |
| PDF | Plantillas oficiales, C/E, borradores individuales/colectivos y carátulas | Borrador individual en castellano y conservación; plantilla fijada por SHA-256 |
| Presentación colectiva y presentador externo | Implementado | No expuesto: el recorrido actual opera sobre un solo obligado activo |
| Lectores de formatos externos y HOST/PDF417 histórico | Implementado en biblioteca | No son importadores del libro ni de decisiones del panel |
| Firma y transporte de la presentación | Externos a la biblioteca | Pendientes de contrato/ensayo oficial; no implementados |

La imagen de producción y el devcontainer extraen la plantilla oficial durante su construcción y verifican tanto el JAR como el PDF. No ejecutan Java en el producto. Si falta la plantilla, la pantalla explica que no hay PDF disponible; TXT, `.349` y JSON siguen disponibles. La instalación manual puede usar `KUESTOR_PLANTILLA_349`; el contenido debe coincidir con la versión fijada.

El contraste local con Java no acredita aceptación de Sede. Sigue pendiente el ensayo externo de importación/guardado y canal aplicable. [Contrato del paquete](plan-paquete349.md), [investigación del canal](investigacion/modelo349-bizkaia.md).

## Persistencia e integridad

`asistencia/modelo349.json` conserva clasificaciones con la huella de cada anotación, datos adicionales por período, revisión ROI e historial VIES. Mantiene compatibilidad con archivos anteriores sin datos adicionales. Las huellas del libro y de las decisiones impiden sobrescribir cambios de otra sesión. Si cambia o desaparece una anotación, su clasificación exige revisión o descarte con motivo.

La [ficha del expediente](guia-expediente-declaracion.md) congela cifras, fuentes y huellas, declaración calculada y decisiones completas. Conserva TXT, intercambio JSON, `.349` y PDF cuando la plantilla está disponible como **documentos preparados**, nunca como justificantes. Una nueva preparación no sustituye los originales anteriores. PostgreSQL y S3 son la persistencia; el árbol local es caché. Los lectores no pueden guardar, consultar VIES ni generar documentos.

Las rectificaciones conservan también su número y base total para contrastar la presentación: si el documento no permite leer esas cifras, el contraste queda pendiente. No se infieren ceros ni se declara verificación a partir de la descarga local.

**Límite conocido (auditoría del 26/10/2026, H19).** La instantánea del 349 fija siempre `rectificaciones` y `base_rectificaciones`, también cuando valen `0` y `0.00` (`internal/servidor/declaracion.go:97-98`); el contraste exige que la declaración observada traiga cada cifra de la versión (`internal/nucleo/expedientes/hechos.go:176-183`) y `observarDeclaracion` solo rellena esas dos claves si el PDF las contiene (`internal/servidor/declaracion.go:509-514`). La hoja oficial omite NUM003/PART004 cuando son cero, así que un 349 ordinario sin rectificaciones queda con el contraste de la declaración pendiente («Cifra rectificaciones ausente o distinta») frente a un justificante real de Sede; la prueba `internal/servidor/modelo349_contraste_test.go` usa un PDF sintético con una rectificación y no cubre este caso. La política de no inferir ceros se mantiene a propósito: resolverlo exige decidir si la instantánea deja de fijar las claves a cero o si el contraste admite su ausencia solo cuando la versión las tiene a cero, y comprobarlo con un PDF real de Sede.

Las ventas del libro no traen `Base imponible N`, que es una columna de los gastos: llevan sus bases en el desglose (`D.Fact.: `, `D.Prest.Servicios: ` o `D.Entr.Bienes: ` seguido de `Sujeta exenta.Base imponible exenta N`, `Sujeta no exenta.Base imponible N` o `No sujeta.Importe N`). `intracomunitarias.Preparar` bloquea con `cuota_repercutida` las que llevan cuota y con `desglose_venta_mixto` las que mezclan líneas no exentas con exentas o no sujetas. De las demás, la base del 349 es la suma de sus líneas exentas y no sujetas, y la causa de cada línea tiene que corresponder a la clave con que se declara: una entrega (E, T, M o H) solo admite líneas exentas por el artículo 25 de la Norma Foral (`E5`) y una prestación de servicios (S) solo líneas no sujetas por reglas de localización (`RL`). Si alguna línea lleva otra causa, o ninguna, la operación queda fuera con el aviso `causa_no_corresponde`; sin líneas o con un importe ilegible, con `base_invalida`. Un abono (suma negativa) se trata como rectificación, igual que en las compras.

## VIES, ROI y posibles omisiones

Los gastos con indicios comunitarios sin clave 09 se muestran aparte: país UE o NIF-IVA son indicios, no prueba del tratamiento fiscal. No se suman como adquisiciones ni se ocultan por tener IVA deducible cero. Hay que resolver la calificación del libro antes de clasificarlos. No se deduce el transporte a partir de la residencia del proveedor.

VIES se consulta únicamente al pulsar el botón, para el declarante activo o los operadores del libro y las entradas adicionales guardadas del período. Se conserva la respuesta fechada, distinguiendo inválido de servicio no disponible. No acredita la situación histórica. La revisión ROI es una conclusión documentada por período, con fecha y fuente; el perfil fiscal se muestra aparte. Ninguno de estos avisos elimina operaciones ni bloquea por sí solo un borrador. [Contrato VIES](investigacion/vies.md).

## Pruebas y procedencia

Los [ejemplos publicados por Bizkaia](investigacion/r08-ejemplos349.md) aportan importes y resultados de agrupación y rectificación. Identidades y fechas adaptadas son sintéticas y están identificadas como tales. No se ha localizado un TXT completo publicado equivalente al del 303.

Los tests HTTP comprueban guardar/reabrir, agrupar 3.455,25 + 2.841,91 = 6.297,16 €, rectificar a 2.841,91 €, fuentes obligatorias, libro cambiado y recuperación de documentos. La prueba PostgreSQL/S3 usa la base de 1.000 € del caso oficial LROE y verifica operaciones adicionales, rectificación, permisos, aislamiento y bytes idénticos tras vaciar la caché. Las pruebas de navegador cubren captura, reapertura y descarga; sus respuestas HTTP son fixtures sintéticas. El laboratorio Java contrasta reglas y formatos, no aceptación de Sede.
