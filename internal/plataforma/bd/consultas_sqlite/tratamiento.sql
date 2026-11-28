-- name: BorrarTratamientosDeObligado :exec
delete from tratamiento where obligado_id = ?;

-- name: InsertarTratamiento :exec
insert into tratamiento (obligado_id, objeto, clave, huella, estado, nota, actualizado_el, historial)
values (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListarTratamientos :many
select * from tratamiento where obligado_id = ? order by objeto, clave;
