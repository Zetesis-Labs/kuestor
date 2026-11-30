-- +goose Up
alter table sesion add column agente text;

-- +goose Down
alter table sesion drop column agente;
