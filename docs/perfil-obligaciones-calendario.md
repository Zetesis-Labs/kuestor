# Perfil fiscal, obligaciones y calendario

En **Configuración → Perfil**, el titular revisa el perfil, las obligaciones y los calendarios desde formularios. Los roles de colaboración y lectura pueden consultarlos. La identidad del obligado se muestra desde su ficha registrada y no se cambia aquí.

## Perfil

Actividad, IVA, IRPF y ROI tienen campos propios, fecha de efecto, fecha final opcional, fuente, fecha de comprobación y nota. Solo las secciones modificadas requieren completar su evidencia; el perfil heredado puede consultarse aunque esa evidencia esté incompleta. Los datos desconocidos y las secciones ajenas al editor se conservan.

El perfil recoge decisiones documentadas. Cambiar el régimen en el formulario no añade un régimen al motor de cálculo: sigue vigente la [matriz de IVA soportada](investigacion/r05-matriz-iva.md). La referencia ROI de la ficha 349 muestra el perfil actualizado y sus fechas; la revisión histórica de cada período sigue siendo independiente. Ni VIES ni el estado ROI dan de alta o eliminan una obligación automáticamente.

## Obligaciones

Cada tramo identifica modelo, periodicidad, primer y último período y fuente. Para cambiar de periodicidad, cierra el tramo anterior y añade el siguiente. El formulario conserva el modelo, periodicidad e inicio de los tramos guardados; su historial no se reemplaza al cerrar un tramo.

- Trimestres: `2026-1T`. Años: `2026`. Meses: `2026-09`.
- El 349 admite meses, trimestres y un bimestre truncado dentro de un trimestre. Para enero-febrero se indica `2026-02` tanto al inicio como al final; los demás códigos posibles son `05`, `08` y `11`. El mes siguiente se configura aparte. No son bimestres sucesivos.
- Se rechazan tramos solapados, incluso si usan periodicidades distintas. Se permite dejar programada una vigencia futura; la agenda desarrolla hasta el período en curso.
- Los modelos de agenda disponibles son 303, 390, 349, 110, 130, 190, IRPF y 140. Su presencia en la agenda no implica que Kuestor prepare o presente todos ellos.

El calendario y el inicio utilizan estos vencimientos. Abrir un 349 truncado conserva su código mensual oficial y su indicador; una revisión del borrador ya guardada tiene prioridad y no se reescribe automáticamente.

## Calendarios por ejercicio

El año del calendario es el **año de vencimiento**, que puede ser posterior al ejercicio declarado. Se pueden introducir días inhábiles y plazos especiales para un modelo, ejercicio declarado y período, con su fuente y confirmación. Los sábados y domingos se desplazan automáticamente. Una lista vacía de días conserva el calendario base; una lista aportada debe incluir todos los inhábiles del año, no solo los nuevos.

Kuestor incluye los días publicados de Bizkaia de 2026 y 2027. Los años sin calendario conocido y las campañas pendientes de publicación se muestran provisionales. Un plazo aportado por el titular no se convierte por ello en una validación de Hacienda. Consulta las [fuentes y reglas del 349](investigacion/r10-calendario.md).

## Guardado y recuperación

Todos los cambios se guardan juntos con motivo, fecha y autor. Una huella impide sobrescribir una edición posterior de otra pestaña; ante un conflicto el formulario conserva el borrador. El primer cambio conserva también la configuración de partida. Las versiones son originales inmutables; el historial del formulario muestra sus motivos y autores.

La configuración se guarda en PostgreSQL y S3 antes de confirmar el éxito. Después se recalculan y sincronizan los derivados; si ese paso falla, el mensaje distingue la configuración ya guardada del cálculo pendiente. Las declaraciones y versiones preparadas anteriores conservan su evidencia.

Los archivos heredados se conservan como punto de partida. La referencia vigente está en `asistencia/configuracion-fiscal.json`, y las versiones en `originales/configuracion-fiscal/`. La subida genérica del panel no permite sustituir estos archivos ni el perfil o las obligaciones heredados. El calendario, el ROI del 349, las fuentes del cálculo y las rutas de consulta del perfil usan la misma configuración vigente.

## Comprobaciones

Las pruebas cubren edición y permisos HTTP, conflicto entre pestañas, preservación de campos heredados, alteración de historial, recuperación desde PostgreSQL/S3, regeneración tras guardar, solapes y transiciones de periodicidad, plazos mensuales y bimestres truncados, calendarios aportados y formulario en navegador aislado. No se efectúan presentaciones ni consultas fiscales reales en este bloque.
