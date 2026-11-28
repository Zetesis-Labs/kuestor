# Origen de los ZIP 303

Los nueve casos base, tres casos adicionales y el colectivo contienen `original.zip`, `entrada.properties` y
`metadata-java.json` producidos por los ensayos `EnsayoFormatosIVA` y
`EnsayoPDFIVA` de `scripts/bila/`, con el JAR oficial
[`YB25BEZD` 1.1.1](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar)
(SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`).
Cada `metadata-java.json` identifica la ejecución con Java 8u66 y las huellas
de los artefactos. Se reproduce el laboratorio con
`bash scripts/bila/verificar-paquetes-iva.sh /ruta/externa/bila-lab 303 --vigente`.
Una ejecución nueva genera sus propios sellos y marcas horarias, por lo que
sus ZIP no tendrán la misma huella.

`casos.json` expresa las entradas fiscales de `entrada.properties` como
casillas en céntimos y porcentajes en milésimas. Los sellos y tiempos se
extraen de los artefactos originales como contexto externo de serialización;
la versión de origen y la plantilla PDF quedan sin fijar para probar los
valores por defecto del paquete. Los hashes anclan los archivos originales y
el test compara el XML y el ZIP completos con la salida de la interfaz pública.
El colectivo añade `entrada2.properties` y dos contextos documentales distintos
para probar el orden de los declarantes y sus referencias RIM.

`oficial-2022-preparado` adapta identidad y ejercicio del
[TXT público del 303](../sede/ORIGEN.md). El ejemplo omite totales
necesarios para imprimirlo con el JAR fijado; el ensayo ejecuta las clases de
cálculo originales y `adaptacion-sede.json` enumera las casillas derivadas.
Ninguna cifra de entrada fue sustituida. El test llama `Preparar` antes de la
presentación. El ZIP y el RIM resultantes son salidas de BILA, no archivos
publicados por Sede. `contacto-actividad` es sintético y añade teléfono,
correo y actividad para comprobar su representación.
`prorrata-reconstruida` contrasta dos entradas distintas: porcentaje fiscal
`34,567 %` y porcentaje entero de impresión `34`. La carga Java reconstruye
la casilla 103 exportada desde el entero y el RIM conserva ese mismo valor;
ambas salidas están fijadas como artefactos originales del ensayo.

Las identidades `00000000T` y `PRUEBA GOMEZ ANA` son ejemplos sintéticos
publicados por el laboratorio. No se incluyen datos tributarios privados. La
igualdad de bytes acredita estos casos y esta versión del JAR; no acredita
presentación ni aceptación por la Sede.
