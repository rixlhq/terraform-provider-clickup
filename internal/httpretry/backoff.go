package httpretry

import (
	"net/http"
	"strconv"
	"time"
)

// backoff computes the wait before the next attempt, respecting Retry-After and
// X-Ratelimit-Reset headers.
func (t *Transport) backoff(attempt int, headers http.Header) time.Duration {
	if retryAfter := headers.Get("Retry-After"); retryAfter != "" {
		if secs, err := strconv.Atoi(retryAfter); err == nil && secs > 0 {
			return min(time.Duration(secs)*time.Second, t.Policy.MaxWait)
		}
	}
	if resetVal := headers.Get("X-Ratelimit-Reset"); resetVal != "" {
		if epoch, err := strconv.ParseInt(resetVal, 10, 64); err == nil {
			if wait := time.Until(time.Unix(epoch, 0)); wait > 0 && wait <= t.Policy.MaxWait {
				return wait
			}
		}
	}
	return min(t.Policy.MinWait*(1<<attempt), t.Policy.MaxWait)
}
