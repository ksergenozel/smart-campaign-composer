package delivery

import (
	"context"
	"time"
)

func MockSend(ctx context.Context, _ Message) error {
	timer := time.NewTimer(600 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
