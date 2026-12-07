package delivery

import (
	"context"
	"database/sql"
	"time"
)

type mockOutcome uint8

const mockLostResponse mockOutcome = 1

type MockProvider struct {
	db       *sql.DB
	delay    time.Duration
	scenario func(Message) mockOutcome
}

func NewMockProvider(db *sql.DB) *MockProvider {
	return &MockProvider{db: db, delay: 600 * time.Millisecond}
}

func (p *MockProvider) Send(ctx context.Context, message Message) error {
	accepted, err := p.Accepted(ctx, message.JobID)
	if err != nil || accepted {
		return err
	}
	if err := wait(ctx, p.delay); err != nil {
		return err
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO provider_receipts (job_id) VALUES ($1) ON CONFLICT DO NOTHING`, message.JobID); err != nil {
		return err
	}
	if p.scenario != nil && p.scenario(message) == mockLostResponse {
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
