-- name: CrearPertenencia :one
insert into pertenencia (usuario_id, obligado_id, rol)
values ($1, $2, $3)
on conflict (usuario_id, obligado_id) do update set rol = excluded.rol
returning *;

-- name: RolEnObligado :one
select rol from pertenencia where usuario_id = $1 and obligado_id = $2;
