-- name: BorrarConfirmacionesDeObligado :exec
delete from confirmacion where obligado_id = $1;

-- name: InsertarConfirmacion :exec
insert into confirmacion (obligado_id, fecha, id, hecho, origen)
values ($1, $2, $3, $4, $5);

-- name: ListarConfirmaciones :many
select * from confirmacion where obligado_id = $1 order by fecha, id;
