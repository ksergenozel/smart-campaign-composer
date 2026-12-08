package delivery

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type mockOutcome uint8

const (
	mockSuccess mockOutcome = iota
	mockLostResponse
	mockTemporaryFailure
	mockRejected
	mockRateLimited
)

type ProviderError struct {
	Status     int
	Retryable  bool
	RetryAfter time.Duration
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("mock provider returned %d", e.Status)
}

type MockProvider struct {
	db       *sql.DB
	delay    time.Duration
	scenario func(Message) mockOutcome
}

func NewMockProvider(db *sql.DB) *MockProvider {
	return &MockProvider{db: db, delay: 600 * time.Millisecond}
}

// ConfigureScenario selects the mock behavior before starting the worker.
func (p *MockProvider) ConfigureScenario(name string) error {
	switch name {
	case "":
		p.scenario = nil
	case "retry-and-reject":
		p.scenario = func(message Message) mockOutcome {
			if message.Channel == "email" {
				return mockRejected
			}
			if message.Channel == "sms" && message.Attempt == 1 {
				return mockRateLimited
			}
			return mockSuccess
		}
	default:
		return fmt.Errorf("MOCK_DELIVERY_SCENARIO must be empty or retry-and-reject")
	}
	return nil
}

func (p *MockProvider) Send(ctx context.Context, message Message) error {
	accepted, err := p.Accepted(ctx, message.JobID)
	if err != nil {
		return &ProviderError{Status: 503, Retryable: true}
	}
	if accepted {
		return nil
	}
	if err := wait(ctx, p.delay); err != nil {
		return err
	}
	outcome := mockSuccess
	if p.scenario != nil {
		outcome = p.scenario(message)
	}
	switch outcome {
	case mockTemporaryFailure:
		return &ProviderError{Status: 503, Retryable: true}
	case mockRejected:
		return &ProviderError{Status: 400}
	case mockRateLimited:
		const retryAfter = 2 * time.Second
		// Save the provider's deadline even if the worker stops before recording the result.
		result, err := p.db.ExecContext(ctx, `
			UPDATE delivery_jobs
			SET next_attempt_at = GREATEST(next_attempt_at, clock_timestamp() + $3 * interval '1 microsecond')
			WHERE id = $1 AND status = 'processing' AND attempts = $2`,
			message.JobID, message.Attempt, retryAfter.Microseconds())
		if err != nil {
			return &ProviderError{Status: 503, Retryable: true}
		}
		if rows, err := result.RowsAffected(); err != nil || rows != 1 {
			return &ProviderError{Status: 503, Retryable: true}
		}
		return &ProviderError{Status: 429, Retryable: true, RetryAfter: retryAfter}
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO provider_receipts (job_id) VALUES ($1) ON CONFLICT DO NOTHING`, message.JobID); err != nil {
		return &ProviderError{Status: 503, Retryable: true}
	}
	if outcome == mockLostResponse {
		return context.DeadlineExceeded
	}
	return nil
}

func (p *MockProvider) Accepted(ctx context.Context, id int64) (bool, error) {
	var accepted bool
	err := p.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM provider_receipts WHERE job_id = $1)`, id).Scan(&accepted)
	return accepted, err
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
