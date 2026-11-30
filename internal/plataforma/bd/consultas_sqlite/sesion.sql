-- name: CrearSesion :one
insert into sesion (id, usuario_id, obligado_activo, caduca_el, agente)
values (?, ?, ?, ?, ?)
returning *;

-- name: SesionPorID :one
select * from sesion where id = ?;

-- name: TocarSesion :exec
update sesion set ultima_vez = strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z' where id = ?;

-- name: FijarObligadoActivo :exec
update sesion set obligado_activo = ? where id = ?;

-- name: BorrarSesion :exec
delete from sesion where id = ?;

-- name: BorrarSesionesCaducadas :execrows
delete from sesion where caduca_el < strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z';

-- name: AgentesDeUsuario :many
select * from sesion where usuario_id = ? and agente is not null order by creada_el desc;

-- name: RenovarSesion :exec
update sesion set ultima_vez = strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z', caduca_el = ? where id = ?;
