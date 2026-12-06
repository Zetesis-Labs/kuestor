---
name: ponerse-al-dia
description: Ponerse al día de un obligado en Kuestor. Quién eres y con qué rol, qué vence, en qué punto está cada declaración, qué pide decisión en la cola de revisión y qué obligaciones quedan fuera de Kuestor. Úsalo al empezar a trabajar con Kuestor o cuando pregunten qué toca, qué falta o qué está pendiente.
---

# Ponerse al día

Kuestor es la fuente de verdad de las presentaciones fiscales de un obligado de Bizkaia: qué toca, qué está preparado, qué se presentó y con qué justificante. Nada de lo que hagas por MCP presenta nada ante Hacienda.

Terminas cuando puedes dar a la persona un parte con cinco cosas: tu rol, lo vencido sin presentar, lo que vence en las próximas semanas con su siguiente paso, lo que pide decisión en la cola y lo que solo puede hacer el titular.

## 1. Quién eres

Llama a «sesion». Devuelve tu usuario y los obligados a los que perteneces, con tu rol en cada uno:

- `lectura`: consulta.
- `colaborador`: consulta y prepara (borradores, expedientes, tratamientos de la cola).
- `titular`: además decide. Cierra y reabre expedientes, registra presentaciones, pagos y resoluciones, ensaya y concilia envíos al LROE y guarda la configuración fiscal.

Si perteneces a varios obligados, pasa `obligado` (el NIF) en cada herramienta y en las funciones de `kuestor` que leen datos de un obligado. Sin contraseña del certificado guardada (`contrasena_guardada: false`) no se puede consultar el LROE ni ensayar envíos: eso lo arregla el titular en el panel.

«agentes» lista las sesiones de agente de tu usuario; «agentes_retirar» corta una, y si es la tuya, pierdes el acceso al instante.

## 2. Qué vence y cómo va cada declaración

Con un programa de «calcular»:

```js
const hoy = await kuestor.hoy();
const abiertos = (await kuestor.expedientes())
  .filter(e => e.estado !== "cerrado")
  .sort((a, b) => a.plazo_fin.localeCompare(b.plazo_fin))
  .map(e => ({ modelo: e.modelo, ejercicio: e.ejercicio, periodo: e.periodo, plazo_fin: e.plazo_fin, dias: e.dias,
    estado: e.estado, siguiente: e.siguiente, cierre_desfasado: e.cierre_desfasado }));
return { hoy, abiertos };
```

- `kuestor.expedientes()` da un expediente por vencimiento: su estado, qué falta para avanzar (`siguiente`), el resultado declarado y el del libro, las diferencias, los avisos, el pago y la decisión del titular. Lee `siguiente`: un expediente `presentado` puede seguir pidiendo el justificante o su contraste, y uno con `cierre_desfasado` se cerró con otro resultado del libro y vuelve a pedir decisión.
- `kuestor.vencimientos()` da el calendario: un vencimiento por obligación y periodo, con estado `en_curso`, `pendiente`, `en_plazo`, `vencida` o `presentada`, sus plazos y los días que faltan. Con `plazo_provisional`, el calendario oficial de ese año aún no se ha publicado.
- `kuestor.hoy()` es la fecha del servidor, la que usan esos estados. No uses la del sistema del programa.
- Si no hay vencimientos y `(await kuestor.perfil()).obligaciones` está vacío, el obligado no tiene obligaciones configuradas: el titular las da de alta en Situación fiscal › Perfil fiscal o con «configuracion_fiscal_guardar».

Cómo sale el calendario: cada obligación del perfil (modelo, periodicidad y primer periodo) da un vencimiento por periodo hasta el en curso, con el plazo de Bizkaia. Está presentado si el archivo tiene una declaración o un justificante de ese modelo, ejercicio y periodo; si no, está en curso mientras el periodo no termina, pendiente hasta que abre el plazo, en plazo dentro de él y vencido después. Un plazo que acaba en sábado, domingo o festivo pasa al siguiente día hábil; para una fecha concreta, `calc.plazo(modelo, ejercicio, periodo)`. En Bizkaia el cuarto trimestre del IVA se liquida en el 390, así que el 303 tiene tres vencimientos al año. Es un calendario de plazos, no una validación de la obligación de presentar.

**Lo vencido va primero en el parte.** Presentar tarde sin requerimiento tiene en Bizkaia recargo y multa (manual del IVA en Bizkaia, «Corregir una declaración presentada»), y cada día cuenta: dilo al titular con el plazo que pasó y qué falta para presentar.

Para la ficha completa de una declaración (cifras por casilla, versiones preparadas, documentos, presentación y pago), «expediente_detalle».

## 3. Qué pide decisión

«cola_de_revision» reúne lo que pide una decisión: avisos de los modelos recompuestos desde el libro, anotaciones del LROE sin justificante, números de factura repetidos, facturas en PDF sin anotación, gastos recurrentes que faltan y presentaciones sin justificante. Pide primero la parte `resumen` o `periodos` (argumento `campo`) y después `elementos`.

Colaborador y titular registran la decisión con «tratar_elementos»: `corregir` (hay que arreglarlo), `pendiente` (visto, se decide después) o `aceptada` (se da por bueno; la nota dice por qué y con qué fuente). Tratar no cambia el libro: si el fondo cambia, el elemento vuelve a pedir decisión. Un elemento `aceptada` y un expediente cerrado con su nota son decisiones del titular: cuéntalos en el parte como decididos y vuelve a plantearlos solo si su fondo cambió.

Un número repetido no es siempre un duplicado: una factura y su rectificativa comparten número. Míralo antes de marcarlo.

## 4. Lo que Kuestor no lleva

El calendario solo conoce los modelos que el titular declaró en su perfil, y conocer un plazo no es prepararlo: Kuestor prepara el 303, el 390 y el 349. Un autónomo de Bizkaia puede tener además:

- **110 y 190**, si pagó a profesionales con retención: el 110 por trimestre en que hubo pagos y el 190 en enero. Kuestor los calendariza si están en el perfil, pero no los prepara.
- **115 y 180**, si paga el alquiler de un local con retención, y **111** si tiene trabajadores: fuera del calendario de Kuestor.
- **El IRPF y sus pagos fraccionados (130)**: los lleva el titular fuera de Kuestor. No presenta 130 quien tuvo con retención al menos el 70 % de sus ingresos del penúltimo año.
- **El 347 no se presenta**: el LROE lo sustituye a quien lo lleva desde el 1 de enero.

Si los datos apuntan a una obligación que no está en el perfil (por ejemplo, facturas de profesionales con retención y sin 110), díselo al titular; dar de alta obligaciones es suyo.

## 5. Ficheros en crudo

`kuestor.leer({ruta})` lee cualquier JSON de `datos/`, `asistencia/` o `analisis/`. `datos/indice.json` es el índice: los ejercicios con la ruta de sus ficheros derivados (libro del LROE, IVA recompuesto, documentos), los envíos al LROE y el informe de la última importación. Para un PDF, `kuestor.texto({ruta})` o «pedir_descarga». Tras subir originales, «importar» extrae su texto y regenera los datos derivados; «lroe_sincronizar» es otra cosa: consulta el LROE.

## Lo que no se hace por MCP

Enviar al LROE real, presentar declaraciones, tocar el certificado o su contraseña y pedir el borrador oficial del IVA son del titular en el panel o en la sede. Kuestor no liquida el IRPF.
