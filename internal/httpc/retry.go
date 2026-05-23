package httpc

import (
	"context"
	"math/rand/v2"
	"net/http"
	"time"
)

// isRetryableStatus reports whether an HTTP status code is worth a retry:
// 429 (Too Many Requests) and any 5xx.
func isRetryableStatus(status int) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	return status >= 500 && status <= 599
}

// backoff returns the wait before attempt n (1-based): 500ms, 1s, 2s, 4s, ...
// capped at 10s, plus up to 250ms of jitter.
func backoff(attempt int) time.Duration {
	d := 500 * time.Millisecond << (attempt - 1)
	if d > 10*time.Second {
		d = 10 * time.Second
	}
	return d + time.Duration(rand.Int64N(int64(250*time.Millisecond)))
}

// sleep blocks for d or returns early if ctx is cancelled.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
