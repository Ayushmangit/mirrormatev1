-- +goose Up
create table IF NOT EXISTS posts(
		id bigint generated always as identity primary key,
		user_id bigint not null references users (id),
		body text not null check (char_length(body) between 1 and 280),
		created_at timestamptz not null default now()
);

create index posts_user_id_id_idx on posts (user_id,id desc);

-- +goose Down
DROP table if exists posts;
