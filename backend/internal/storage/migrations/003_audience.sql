CREATE TABLE users (
    id text PRIMARY KEY,
    first_name text NOT NULL,
    email text,
    phone text,
    city text NOT NULL,
    sms_opt_in boolean NOT NULL DEFAULT false,
    email_opt_in boolean NOT NULL DEFAULT false
);

CREATE TABLE events (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users (id),
    type text NOT NULL CHECK (type IN ('cart_add', 'purchase')),
    occurred_at timestamptz NOT NULL
);

CREATE INDEX events_user_type_time_idx ON events (user_id, type, occurred_at);

CREATE TABLE audience_previews (
    id text PRIMARY KEY,
    segment jsonb NOT NULL,
    reference_at timestamptz NOT NULL
);

ALTER TABLE approvals
    ALTER COLUMN city DROP NOT NULL,
    ALTER COLUMN lookback_days DROP NOT NULL,
    ADD COLUMN preview_id text REFERENCES audience_previews (id);
