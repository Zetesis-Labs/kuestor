-- +goose Up
create table usuario (
  id text primary key,
  correo text not null unique,
  nombre text not null default '',
  hash_contrasena text,
  creado_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z')
);
create table identidad (
  id text primary key,
  usuario_id text not null references usuario(id),
  proveedor text not null,
  sujeto text not null,
  creado_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  unique (proveedor, sujeto)
);
create table obligado (
  id text primary key,
  territorio text not null default 'bizkaia',
  nif text not null,
  nombre text not null,
  apellido1 text not null default '',
  apellido2 text not null default '',
  regimen text not null default '',
  creado_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  unique (territorio, nif)
);
create table pertenencia (
  usuario_id text not null references usuario(id),
  obligado_id text not null references obligado(id),
  rol text not null check (rol in ('titular', 'colaborador', 'lectura')),
  desde text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  primary key (usuario_id, obligado_id)
);
create table sesion (
  id text primary key,
  usuario_id text not null references usuario(id),
  obligado_activo text references obligado(id),
  creada_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  caduca_el text not null,
  ultima_vez text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z')
);
create table secreto (
  obligado_id text not null references obligado(id),
  clase text not null,
  nonce blob not null,
  cifrado blob not null,
  metadatos text not null default '{}',
  actualizado_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  primary key (obligado_id, clase)
);
create table fichero (
  id text primary key,
  obligado_id text not null references obligado(id),
  ruta text not null,
  clase text not null check (clase in ('original', 'intermedio', 'decision', 'derivado', 'analisis')),
  sha256 text not null,
  bytes integer not null,
  tipo text not null default '',
  clave_objeto text not null,
  actualizado_el text not null default (strftime('%Y-%m-%dT%H:%M:%f', 'now') || '000000Z'),
  unique (obligado_id, ruta)
);
create index fichero_huella on fichero (obligado_id, sha256);
create table tratamiento (
  obligado_id text not null references obligado(id),
  objeto text not null,
  clave text not null,
  huella text not null default '',
  estado text not null,
  nota text not null default '',
  actualizado_el text,
  historial text not null default '[]',
  primary key (obligado_id, objeto, clave)
);
create table regla_recurrente (
  obligado_id text not null references obligado(id),
  id text not null,
  descripcion text not null default '',
  subcapitulo text not null,
  epigrafe text not null default '',
  concepto text not null default '',
  importe_centimos integer not null check (typeof(importe_centimos) = 'integer' and importe_centimos between -99999999999999 and 99999999999999),
  periodicidad text not null,
  dia text not null default 'ultimo',
  primer_mes text not null,
  ultimo_mes text,
  excepciones text not null default '{}',
  fuentes text not null default '[]',
  primary key (obligado_id, id)
);
create table confirmacion (
  obligado_id text not null references obligado(id),
  fecha text not null,
  id text not null,
  hecho text not null,
  origen text not null default '',
  primary key (obligado_id, fecha, id)
);

-- +goose Down
drop table if exists confirmacion;
drop table if exists regla_recurrente;
drop table if exists tratamiento;
drop table if exists fichero;
drop table if exists secreto;
drop table if exists sesion;
drop table if exists pertenencia;
drop table if exists obligado;
drop table if exists identidad;
drop table if exists usuario;
