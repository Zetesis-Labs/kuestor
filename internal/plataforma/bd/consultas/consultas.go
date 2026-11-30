// Package consultas define los datos y operaciones comunes de los dos motores de Kuestor.
package consultas

import pg "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_pg"

type Queries = pg.Querier

type Confirmacion = pg.Confirmacion
type Fichero = pg.Fichero
type Identidad = pg.Identidad
type Obligado = pg.Obligado
type Pertenencium = pg.Pertenencium
type ReglaRecurrente = pg.ReglaRecurrente
type Secreto = pg.Secreto
type Sesion = pg.Sesion
type Tratamiento = pg.Tratamiento
type Usuario = pg.Usuario

type InsertarConfirmacionParams = pg.InsertarConfirmacionParams
type BorrarFicheroParams = pg.BorrarFicheroParams
type FicheroPorRutaParams = pg.FicheroPorRutaParams
type GuardarFicheroParams = pg.GuardarFicheroParams
type VersionDeArbolRow = pg.VersionDeArbolRow
type CrearIdentidadParams = pg.CrearIdentidadParams
type IdentidadPorSujetoParams = pg.IdentidadPorSujetoParams
type CrearObligadoParams = pg.CrearObligadoParams
type ObligadoPorNIFParams = pg.ObligadoPorNIFParams
type ObligadosDeUsuarioRow = pg.ObligadosDeUsuarioRow
type CrearPertenenciaParams = pg.CrearPertenenciaParams
type RolEnObligadoParams = pg.RolEnObligadoParams
type InsertarReglaParams = pg.InsertarReglaParams
type BorrarSecretoParams = pg.BorrarSecretoParams
type GuardarSecretoParams = pg.GuardarSecretoParams
type SecretoPorClaseParams = pg.SecretoPorClaseParams
type CrearSesionParams = pg.CrearSesionParams
type FijarObligadoActivoParams = pg.FijarObligadoActivoParams
type RenovarSesionParams = pg.RenovarSesionParams
type InsertarTratamientoParams = pg.InsertarTratamientoParams
type CambiarContrasenaParams = pg.CambiarContrasenaParams
type CrearUsuarioParams = pg.CrearUsuarioParams
type RestaurarUsuarioParams = pg.RestaurarUsuarioParams
type RestaurarIdentidadParams = pg.RestaurarIdentidadParams
type RestaurarObligadoParams = pg.RestaurarObligadoParams
type RestaurarPertenenciaParams = pg.RestaurarPertenenciaParams
type RestaurarSecretoParams = pg.RestaurarSecretoParams
type RestaurarFicheroParams = pg.RestaurarFicheroParams
