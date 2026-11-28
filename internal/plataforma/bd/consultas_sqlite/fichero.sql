-- name: GuardarFichero :one
insert into fichero (id, obligado_id, ruta, clase, sha256, bytes, tipo, clave_objeto)
values (?, ?, ?, ?, ?, ?, ?, ?)
on conflict (obligado_id, ruta) do update
set clase = excluded.clase,
    sha256 = excluded.sha256,
    bytes = excluded.bytes,
    tipo = excluded.tipo,
    clave_objeto = excluded.clave_objeto,
    actualizado_el = strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'
where fichero.clase <> 'original' or fichero.sha256 = excluded.sha256
returning *;

-- name: FicherosDeObligado :many
select * from fichero where obligado_id = ? order by ruta;

-- name: FicheroPorRuta :one
select * from fichero where obligado_id = ? and ruta = ?;

-- name: BorrarFichero :execrows
delete from fichero where obligado_id = ? and ruta = ? and clase <> 'original';

-- name: VersionDeArbol :one
select count(*) as ficheros, cast(coalesce(max(actualizado_el), '1970-01-01T00:00:00.000000000Z') as text) as ultimo
from fichero where obligado_id = ?;
