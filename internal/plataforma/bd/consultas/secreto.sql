-- name: GuardarSecreto :one
insert into secreto (obligado_id, clase, nonce, cifrado, metadatos)
values ($1, $2, $3, $4, $5)
on conflict (obligado_id, clase) do update
set nonce = excluded.nonce,
    cifrado = excluded.cifrado,
    metadatos = excluded.metadatos,
    actualizado_el = now()
returning *;

-- name: SecretoPorClase :one
select * from secreto where obligado_id = $1 and clase = $2;

-- name: ClasesDeSecreto :many
select clase from secreto where obligado_id = $1 order by clase;

-- name: BorrarSecreto :exec
delete from secreto where obligado_id = $1 and clase = $2;
