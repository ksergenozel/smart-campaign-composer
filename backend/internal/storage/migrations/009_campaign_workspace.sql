CREATE TABLE campaigns (
    id text PRIMARY KEY,
    title text NOT NULL DEFAULT 'Yeni kampanya',
    step text NOT NULL DEFAULT 'brief' CHECK (step IN ('brief', 'audience', 'content', 'approval', 'delivery')),
    version integer NOT NULL DEFAULT 1,
    draft jsonb NOT NULL DEFAULT '{}',
    approval_id text UNIQUE REFERENCES approvals(id),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE approvals ADD COLUMN campaign_id text REFERENCES campaigns(id);
