package httpc

import (
	"context"
	"fmt"

	"webmirror/internal/atomicfile"
)

// DownloadTo fetches url and atomically writes its body to dstPath. The
// entire operation (GET + body copy) is retried as one unit so transient
// body-read errors (e.g. mid-stream timeouts, connection resets) are
// recovered. Non-retryable HTTP errors (4xx except 429) return immediately.
func (c *Client) DownloadTo(ctx context.Context, url, dstPath string) error {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			if err := sleep(ctx, backoff(attempt)); err != nil {
				return err
			}
		}
		retry, err := c.downloadOnce(ctx, url, dstPath)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !retry {
			return err
		}
		lastErr = err
	}
	return fmt.Errorf("after %d attempts: %w", c.maxRetries+1, lastErr)
}

func (c *Client) downloadOnce(ctx context.Context, url, dstPath string) (retry bool, err error) {
	resp, err := c.do(ctx, url)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		if isRetryableStatus(resp.StatusCode) {
			return true, fmt.Errorf("status %d", resp.StatusCode)
		}
		return false, fmt.Errorf("status %d", resp.StatusCode)
	}

	if err := atomicfile.Write(dstPath, resp.Body); err != nil {
		return true, err
	}
	return false, nil
}
