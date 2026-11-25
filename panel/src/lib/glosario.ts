export type Termino = {
  nombre: string
  texto: string
}

export const GLOSARIO = {
  saldo_declarado: {
    nombre: "Saldo declarado",
    texto:
      "Importe consignado en una presentación identificada. Puede estar sujeto a comprobación o modificación posterior.",
  },
  calculo_propuesto: {
    nombre: "Cálculo propuesto",
    texto:
      "Resultado condicionado por datos y criterios declarados que todavía no constituye saldo reconocido.",
  },
  presentacion_verificada: {
    nombre: "Presentación verificada",
    texto:
      "Envío respaldado por justificante y documento con período, registro y resultado comprobados. La lectura no implica validación criptográfica.",
  },
  borrador: {
    nombre: "Borrador",
    texto: "Documento preparado o descargado que no acredita presentación.",
  },
  registro_de_origen: {
    nombre: "Registro de origen",
    texto:
      "Apunte tal como aparece en una exportación o consulta del LROE, incluidos sus signos y estado.",
  },
  regla_recurrente: {
    nombre: "Regla recurrente",
    texto:
      "Gasto sin factura que debe constar en el LROE cada mes sin que nadie lo facture, como la cuota de autónomos. Produce anotaciones esperadas; no anota nada por sí misma.",
  },
  anotacion_esperada: {
    nombre: "Anotación esperada",
    texto:
      "La que una regla recurrente prevé para un mes, identificada como en el LROE (fecha, epígrafe, concepto y línea). Frente al libro cuadra, falta, está anulada o difiere en importe.",
  },
  expediente_de_envio: {
    nombre: "Expediente de envío",
    texto:
      "Carpeta con la petición XML validada, su ficha y un fichero fechado por cada envío, verificación o retirada, con la respuesta del servicio. Nada de la carpeta se modifica. Nace preparado y queda enviado, parcial, rechazado, sin respuesta (el envío real empezó y no quedó su respuesta) o retirado; al real va una sola vez y solo tras un ensayo en pruebas correcto de la misma petición. La sincronización solo consulta.",
  },
  expediente_de_preparacion: {
    nombre: "Expediente de preparación",
    texto:
      "Trabajo sobre un impuesto y un período concreto, desde recopilación hasta presentación documentada.",
  },
  expediente_cerrado: {
    nombre: "Expediente cerrado",
    texto:
      "Decisión del titular que da por bueno un expediente ya presentado, con una nota. Mientras el resultado según el libro sea el mismo que al cerrarlo, sus diferencias no piden decisión; si cambia, el cierre queda desfasado. Confirma que la declaración se presentó: el expediente deja de pedir justificante y la declaración de un 390 cerrado acredita el saldo a compensar del ejercicio siguiente, aunque el cierre esté desfasado.",
  },
  comparacion_pendiente: {
    nombre: "Comparación pendiente",
    texto:
      "Casilla que el libro calcula y cuyo importe declarado no se conoce. No es una diferencia ni pide decisión.",
  },
  diferencia_de_desglose: {
    nombre: "Diferencia de desglose",
    texto:
      "Diferencia en casillas informativas, que no forman parte del resultado de la liquidación. Se revisa en el expediente y no pide decisión.",
  },
  decision_del_titular: {
    nombre: "Decisión del titular",
    texto:
      "Dato que una persona afirmó, marcó o configuró y que no se puede recomputar: perfil, confirmación, tratamiento, regla recurrente, catálogo manual, estado de un expediente.",
  },
  derivado: {
    nombre: "Derivado",
    texto:
      "Dato que el producto calcula a partir de originales y decisiones del titular y puede regenerar en cualquier momento.",
  },
  original: {
    nombre: "Original",
    texto:
      "Fichero conservado tal como llegó, identificado por su huella SHA-256. Es irreemplazable; nunca se modifica ni se borra.",
  },
  fuente: {
    nombre: "Fuente",
    texto:
      "Documento, registro o manifestación identificable que respalda un dato. Una confirmación del titular no se convierte por su registro en certificado administrativo.",
  },
  ejercicio_de_emision: {
    nombre: "Ejercicio de emisión",
    texto:
      "Año de la fecha de emisión del documento. No equivale necesariamente al ejercicio de imputación del ingreso, gasto o deducción.",
  },
  segun_el_libro: {
    nombre: "Según el libro",
    texto:
      "Cifra recompuesta casilla a casilla desde las anotaciones del LROE. Es un cálculo propuesto, no un saldo declarado ni reconocido.",
  },
  tratamiento: {
    nombre: "Tratamiento",
    texto:
      "Decisión del titular sobre un elemento de la cola: corregir, pendiente o aceptada. Queda desfasado si el elemento cambia después.",
  },
} as const satisfies Record<string, Termino>

export type ClaveTermino = keyof typeof GLOSARIO

export function termino(clave: ClaveTermino): Termino {
  return GLOSARIO[clave]
}
