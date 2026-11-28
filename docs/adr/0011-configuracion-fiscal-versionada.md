---
status: accepted
fecha: 2026-10-25
---

# La configuración fiscal se publica como una versión completa

El perfil y las obligaciones heredados son archivos separados. R10 permite editarlos desde el producto junto con los calendarios por ejercicio. Actualizar tres archivos independientemente podría dejar una combinación parcial tras un fallo, y reemplazar sus valores perdería la decisión anterior.

Decidimos guardar cada configuración completa en `originales/configuracion-fiscal/<huella>.json`: perfil, agenda, calendarios, autor, momento, motivo y referencia a la versión anterior. La primera versión incluye los datos de partida. La lectura comprueba las huellas de la cadena. Una referencia mutable única, `asistencia/configuracion-fiscal.json`, selecciona la versión vigente y se cambia atómicamente en el árbol.

Mientras esa referencia no exista, se leen los archivos heredados. Estos se conservan y los campos desconocidos del perfil no se pierden al editar. Los consumidores del producto usan el lector canónico; las rutas HTTP heredadas proyectan los datos vigentes. El verificador del archivo de asistencia histórico continúa comprobando su documentación de origen.

El titular guarda una versión con la huella que leyó: una edición desfasada se rechaza. La plataforma serializa las escrituras del obligado, sincroniza los originales antes de publicar la referencia y solo devuelve éxito después de sincronizar también los derivados recalculados. La ruta de recuperación del árbol de arranque respeta el mismo orden. Un fallo de recálculo se comunica como configuración guardada y cálculos pendientes, sin afirmar éxito completo.

La vigencia es un dato del perfil o del tramo de obligación; el momento de registro identifica la decisión. Una revisión de ROI no equivale a una revisión histórica de cada período ni modifica automáticamente las obligaciones. El formulario cierra y añade tramos al cambiar periodicidad. Las versiones de declaración ya preparadas conservan sus cifras y evidencia.

Esta decisión mantiene la arquitectura del ADR 0008: PostgreSQL y S3 son la fuente persistente y el árbol es caché. No añade una segunda base ni exige una migración SQL. Una proyección relacional posterior puede conservar las mismas versiones.
