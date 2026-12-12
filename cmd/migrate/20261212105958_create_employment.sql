-- +goose Up
CREATE TABLE employments (
	id bigint generated always as identity primary key,

    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,

    job_title VARCHAR(255) NOT NULL,
    employment_type VARCHAR(50) NOT NULL,
    location VARCHAR(255),

    start_date DATE NOT NULL,
    end_date DATE,

    description TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT employment_dates_valid
        CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX idx_employments_user_start_date
    ON employments (user_id, start_date DESC);

CREATE INDEX idx_employments_company
    ON employments (company_id);

-- +goose Down
DROP TABLE employments;
