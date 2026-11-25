# Panel del archivo fiscal

Consulta local de todos los datos del repositorio. Se organiza por preguntas, con un menú lateral de cinco páginas y el ejercicio como filtro global:

- **Inicio**, ¿cómo estoy?: avisos del libro del ejercicio (303 y 390 recompuestos frente a lo declarado), última importación, situación fiscal vigente (IVA, IRPF, pendientes) y el ejercicio trimestre a trimestre: estado del 303 (o del 390 en el 4T) frente al LROE, resultado declarado y resultado según el libro, cuota devengada e IVA deducible declarados y en el LROE, avisos del trimestre, registros del LROE, discrepancias abiertas y facturas de Holded sin PDF. Un trimestre sin 303 que aún no ha terminado al corte aparece «En curso».
- **Libro**, ¿qué consta?: el libro por trimestre según el LROE, los registros del LROE, los de Holded y el cuadro de cuentas.
- **Discrepancias**, ¿qué no cuadra y qué hago con ello?: cola de trabajo, última importación y conciliación del ejercicio.
- **Declaraciones**, ¿qué se presentó y qué sale del libro?: 303 y 390 casilla a casilla, declaraciones y justificantes, situación fiscal.
- **Archivo**, ¿de dónde sale cada dato?: archivo NAS y datos y fuentes.

Las vistas, por secciones:

- **Cola de trabajo** (en Discrepancias): las discrepancias vigentes de la última importación, los avisos raíz de los modelos recompuestos (sin arrastres, redondeos ni gravedad baja) y las facturas de Holded sin PDF enlazado o con TicketBAI fallido (si la factura es la misma que una discrepancia, el problema aparece como indicio de esa discrepancia y no se repite), cada uno con su tratamiento: sin tratar, corregir, pendiente, aceptada o desfasada (el elemento cambió desde que se marcó). Se filtra por tratamiento, objeto, ejercicio y texto; cada fila lleva a la conciliación o al modelo casilla a casilla, y los botones Corregir, Pendiente y Aceptar guardan el tratamiento con una nota en `asistencia/tratamientos.json` a través del servidor. La tarjeta «Cola de trabajo» del inicio resume lo sin tratar y lo que hay que corregir.
- **Última importación** (en Discrepancias): la última importación (`datos/importaciones/<fecha>.json`): discrepancias vigentes de todos los ejercicios con la importación desde la que existen, las cerradas, los registros del LROE y de Holded que cambiaron respecto a la importación anterior y las exportaciones que la forman. Al abrir una discrepancia se ve el mismo detalle que en la conciliación.
- **Conciliación** (en Discrepancias): conciliación por ejercicio (`datos/ejercicios/*/conciliacion.json`). Al abrir un registro se ven, campo a campo, Holded y Hacienda con las diferencias marcadas, la factura original, todos los campos de LROE y de Holded, y la fila de cada exportación.
- **Por trimestre** (en Libro): el LROE mes a mes con una gráfica de bases de ingresos y gastos y una tabla por trimestre (registros, base, IVA repercutido, retención, base y cuota soportada y deducible de los gastos, bienes y anulados), el total del trimestre, el resultado del 303 según el libro frente al declarado y sus avisos.
- **303 y 390 casilla a casilla** (en Declaraciones): por cada trimestre, el 303 recompuesto desde el LROE (`simulacion_303` de `iva.json`) frente a las casillas de la declaración presentada, con la diferencia y su clase (difiere, arrastre de otra casilla, redondeo), los avisos del trimestre ordenados por gravedad y, al abrir una casilla, los registros del LROE que la componen; lo mismo para el 390 del ejercicio. El cuarto trimestre se liquida en el 390, así que su 303 recompuesto se muestra sin columna declarada.
- **Declaraciones**: catálogo de documentos de Hacienda (303, 390, 130, 140, IRPF, 036, 621…), filtrable por ejercicio y modelo, con su PDF, sus casillas, la validación de sus sumas y todos los valores extraídos.
- **Archivo NAS**: los documentos conservados del NAS por categoría, con su texto y sus valores extraídos; los excluidos (bancario, terceros) se listan pero no se abren.
- **Situación fiscal**: estado vigente, perfil, próximas declaraciones, correcciones y confirmaciones del titular. Cada fuente citada se abre con un clic.
- **Holded**, **LROE** y **Contabilidad** (cuadro de cuentas): los registros tal como se exportaron.
- **Datos y fuentes**: cualquier JSON del índice y cualquier fuente registrada.

```bash
nvm use                          # Node 22 (.nvmrc)
pnpm install && pnpm build       # compila la interfaz en dist/, sin datos
cd .. && go run ./cmd/archivo servir   # http://127.0.0.1:5180
```

Para trabajar en la interfaz, con `archivo servir` en marcha: `pnpm dev` (http://127.0.0.1:5181, reenvía `/archivo/` al 5180). `pnpm test` prueba la lógica pura de los registros.

## Qué sirve y qué no

- Solo escucha en `127.0.0.1`. No se despliega ni se publica, y `pnpm build` no copia datos: la aplicación los pide en cada carga.
- Tres rutas calculadas: `GET /archivo/cola` compone la cola de trabajo en vivo, `POST /archivo/tratar` registra un tratamiento en `asistencia/tratamientos.json` y `POST /archivo/importar` ejecuta `archivo importar` (una sola a la vez; escribe lo mismo que la orden: `originales/holded/api/`, `inventarios/`, `extracciones/` y `datos/`). El botón «Importar ahora» del menú lateral la lanza, muestra el resumen y recarga el panel si hubo importación nueva.
- El servidor Go (`internal/servidor/`) atiende `/archivo/<ruta>` desde la raíz del repositorio y sirve `dist/` en el resto. Sirve los JSON de `datos/`, `asistencia/` y `analisis/` y las rutas registradas en `datos/fuentes.json` o `asistencia/fuentes.json`; cualquier otra ruta devuelve 404. Un original solo se ve en el panel cuando un JSON ya remite a él, como exige la regla de datos.
- La entrada es `datos/indice.json`. Las vistas nuevas leen desde ahí; si un dato no es alcanzable desde el índice, primero se incorpora a `datos/` con `go run ./cmd/archivo estructurar`.

## Organización

- `src/lib/`: lógica pura con tests (filtros, sumas en céntimos, conciliación, catálogo de declaraciones, libro mensual, casillas y avisos de los modelos, formato de JSON).
- `src/lib/api.ts`: lectura de los JSON.
- `src/components/shell.tsx` y `pages.tsx`: menú lateral, selector de ejercicio y composición de cada página; el ejercicio y la página actual viven en el contexto de `archive.tsx`.
- `src/components/`: una vista por sección y un visor común (`viewer-sheet.tsx`) para documentos y JSON, con componentes de shadcn/ui (`src/components/ui/`, generados con `pnpm dlx shadcn@latest add`).
