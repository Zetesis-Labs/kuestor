-- name: ListarIdentidades :many
select * from identidad order by usuario_id, proveedor, sujeto;

-- name: ListarPertenencias :many
select * from pertenencia order by usuario_id, obligado_id;

-- name: SecretosDeObligado :many
select * from secreto where obligado_id = $1 order by clase;

-- name: RestaurarUsuario :exec
insert into usuario (id, correo, nombre, hash_contrasena, creado_el)
values ($1, $2, $3, $4, $5);

-- name: RestaurarIdentidad :exec
insert into identidad (id, usuario_id, proveedor, sujeto, creado_el)
values ($1, $2, $3, $4, $5);

-- name: RestaurarObligado :exec
insert into obligado (id, territorio, nif, nombre, apellido1, apellido2, regimen, creado_el)
values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: RestaurarPertenencia :exec
insert into pertenencia (usuario_id, obligado_id, rol, desde)
values ($1, $2, $3, $4);

-- name: RestaurarSecreto :exec
insert into secreto (obligado_id, clase, nonce, cifrado, metadatos, actualizado_el)
values ($1, $2, $3, $4, $5, $6);

-- name: RestaurarFichero :exec
insert into fichero (id, obligado_id, ruta, clase, sha256, bytes, tipo, clave_objeto, actualizado_el)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9);
