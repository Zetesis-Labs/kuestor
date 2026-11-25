-- name: CrearUsuario :one
insert into usuario (id, correo, nombre, hash_contrasena)
values ($1, $2, $3, $4)
returning *;

-- name: UsuarioPorCorreo :one
select * from usuario where correo = $1;

-- name: UsuarioPorID :one
select * from usuario where id = $1;

-- name: ListarUsuarios :many
select * from usuario order by correo;

-- name: CambiarContrasena :exec
update usuario set hash_contrasena = $2 where id = $1;

-- name: BorrarSesionesDeUsuario :exec
delete from sesion where usuario_id = $1;

-- name: BorrarPertenenciasDeUsuario :exec
delete from pertenencia where usuario_id = $1;

-- name: BorrarIdentidadesDeUsuario :exec
delete from identidad where usuario_id = $1;

-- name: BorrarUsuario :exec
delete from usuario where id = $1;
