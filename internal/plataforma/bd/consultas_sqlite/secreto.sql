-- name: GuardarSecreto :one
insert into secreto (obligado_id, clase, nonce, cifrado, metadatos)
values (?, ?, ?, ?, ?)
on conflict (obligado_id, clase) do update
set nonce = excluded.nonce,
    cifrado = excluded.cifrado,
    metadatos = excluded.metadatos,
    actualizado_el = strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'
returning *;

-- name: SecretoPorClase :one
select * from secreto where obligado_id = ? and clase = ?;

-- name: ClasesDeSecreto :many
select clase from secreto where obligado_id = ? order by clase;

-- name: BorrarSecreto :exec
delete from secreto where obligado_id = ? and clase = ?;
