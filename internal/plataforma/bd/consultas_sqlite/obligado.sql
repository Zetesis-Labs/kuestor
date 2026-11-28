-- name: CrearObligado :one
insert into obligado (id, territorio, nif, nombre, apellido1, apellido2, regimen)
values (?, ?, ?, ?, ?, ?, ?)
returning *;

-- name: ObligadoPorNIF :one
select * from obligado where territorio = ? and nif = ?;

-- name: ObligadoPorID :one
select * from obligado where id = ?;

-- name: ObligadosDeUsuario :many
select o.id, o.territorio, o.nif, o.nombre, o.apellido1, o.apellido2, o.regimen, o.creado_el, p.rol
from obligado o
join pertenencia p on p.obligado_id = o.id
where p.usuario_id = ?
order by o.nombre;

-- name: ListarObligados :many
select * from obligado order by nombre;
