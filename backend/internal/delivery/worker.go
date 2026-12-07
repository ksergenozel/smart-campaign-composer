package delivery

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
)

func (h *Handler) Run(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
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
		message, err := h.claim(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Print("delivery job claim failed; recovering queue")
			recovering = true
			continue
		}

		state, err := h.acceptedStatus(ctx, message)
		if err != nil {
			if ctx.Err() == nil {
				log.Print("delivery receipt lookup failed; recovering queue")
			}
			recovering = true
			continue
		}
		if state == "" {
			state = "sent"
			if err := h.send(ctx, message); err != nil {
				state = "failed"
			}
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := h.db.ExecContext(ctx, `UPDATE delivery_jobs SET status = $2 WHERE id = $1`, message.JobID, state); err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Print("delivery result write failed; recovering queue")
			recovering = true
		}
	}
}
