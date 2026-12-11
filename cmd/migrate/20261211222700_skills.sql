-- +goose Up
CREATE TABLE skills (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    skills text[] NOT NULL DEFAULT '{}',
    language text[] NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE IF EXISTS skills;
