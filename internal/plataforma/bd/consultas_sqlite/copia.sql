-- name: ListarIdentidades :many
select * from identidad order by usuario_id, proveedor, sujeto;

-- name: ListarPertenencias :many
select * from pertenencia order by usuario_id, obligado_id;

-- name: SecretosDeObligado :many
select * from secreto where obligado_id = ? order by clase;

-- name: RestaurarUsuario :exec
insert into usuario (id, correo, nombre, hash_contrasena, creado_el)
values (?, ?, ?, ?, ?);

-- name: RestaurarIdentidad :exec
insert into identidad (id, usuario_id, proveedor, sujeto, creado_el)
values (?, ?, ?, ?, ?);

-- name: RestaurarObligado :exec
insert into obligado (id, territorio, nif, nombre, apellido1, apellido2, regimen, creado_el)
values (?, ?, ?, ?, ?, ?, ?, ?);

-- name: RestaurarPertenencia :exec
insert into pertenencia (usuario_id, obligado_id, rol, desde)
values (?, ?, ?, ?);

-- name: RestaurarSecreto :exec
insert into secreto (obligado_id, clase, nonce, cifrado, metadatos, actualizado_el)
values (?, ?, ?, ?, ?, ?);

-- name: RestaurarFichero :exec
insert into fichero (id, obligado_id, ruta, clase, sha256, bytes, tipo, clave_objeto, actualizado_el)
values (?, ?, ?, ?, ?, ?, ?, ?, ?);
