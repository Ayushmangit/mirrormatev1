-- +goose Up
CREATE TABLE IF NOT EXISTS user_career_preferences (
	id bigint generated always as identity primary key,

    user_id BIGINT NOT NULL UNIQUE
        REFERENCES users(id) ON DELETE CASCADE,

    looking_for VARCHAR(20)[] NOT NULL
        CHECK (
            cardinality(looking_for) > 0
            AND looking_for <@ ARRAY['internships', 'jobs']::VARCHAR(20)[]
        ),

    availability_to_work VARCHAR(30) NOT NULL
        CHECK (
            availability_to_work IN (
                '1_month',
                '2_months',
                '3_months',
                'more_than_3_months'
            )
        ),

    preferred_location TEXT[] NOT NULL DEFAULT '{}',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
drop table IF EXISTS user_career_preferences;
