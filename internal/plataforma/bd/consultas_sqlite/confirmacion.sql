-- name: BorrarConfirmacionesDeObligado :exec
delete from confirmacion where obligado_id = ?;

-- name: InsertarConfirmacion :exec
insert into confirmacion (obligado_id, fecha, id, hecho, origen)
values (?, ?, ?, ?, ?);

-- name: ListarConfirmaciones :many
select * from confirmacion where obligado_id = ? order by fecha, id;
