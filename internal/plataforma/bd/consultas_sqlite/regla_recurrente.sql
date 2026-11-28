-- name: BorrarReglasDeObligado :exec
delete from regla_recurrente where obligado_id = ?;

-- name: InsertarRegla :exec
insert into regla_recurrente (obligado_id, id, descripcion, subcapitulo, epigrafe, concepto, importe_centimos, periodicidad, dia, primer_mes, ultimo_mes, excepciones, fuentes)
values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListarReglas :many
select * from regla_recurrente where obligado_id = ? order by id;
