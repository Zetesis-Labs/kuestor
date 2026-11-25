# Historias del panel (Storybook)

El panel se puede recorrer sin servidor: `panel/` trae un Storybook con cada pantalla abierta sobre una instancia inventada. Sirve para enseñar el producto, para trabajar en la interfaz sin base de datos ni certificado y para comprobar en cada PR que las pantallas se siguen pintando.

## Verlo

Dentro del devcontainer:

```sh
cd panel && pnpm install
pnpm historias          # http://127.0.0.1:6006, recarga al guardar
pnpm historias:build    # sitio estático en panel/storybook-static/
pnpm test:historias     # abre cada historia compilada y falla si alguna no carga
```

`pnpm test:historias` necesita Chromium (`pnpm exec playwright install chromium`) y el sitio compilado. `KUESTOR_HISTORIAS_CAPTURAS=<carpeta>` guarda una imagen de cada historia.

## Cómo está hecho

- **Pantallas** (`panel/src/historias/pantallas.stories.tsx`): cada historia monta el panel entero (`App`) en una ruta de `panel/src/historias/rutas.ts`.
- **Servidor simulado** (`panel/src/historias/servidor.ts`): sustituye `fetch` para las rutas del producto. Una lectura devuelve la respuesta guardada en `panel/src/historias/instancia/`; cualquier escritura contesta 403 con un aviso de que es una demostración.
- **Piezas** (`panel/src/historias/piezas/`): componentes que no piden datos, con sus propiedades escritas en la historia.

## La instancia de demostración

Las respuestas de `panel/src/historias/instancia/` no se escriben ni se retocan a mano: las produce el propio Kuestor.

```sh
./scripts/instancia-demo.sh
```

El guion, con el devcontainer en marcha, compila el panel y el binario, crea una base y un cubo nuevos, da de alta a una autónoma inventada, sube el libro de dos ejercicios que genera `panel/demo/libro.ts`, importa, cierra los expedientes vencidos, da por buenos casi todos los avisos de factura sin PDF y recorre con Chromium las rutas de `rutas.ts` guardando cada respuesta `GET` del servidor. Al terminar borra la base. `KUESTOR_DEMO_CAPTURAS=<carpeta>` guarda una imagen de cada pantalla del producto real.

Hay que relanzarlo cuando cambia lo que responde el servidor, cuando se añade una ruta a `rutas.ts` o cuando se cambia el libro inventado. Las fechas relativas («quedan 68 días») quedan fijadas al día de la captura.

Ningún dato es de una persona real: el NIF es `00000000T`, los de clientes y proveedores empiezan por una provincia que no existe y los importes salen de una fórmula.

## Lo que no está

Corregir facturas, gastos sin factura y bienes necesitan una consulta al servicio del LROE, que la instancia de demostración no tiene porque se alimenta de exportaciones CSV. Tampoco hay PDF de facturas ni declaraciones presentadas: por eso las anotaciones salen «Sin PDF» y los expedientes cerrados no tienen justificante.

## Publicación

`.github/workflows/pruebas.yaml` compila y recorre las historias en cada PR. Si el repositorio define la variable `HISTORIAS_EN_PAGES=1` y tiene GitHub Pages con origen «GitHub Actions», cada push a `main` las publica.
