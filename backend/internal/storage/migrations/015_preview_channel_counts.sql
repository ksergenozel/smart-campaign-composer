ALTER TABLE audience_previews
    ADD COLUMN sms_eligible_count integer CHECK (sms_eligible_count >= 0),
    ADD COLUMN email_eligible_count integer CHECK (email_eligible_count >= 0),
    ADD CHECK ((sms_eligible_count IS NULL) = (email_eligible_count IS NULL));
