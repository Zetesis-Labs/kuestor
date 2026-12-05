---
name: ponerse-al-dia
description: Ponerse al día de un obligado en Kuestor. Quién eres y con qué rol, qué vence, en qué punto está cada declaración y qué pide decisión en la cola de revisión. Úsalo al empezar a trabajar con Kuestor o cuando pregunten qué toca, qué falta o qué está pendiente.
---

# Ponerse al día

Kuestor es la fuente de verdad de las presentaciones fiscales de un obligado de Bizkaia: qué toca, qué está preparado, qué se presentó y con qué justificante. Nada de lo que hagas por MCP presenta nada ante Hacienda.

## 1. Quién eres

Llama a «sesion». Devuelve tu usuario y los obligados a los que perteneces, con tu rol en cada uno:

- `lectura`: solo consulta.
- `colaborador`: consulta y prepara (borradores, expedientes, tratamientos de la cola).
- `titular`: además decide (cerrar expedientes, registrar presentaciones y pagos, ensayar envíos al LROE).

Si perteneces a varios obligados, pasa `obligado` (el NIF) en cada herramienta y en cada función de `kuestor`. Sin contraseña del certificado guardada (`contrasena_guardada: false`) no se puede consultar el LROE ni ensayar envíos: eso lo arregla el titular en el panel.

## 2. Qué vence y cómo va cada declaración

Con un programa de «calcular»:

```js
const hoy = await kuestor.hoy();
const abiertos = (await kuestor.expedientes())
  .filter(e => !e.presentado && e.decision !== "cerrado")
  .sort((a, b) => a.plazo_fin.localeCompare(b.plazo_fin))
  .map(e => ({ modelo: e.modelo, ejercicio: e.ejercicio, periodo: e.periodo, plazo_fin: e.plazo_fin,
    dias: e.dias, estado: e.estado, siguiente: e.siguiente }));
return { hoy, abiertos };
```

- `kuestor.expedientes()` da un expediente por vencimiento: su estado, qué falta para avanzar (`siguiente`), el resultado declarado y el del libro, las diferencias, los avisos, el pago y la decisión del titular.
- `kuestor.vencimientos()` da el calendario: un vencimiento por obligación y periodo, con estado `en_curso`, `pendiente`, `en_plazo`, `vencida` o `presentada`, sus plazos y los días que faltan.
- `kuestor.hoy()` es la fecha del servidor, la que usan esos estados. No uses la del sistema del programa.
- Si no hay vencimientos y `(await kuestor.perfil()).obligaciones` está vacío, el obligado no tiene obligaciones configuradas: el titular las da de alta en Situación fiscal › Perfil fiscal o con «configuracion_fiscal_guardar».

Cómo sale el calendario: cada obligación (modelo, periodicidad y primer periodo) da un vencimiento por periodo hasta el periodo en curso, con el plazo de Bizkaia. Un vencimiento está presentado si el archivo tiene una declaración o un justificante de ese modelo, ejercicio y periodo; si no, está en curso mientras el periodo no termina, pendiente hasta que abre el plazo, en plazo dentro de él y vencido después. En Bizkaia el cuarto trimestre del IVA se liquida en el 390, así que el 303 tiene tres vencimientos al año. Un plazo que acaba en día inhábil pasa al siguiente hábil; para una fecha concreta usa `calc.plazo(modelo, ejercicio, periodo)`. Es un calendario de plazos, no una validación de la obligación de presentar.

Para la ficha completa de una declaración (cifras por casilla, versiones preparadas, documentos, presentación y pago), «expediente_detalle».

## 3. Qué pide decisión

«cola_de_revision» reúne lo que pide una decisión: avisos de los modelos recompuestos desde el libro, anotaciones del LROE sin justificante, números de factura repetidos, facturas en PDF sin anotación, gastos recurrentes que faltan y presentaciones sin justificante. Pide primero la parte `resumen` o `periodos` (argumento `campo`) y después `elementos`.

Colaborador y titular registran la decisión con «tratar_elementos»: `corregir` (hay que arreglarlo), `pendiente` (visto, se decide después) o `aceptada` (se da por bueno; la nota dice por qué y con qué fuente). Tratar no cambia el libro: si el fondo cambia, el elemento vuelve a pedir decisión.

Un número repetido no es siempre un duplicado: una factura y su rectificativa R1 que la anula comparten número. Míralo antes de marcarlo.

## 4. Ficheros en crudo

`kuestor.leer({ruta})` lee cualquier JSON o texto de `datos/`, `asistencia/` o `analisis/`. `datos/indice.json` es el índice: los ejercicios con la ruta de sus ficheros derivados (libro del LROE, IVA recompuesto, documentos), los envíos al LROE y el informe de la última importación. Para un PDF, `kuestor.texto({ruta})` o «pedir_descarga».

## Lo que no se hace por MCP

Enviar al LROE real, presentar declaraciones, tocar el certificado o su contraseña y pedir el borrador oficial del IVA son del titular en el panel o en la sede. Kuestor no liquida el IRPF.
