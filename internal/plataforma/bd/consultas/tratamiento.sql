-- name: BorrarTratamientosDeObligado :exec
delete from tratamiento where obligado_id = $1;

-- name: InsertarTratamiento :exec
insert into tratamiento (obligado_id, objeto, clave, huella, estado, nota, actualizado_el, historial)
values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListarTratamientos :many
select * from tratamiento where obligado_id = $1 order by objeto, clave;
