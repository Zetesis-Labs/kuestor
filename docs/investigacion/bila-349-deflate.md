# DEFLATE del ZIP telemático 349

Ensayo del 26/10/2026 sobre los siete ZIP sintéticos de
`~/.cache/kuestor/bila-lab/paquete349.MvxYD3/`. Cada entrada descomprimida
coincide con su `BFANET.txt`. El JRE oficial `1.8.0_66` del laboratorio contiene
la cadena `1.2.8` en `lib/amd64/libzip.so` junto a `zlibVersion`; esto identifica
la versión integrada en esa biblioteca, no todas las variantes de JRE 8.

La implementación fijada es [`modernc.org/libz` v0.21.2](https://pkg.go.dev/modernc.org/libz@v0.21.2),
traducción a Go de zlib 1.3.2. Se invoca `deflateInit2` con nivel 6, método 8,
ventana −15 (DEFLATE raw), memoria 8 y estrategia 0. El paquete interno
[`deflatebila`](../../modelos/modelo349/internal/deflatebila/deflate.go) expone
`Comprimir([]byte) ([]byte, error)`. No usa CGO ni enlaza `libz.so`.

| Caso | XML (bytes) | DEFLATE (bytes) | Igual al Java original |
| --- | ---: | ---: | --- |
| individual castellano | 8 981 | 1 580 | sí |
| individual euskera | 8 981 | 1 583 | sí |
| colectivo | 24 056 | 2 054 | sí |
| rectificación de importe | 10 296 | 1 676 | sí |
| rectificación de importe, euskera | 10 296 | 1 673 | sí |
| rectificación de datos | 10 825 | 1 685 | sí |
| rectificación de importe y datos | 10 825 | 1 690 | sí |

El ensayo temporal comparó todos los bytes de las siete entradas, no solo el
tamaño o la huella. Se ejecutó en el devcontainer con `CGO_ENABLED=0` sobre
Linux arm64 y con un binario Linux amd64 compilado allí y ejecutado en
contenedor amd64; ambos dieron 7/7. La prueba interna definitiva conserva un
vector corto obtenido con `Deflater(6, true)` del JRE oficial 1.8.0_66; los
contrastes públicos del ZIP completo cubren los casos grandes. El
binario arm64 no tiene dependencias dinámicas (`ldd`: «not a dynamic
executable»). La coincidencia de estas muestras no garantiza los bytes de
cualquier versión futura de la dependencia: la versión se fija en `go.mod` y
el test de contraste bloquea regresiones.

El coste de la traducción es `modernc.org/libz` más `modernc.org/libc` y sus
dependencias y la memoria interna que zlib reserva durante la llamada. El
estado y los buffers de entrada y salida son memoria Go fijada con
`runtime.Pinner`; el wrapper no duplica la entrada. La entrada se limita a
4 GiB porque `avail_in` y `avail_out` son de 32 bits. El código comprueba
límites y códigos de error, y libera el estado incluso si falla la compresión.
En el ensayo un binario Go mínimo fue de 1,82 MB y el ejecutable de contraste
con zlib y SHA-256 de 3,79 MB; el incremento del producto no se deduce de esa
comparación porque el ejecutable de contraste incorpora otras funciones.

La licencia del código Go traducido es [BSD de tres cláusulas](https://gitlab.com/cznic/libz/-/blob/v0.21.2/LICENSE)
y el código zlib conserva su [licencia zlib](https://gitlab.com/cznic/libz/-/blob/v0.21.2/LICENSE-ZLIB).
La primera pide conservar el aviso de licencia también al distribuir binarios.
Los textos upstream de esta dependencia y las transitivas añadidas se
distribuyen en `third_party/licencias/` y en la imagen de producción.

La igualdad del flujo DEFLATE es solo una parte del ZIP completo. La fecha DOS,
flags UTF-8, directorio central y descriptor de datos se contrastan por
separado en [la investigación del contenedor](bila-349-zip.md).
