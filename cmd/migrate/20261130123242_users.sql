-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;
create table IF NOT EXISTS users(
		id bigint generated always as identity primary key,
		handle text not null unique,
		email citext not null unique,
		password bytea NOT NULL,
		followers_count integer not null default 0,
		created_at timestamptz not null default now()
);

-- +goose Down
DROP TABLE IF EXISTS users;

