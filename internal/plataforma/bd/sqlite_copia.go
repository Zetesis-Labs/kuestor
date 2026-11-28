package bd

import (
	"context"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	sqlite "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_sqlite"
	"github.com/google/uuid"
)

func (a *consultasSQLite) ListarIdentidades(ctx context.Context) ([]consultas.Identidad, error) {
	defer a.bloquear()()
	s, err := a.q.ListarIdentidades(ctx)
	return mapearListaSQLite(s, err, identidadDeSQLite)
}

func (a *consultasSQLite) ListarPertenencias(ctx context.Context) ([]consultas.Pertenencium, error) {
	defer a.bloquear()()
	s, err := a.q.ListarPertenencias(ctx)
	return mapearListaSQLite(s, err, pertenenciaDeSQLite)
}

func (a *consultasSQLite) SecretosDeObligado(ctx context.Context, id uuid.UUID) ([]consultas.Secreto, error) {
	defer a.bloquear()()
	s, err := a.q.SecretosDeObligado(ctx, id.String())
	return mapearListaSQLite(s, err, secretoDeSQLite)
}

func (a *consultasSQLite) RestaurarUsuario(ctx context.Context, arg consultas.RestaurarUsuarioParams) error {
	defer a.bloquear()()
	creado, err := instanteParaSQLite(arg.CreadoEl)
	if err != nil {
		return err
	}
	return a.q.RestaurarUsuario(ctx, sqlite.RestaurarUsuarioParams{ID: arg.ID.String(), Correo: arg.Correo, Nombre: arg.Nombre,
		HashContrasena: textoNuloParaSQLite(arg.HashContrasena), CreadoEl: creado})
}

func (a *consultasSQLite) RestaurarIdentidad(ctx context.Context, arg consultas.RestaurarIdentidadParams) error {
	defer a.bloquear()()
	creado, err := instanteParaSQLite(arg.CreadoEl)
	if err != nil {
		return err
	}
	return a.q.RestaurarIdentidad(ctx, sqlite.RestaurarIdentidadParams{ID: arg.ID.String(), UsuarioID: arg.UsuarioID.String(),
		Proveedor: arg.Proveedor, Sujeto: arg.Sujeto, CreadoEl: creado})
}

func (a *consultasSQLite) RestaurarObligado(ctx context.Context, arg consultas.RestaurarObligadoParams) error {
	defer a.bloquear()()
	creado, err := instanteParaSQLite(arg.CreadoEl)
	if err != nil {
		return err
	}
	return a.q.RestaurarObligado(ctx, sqlite.RestaurarObligadoParams{ID: arg.ID.String(), Territorio: arg.Territorio, Nif: arg.Nif,
		Nombre: arg.Nombre, Apellido1: arg.Apellido1, Apellido2: arg.Apellido2, Regimen: arg.Regimen, CreadoEl: creado})
}

func (a *consultasSQLite) RestaurarPertenencia(ctx context.Context, arg consultas.RestaurarPertenenciaParams) error {
	defer a.bloquear()()
	desde, err := instanteParaSQLite(arg.Desde)
	if err != nil {
		return err
	}
	return a.q.RestaurarPertenencia(ctx, sqlite.RestaurarPertenenciaParams{UsuarioID: arg.UsuarioID.String(),
		ObligadoID: arg.ObligadoID.String(), Rol: arg.Rol, Desde: desde})
}

func (a *consultasSQLite) RestaurarSecreto(ctx context.Context, arg consultas.RestaurarSecretoParams) error {
	defer a.bloquear()()
	actualizado, err := instanteParaSQLite(arg.ActualizadoEl)
	if err != nil {
		return err
	}
	return a.q.RestaurarSecreto(ctx, sqlite.RestaurarSecretoParams{ObligadoID: arg.ObligadoID.String(), Clase: arg.Clase,
		Nonce: arg.Nonce, Cifrado: arg.Cifrado, Metadatos: string(arg.Metadatos), ActualizadoEl: actualizado})
}

func (a *consultasSQLite) RestaurarFichero(ctx context.Context, arg consultas.RestaurarFicheroParams) error {
	defer a.bloquear()()
	actualizado, err := instanteParaSQLite(arg.ActualizadoEl)
	if err != nil {
		return err
	}
	return a.q.RestaurarFichero(ctx, sqlite.RestaurarFicheroParams{ID: arg.ID.String(), ObligadoID: arg.ObligadoID.String(),
		Ruta: arg.Ruta, Clase: arg.Clase, Sha256: arg.Sha256, Bytes: arg.Bytes, Tipo: arg.Tipo, ClaveObjeto: arg.ClaveObjeto,
		ActualizadoEl: actualizado})
}
