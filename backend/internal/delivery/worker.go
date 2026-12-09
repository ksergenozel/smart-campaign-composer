package delivery

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"
)

const channelConcurrency = 32

func (h *Handler) Run(ctx context.Context) {
	for wait(ctx, time.Second) == nil {
		dispatch, stop := context.WithCancel(ctx)
		var channels sync.WaitGroup
		for _, channel := range []string{"sms", "email"} {
			channels.Go(func() { h.dispatchChannel(dispatch, ctx, channel, stop) })
		}
		channels.Wait()
		stop()
		if ctx.Err() != nil {
			return
		}
		// No live call can still own a processing job during recovery.
		for h.Recover(ctx) != nil {
			if wait(ctx, time.Second) != nil {
				return
			}
		}
	}
}

func (h *Handler) dispatchChannel(dispatch, ctx context.Context, channel string, stop context.CancelFunc) {
	var calls sync.WaitGroup
	defer calls.Wait()
	slots := make(chan struct{}, channelConcurrency)
	var next time.Time
	var starts [100]time.Time
	cursor := 0
	for dispatch.Err() == nil {
		select {
		case slots <- struct{}{}:
		case <-dispatch.Done():
			return
		}
		message, err := h.nextJob(dispatch, channel == "sms", channel == "email")
		if errors.Is(err, sql.ErrNoRows) {
			<-slots
			if wait(dispatch, 20*time.Millisecond) != nil {
				return
			}
			continue
		}
		if err != nil {
			if dispatch.Err() == nil {
				h.logger.ErrorContext(ctx, "delivery job claim failed; recovering queue")
			}
			stop()
			return
		}
		state, err := h.acceptedStatus(dispatch, message)
		if err != nil {
			if dispatch.Err() == nil {
				h.logger.ErrorContext(ctx, "delivery receipt lookup failed; recovering queue")
			}
			stop()
			return
		}
		if state != "" {
			<-slots
			if !h.recordAttempt(ctx, message.JobID, state, 0) {
				stop()
				return
			}
			continue
		}
		// Smooth starts without accumulating credit; the ring enforces the sliding ceiling.
		ready := next
		if oldest := starts[cursor]; !oldest.IsZero() && oldest.Add(time.Second+time.Millisecond).After(ready) {
			ready = oldest.Add(time.Second + time.Millisecond)
		}
		if delay := time.Until(ready); delay > 0 && wait(dispatch, delay) != nil {
			return
		}
		attempt, err := h.reserveAttempt(dispatch, message.JobID)
		if errors.Is(err, sql.ErrNoRows) {
			<-slots
			continue // A channel cooldown may have begun since selection.
		}
		if err != nil {
			if dispatch.Err() == nil {
				h.logger.ErrorContext(ctx, "delivery attempt reservation failed; recovering queue")
			}
			stop()
			return
		}
		if attempt == 0 {
			<-slots
			continue
		}
		message.Attempt = attempt
		started := make(chan time.Time, 1)
		calls.Go(func() {
			defer func() { <-slots }()
			// Stop dispatch on shutdown, but give an already reserved call and its result time to finish.
			drain := context.WithoutCancel(ctx)
			callCtx, cancel := context.WithTimeout(drain, 5*time.Second)
			// The dispatcher cannot issue the next call until this goroutine reaches the call boundary.
			started <- time.Now()
			sendErr := h.send(callCtx, message)
			cancel()
			resultCtx, finish := context.WithTimeout(drain, 3*time.Second)
			defer finish()
			state, delay := attemptResult(attempt, sendErr)
			if state == "failed" && sendErr != nil {
				accepted, err := h.acceptedStatus(resultCtx, message)
				if err != nil {
					if ctx.Err() == nil {
						h.logger.ErrorContext(ctx, "final delivery receipt lookup failed; recovering queue")
					}
					stop()
					return
				}
				if accepted != "" {
					state = accepted
				}
			}
			if !h.recordAttempt(resultCtx, message.JobID, state, delay) {
				stop()
			}
		})
		at := <-started
		starts[cursor] = at
		cursor = (cursor + 1) % len(starts)
		next = at.Add(4 * time.Millisecond)
	}
}

func (h *Handler) recordAttempt(ctx context.Context, id int64, state string, delay time.Duration) bool {
	if err := h.finishAttempt(ctx, id, state, delay); err != nil {
		if ctx.Err() == nil {
			h.logger.ErrorContext(ctx, "delivery result write failed; recovering queue")
		}
		return false
	}
	return true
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
