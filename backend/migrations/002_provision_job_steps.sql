CREATE TABLE IF NOT EXISTS schema_migrations (
    name TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS provision_job_steps (
    id TEXT PRIMARY KEY,
    job_id TEXT NOT NULL REFERENCES provision_jobs(id),
    step_name TEXT NOT NULL,
    status TEXT NOT NULL,
    metadata_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_provision_job_steps_job_id ON provision_job_steps(job_id);
CREATE INDEX IF NOT EXISTS idx_provision_job_steps_status ON provision_job_steps(status);
