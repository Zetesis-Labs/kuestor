# Origen de los ZIP 390

Los ocho casos sintéticos individuales, la adaptación del ejemplo público de
Sede 2022 y el colectivo contienen `original.zip`, `entrada.properties`
y `metadata-java.json` producidos por los ensayos `EnsayoFormatosIVA` y
`EnsayoPDFIVA` de `scripts/bila/`, con el JAR oficial
[`YB25BEZD` 1.1.1](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar)
(SHA-256 `18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6`).
Cada `metadata-java.json` identifica la ejecución con Java 8u66 y las huellas
de los artefactos. Se reproduce el laboratorio con
`bash scripts/bila/verificar-paquetes-iva.sh /ruta/externa/bila-lab 390 --vigente`.
Una ejecución nueva genera sus propios sellos y marcas horarias, por lo que
sus ZIP no tendrán la misma huella.

`casos.json` expresa las entradas fiscales de `entrada.properties` como
casillas en céntimos y porcentajes en milésimas. El código postal `48000`
corresponde al valor que el ensayo Java establece mediante
`setVivoEnBizkaia(true)` para el obligado; se entrega explícitamente al
paquete como dato del declarante. Los sellos y tiempos se extraen de los
artefactos originales como contexto externo de serialización; la versión de
origen y la plantilla PDF quedan sin fijar para probar los valores por defecto.
Los hashes anclan los archivos originales y el test compara el XML y el ZIP
completos con la salida de la interfaz pública.

El colectivo añade `entrada2.properties` y dos contextos documentales distintos
para probar el orden de los declarantes y sus referencias RIM.

`oficial-2022-adaptado` toma todas las cifras, F01 y T01 del
[TXT público del 390](../sede/ORIGEN.md). El ensayo cambia solo ejercicio
2022 a 2025, identidad a un ejemplo sintético y las representaciones booleanas
necesarias para persistirlo en el JAR fijado; los cambios constan en
`adaptacion-sede.json`. Su `original.zip` y `original.rim` los generó BILA a
partir de esa adaptación. Son salidas del laboratorio, no archivos publicados
por Sede.

`contacto-prorrata` es sintético y añade teléfono, correo, actividad y una
fila T01 para comprobar su representación sin depender del ejemplo oficial.
`prorrata-conflicto` y `prorrata-solo-porcentaje` proceden de ensayos Java
adicionales. Ambos reciben `especifica.porcentaje=34.567`; el primero recibe
también `especifica.porProrrEnt=35`, y el segundo no. El exportador original
reconstruye la partida 195 desde `porProrrEnt`: emite `35.000` en el primer
caso y omite 195 en el segundo. Sus ZIP y RIM originales están fijados por
hash en `casos.json`. Esta observación acota el comportamiento de salida; el
paquete conserva por separado la entrada porcentual antes de exportar.

Las identidades `00000000T` y `PRUEBA GOMEZ ANA` son ejemplos sintéticos
publicados por el laboratorio. No se incluyen datos tributarios privados. La
igualdad de bytes acredita estos casos y esta versión del JAR; no acredita
presentación ni aceptación por la Sede.
