ALTER TABLE delivery_jobs
    ADD COLUMN attempts integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 3),
    ADD COLUMN next_attempt_at timestamptz NOT NULL DEFAULT now(),
    DROP CONSTRAINT delivery_jobs_status_check,
    ADD CONSTRAINT delivery_jobs_status_check
        CHECK (status IN ('queued', 'processing', 'sent', 'failed', 'uncertain', 'skipped'));

CREATE TABLE provider_receipts (
    job_id bigint PRIMARY KEY REFERENCES delivery_jobs (id),
    accepted_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX delivery_jobs_recipient_channel_idx ON delivery_jobs (recipient_id, channel);
