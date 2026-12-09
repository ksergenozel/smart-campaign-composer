package delivery

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func (h *Handler) Run(ctx context.Context) {
	// A full quiet window prevents a new worker from overlapping the old rate window.
	if wait(ctx, time.Second) != nil {
		return
	}
	var smsAfter, emailAfter time.Time
	recovering := false
	for ctx.Err() == nil {
		if recovering {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			if err := h.Recover(ctx); err != nil {
				continue
			}
			recovering = false
		}
		now := time.Now()
		smsReady, emailReady := !now.Before(smsAfter), !now.Before(emailAfter)
		message, err := h.nextJob(ctx, smsReady, emailReady)
		if errors.Is(err, sql.ErrNoRows) {
			pause := 100 * time.Millisecond
			if !smsReady {
				pause = min(pause, time.Until(smsAfter))
			}
			if !emailReady {
				pause = min(pause, time.Until(emailAfter))
			}
			if wait(ctx, pause) != nil {
				return
			}
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			h.logger.ErrorContext(ctx, "delivery job claim failed; recovering queue")
			recovering = true
			continue
		}

		state, err := h.acceptedStatus(ctx, message)
		if err != nil {
			if ctx.Err() == nil {
				h.logger.ErrorContext(ctx, "delivery receipt lookup failed; recovering queue")
			}
			recovering = true
			continue
		}
		var delay time.Duration
		if state == "" {
			attempt, err := h.reserveAttempt(ctx, message.JobID)
			if err != nil {
				if ctx.Err() == nil {
					h.logger.ErrorContext(ctx, "delivery attempt reservation failed; recovering queue")
				}
				recovering = true
				continue
			}
			if attempt == 0 {
				continue
			}
			message.Attempt = attempt
			callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			sendErr := h.send(callCtx, message)
			cancel()
			// Pace from completion so actual call starts are always at least 10 ms apart.
			next := time.Now().Add(10 * time.Millisecond)
			if message.Channel == "sms" {
				smsAfter = next
			} else {
				emailAfter = next
			}
			if ctx.Err() != nil {
				return
			}
			state, delay = attemptResult(attempt, sendErr)
			if state == "failed" && sendErr != nil {
				accepted, err := h.acceptedStatus(ctx, message)
				if err != nil {
					if ctx.Err() == nil {
						h.logger.ErrorContext(ctx, "final delivery receipt lookup failed; recovering queue")
					}
					recovering = true
					continue
				}
				if accepted != "" {
					state = accepted
				}
			}
		}
		if err := h.finishAttempt(ctx, message.JobID, state, delay); err != nil {
			if ctx.Err() != nil {
				return
			}
			h.logger.ErrorContext(ctx, "delivery result write failed; recovering queue")
			recovering = true
		}
	}
}

func attemptResult(attempt int, err error) (string, time.Duration) {
	if err == nil {
		return "sent", 0
	}
	var providerErr *ProviderError
	var retryAfter time.Duration
	retryable := errors.Is(err, context.DeadlineExceeded)
	if errors.As(err, &providerErr) {
		retryable = providerErr.Retryable
		retryAfter = providerErr.RetryAfter
	}
	if retryable && attempt < 3 {
		return "queued", max(time.Duration(attempt)*time.Second, retryAfter)
	}
	return "failed", 0
}
