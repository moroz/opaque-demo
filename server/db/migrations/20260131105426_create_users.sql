-- +goose Up
-- +goose StatementBegin
create extension if not exists citext;

create table users (
    id uuid not null primary key default uuidv7(),
    email citext not null unique,
    registration_record text,
    inserted_at timestamp not null default now(),
    updated_at timestamp not null default now()
);

create table login_states (
    id uuid not null primary key default uuidv7(),
    user_id uuid not null unique references users (id),
    state text not null,
    inserted_at timestamp not null default now(),
    updated_at timestamp not null default now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table login_states;
drop table users;
-- +goose StatementEnd
