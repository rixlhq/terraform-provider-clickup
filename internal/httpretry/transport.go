// Package httpretry provides the retrying http.RoundTripper shared by the
// ClickUp V2 and V3 clients.
package httpretry

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

const (
	defaultMaxRetries     = 3
	defaultMinWait        = 200 * time.Millisecond
	defaultMaxWait        = 10 * time.Second
	defaultAttemptTimeout = 30 * time.Second
)

// Policy configures retry counts, waits and the per-attempt timeout.
type Policy struct {
	MaxRetries     int
	MinWait        time.Duration
	MaxWait        time.Duration
	AttemptTimeout time.Duration
}

// DefaultPolicy returns the policy used by the provider.
func DefaultPolicy() Policy {
	return Policy{
		MaxRetries:     defaultMaxRetries,
		MinWait:        defaultMinWait,
		MaxWait:        defaultMaxWait,
		AttemptTimeout: defaultAttemptTimeout,
	}
}

// Transport retries failed requests. A 429 is retried for every method because
// the request was rejected. Gateway errors and network errors are retried only
// for idempotent methods, unless the connection was never established.
type Transport struct {
	Base   http.RoundTripper
	Policy Policy
	// Sleep waits for d or until ctx is done. Tests replace it.
	Sleep func(ctx context.Context, d time.Duration) error
}

// New wraps base (http.DefaultTransport when nil) with the default policy.
func New(base http.RoundTripper) *Transport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &Transport{Base: base, Policy: DefaultPolicy(), Sleep: sleep}
}

// RoundTrip implements http.RoundTripper. The response body is fully buffered so
// that the per-attempt timeout covers reading it but not the waits in between.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	body, err := readRequestBody(req)
	if err != nil {
		return nil, err
	}

	for attempt := 0; ; attempt++ {
		resp, err := t.attempt(req, body)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if attempt >= t.Policy.MaxRetries || !shouldRetry(req.Method, resp, err) {
			return resp, err
		}
		var header http.Header
		if resp != nil {
			header = resp.Header
		}
		if err := t.Sleep(ctx, t.backoff(attempt, header)); err != nil {
			return nil, err
		}
	}
}

// attempt sends one copy of req under the per-attempt timeout.
func (t *Transport) attempt(req *http.Request, body []byte) (*http.Response, error) {
	ctx := req.Context()
	if t.Policy.AttemptTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.Policy.AttemptTimeout)
		defer cancel()
	}

	clone := req.Clone(ctx)
	if body != nil {
		clone.Body = io.NopCloser(bytes.NewReader(body))
		clone.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }
		clone.ContentLength = int64(len(body))
	}

	resp, err := t.Base.RoundTrip(clone)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp, nil
}

// readRequestBody drains the request body so it can be replayed.
func readRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}
	defer func() { _ = req.Body.Close() }()
	return io.ReadAll(req.Body)
}

func shouldRetry(method string, resp *http.Response, err error) bool {
	if err != nil {
		return isIdempotent(method) || isDialError(err)
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return true
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return isIdempotent(method)
	default:
		return false
	}
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

// isDialError reports a failure to connect, in which case nothing was sent.
func isDialError(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && (opErr.Op == "dial" || opErr.Op == "proxyconnect")
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
