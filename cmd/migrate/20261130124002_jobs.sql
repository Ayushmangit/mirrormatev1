-- +goose Up

CREATE TABLE IF NOT EXISTS jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'waiting'
        CHECK (status IN ('waiting', 'running', 'dead')),
    attempts integer NOT NULL DEFAULT 0,
    run_at timestamptz NOT NULL DEFAULT now(),
    claimed_at timestamptz,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Existing running jobs are considered claimed now.
UPDATE jobs
SET claimed_at = now()
WHERE status = 'running';

CREATE INDEX jobs_run_at_id_idx
ON jobs (run_at, id)
WHERE status = 'waiting';


-- +goose Down

DROP TABLE IF EXISTS jobs;
