# Esquema de datos telemáticos IVA

`esquema.json` es una proyección de las tablas originales de
`modeloYB25BEZD.sqlite` contenida en `YB25BEZD.jar` 1.1.1:

- JAR SHA-256: `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`.
- SQLite SHA-256: `ffc5f85bbfcf67b59ce7ee2bb5bbbe9cae2723143dafd191a4fba05a214ab3c3`.
- `MI_FORMATO_PDF`: HOST por modelo, orden `ORDEN`; en 303 se selecciona
  `INTERNET=1`, mientras el 390 tiene ese indicador nulo.
- `MI_FORMATO_XML`: registros comunes y del modelo, orden `ORDEN`.
- `MI_OBJETOS`: correspondencia de partidas con objetos/campos del módulo.
- `PARTIDAS`: correspondencia con setters utilizada únicamente por el laboratorio.

La biblioteca embebe los datos y no necesita SQLite, Java ni red. El guion
reproducible recibe la base extraída del JAR y abre SQLite en solo lectura:

```bash
python3 scripts/bila/extraer-esquema-datos-iva.py \
  /ruta/externa/modeloYB25BEZD.sqlite modelos/internal/datosiva/esquema.json
```

La reducción de columnas no cambia el orden ni los valores usados. Las pruebas
de los paquetes públicos comparan HOST, XML, RIM y ZIP completos contra Java.
Actualizar este esquema exige revisar esas diferencias; CI nunca regenera el
esperado para hacer pasar automáticamente una nueva versión oficial.

El mismo guion con `--modelo 110 --jar --version` extrae
`modelos/modelo110/esquema.json` de `modeloYT19110D.sqlite`, sin filtros por
`MODELO` y con las partidas de `OBJETOS`; el 110 no entra en este esquema.
Lo genérico de la plataforma (tipos de campo, formato HOST, sobre `<ENVIO>`)
vive en `formatobila`; aquí quedan las reglas del IVA (`valores`,
`registrosHost`, `periodo`, `codigo`, `AgruparXML`, `LeerPresentacion`).

## Lectura de presentaciones

`LeerPresentacion` admite un ZIP o XML de hasta 8 MiB (`TamanoMaximo`), y lo
mismo para la entrada descomprimida: el colectivo más grande observado, 70
declarantes del 349, ocupa 555 KB de XML, así que el tope deja un margen de
unas quince veces. La huella `<HASH>` se extrae de los bytes crudos y se
contrasta antes de construir el árbol XML, de modo que un fichero manipulado
se rechaza sin decodificarlo.

## Campos HOST numéricos

`hostCampo` exige dígitos en los campos `NUM`, `IMP`, `NE+` y `NNE+` (y un signo
opcional en `NNE+-`); un código postal como `4800A` se rechaza. Un valor vacío se
emite relleno de ceros (`00000` en `CP`), igual que hace el módulo Java y como
acreditan los ZIP de `modelo303/testdata` y `modelo390/testdata`; lo mismo hace
`soporteiva.DesdeDatos` con el `CP` de R05 en BFADAT.
