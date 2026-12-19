CREATE TABLE generation_result_inbox (
    job_id uuid NOT NULL REFERENCES generation_jobs(id) ON DELETE CASCADE,
    dispatch_seq bigint NOT NULL CHECK (dispatch_seq > 0),
    received_at timestamptz NOT NULL DEFAULT current_timestamp,
    PRIMARY KEY (job_id, dispatch_seq)
);

CREATE INDEX generation_requests_owner_created_idx ON generation_requests(owner_id, created_at DESC);

CREATE TABLE generation_http_budgets (
    owner_id text PRIMARY KEY,
    window_start timestamptz NOT NULL,
    used bigint NOT NULL CHECK (used > 0)
);
