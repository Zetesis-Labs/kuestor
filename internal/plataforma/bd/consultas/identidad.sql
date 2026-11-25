-- name: CrearIdentidad :one
insert into identidad (id, usuario_id, proveedor, sujeto)
values ($1, $2, $3, $4)
returning *;

-- name: IdentidadPorSujeto :one
select * from identidad where proveedor = $1 and sujeto = $2;
