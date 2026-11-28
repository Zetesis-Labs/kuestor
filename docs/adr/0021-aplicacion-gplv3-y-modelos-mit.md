---
status: accepted
fecha: 2026-11-28
---

# La aplicación se publica con licencia GPLv3 y `modelos/` con licencia MIT

El ADR 0019 puso todo el repositorio bajo MIT. El ADR 0020 incorpora Poppler, que es GPL, al ejecutable de escritorio, y ese ejecutable pasa a distribuirse bajo GPLv3. Quedaba un producto con código MIT y un binario GPL. El 28/11/2026, antes de publicar el repositorio y siendo todo el código del titular, el titular decide simplificarlo.

Decidimos que la **aplicación** se publica con licencia **GPLv3** (`GPL-3.0-only`): el servidor, el panel, la cáscara de escritorio, las herramientas y la documentación. Decidimos también que los paquetes de **`modelos/`** siguen con licencia **MIT**, para que cualquiera pueda usarlos en su propio programa, también cerrado. El `LICENSE` de la raíz es el texto de la GPLv3 y `modelos/LICENSE` el de la MIT.

Este ADR sustituye al 0019 solo en la licencia. El nombre del producto y el resto de sus consecuencias siguen vigentes.

## Alternativas descartadas

- **Seguir con MIT y un único binario bajo GPLv3.** Obliga a explicar qué licencia tiene cada cosa que se distribuye.
- **Todo bajo GPLv3.** Una sola licencia, a cambio de que los paquetes de modelos solo se pudieran reutilizar en programas GPL.
- **AGPL.** Es la que obliga a publicar los cambios a quien ofrece el producto como servicio; el titular no la pide.

## Consecuencias

- Quien distribuya Kuestor modificado tiene que publicar sus cambios bajo GPLv3. Ofrecerlo como servicio sin distribuirlo no obliga a nada.
- `modelos/` no puede importar código de fuera de `modelos/`: dejaría de poder usarse con su licencia. El ADR 0015 ya lo exigía por diseño; ahora es además una frontera de licencia, y una prueba la vigila.
- La versión es la 3 y no «o posterior»: el código de Xpdf que hay dentro de Poppler no admite versiones futuras, y la GPLv2 no es compatible con la Apache-2.0 de wazero.
- La imagen y el paquete de escritorio incluyen los dos textos de licencia junto a los avisos de terceros.
- Una aportación se publica con la licencia de la parte que toca. Mientras todo el código sea del titular puede cambiar de licencia; con aportaciones de otros haría falta su acuerdo.
- Los esquemas, plantillas y ejemplos de la Diputación Foral de Bizkaia siguen fuera de las dos licencias, con su origen junto a cada uno.
