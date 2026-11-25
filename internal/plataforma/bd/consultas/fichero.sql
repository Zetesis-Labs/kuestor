-- name: GuardarFichero :one
insert into fichero (id, obligado_id, ruta, clase, sha256, bytes, tipo, clave_objeto)
values ($1, $2, $3, $4, $5, $6, $7, $8)
on conflict (obligado_id, ruta) do update
set clase = excluded.clase,
    sha256 = excluded.sha256,
    bytes = excluded.bytes,
    tipo = excluded.tipo,
    clave_objeto = excluded.clave_objeto,
    actualizado_el = now()
where fichero.clase <> 'original' or fichero.sha256 = excluded.sha256
returning *;

-- name: FicherosDeObligado :many
select * from fichero where obligado_id = $1 order by ruta;

-- name: FicheroPorRuta :one
select * from fichero where obligado_id = $1 and ruta = $2;

-- name: BorrarFichero :execrows
delete from fichero where obligado_id = $1 and ruta = $2 and clase <> 'original';

-- name: VersionDeArbol :one
select count(*)::bigint as ficheros, coalesce(max(actualizado_el), 'epoch'::timestamptz)::timestamptz as ultimo
from fichero where obligado_id = $1;
