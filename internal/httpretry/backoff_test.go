package httpretry_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"
)

// waitsFor returns the waits taken while the server keeps answering status.
func waitsFor(t *testing.T, status int, header http.Header, jitter time.Duration) []time.Duration {
	t.Helper()
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	var waits []time.Duration
	tr := newTransport(func(*http.Request) (*http.Response, error) {
		return response(status, header), nil
	}, &waits)
	tr.Now = func() time.Time { return now }
	tr.Jitter = func(time.Duration) time.Duration { return jitter }
	got, err := do(t, tr, http.MethodGet, "")
	if err != nil || got != status {
		t.Fatalf("status=%d err=%v", got, err)
	}
	return waits
}

func TestRateLimitWaits(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	unix := func(d time.Duration) string { return strconv.FormatInt(now.Add(d).Unix(), 10) }
	tests := map[string]struct {
		header http.Header
		want   time.Duration
	}{
		"reset":              {http.Header{"X-Ratelimit-Reset": {unix(42 * time.Second)}}, 42 * time.Second},
		"reset capped":       {http.Header{"X-Ratelimit-Reset": {unix(time.Hour)}}, 65 * time.Second},
		"retry-after":        {http.Header{"Retry-After": {"30"}}, 30 * time.Second},
		"retry-after date":   {http.Header{"Retry-After": {now.Add(25 * time.Second).Format(http.TimeFormat)}}, 25 * time.Second},
		"retry-after capped": {http.Header{"Retry-After": {"600"}}, 65 * time.Second},
		"retry-after preferred": {http.Header{
			"Retry-After": {"5"}, "X-Ratelimit-Reset": {unix(50 * time.Second)},
		}, 5 * time.Second},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			waits := waitsFor(t, http.StatusTooManyRequests, tc.header, time.Millisecond)
			if len(waits) != 10 || waits[0] != tc.want+time.Millisecond {
				t.Fatalf("waits = %v, want 10 starting at %v plus jitter", waits, tc.want)
			}
		})
	}
}

func TestRateLimitWithoutHeadersOutlastsTheWindow(t *testing.T) {
	var total time.Duration
	for _, w := range waitsFor(t, http.StatusTooManyRequests, http.Header{}, 0) {
		total += w
	}
	if total < time.Minute {
		t.Fatalf("total wait %v does not cover a one minute window", total)
	}
}

func TestTransientWaitsStayShort(t *testing.T) {
	got := waitsFor(t, http.StatusServiceUnavailable, http.Header{"X-Ratelimit-Reset": {"99999999999"}}, time.Second)
	want := []time.Duration{200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond}
	if !slices.Equal(got, want) {
		t.Fatalf("waits = %v, want %v", got, want)
	}
}
