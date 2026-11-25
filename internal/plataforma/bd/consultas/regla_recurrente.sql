-- name: BorrarReglasDeObligado :exec
delete from regla_recurrente where obligado_id = $1;

-- name: InsertarRegla :exec
insert into regla_recurrente (obligado_id, id, descripcion, subcapitulo, epigrafe, concepto, importe, periodicidad, dia, primer_mes, ultimo_mes, excepciones, fuentes)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: ListarReglas :many
select * from regla_recurrente where obligado_id = $1 order by id;
