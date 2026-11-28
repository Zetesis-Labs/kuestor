# Identidad visual

Kuestor combina la tradición foral de Bizkaia con la estética de un software financiero actual. El rojo de la hoja de roble identifica el producto; lo acompañan tonos cálidos de papel, tinta y libro contable. Los tokens viven en `panel/src/index.css` y los usan el panel, el Storybook y el selector de escritorio.

## Marca

La marca es una hoja de roble convertida en pluma, con plumín caligráfico, en un degradado de rojos.

- Panel: `panel/src/components/marca.tsx`, junto al nombre en la cabecera.
- Icono de la pestaña: `panel/public/favicon.svg`.
- Icono de la aplicación de escritorio: `escritorio/icono.svg`, la hoja sobre una loseta marfil. Los tamaños de `escritorio/src-tauri/icons/` se generan con `tauri icon escritorio/icono.svg`.

## Paleta

| Nombre | Hex | Uso |
| --- | --- | --- |
| Rojo Kuestor | #B71923 | Color principal: acciones importantes y marca |
| Granate | #98151E | Botón principal al pasar por encima |
| Tinta | #19282D | Texto e identidad |
| Verde roble | #37685F | Acento secundario (`roble`) |
| Marfil | #F8F4ED | Fondo general |
| Pergamino | #EDE4D6 | Superficies secundarias y elemento activo |
| Pizarra | #54666D | Texto secundario |
| Cobre | #B28656 | Acento editorial (`cobre`) |

Proporción: un 70 % de neutros cálidos, un 20 % de tinta y un 10 % de rojo y acentos. El rojo se reserva para acciones importantes, enlaces y marca. El cobre y el verde roble son auxiliares y no se usan para estados.

La escala del rojo está en `primario-50` a `primario-900`, con #B71923 en el 600.

## Estados

En una aplicación fiscal los estados se distinguen sin ambigüedad. Siempre van con texto, nunca solo con el color.

| Estado | Token | Texto | Fondo | Ejemplos |
| --- | --- | --- | --- | --- |
| Éxito | `exito` | #21664B | #E5F3EB | Pagado, presentado, verificado, correcto |
| Aviso | `aviso` | #85530B | #FFF2DA | Pendiente, vencimiento cercano |
| Peligro | `peligro` (y `destructive`) | #A12835 | #FCE8EB | Error, fuera de plazo, difiere |
| Información | `info` | #245D82 | #E7F1F8 | Información fiscal |

El distintivo tiene las variantes `exito`, `aviso`, `info` y `destructive`. `components/tonos.ts` traduce los tonos de los expedientes a esos colores.

## Gráficos

Los gráficos usan una rampa ordinal de tinta y pizarra (`--serie-1` a `--serie-4`: #9DABAF, #74868B, #4E6066 y #19282D; en oscuro, #4A5C62, #6F8388, #A7B4B8 y #E3EAEC). El rojo solo marca «difiere». La rampa pasa el validador de la skill `dataviz` (`--ordinal`) sobre la superficie y el fondo de los dos modos.

## Tipografía

- **Manrope**: marca, encabezados y titulares (`font-heading`, y `h1` a `h3`).
- **Inter**: interfaz, formularios y navegación (`font-sans`).
- **IBM Plex Mono**: importes, NIF, referencias y datos contables (`font-mono`). Las cifras alineadas usan `font-mono tabular-nums`.

Las tres se empaquetan con el panel (`@fontsource`), sin pedir nada a internet: el escritorio no lo permite y protege la privacidad de quien lo usa. Son SIL Open Font License; sus avisos están en `third_party/licencias/fuentes/`.

## Modo oscuro

El modo oscuro no invierte la paleta: tiene sus propios valores, elegidos para el mismo contraste. El fondo es una tinta profunda (#11191C), las superficies son tinta (#19282D) y el texto es marfil (#F3EEE6). El rojo se aclara a #E8707A, con texto oscuro encima.

## Contraste

Contraste WCAG 2 de las parejas que usa el panel, calculado sobre los valores de los tokens:

| Pareja | Claro | Oscuro | Mínimo |
| --- | --- | --- | --- |
| Texto sobre fondo | 13,85 | 15,41 | 4,5:1 |
| Texto sobre superficie | 15,19 | 13,15 | 4,5:1 |
| Texto secundario sobre fondo | 5,48 | 8,36 | 4,5:1 |
| Texto secundario sobre superficie apagada | 5,06 | 6,09 | 4,5:1 |
| Texto sobre rojo (botón principal) | 6,61 | 6,58 | 4,5:1 |
| Texto sobre rojo (botón al pasar) | 8,53 | 8,84 | 4,5:1 |
| Rojo sobre superficie | 6,61 | 5,08 | 4,5:1 |
| Peligro sobre peligro fondo | 6,23 | 6,25 | 4,5:1 |
| Éxito sobre éxito fondo | 5,98 | 6,85 | 4,5:1 |
| Aviso sobre aviso fondo | 5,85 | 8,24 | 4,5:1 |
| Información sobre información fondo | 6,19 | 7,27 | 4,5:1 |
| Borde de campo sobre superficie | 3,67 | 3,57 | 3:1 |

El borde decorativo (#E1DAD0) no separa controles y queda por debajo de 3:1 a propósito. El de los campos de formulario es `--input`, que sí cumple.
