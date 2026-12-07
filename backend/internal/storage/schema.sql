CREATE TABLE IF NOT EXISTS approvals (
    id text PRIMARY KEY,
    city text NOT NULL CHECK (btrim(city) <> ''),
    lookback_days integer NOT NULL CHECK (lookback_days BETWEEN 1 AND 365),
    sms text NOT NULL CHECK (char_length(sms) BETWEEN 1 AND 160),
    email_subject text NOT NULL CHECK (char_length(email_subject) BETWEEN 1 AND 80),
    email_body text NOT NULL CHECK (char_length(email_body) > 0),
    approved_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS deliveries (
    id text PRIMARY KEY,
    approval_id text NOT NULL UNIQUE REFERENCES approvals (id),
    started_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS delivery_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    delivery_id text NOT NULL REFERENCES deliveries (id),
    recipient_id text NOT NULL,
    channel text NOT NULL CHECK (channel IN ('sms', 'email')),
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'processing', 'sent', 'failed', 'uncertain')),
    UNIQUE (delivery_id, recipient_id, channel)
);

CREATE INDEX IF NOT EXISTS delivery_jobs_queued_idx ON delivery_jobs (id) WHERE status = 'queued';
