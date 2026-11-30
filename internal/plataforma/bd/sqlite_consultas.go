package bd

import (
	"context"
	"sync"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	sqlite "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_sqlite"
	"github.com/google/uuid"
)

type consultasSQLite struct {
	q       *sqlite.Queries
	cerrojo *sync.Mutex
}

func nuevasConsultasSQLite(q *sqlite.Queries, cerrojo *sync.Mutex) consultas.Queries {
	return &consultasSQLite{q: q, cerrojo: cerrojo}
}

func (a *consultasSQLite) bloquear() func() {
	if a.cerrojo == nil {
		return func() {}
	}
	a.cerrojo.Lock()
	return a.cerrojo.Unlock
}

var _ consultas.Queries = (*consultasSQLite)(nil)

func mapearUnoSQLite[T, S any](origen S, err error, convertir func(S) (T, error)) (T, error) {
	if err != nil {
		var cero T
		return cero, err
	}
	return convertir(origen)
}

func mapearListaSQLite[T, S any](origen []S, err error, convertir func(S) (T, error)) ([]T, error) {
	if err != nil {
		return nil, err
	}
	destino := make([]T, 0, len(origen))
	for _, fila := range origen {
		item, err := convertir(fila)
		if err != nil {
			return nil, err
		}
		destino = append(destino, item)
	}
	return destino, nil
}

func (a *consultasSQLite) BorrarUsuario(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarUsuario(ctx, id.String())
}
func (a *consultasSQLite) BorrarIdentidadesDeUsuario(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarIdentidadesDeUsuario(ctx, id.String())
}
func (a *consultasSQLite) BorrarPertenenciasDeUsuario(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarPertenenciasDeUsuario(ctx, id.String())
}
func (a *consultasSQLite) BorrarSesionesDeUsuario(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarSesionesDeUsuario(ctx, id.String())
}
func (a *consultasSQLite) BorrarSesion(ctx context.Context, id string) error {
	defer a.bloquear()()
	return a.q.BorrarSesion(ctx, id)
}
func (a *consultasSQLite) TocarSesion(ctx context.Context, id string) error {
	defer a.bloquear()()
	return a.q.TocarSesion(ctx, id)
}

func (a *consultasSQLite) CrearUsuario(ctx context.Context, arg consultas.CrearUsuarioParams) (consultas.Usuario, error) {
	defer a.bloquear()()
	s, err := a.q.CrearUsuario(ctx, sqlite.CrearUsuarioParams{ID: arg.ID.String(), Correo: arg.Correo, Nombre: arg.Nombre, HashContrasena: textoNuloParaSQLite(arg.HashContrasena)})
	return mapearUnoSQLite(s, err, usuarioDeSQLite)
}

func (a *consultasSQLite) UsuarioPorID(ctx context.Context, id uuid.UUID) (consultas.Usuario, error) {
	defer a.bloquear()()
	s, err := a.q.UsuarioPorID(ctx, id.String())
	return mapearUnoSQLite(s, err, usuarioDeSQLite)
}

func (a *consultasSQLite) UsuarioPorCorreo(ctx context.Context, correo string) (consultas.Usuario, error) {
	defer a.bloquear()()
	s, err := a.q.UsuarioPorCorreo(ctx, correo)
	return mapearUnoSQLite(s, err, usuarioDeSQLite)
}

func (a *consultasSQLite) ListarUsuarios(ctx context.Context) ([]consultas.Usuario, error) {
	defer a.bloquear()()
	s, err := a.q.ListarUsuarios(ctx)
	return mapearListaSQLite(s, err, usuarioDeSQLite)
}

func (a *consultasSQLite) CambiarContrasena(ctx context.Context, arg consultas.CambiarContrasenaParams) error {
	defer a.bloquear()()
	return a.q.CambiarContrasena(ctx, sqlite.CambiarContrasenaParams{ID: arg.ID.String(), HashContrasena: textoNuloParaSQLite(arg.HashContrasena)})
}

func (a *consultasSQLite) CrearObligado(ctx context.Context, arg consultas.CrearObligadoParams) (consultas.Obligado, error) {
	defer a.bloquear()()
	s, err := a.q.CrearObligado(ctx, sqlite.CrearObligadoParams{ID: arg.ID.String(), Territorio: arg.Territorio, Nif: arg.Nif, Nombre: arg.Nombre, Apellido1: arg.Apellido1, Apellido2: arg.Apellido2, Regimen: arg.Regimen})
	return mapearUnoSQLite(s, err, obligadoDeSQLite)
}

func (a *consultasSQLite) ObligadoPorID(ctx context.Context, id uuid.UUID) (consultas.Obligado, error) {
	defer a.bloquear()()
	s, err := a.q.ObligadoPorID(ctx, id.String())
	return mapearUnoSQLite(s, err, obligadoDeSQLite)
}

func (a *consultasSQLite) ObligadoPorNIF(ctx context.Context, arg consultas.ObligadoPorNIFParams) (consultas.Obligado, error) {
	defer a.bloquear()()
	s, err := a.q.ObligadoPorNIF(ctx, sqlite.ObligadoPorNIFParams{Territorio: arg.Territorio, Nif: arg.Nif})
	return mapearUnoSQLite(s, err, obligadoDeSQLite)
}

func (a *consultasSQLite) ListarObligados(ctx context.Context) ([]consultas.Obligado, error) {
	defer a.bloquear()()
	s, err := a.q.ListarObligados(ctx)
	return mapearListaSQLite(s, err, obligadoDeSQLite)
}

func (a *consultasSQLite) ObligadosDeUsuario(ctx context.Context, id uuid.UUID) ([]consultas.ObligadosDeUsuarioRow, error) {
	defer a.bloquear()()
	s, err := a.q.ObligadosDeUsuario(ctx, id.String())
	return mapearListaSQLite(s, err, obligadoDeUsuarioDeSQLite)
}

func (a *consultasSQLite) CrearIdentidad(ctx context.Context, arg consultas.CrearIdentidadParams) (consultas.Identidad, error) {
	defer a.bloquear()()
	s, err := a.q.CrearIdentidad(ctx, sqlite.CrearIdentidadParams{ID: arg.ID.String(), UsuarioID: arg.UsuarioID.String(), Proveedor: arg.Proveedor, Sujeto: arg.Sujeto})
	return mapearUnoSQLite(s, err, identidadDeSQLite)
}

func (a *consultasSQLite) IdentidadPorSujeto(ctx context.Context, arg consultas.IdentidadPorSujetoParams) (consultas.Identidad, error) {
	defer a.bloquear()()
	s, err := a.q.IdentidadPorSujeto(ctx, sqlite.IdentidadPorSujetoParams{Proveedor: arg.Proveedor, Sujeto: arg.Sujeto})
	return mapearUnoSQLite(s, err, identidadDeSQLite)
}

func (a *consultasSQLite) CrearPertenencia(ctx context.Context, arg consultas.CrearPertenenciaParams) (consultas.Pertenencium, error) {
	defer a.bloquear()()
	s, err := a.q.CrearPertenencia(ctx, sqlite.CrearPertenenciaParams{UsuarioID: arg.UsuarioID.String(), ObligadoID: arg.ObligadoID.String(), Rol: arg.Rol})
	return mapearUnoSQLite(s, err, pertenenciaDeSQLite)
}

func (a *consultasSQLite) RolEnObligado(ctx context.Context, arg consultas.RolEnObligadoParams) (string, error) {
	defer a.bloquear()()
	return a.q.RolEnObligado(ctx, sqlite.RolEnObligadoParams{UsuarioID: arg.UsuarioID.String(), ObligadoID: arg.ObligadoID.String()})
}

func (a *consultasSQLite) CrearSesion(ctx context.Context, arg consultas.CrearSesionParams) (consultas.Sesion, error) {
	defer a.bloquear()()
	caduca, err := instanteParaSQLite(arg.CaducaEl)
	if err != nil {
		return consultas.Sesion{}, err
	}
	s, err := a.q.CrearSesion(ctx, sqlite.CrearSesionParams{ID: arg.ID, UsuarioID: arg.UsuarioID.String(), ObligadoActivo: uuidNuloParaSQLite(arg.ObligadoActivo), CaducaEl: caduca,
		Agente: textoNuloParaSQLite(arg.Agente)})
	return mapearUnoSQLite(s, err, sesionDeSQLite)
}

func (a *consultasSQLite) RenovarSesion(ctx context.Context, arg consultas.RenovarSesionParams) error {
	defer a.bloquear()()
	caduca, err := instanteParaSQLite(arg.CaducaEl)
	if err != nil {
		return err
	}
	return a.q.RenovarSesion(ctx, sqlite.RenovarSesionParams{ID: arg.ID, CaducaEl: caduca})
}

func (a *consultasSQLite) AgentesDeUsuario(ctx context.Context, usuario uuid.UUID) ([]consultas.Sesion, error) {
	defer a.bloquear()()
	s, err := a.q.AgentesDeUsuario(ctx, usuario.String())
	return mapearListaSQLite(s, err, sesionDeSQLite)
}

func (a *consultasSQLite) SesionPorID(ctx context.Context, id string) (consultas.Sesion, error) {
	defer a.bloquear()()
	s, err := a.q.SesionPorID(ctx, id)
	return mapearUnoSQLite(s, err, sesionDeSQLite)
}

func (a *consultasSQLite) FijarObligadoActivo(ctx context.Context, arg consultas.FijarObligadoActivoParams) error {
	defer a.bloquear()()
	return a.q.FijarObligadoActivo(ctx, sqlite.FijarObligadoActivoParams{ID: arg.ID, ObligadoActivo: uuidNuloParaSQLite(arg.ObligadoActivo)})
}

func (a *consultasSQLite) BorrarSesionesCaducadas(ctx context.Context) (int64, error) {
	defer a.bloquear()()
	return a.q.BorrarSesionesCaducadas(ctx)
}

func (a *consultasSQLite) BorrarFichero(ctx context.Context, arg consultas.BorrarFicheroParams) (int64, error) {
	defer a.bloquear()()
	return a.q.BorrarFichero(ctx, sqlite.BorrarFicheroParams{ObligadoID: arg.ObligadoID.String(), Ruta: arg.Ruta})
}

func (a *consultasSQLite) GuardarFichero(ctx context.Context, arg consultas.GuardarFicheroParams) (consultas.Fichero, error) {
	defer a.bloquear()()
	s, err := a.q.GuardarFichero(ctx, sqlite.GuardarFicheroParams{ID: arg.ID.String(), ObligadoID: arg.ObligadoID.String(), Ruta: arg.Ruta, Clase: arg.Clase, Sha256: arg.Sha256, Bytes: arg.Bytes, Tipo: arg.Tipo, ClaveObjeto: arg.ClaveObjeto})
	return mapearUnoSQLite(s, err, ficheroDeSQLite)
}

func (a *consultasSQLite) FicheroPorRuta(ctx context.Context, arg consultas.FicheroPorRutaParams) (consultas.Fichero, error) {
	defer a.bloquear()()
	s, err := a.q.FicheroPorRuta(ctx, sqlite.FicheroPorRutaParams{ObligadoID: arg.ObligadoID.String(), Ruta: arg.Ruta})
	return mapearUnoSQLite(s, err, ficheroDeSQLite)
}

func (a *consultasSQLite) FicherosDeObligado(ctx context.Context, id uuid.UUID) ([]consultas.Fichero, error) {
	defer a.bloquear()()
	s, err := a.q.FicherosDeObligado(ctx, id.String())
	return mapearListaSQLite(s, err, ficheroDeSQLite)
}

func (a *consultasSQLite) VersionDeArbol(ctx context.Context, id uuid.UUID) (consultas.VersionDeArbolRow, error) {
	defer a.bloquear()()
	s, err := a.q.VersionDeArbol(ctx, id.String())
	return mapearUnoSQLite(s, err, versionDeSQLite)
}

func (a *consultasSQLite) GuardarSecreto(ctx context.Context, arg consultas.GuardarSecretoParams) (consultas.Secreto, error) {
	defer a.bloquear()()
	s, err := a.q.GuardarSecreto(ctx, sqlite.GuardarSecretoParams{ObligadoID: arg.ObligadoID.String(), Clase: arg.Clase, Nonce: arg.Nonce, Cifrado: arg.Cifrado, Metadatos: string(arg.Metadatos)})
	return mapearUnoSQLite(s, err, secretoDeSQLite)
}

func (a *consultasSQLite) SecretoPorClase(ctx context.Context, arg consultas.SecretoPorClaseParams) (consultas.Secreto, error) {
	defer a.bloquear()()
	s, err := a.q.SecretoPorClase(ctx, sqlite.SecretoPorClaseParams{ObligadoID: arg.ObligadoID.String(), Clase: arg.Clase})
	return mapearUnoSQLite(s, err, secretoDeSQLite)
}

func (a *consultasSQLite) ClasesDeSecreto(ctx context.Context, id uuid.UUID) ([]string, error) {
	defer a.bloquear()()
	return a.q.ClasesDeSecreto(ctx, id.String())
}
func (a *consultasSQLite) BorrarSecreto(ctx context.Context, arg consultas.BorrarSecretoParams) error {
	defer a.bloquear()()
	return a.q.BorrarSecreto(ctx, sqlite.BorrarSecretoParams{ObligadoID: arg.ObligadoID.String(), Clase: arg.Clase})
}

func (a *consultasSQLite) BorrarConfirmacionesDeObligado(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarConfirmacionesDeObligado(ctx, id.String())
}
func (a *consultasSQLite) BorrarReglasDeObligado(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarReglasDeObligado(ctx, id.String())
}
func (a *consultasSQLite) BorrarTratamientosDeObligado(ctx context.Context, id uuid.UUID) error {
	defer a.bloquear()()
	return a.q.BorrarTratamientosDeObligado(ctx, id.String())
}

func (a *consultasSQLite) InsertarConfirmacion(ctx context.Context, arg consultas.InsertarConfirmacionParams) error {
	defer a.bloquear()()
	fecha, err := fechaParaSQLite(arg.Fecha)
	if err != nil {
		return err
	}
	return a.q.InsertarConfirmacion(ctx, sqlite.InsertarConfirmacionParams{ObligadoID: arg.ObligadoID.String(), Fecha: fecha, ID: arg.ID, Hecho: arg.Hecho, Origen: arg.Origen})
}

func (a *consultasSQLite) ListarConfirmaciones(ctx context.Context, id uuid.UUID) ([]consultas.Confirmacion, error) {
	defer a.bloquear()()
	s, err := a.q.ListarConfirmaciones(ctx, id.String())
	return mapearListaSQLite(s, err, confirmacionDeSQLite)
}

func (a *consultasSQLite) InsertarTratamiento(ctx context.Context, arg consultas.InsertarTratamientoParams) error {
	defer a.bloquear()()
	fecha, err := fechaNulaParaSQLite(arg.ActualizadoEl)
	if err != nil {
		return err
	}
	return a.q.InsertarTratamiento(ctx, sqlite.InsertarTratamientoParams{ObligadoID: arg.ObligadoID.String(), Objeto: arg.Objeto, Clave: arg.Clave, Huella: arg.Huella, Estado: arg.Estado, Nota: arg.Nota, ActualizadoEl: fecha, Historial: string(arg.Historial)})
}

func (a *consultasSQLite) ListarTratamientos(ctx context.Context, id uuid.UUID) ([]consultas.Tratamiento, error) {
	defer a.bloquear()()
	s, err := a.q.ListarTratamientos(ctx, id.String())
	return mapearListaSQLite(s, err, tratamientoDeSQLite)
}

func (a *consultasSQLite) InsertarRegla(ctx context.Context, arg consultas.InsertarReglaParams) error {
	defer a.bloquear()()
	centimos, err := centimosSQLite(arg.Importe)
	if err != nil {
		return err
	}
	return a.q.InsertarRegla(ctx, sqlite.InsertarReglaParams{ObligadoID: arg.ObligadoID.String(), ID: arg.ID, Descripcion: arg.Descripcion, Subcapitulo: arg.Subcapitulo, Epigrafe: arg.Epigrafe, Concepto: arg.Concepto, ImporteCentimos: centimos, Periodicidad: arg.Periodicidad, Dia: arg.Dia, PrimerMes: arg.PrimerMes, UltimoMes: textoNuloParaSQLite(arg.UltimoMes), Excepciones: string(arg.Excepciones), Fuentes: string(arg.Fuentes)})
}

func (a *consultasSQLite) ListarReglas(ctx context.Context, id uuid.UUID) ([]consultas.ReglaRecurrente, error) {
	defer a.bloquear()()
	s, err := a.q.ListarReglas(ctx, id.String())
	return mapearListaSQLite(s, err, reglaDeSQLite)
}
