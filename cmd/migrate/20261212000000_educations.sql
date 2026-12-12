-- +goose Up
CREATE TABLE educations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    institution text NOT NULL CHECK (length(btrim(institution)) > 0),
    degree text NOT NULL CHECK (length(btrim(degree)) > 0),
    field_of_study text NOT NULL CHECK (length(btrim(field_of_study)) > 0),
    start_date date NOT NULL,
    end_date date,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE UNIQUE INDEX educations_unique_entry
    ON educations (
        user_id,
        lower(btrim(institution)),
        lower(btrim(degree)),
        lower(btrim(field_of_study)),
        start_date
    );

-- +goose Down
DROP TABLE IF EXISTS educations;
