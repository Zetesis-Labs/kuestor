-- name: CrearSesion :one
insert into sesion (id, usuario_id, obligado_activo, caduca_el, agente)
values ($1, $2, $3, $4, $5)
returning *;

-- name: SesionPorID :one
select * from sesion where id = $1;

-- name: TocarSesion :exec
update sesion set ultima_vez = now() where id = $1;

-- name: FijarObligadoActivo :exec
update sesion set obligado_activo = $2 where id = $1;

-- name: BorrarSesion :exec
delete from sesion where id = $1;

-- name: BorrarSesionesCaducadas :execrows
delete from sesion where caduca_el < now();

-- name: AgentesDeUsuario :many
select * from sesion where usuario_id = $1 and agente is not null order by creada_el desc;

-- name: RenovarSesion :exec
update sesion set ultima_vez = now(), caduca_el = $2 where id = $1;
