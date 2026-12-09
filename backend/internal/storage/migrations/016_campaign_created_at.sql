ALTER TABLE campaigns ADD COLUMN created_at timestamptz;
ALTER TABLE campaigns ALTER COLUMN created_at SET DEFAULT clock_timestamp();
