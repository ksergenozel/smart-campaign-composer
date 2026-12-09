package delivery

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"time"
)

const workerLockKey int64 = 0x53434301

func tryWorkerLock(ctx context.Context, db *sql.DB) (*sql.Conn, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	var acquired bool
	err = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, workerLockKey).Scan(&acquired)
	if err != nil {
		// The server may have acquired the lock even if its reply was lost.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
	if err != nil || !acquired {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func releaseWorkerLock(conn *sql.Conn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	defer conn.Close()
	var unlocked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_advisory_unlock($1)`, workerLockKey).Scan(&unlocked); err != nil || !unlocked {
		// Closing an sql.Conn alone returns its session to the pool.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

func (h *Handler) runOwned(ctx context.Context, conn *sql.Conn) {
	defer releaseWorkerLock(conn)
	owned, stop := context.WithCancel(ctx)
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		for wait(owned, time.Second) == nil {
			// Do not cancel a PostgreSQL ping in flight just because shutdown began.
			ping, cancel := context.WithTimeout(context.WithoutCancel(owned), time.Second)
			err := conn.PingContext(ping)
			cancel()
			if err != nil {
				if owned.Err() == nil {
					h.logger.ErrorContext(ctx, "delivery worker lock connection lost")
				}
				stop()
				return
			}
		}
	}()
	defer func() { stop(); <-watchDone }()

	for owned.Err() == nil {
		if err := h.recoverJobs(owned); err != nil {
			if wait(owned, time.Second) != nil {
				return
			}
			continue
		}
		if wait(owned, time.Second) != nil {
			return
		}
		h.runDispatchers(owned)
	}
}
