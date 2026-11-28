-- name: CrearPertenencia :one
insert into pertenencia (usuario_id, obligado_id, rol)
values (?, ?, ?)
on conflict (usuario_id, obligado_id) do update set rol = excluded.rol
returning *;

-- name: RolEnObligado :one
select rol from pertenencia where usuario_id = ? and obligado_id = ?;
