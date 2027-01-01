package httpretry

import (
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

const (
	maxJitter = time.Second
	// jitterFraction keeps jitter small relative to short test policies.
	jitterFraction = 10
	maxShift       = 30
)

// rateLimitWait is the wait before repeating a rejected (429) request: until
// Retry-After or X-Ratelimit-Reset, plus jitter so that parallel requests do not
// all return at once.
func (t *Transport) rateLimitWait(attempt int, headers http.Header) time.Duration {
	wait, ok := t.retryAfter(headers)
	if !ok {
		wait, ok = t.untilReset(headers)
	}
	if !ok {
		wait = exponential(t.Policy.MinWait, attempt)
	}
	limit := t.Policy.RateLimitMaxWait
	return min(wait, limit) + t.Jitter(min(maxJitter, limit/jitterFraction))
}

// transientWait is the short exponential backoff for gateway and network errors.
func (t *Transport) transientWait(attempt int, headers http.Header) time.Duration {
	if wait, ok := t.retryAfter(headers); ok {
		return min(wait, t.Policy.MaxWait)
	}
	return min(exponential(t.Policy.MinWait, attempt), t.Policy.MaxWait)
}

// retryAfter parses Retry-After, given either in seconds or as an HTTP date.
func (t *Transport) retryAfter(headers http.Header) (time.Duration, bool) {
	value := headers.Get("Retry-After")
	if secs, err := strconv.ParseInt(value, 10, 32); err == nil {
		return time.Duration(secs) * time.Second, secs > 0
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	wait := date.Sub(t.Now())
	return wait, wait > 0
}

// untilReset parses X-Ratelimit-Reset, a unix time in seconds.
func (t *Transport) untilReset(headers http.Header) (time.Duration, bool) {
	epoch, err := strconv.ParseInt(headers.Get("X-Ratelimit-Reset"), 10, 64)
	if err != nil {
		return 0, false
	}
	wait := time.Unix(epoch, 0).Sub(t.Now())
	return wait, wait > 0
}

func exponential(base time.Duration, attempt int) time.Duration {
	return base << min(attempt, maxShift)
}

func randomJitter(limit time.Duration) time.Duration {
	if limit <= 0 {
		return 0
	}
	return rand.N(limit)
}
