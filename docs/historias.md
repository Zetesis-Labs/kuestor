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

`pnpm test:historias` necesita Chromium (`pnpm exec playwright install chromium`) y el sitio compilado: abre cada historia, espera a que dé sus pasos y falla si queda cargando, enseña un error de carga o pide algo fuera del servidor simulado. `KUESTOR_HISTORIAS_CAPTURAS=<carpeta>` guarda una imagen de cada una.

## Cómo está hecho

- **Pantallas** (`panel/src/historias/pantallas.ts`): cada una es una ruta del panel más unos pasos (pulsar una pestaña, un botón o un texto, escribir en un campo, elegir una opción). Las historias, una por pantalla y repartidas por área del menú en `panel/src/historias/*.stories.tsx`, montan el panel entero (`App`) en esa ruta y dan los pasos al pintarse.
- **Servidor simulado** (`panel/src/historias/servidor.ts`): sustituye `fetch` para las rutas del producto. Una lectura devuelve la respuesta guardada en `panel/src/historias/instancia/`; cualquier escritura contesta 403 con un aviso de que es una demostración. Los PDF e imágenes que el panel enlaza se sirven desde la misma carpeta. Admite variantes que el producto real no deja capturar con un solo usuario: rol de lectura o de colaborador, varios obligados y fallos de una ruta (`acceso.stories.tsx`).
- **Piezas** (`panel/src/historias/piezas/`): componentes que no piden datos, con sus propiedades escritas en la historia.

Una pantalla nueva es una entrada en `pantallas.ts`, su historia y una captura nueva.

## La instancia de demostración

Las respuestas de `panel/src/historias/instancia/` no se escriben ni se retocan a mano: las da el propio Kuestor.

```sh
./scripts/instancia-demo.sh
```

El guion, con el devcontainer en marcha, compila el panel y arranca `cmd/kuestor-demo`: el producto real, con su base y su almacén efímeros, conectado a una Hacienda simulada en memoria (`internal/pruebas/hacienda`) y con el reloj fijo en el 25/11/2026. Después recorre con Chromium las pantallas de `pantallas.ts`, da sus pasos y guarda cada respuesta `GET` del servidor y cada documento enlazado. `KUESTOR_DEMO_CAPTURAS=<carpeta>` guarda además una imagen de cada pantalla del producto real.

Hay que relanzarlo cuando cambia lo que responde el servidor, cuando se añade una pantalla o cuando cambia el guion de la instancia. Dos arranques dan las mismas respuestas salvo los PDF que genera el producto (llevan su fecha de creación) y el identificador de la carpeta donde se recoge el borrador oficial.

### Qué hay en la instancia

La monta `internal/pruebas/demo` por las rutas reales del panel, no escribiendo ficheros:

- una autónoma inventada, Ane Etxebarria Ejemplo (`00000000T`), con un usuario titular y otro de lectura;
- un certificado autofirmado generado al arrancar, su contraseña guardada y el libro de 2025 y 2026 sincronizado desde la Hacienda simulada: facturas emitidas (una a un cliente de la UE), recibidas, cuota de autónomos y bienes;
- trece expedientes de envío al LROE en todos sus estados: preparado, ensayado, enviado y verificado, rechazado en pruebas por duplicado, retirado, un lote, una modificación, una anulación, un gasto sin factura puntual y el alta de un bien;
- facturas recibidas con su PDF, un ajuste pendiente y varios aplicados;
- el 303 de 2026 con un trimestre verificado y pagado, otro con el contraste pendiente y otro preparado con sus documentos; el borrador oficial de un trimestre recogido y comparado y el de otro pendiente;
- el 349 de octubre con la situación ROI y las consultas VIES hechas.

Ningún dato es de una persona real: los NIF de clientes y proveedores empiezan por una provincia que no existe, los importes salen de una fórmula y los PDF llevan la leyenda «Documento inventado para la demostración de Kuestor».

### La Hacienda simulada

`internal/pruebas/hacienda` atiende en memoria la consulta y la presentación del LROE, con el entorno real y el de pruebas separados: guarda lo que se le envía y lo devuelve al consultarlo, de modo que la verificación que el producto hace tras cada envío no encuentra diferencias. Rechaza un alta duplicada o una anulación de lo que no existe con los códigos de Batuz. No aplica reglas fiscales. `internal/pruebas/demo` añade un VIES y un servicio de borradores de IVA simulados. Ninguno abre red: las direcciones reales del LROE son constantes del producto y el simulador las reconoce sin llamarlas.

### Probar la demostración a mano

Dentro del devcontainer, con el panel compilado:

```sh
go run ./cmd/kuestor-demo -panel panel/dist -direccion 127.0.0.1:5189
```

Imprime la dirección y las credenciales (`ane@demo.test` o `lectura@demo.test`, contraseña `demostracion`). Solo escucha en loopback, así que desde fuera del contenedor hace falta reenviar el puerto (el editor lo hace al abrir el repositorio en el devcontainer). Aquí sí se puede escribir: preparar, ensayar y enviar van contra la Hacienda simulada. Al parar se borran su esquema y su cubo.

## Lo que no está

Declaraciones y justificantes descargados de la Sede y el archivo de documentos: la instancia no los tiene, y los PDF de declaración que usa para el contraste imitan la rejilla de las pruebas del repositorio, no un documento oficial. El 303 y el 390 empiezan en 2026, porque el producto no acredita el saldo anterior sin el justificante del 390 de 2025.

## Publicación

`.github/workflows/pruebas.yaml` compila y recorre las historias en cada PR. Si el repositorio define la variable `HISTORIAS_EN_PAGES=1` y tiene GitHub Pages con origen «GitHub Actions», cada push a `main` las publica.
