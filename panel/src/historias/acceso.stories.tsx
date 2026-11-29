import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Acceso y permisos",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Entrada: Historia = {
  args: { ruta: "#/", sinSesion: true },
}

export const EntradaConProveedorDeIdentidad: Historia = {
  name: "Entrada con proveedor de identidad",
  args: { ruta: "#/", sinSesion: true, proveedor: "Acceso de ejemplo" },
}

export const EntradaSinCuenta: Historia = {
  name: "Entrada: el proveedor no encuentra la cuenta",
  args: {
    ruta: "#/",
    consulta: "entrada=sin-cuenta",
    sinSesion: true,
    proveedor: "Acceso de ejemplo",
  },
}

export const SesionSinComprobar: Historia = {
  name: "La sesión no se puede comprobar",
  tags: ["fallo"],
  args: { ruta: "#/", fallan: ["/acceso/sesion"] },
}

export const ArchivoQueNoAbre: Historia = {
  name: "El archivo no se puede abrir",
  tags: ["fallo"],
  args: { ruta: "#/", fallan: ["/archivo/datos/indice.json"] },
}

export const PrimerEjercicio: Historia = {
  name: "Primer ejercicio",
  args: { ruta: "#/", sinEjercicios: true, sinCertificado: true },
}

export const PrimerEjercicioConCertificado: Historia = {
  name: "Primer ejercicio con el certificado ya guardado",
  args: { ruta: "#/", sinEjercicios: true },
}

export const VariosObligados: Historia = {
  name: "Usuario con varios obligados",
  args: { ...PANTALLAS.inicio, otroObligado: true },
}

export const LecturaPerfil: Historia = {
  name: "Acceso de lectura: perfil",
  args: { ...PANTALLAS.perfil, rol: "lectura" },
}

export const LecturaAnadirFacturas: Historia = {
  name: "Acceso de lectura: añadir facturas",
  args: { ...PANTALLAS.anadirFacturas, rol: "lectura" },
}

export const LecturaExpediente: Historia = {
  name: "Acceso de lectura: expediente",
  args: { ...PANTALLAS.expedienteLoPresentado, rol: "lectura" },
}

export const ColaboradorExpediente: Historia = {
  name: "Colaborador: expediente",
  args: { ...PANTALLAS.expedienteLoPresentado, rol: "colaborador" },
}
