---
status: accepted
fecha: 2026-10-23
---

# Un expediente de envío al LROE es una carpeta de hechos que no se modifican

La ficha `envio.json` de cada expediente se reescribía con cada envío, verificación o retirada, y cada ensayo en pruebas sobrescribía la respuesta y las páginas consultadas del anterior. La carpeta está bajo `originales/`, así que la base la registraba como original con una fila por ruta y solo conservaba su última versión. El registro más delicado de la instancia, qué se mandó a Hacienda y qué contestó, contradecía la definición de original: nunca se modifica ni se borra.

Decidimos que la petición y la ficha se escriben una sola vez al preparar el expediente. Cada hecho posterior es un fichero nuevo con su momento en el nombre:

- el intento, `<momento>-pruebas.json` o `<momento>-real.json`;
- su respuesta tal como llega, `<momento>-<servicio>-respuesta.xml`;
- la verificación, `<momento>-<servicio>-verificacion.json`, con las páginas consultadas en pruebas en `<momento>-pruebas-consulta-pN.xml`;
- la retirada, `retirada.json`.

Todos se crean en exclusiva: si el fichero ya existe, la escritura falla. El estado del expediente (preparado, enviado, parcial, rechazado o retirado) y el de cada registro se deducen al leer la carpeta. Las fichas anteriores llevan dentro sus envíos y su retirada; se leen como los primeros hechos y no se tocan.

La base hace cumplir la regla para toda la instancia: no actualiza una fila de clase original con otra huella ni la da de baja.

## Alternativa descartada

Descartamos llevar ya el expediente a las tablas `expediente_lroe`, `intento_lroe` y `registro_expediente_lroe` de `docs/modelo-de-datos.md`. La cáscara que envía corre sobre el árbol sin base (ADR 0008), y la orden `lroe enviar` del contenedor tampoco tiene base: habría que reescribir esa capa. Cada hecho en fichero corresponde a una fila de esas tablas, así que se pueden proyectar después, como ya se hace con tratamientos y reglas.

## Consecuencias

- El intento se escribe antes que la respuesta. Es lo que impide repetir un envío real si algo falla a medias.
- El panel lee el expediente con sus hechos aplicados en `GET /archivo/lroe/envio/<carpeta>`, no el `envio.json`.
- Los ensayos repetidos en pruebas se conservan todos. Vale el último, con su verificación más reciente.
- Antes de este cambio, cada ensayo repetido perdió en el árbol la respuesta del anterior. Los envíos reales no se repitieron, porque solo hay uno por expediente.
- Si una escritura de la cáscara modifica o borra un original, la sincronización falla en vez de perder la versión registrada. Si un árbol de trabajo anterior trae un original distinto, esa copia va a la cuarentena.
