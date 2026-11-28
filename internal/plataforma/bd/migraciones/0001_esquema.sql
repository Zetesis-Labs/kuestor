-- +goose Up
create table usuario (
  id uuid primary key,
  correo text not null unique,
  nombre text not null default '',
  hash_contrasena text,
  creado_el timestamptz not null default now()
);
create table identidad (
  id uuid primary key,
  usuario_id uuid not null references usuario(id),
  proveedor text not null,
  sujeto text not null,
  creado_el timestamptz not null default now(),
  unique (proveedor, sujeto)
);
create table obligado (
  id uuid primary key,
  territorio text not null default 'bizkaia',
  nif text not null,
  nombre text not null,
  apellido1 text not null default '',
  apellido2 text not null default '',
  regimen text not null default '',
  creado_el timestamptz not null default now(),
  unique (territorio, nif)
);
create table pertenencia (
  usuario_id uuid not null references usuario(id),
  obligado_id uuid not null references obligado(id),
  rol text not null check (rol in ('titular', 'colaborador', 'lectura')),
  desde timestamptz not null default now(),
  primary key (usuario_id, obligado_id)
);
create table sesion (
  id text primary key,                 -- sha256 hex del token de la cookie
  usuario_id uuid not null references usuario(id),
  obligado_activo uuid references obligado(id),
  creada_el timestamptz not null default now(),
  caduca_el timestamptz not null,
  ultima_vez timestamptz not null default now()
);
create table secreto (
  obligado_id uuid not null references obligado(id),
  clase text not null,                 -- certificado_p12 | certificado_titular | holded_api_key
  nonce bytea not null,
  cifrado bytea not null,
  metadatos jsonb not null default '{}',
  actualizado_el timestamptz not null default now(),
  primary key (obligado_id, clase)
);
create table fichero (
  id uuid primary key,
  obligado_id uuid not null references obligado(id),
  ruta text not null,
  clase text not null check (clase in ('original', 'intermedio', 'decision', 'derivado', 'analisis')),
  sha256 text not null,
  bytes bigint not null,
  tipo text not null default '',
  clave_objeto text not null,
  actualizado_el timestamptz not null default now(),
  unique (obligado_id, ruta)
);
create index fichero_huella on fichero (obligado_id, sha256);
create table tratamiento (
  obligado_id uuid not null references obligado(id),
  objeto text not null,
  clave text not null,
  huella text not null default '',
  estado text not null,
  nota text not null default '',
  actualizado_el date,
  historial jsonb not null default '[]',
  primary key (obligado_id, objeto, clave)
);
create table regla_recurrente (
  obligado_id uuid not null references obligado(id),
  id text not null,
  descripcion text not null default '',
  subcapitulo text not null,
  epigrafe text not null default '',
  concepto text not null default '',
  importe numeric(14,2) not null,
  periodicidad text not null,
  dia text not null default 'ultimo',
  primer_mes text not null,
  ultimo_mes text,
  excepciones jsonb not null default '{}',
  fuentes jsonb not null default '[]',
  primary key (obligado_id, id)
);
create table confirmacion (
  obligado_id uuid not null references obligado(id),
  fecha date not null,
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
