package delivery

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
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
	db            *sql.DB
	delay         time.Duration
	variableDelay bool
	scenario      func(Message) mockOutcome
	random        bool
	lowFailures   bool
}

func NewMockProvider(db *sql.DB) *MockProvider {
	return &MockProvider{db: db, variableDelay: true}
}

// ConfigureScenario selects the mock behavior before starting the worker.
func (p *MockProvider) ConfigureScenario(name string) error {
	switch name {
	case "", "none", "random":
		p.random, p.lowFailures, p.scenario = name == "random", name == "", nil
	case "retry-and-reject":
		p.random, p.lowFailures = false, false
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
		return fmt.Errorf("MOCK_DELIVERY_SCENARIO must be empty, none, retry-and-reject, or random")
	}
	return nil
}

func (p *MockProvider) Send(ctx context.Context, message Message) error {
	accepted, err := p.Status(ctx, message.JobID)
	if err != nil {
		return &ProviderError{Status: 503, Retryable: true}
	}
	if accepted {
		return nil
	}
	delay, outcome := p.result(message)
	if err := wait(ctx, delay); err != nil {
		return err
	}
	if p.scenario != nil {
		outcome = p.scenario(message)
	}
	switch outcome {
	case mockTemporaryFailure:
		return &ProviderError{Status: 503, Retryable: true}
	case mockRejected:
		return &ProviderError{Status: 400}
	case mockRateLimited:
		return &ProviderError{Status: 429, Retryable: true, RetryAfter: 2 * time.Second}
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO mock_provider_acceptances (job_id) VALUES ($1) ON CONFLICT DO NOTHING`, message.JobID); err != nil {
		return &ProviderError{Status: 503, Retryable: true}
	}
	if outcome == mockLostResponse {
		return context.DeadlineExceeded
	}
	return nil
}

func (p *MockProvider) result(message Message) (time.Duration, mockOutcome) {
	if p.random {
		return randomMockResult(message)
	}
	if !p.variableDelay {
		return p.delay, mockSuccess
	}
	hash := mockHash(message)
	outcome := mockSuccess
	if p.lowFailures {
		outcome = simulatedOutcome(hash, defaultTemporaryPercent, defaultRateLimitPercent)
	}
	return time.Duration(50+binary.LittleEndian.Uint32(hash[4:8])%251) * time.Millisecond, outcome
}

// Base the simulated result on the persisted job and attempt, not call order.
func mockHash(message Message) [sha256.Size]byte {
	var key [16]byte
	binary.LittleEndian.PutUint64(key[:8], uint64(message.JobID))
	binary.LittleEndian.PutUint64(key[8:], uint64(message.Attempt))
	return sha256.Sum256(key[:])
}

const (
	defaultTemporaryPercent = 3
	defaultRateLimitPercent = 1
	randomTemporaryPercent  = 5
	randomRateLimitPercent  = 5
)

func randomMockResult(message Message) (time.Duration, mockOutcome) {
	hash := mockHash(message)
	delay := time.Duration(200+binary.LittleEndian.Uint32(hash[4:8])%701) * time.Millisecond
	return delay, simulatedOutcome(hash, randomTemporaryPercent, randomRateLimitPercent)
}

func simulatedOutcome(hash [sha256.Size]byte, temporary, limited uint32) mockOutcome {
	slot := binary.LittleEndian.Uint32(hash[:4]) % 100
	switch {
	case slot < temporary:
		return mockTemporaryFailure
	case slot < temporary+limited:
		return mockRateLimited
	default:
		return mockSuccess
	}
}

func (p *MockProvider) Status(ctx context.Context, id int64) (bool, error) {
	var accepted bool
	err := p.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mock_provider_acceptances WHERE job_id = $1)`, id).Scan(&accepted)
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
