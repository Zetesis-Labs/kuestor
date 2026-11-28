-- name: CrearUsuario :one
insert into usuario (id, correo, nombre, hash_contrasena)
values (?, ?, ?, ?)
returning *;

-- name: UsuarioPorCorreo :one
select * from usuario where correo = ?;

-- name: UsuarioPorID :one
select * from usuario where id = ?;

-- name: ListarUsuarios :many
select * from usuario order by correo;

-- name: CambiarContrasena :exec
update usuario set hash_contrasena = ? where id = ?;

-- name: BorrarSesionesDeUsuario :exec
delete from sesion where usuario_id = ?;

-- name: BorrarPertenenciasDeUsuario :exec
delete from pertenencia where usuario_id = ?;

-- name: BorrarIdentidadesDeUsuario :exec
delete from identidad where usuario_id = ?;

-- name: BorrarUsuario :exec
delete from usuario where id = ?;
