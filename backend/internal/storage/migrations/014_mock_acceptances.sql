CREATE TABLE mock_provider_acceptances (
    job_id bigint PRIMARY KEY
);

INSERT INTO mock_provider_acceptances (job_id)
SELECT job_id FROM provider_receipts;
