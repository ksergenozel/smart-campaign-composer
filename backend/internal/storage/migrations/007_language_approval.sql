ALTER TABLE approvals
    ADD COLUMN localized_content jsonb,
    ALTER COLUMN sms DROP NOT NULL,
    ALTER COLUMN email_subject DROP NOT NULL,
    ALTER COLUMN email_body DROP NOT NULL;
