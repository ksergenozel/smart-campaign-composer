ALTER TABLE users ADD COLUMN last_name text;

UPDATE users SET last_name = CASE id
    WHEN 'seed-case-edge' THEN 'Özdemir'
    WHEN 'seed-case-multi' THEN 'Yılmaz'
    ELSE 'Demir'
END
WHERE id ~ '^seed-([0-9]+|case-[a-z-]+)$';

ALTER TABLE approvals
    DROP CONSTRAINT approvals_sms_check,
    DROP CONSTRAINT approvals_email_subject_check,
    ADD CONSTRAINT approvals_sms_check CHECK (char_length(sms) > 0),
    ADD CONSTRAINT approvals_email_subject_check CHECK (char_length(email_subject) > 0),
    ADD COLUMN template_validated boolean NOT NULL DEFAULT false;

ALTER TABLE delivery_jobs ADD COLUMN subject text NOT NULL DEFAULT '', ADD COLUMN body text;

UPDATE delivery_jobs j
SET subject = CASE j.channel WHEN 'email' THEN a.email_subject ELSE '' END,
    body = CASE j.channel WHEN 'email' THEN a.email_body ELSE a.sms END
FROM deliveries d JOIN approvals a ON a.id = d.approval_id
WHERE j.delivery_id = d.id;

ALTER TABLE delivery_jobs ALTER COLUMN body SET NOT NULL;
