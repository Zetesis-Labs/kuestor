# Modelo 349 de Bizkaia

Biblioteca Go independiente de Kuestor para el ejercicio **2026**, contrastada
con **YB20349D 1.1.5**. No importa el núcleo de Kuestor ni requiere servidor,
PostgreSQL, S3 o Java. No consulta VIES ni presenta declaraciones.

Los importes se expresan en `Centimos` (`int64`). Las sumas detectan
el desbordamiento y devuelven error. `Importe.Presente` distingue una cifra
omitida de cero; `TotalesPresentes` permite comprobar una cabecera importada
frente a su detalle.

```go
d := modelo349.Declaracion{
    Ejercicio: 2026,
    Periodo: "2M",
    Declarante: modelo349.Declarante{
        NIF: "00000000T", NombreCompleto: "PRUEBA GOMEZ ANA",
        Contacto: &modelo349.Persona{
            NombreCompleto: "ANA PRUEBA", Telefono: "944123456",
        },
    },
    Operaciones: []modelo349.Operacion{{
        Operador: modelo349.Operador{
            Pais: "FR", NIF: "11123456782", Nombre: "PROVEEDOR DE PRUEBA",
        },
        Clave: "A", Base: 15000,
    }},
}
d, err := modelo349.Preparar(d)
if err != nil { return err }
if incidencias := modelo349.Validar(d); len(incidencias) != 0 {
    return fmt.Errorf("declaración inválida: %v", incidencias)
}
soporte, err := modelo349.GenerarSoporte(d)
```

El NIF comunitario se recibe **sin el prefijo del país**. Los códigos de período
son `1M`–`12M`, `1T`–`4T` y `2B`, `5B`, `8B`, `11B`; estos últimos cubren los dos
primeros meses del trimestre y llevan `CambioPeriodo: "X"`. El año objetivo no
admite período anual. Las rectificaciones identifican expresamente el ejercicio
y período anteriores, los datos originales y corregidos y sus marcas.

Para obtener la presentación completa, `GenerarPresentacion` deriva soporte,
RIM, XML y ZIP a partir de esa misma declaración y de un contexto explícito:

```go
presentacion, err := modelo349.GenerarPresentacion(d, "declaracion.349", "C",
    modelo349.ContextoDocumento{
        FechaGeneracion: "26/10/2026", HoraGeneracion: "09:30:00",
        SelloElectronico: "BFA ENSAYO349",
    })
```

`SelloElectronico` es el sello local de generación del módulo, no una aceptación
de Hacienda. El ejemplo es sintético. `GenerarPresentacionColectiva` recibe un
`LotePresentacion` con su presentador y entre 2 y 70 declarantes del mismo
período. Ambas fachadas devuelven los datos preparados, `XML` y `Fichero`.
Si el fichero y los registros de impresión se crearon en instantes diferentes,
`FechaCreacionFichero` y `HoraCreacionFichero` permiten conservar el instante del
fichero; se indican juntas. Omitidas, se usa el mismo instante de generación.
El instante del ZIP puede ser posterior al del XML: `FechaCreacionZIP` y
`HoraCreacionZIP`, también juntos, lo conservan. Omitidos, se usa el instante
de creación del fichero. Ninguno de estos valores se consulta al reloj del sistema;
el paquete no lee el reloj en ningún punto: el único tope temporal, el año de
nacimiento de un número checo de 10 dígitos, se contrasta con el ejercicio del
modelo (2026), no con la fecha actual.
`GenerarPresentacionColectivaConContextos` recibe un contexto por sujeto (el
presentador primero); solo el del presentador fija el instante del fichero y del
ZIP, y los demás deben dejar esos cuatro campos vacíos o repetir exactamente los
del presentador, o la generación falla indicando el contexto discrepante.
El perfil de generación reproduce la ruta externa de BILA (`BFA=N`).

## Contratos distintos

- `GenerarSoporte` / `LeerSoporte`: registros posicionales del modelo, con
  variantes colectivas. El soporte conserva los campos técnicos al editar los
  datos leídos. Las cifras que no caben en el registro producen error.
- `GenerarIntercambio` / `LeerIntercambio`: JSON propio versionado para conservar
  la declaración completa, ausencias y antecedentes. **No es un formato BILA**.
- `GenerarHost`: registros que el módulo incluye en sus salidas, distintos del
  fichero de entrada con representantes.
- `GenerarXMLImpresion` / `GenerarFicheroTelematico`: datos, impresión y control
  de integridad del contenedor telemático. La fecha, hora y procedencia se
  reciben explícitamente; no se atribuye a la biblioteca un envío de Sede.
- `GenerarDocumentoPDF` / `GenerarImpresoPDF`, con sus variantes colectivas:
  documentos sobre la plantilla
  oficial externa, comprobada por SHA-256. El borrador no acredita presentación.
  La salida en papel sin borrador se rechaza para 2026, como hace BILA (908.GRV).

La plantilla `YB34920.pdf` se entrega como bytes en la llamada; no se redistribuye
con el paquete. El laboratorio la obtiene del JAR oficial fijado. No se
necesitan los binarios Java para usar la biblioteca.

## Validación y laboratorio

```sh
# Dentro del devcontainer
go test ./modelos/...

# Desde el anfitrión, con Docker y el devcontainer en marcha
bash scripts/bila/verificar-paquete349.sh ~/.cache/kuestor/bila-lab
```

El segundo comando descarga únicamente los artefactos fijados por hash y
realiza los ensayos Java sin red. Conserva las salidas sintéticas fuera del
repositorio. La suite normal usa fixtures sintéticos de esos contrastes y
no requiere BILA. [Reglas y evidencia](../../docs/investigacion/bila-349-reglas-go.md),
[documentos y contraste](../../docs/investigacion/bila-349-documentos-go.md),
[contrato y límites de cierre](../../docs/plan-paquete349.md).

La integración con el LROE, las pantallas y los expedientes de Kuestor se entrega
por separado. La compatibilidad del módulo tampoco acredita aceptación por
Sede ni amplía automáticamente el paquete a otros ejercicios o versiones.

El contraste de presentación exige igualdad binaria del **`.349` completo**, no
solo del XML descomprimido. Incluye datos fiscales, impresión, hash, cabeceras ZIP,
fecha DOS, flags y DEFLATE. Los metadatos externos deben coincidir. La compresión
usa zlib traducido a Go con versión fijada, sin CGO ni procesos externos. La API
`GenerarFicheroTelematico` exige fecha `YYYYMMDD` y hora `HHMMSS` válidas (años
1980–2107); las fachadas las obtienen del contexto explícito.

Los fixtures Java y las cifras esperadas de ejemplos oficiales se prueban desde
la API pública en `zip_bila_test.go`. La coincidencia del corpus no demuestra
igualdad para cualquier entrada o versión futura de BILA. Véanse
[igualdad del ZIP](../../docs/investigacion/bila-349-zip.md) y
[procedencia de los ejemplos](../../docs/investigacion/r08-ejemplos349.md).
