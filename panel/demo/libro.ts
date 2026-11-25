export const OBLIGADO = {
  nif: "00000000T",
  nombre: "Ane",
  apellido1: "Etxebarria",
  apellido2: "Ejemplo",
}

export const EJERCICIOS = [2025, 2026]

const ACTIVIDAD = "276300"

type Fila = Record<string, string>

function euros(centimos: number) {
  const signo = centimos < 0 ? "-" : ""
  const absoluto = Math.abs(centimos)
  const enteros = Math.floor(absoluto / 100)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, ".")
  const decimales = (absoluto % 100).toString().padStart(2, "0")
  return `${signo}${enteros},${decimales} €`
}

function fecha(ejercicio: number, mes: number, dia: number) {
  return `${String(dia).padStart(2, "0")}/${String(mes).padStart(2, "0")}/${ejercicio}`
}

function cuota(base: number, tipo: number) {
  return Math.round((base * tipo) / 100)
}

type Cliente = { id: string; nombre: string; pais?: string }

const TALLERES: Cliente = { id: "B00000001", nombre: "TALLERES EJEMPLO SL" }
const ESTUDIO: Cliente = { id: "B00000002", nombre: "ESTUDIO DEMO SLP" }
const COOPERATIVA: Cliente = {
  id: "F00000003",
  nombre: "COOPERATIVA FICTICIA S.COOP.",
}
const BEISPIEL: Cliente = {
  id: "DE000000000",
  nombre: "BEISPIEL GMBH",
  pais: "DE",
}

function emitida(
  ejercicio: number,
  mes: number,
  dia: number,
  numero: number,
  cliente: Cliente,
  base: number,
  retencion: number
): Fila {
  const fila: Fila = {
    "Tipo ID Destinatario": cliente.pais ? "02 - NIF-IVA" : "NIF",
    "ID Destinatario": cliente.id,
    "Cod. país Destinatario": cliente.pais ?? "",
    "Apellidos y Nombre o Razón Social Destinatario": cliente.nombre,
    "Fecha expedición": fecha(ejercicio, mes, dia),
    "Serie factura": `F${ejercicio}`,
    "Número factura": String(numero).padStart(3, "0"),
    "Fecha operación": fecha(ejercicio, mes, dia),
    "Clave régimen de IVA 1": "01 - Operación de régimen general",
    "Actividad 1": ACTIVIDAD,
    "Importe ingreso IRPF/Ganancia patrimonial 1": euros(base),
    "Software garante": "S - Sí",
    Estado: "Correcto",
  }
  if (cliente.pais) {
    fila["Importe total"] = euros(base)
    fila["D.Prest.Servicios: No sujeta.Causa no sujeción 1"] =
      "RL - No sujeto por reglas de localización"
    fila["D.Prest.Servicios: No sujeta.Importe 1"] = euros(base)
    return fila
  }
  const iva = cuota(base, 21)
  const retenido = cuota(base, retencion)
  fila["Importe total"] = euros(base + iva)
  fila["Retención soportada"] = retenido ? euros(retenido) : ""
  fila["D.Fact.: Sujeta no exenta.Tipo no exenta 1"] =
    "S1 - Sin inversión del sujeto pasivo"
  fila["D.Fact.: Sujeta no exenta.Base imponible 1"] = euros(base)
  fila["D.Fact.: Sujeta no exenta.Tipo impositivo 1"] = "21,00 %"
  fila["D.Fact.: Sujeta no exenta.Cuota impuesto 1"] = euros(iva)
  return fila
}

type Proveedor = { id: string; nombre: string; pais?: string }

const GESTORIA: Proveedor = { id: "B00000011", nombre: "GESTORÍA MODELO SL" }
const COWORKING: Proveedor = {
  id: "B00000012",
  nombre: "ESPACIO COMPARTIDO SL",
}
const TELEFONIA: Proveedor = {
  id: "A00000013",
  nombre: "TELEFONÍA INVENTADA SA",
}
const INFORMATICA: Proveedor = {
  id: "B00000014",
  nombre: "INFORMÁTICA DE MUESTRA SL",
}
const PAPELERIA: Proveedor = { id: "B00000015", nombre: "PAPELERÍA EJEMPLO SL" }
const PROGRAMAS: Proveedor = {
  id: "B00000016",
  nombre: "PROGRAMAS DE MUESTRA SL",
}

function recibida(
  ejercicio: number,
  mes: number,
  dia: number,
  numero: string,
  proveedor: Proveedor,
  concepto: string,
  base: number,
  opciones: { bien?: string; deducible?: number } = {}
): Fila {
  const soportada = cuota(base, 21)
  const deducible = cuota(soportada, opciones.deducible ?? 100)
  return {
    "Tipo ID Emisor": proveedor.pais ? "02 - NIF-IVA" : "NIF",
    "ID Emisor": proveedor.id,
    "Cod. país Emisor": proveedor.pais ?? "",
    "Apellidos y Nombre o Razón Social Emisor": proveedor.nombre,
    "Fecha expedición": fecha(ejercicio, mes, dia),
    "Serie factura": "",
    "Número factura": numero,
    "Importe total": euros(proveedor.pais ? base : base + soportada),
    "Fecha operación": fecha(ejercicio, mes, dia),
    "Fecha recepción": fecha(ejercicio, mes, dia),
    "Tipo factura":
      "F1 - Factura con identificación del destinatario o de la destinataria",
    "Clave régimen de IVA 1": proveedor.pais
      ? "09 - Adquisiciones intracomunitarias de bienes y prestaciones de servicios"
      : "01 - Operación de régimen general",
    "Actividad 1": ACTIVIDAD,
    "Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1":
      opciones.bien
        ? "R - Adquisición de un bien afecto a la actividad en el IRPF, pero que no es bien de inversión a efectos del IVA"
        : "N - Adquisición de un bien que no se considera ni bien de inversión a efectos del IVA ni bien afecto a la actividad en el IRPF",
    "Concepto 1": opciones.bien ? "" : concepto,
    "Referencia del bien/agrupación 1": opciones.bien ?? "",
    "Inversión sujeto pasivo 1": proveedor.pais ? "S - Sí" : "N - No",
    "Recargo de equivalencia o Régimen simplificado 1":
      "N - Operación que no está ni en recargo de equivalencia ni en régimen simplificado",
    "Base imponible 1": euros(base),
    "Tipo impositivo 1": "21,00 %",
    "Cuota IVA soportada 1": euros(soportada),
    "Cuota IVA deducible 1": euros(deducible),
    "Importe gasto IRPF 1": opciones.bien ? "" : euros(base),
    "Línea 1": "",
    Subcapítulo: "2.1 - Gastos con factura",
    Estado: "Correcto",
  }
}

function cuotaAutonomos(ejercicio: number, mes: number, importe: number): Fila {
  const ultimo = new Date(ejercicio, mes, 0).getDate()
  return {
    "Fecha expedición": fecha(ejercicio, mes, ultimo),
    "Fecha operación": fecha(ejercicio, mes, ultimo),
    "Actividad 1": ACTIVIDAD,
    "Concepto 1": "64201 - Seguridad social a cargo de la empresa: autónomos",
    "Línea 1": "1",
    "Importe gasto IRPF 1": euros(importe),
    Subcapítulo: "2.2 - Gastos sin factura y periodificaciones",
    Estado: "Correcto",
  }
}

const SERVICIOS = "623 - Servicios de profesionales independientes"
const ARRENDAMIENTOS = "621 - Arrendamientos y cánones"
const SUMINISTROS = "628 - Suministros"
const OTROS = "629 - Otros servicios"
const APROVISIONAMIENTOS = "602 - Compras de otros aprovisionamientos"

function ultimoMes(ejercicio: number, hoy: Date) {
  if (ejercicio < hoy.getFullYear()) return 12
  return hoy.getMonth()
}

function emitidas(ejercicio: number, hasta: number): Fila[] {
  const filas: Fila[] = []
  let numero = 0
  const tarifa = ejercicio === 2025 ? 290000 : 310000
  for (let mes = 1; mes <= hasta; mes++) {
    filas.push(emitida(ejercicio, mes, 28, ++numero, COOPERATIVA, tarifa, 15))
    if (mes % 2 === 0)
      filas.push(
        emitida(ejercicio, mes, 15, ++numero, TALLERES, 84000 + mes * 3500, 15)
      )
    if (mes % 3 === 0)
      filas.push(
        emitida(ejercicio, mes, 20, ++numero, ESTUDIO, 126000 + mes * 1000, 15)
      )
    if (ejercicio === 2025 ? mes === 5 || mes === 11 : mes === 10)
      filas.push(emitida(ejercicio, mes, 10, ++numero, BEISPIEL, 180000, 0))
  }
  return filas
}

function gastos(ejercicio: number, hasta: number): Fila[] {
  const filas: Fila[] = []
  const corto = String(ejercicio).slice(2)
  for (let mes = 1; mes <= hasta; mes++) {
    const orden = String(mes).padStart(2, "0")
    filas.push(
      recibida(
        ejercicio,
        mes,
        1,
        `C-${corto}${orden}`,
        COWORKING,
        ARRENDAMIENTOS,
        16500
      ),
      recibida(
        ejercicio,
        mes,
        5,
        `T${corto}${orden}0417`,
        TELEFONIA,
        SUMINISTROS,
        3470,
        { deducible: 50 }
      ),
      recibida(
        ejercicio,
        mes,
        12,
        `PM-${ejercicio}-${orden}`,
        PROGRAMAS,
        OTROS,
        2900
      ),
      cuotaAutonomos(ejercicio, mes, ejercicio === 2025 ? 35020 : 36710)
    )
    if (mes % 3 === 0)
      filas.push(
        recibida(
          ejercicio,
          mes,
          30,
          `G/${corto}/${orden}`,
          GESTORIA,
          SERVICIOS,
          18000
        )
      )
  }
  if (hasta >= 2)
    filas.push(
      recibida(
        ejercicio,
        2,
        18,
        `P-${corto}-0092`,
        PAPELERIA,
        APROVISIONAMIENTOS,
        6240
      )
    )
  if (ejercicio === 2026 && hasta >= 4)
    filas.push(
      recibida(2026, 4, 9, "INF-2026-0311", INFORMATICA, "", 142000, {
        bien: "PORTATIL-2026",
      })
    )
  if (ejercicio === 2025)
    filas.push(
      recibida(2025, 9, 22, "INF-2025-0780", INFORMATICA, "", 38900, {
        bien: "MONITOR-2025",
      })
    )
  return filas
}

function bienes(ejercicio: number, hasta: number): Fila[] {
  const bien = (
    referencia: string,
    mes: number,
    dia: number,
    descripcion: string
  ): Fila => ({
    "Referencia bien": referencia,
    "Referencia bien original": "",
    "Fecha operación": fecha(ejercicio, mes, dia),
    "Tipo operación": "Alta",
    "Tipo bien": "I - Equipo informático",
    "Subtipo bien": "",
    Descripción: descripcion,
    Titularidad: "Propiedad",
    Estado: "Correcto",
  })
  if (ejercicio === 2025)
    return [bien("MONITOR-2025", 9, 22, "Monitor de 27 pulgadas")]
  if (ejercicio === 2026 && hasta >= 4)
    return [bien("PORTATIL-2026", 4, 9, "Ordenador portátil")]
  return []
}

function csv(filas: Fila[], minimas: string[]) {
  const columnas = [...minimas]
  for (const fila of filas)
    for (const columna of Object.keys(fila))
      if (!columnas.includes(columna)) columnas.push(columna)
  const celda = (valor: string) => `"${valor.replaceAll('"', '""')}"`
  const lineas = [columnas.map(celda).join(";")]
  for (const fila of filas)
    lineas.push(columnas.map((columna) => celda(fila[columna] ?? "")).join(";"))
  return "﻿" + lineas.join("\r\n") + "\r\n"
}

export function exportaciones(hoy: Date) {
  const sello = [
    hoy.getFullYear(),
    String(hoy.getMonth() + 1).padStart(2, "0"),
    String(hoy.getDate()).padStart(2, "0"),
  ].join(" ")
  const ficheros: { nombre: string; contenido: string }[] = []
  for (const ejercicio of EJERCICIOS) {
    const hasta = ultimoMes(ejercicio, hoy)
    ficheros.push(
      {
        nombre: `${sello} Ingresos y facturas emitidas ${ejercicio}.csv`,
        contenido: csv(emitidas(ejercicio, hasta), [
          "Fecha expedición",
          "Estado",
        ]),
      },
      {
        nombre: `${sello} Gastos y facturas recibidas ${ejercicio}.csv`,
        contenido: csv(gastos(ejercicio, hasta), [
          "Fecha expedición",
          "Estado",
        ]),
      },
      {
        nombre: `${sello} Bienes ${ejercicio}.csv`,
        contenido: csv(bienes(ejercicio, hasta), [
          "Referencia bien",
          "Referencia bien original",
          "Fecha operación",
          "Tipo operación",
          "Tipo bien",
          "Subtipo bien",
          "Descripción",
          "Titularidad",
          "Estado",
        ]),
      }
    )
  }
  return ficheros
}
