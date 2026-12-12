-- +goose Up
CREATE TABLE companies (
	id bigint generated always as identity primary key,
    name VARCHAR(255) NOT NULL,
    website VARCHAR(255),
    industry VARCHAR(100),
    company_size VARCHAR(50),
    headquarters VARCHAR(255),
    description TEXT,
    logo_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_companies_name ON companies (LOWER(name));

-- +goose Down
DROP TABLE companies;
