-- name: CrearObligado :one
insert into obligado (id, territorio, nif, nombre, apellido1, apellido2, regimen)
values ($1, $2, $3, $4, $5, $6, $7)
returning *;

-- name: ObligadoPorNIF :one
select * from obligado where territorio = $1 and nif = $2;

-- name: ObligadoPorID :one
select * from obligado where id = $1;

-- name: ObligadosDeUsuario :many
select o.id, o.territorio, o.nif, o.nombre, o.apellido1, o.apellido2, o.regimen, o.creado_el, p.rol
from obligado o
join pertenencia p on p.obligado_id = o.id
where p.usuario_id = $1
order by o.nombre;

-- name: ListarObligados :many
select * from obligado order by nombre;
