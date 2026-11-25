# Panel de Kuestor

La interfaz del producto: React 19, Vite y Tailwind 4, con componentes de shadcn/ui. No guarda nada ni calcula impuestos: pinta lo que responde el servidor de Kuestor y le envía lo que el usuario decide. La imagen de producción lo compila y el binario lo sirve junto a la API.

## Trabajar en él

Todo dentro del devcontainer del repositorio ([.devcontainer/README.md](../.devcontainer/README.md)).

```sh
pnpm install
pnpm test          # modelos puros de src/lib
pnpm lint
pnpm build         # compila en dist/, que es lo que sirve `kuestor servir`
```

Hay tres formas de ver el panel mientras se cambia:

- **Sin servidor**, con las historias: `pnpm historias` abre cada pantalla sobre una instancia inventada ([docs/historias.md](../docs/historias.md)). Es lo más rápido para tocar aspecto y estados.
- **Contra la demostración**: con `go run ./cmd/kuestor-demo -panel panel/dist -direccion 127.0.0.1:5180` en marcha, `pnpm dev` sirve el panel en http://127.0.0.1:5181 con recarga al guardar y reenvía `/archivo`, `/acceso` y `/ficheros` al 5180. Aquí se puede escribir: los envíos van a una Hacienda simulada.
- **Contra una instancia propia**: lo mismo con `go run ./cmd/kuestor servir`.

## Pruebas con navegador

- `pnpm test:ui`: recorridos de `e2e-local/` con respuestas fijas de la API, sin servidor.
- `pnpm test:historias`: abre cada historia compilada y falla si alguna no carga.
- `pnpm test:e2e`: la vertical de `e2e/` contra el entorno oficial de pruebas de Batuz; necesita certificado y se lanza a mano ([docs/testing.md](../docs/testing.md)).

## Cómo está organizado

- `src/App.tsx`: sesión y carga del índice de la instancia. `src/components/shell.tsx` y `pages.tsx`: menú, ejercicio y secciones de cada página. La ruta vive en el hash, `#/<ejercicio>/<página>/<sección>/<elemento>` (`src/lib/rutas.ts`).
- `src/components/`: una vista por sección y un visor común (`viewer-sheet.tsx`) para fichas, documentos y JSON. `src/components/ui/` son los componentes de shadcn/ui, generados con `pnpm dlx shadcn@latest add`.
- `src/lib/`: lógica pura con su prueba al lado (importes en céntimos, comparaciones, calendario, glosario). `src/lib/api.ts` es la única puerta al servidor.
- `src/historias/`: las pantallas del Storybook, su servidor simulado y la instancia capturada.
- `demo/` y `historias/`: la captura de la instancia de demostración y la comprobación de las historias.

Dónde está cada función para quien usa el producto: [docs/plan-interfaz.md](../docs/plan-interfaz.md).
