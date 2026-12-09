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
	for ctx.Err() == nil {
		now := time.Now().UnixNano()
		h.smsHeartbeat.Store(now)
		h.emailHeartbeat.Store(now)
		acquire, cancel := context.WithTimeout(ctx, time.Second)
		conn, _ := tryWorkerLock(acquire, h.db)
		cancel()
		if conn != nil {
			h.runOwned(ctx, conn)
		}
		if wait(ctx, time.Second) != nil {
			return
		}
	}
}

func (h *Handler) runDispatchers(ctx context.Context) {
	dispatch, stop := context.WithCancel(ctx)
	defer stop()
	var channels sync.WaitGroup
	for _, channel := range []string{"sms", "email"} {
		channels.Go(func() { h.dispatchChannel(dispatch, ctx, channel, stop) })
	}
	channels.Wait()
}

func (h *Handler) dispatchChannel(dispatch, ctx context.Context, channel string, stop context.CancelFunc) {
	heartbeat := &h.smsHeartbeat
	if channel == "email" {
		heartbeat = &h.emailHeartbeat
	}
	var calls sync.WaitGroup
	var admission sync.Mutex
	defer calls.Wait()
	slots := make(chan struct{}, channelConcurrency)
	var next time.Time
	var starts [100]time.Time
	cursor := 0
	for dispatch.Err() == nil {
		heartbeat.Store(time.Now().UnixNano())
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
			if !h.recordAttempt(ctx, message.JobID, state, 0, "queued", message.Attempt) {
				stop()
				return
			}
			continue
		}
		if message.Attempt > 0 {
			accepted, err := h.providerStatus(dispatch, message.JobID)
			if err != nil {
				<-slots
				if wait(dispatch, time.Second) != nil {
					return
				}
				continue
			}
			if accepted {
				<-slots
				if !h.recordAttempt(ctx, message.JobID, "sent", 0, "queued", message.Attempt) {
					stop()
					return
				}
				continue
			}
		}
		// Smooth starts without accumulating credit; the ring enforces the sliding ceiling.
		ready := next
		if oldest := starts[cursor]; !oldest.IsZero() && oldest.Add(time.Second+time.Millisecond).After(ready) {
			ready = oldest.Add(time.Second + time.Millisecond)
		}
		if delay := time.Until(ready); delay > 0 && wait(dispatch, delay) != nil {
			return
		}
		admission.Lock()
		attempt, err := h.reserveAttempt(dispatch, message.JobID)
		if err != nil || attempt == 0 {
			admission.Unlock()
		}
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
			sendErr := h.provider.Send(callCtx, message)
			cancel()
			resultCtx, finish := context.WithTimeout(drain, 3*time.Second)
			defer finish()
			state, delay := attemptResult(attempt, sendErr)
			var providerErr *ProviderError
			if errors.As(sendErr, &providerErr) && providerErr.Status == 429 && providerErr.RetryAfter > 0 {
				admission.Lock()
				saved := h.persistCooldown(resultCtx, ctx, message.JobID, providerErr.RetryAfter, attempt)
				admission.Unlock()
				if !saved {
					return
				}
			}
			if state == "failed" && sendErr != nil && providerErr == nil {
				accepted, err := h.providerStatus(resultCtx, message.JobID)
				if accepted {
					state = "sent"
				} else if err != nil {
					state = "uncertain"
				}
			}
			if !h.recordAttempt(resultCtx, message.JobID, state, delay, "processing", attempt) {
				stop()
			}
		})
		at := <-started
		admission.Unlock()
		starts[cursor] = at
		cursor = (cursor + 1) % len(starts)
		next = at.Add(4 * time.Millisecond)
	}
}

// Keep this channel closed while persisting the provider deadline. Other channels do not share the lock.
func (h *Handler) persistCooldown(resultCtx, workerCtx context.Context, id int64, period time.Duration, attempt int) bool {
	if h.saveRateLimit(resultCtx, id, period, attempt) == nil {
		return true
	}
	h.logger.ErrorContext(workerCtx, "delivery cooldown write failed", "job_id", id)
	for wait(workerCtx, time.Second) == nil {
		retryCtx, cancel := context.WithTimeout(workerCtx, 3*time.Second)
		err := h.saveRateLimit(retryCtx, id, period, attempt)
		cancel()
		if err == nil {
			return true
		}
	}
	return false
}

func (h *Handler) recordAttempt(ctx context.Context, id int64, state string, delay time.Duration, expectedStatus string, attempt int) bool {
	if err := h.finishAttempt(ctx, id, state, delay, expectedStatus, attempt); err != nil {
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
