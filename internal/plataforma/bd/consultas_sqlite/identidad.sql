-- name: CrearIdentidad :one
insert into identidad (id, usuario_id, proveedor, sujeto)
values (?, ?, ?, ?)
returning *;

-- name: IdentidadPorSujeto :one
select * from identidad where proveedor = ? and sujeto = ?;
