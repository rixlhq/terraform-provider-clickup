package httpretry_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-clickup/internal/httpretry"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(status int, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader("{}"))}
}

// newTransport returns a transport that records waits instead of sleeping.
func newTransport(base roundTripFunc, waits *[]time.Duration) *httpretry.Transport {
	tr := httpretry.New(base)
	tr.Sleep = func(ctx context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		return ctx.Err()
	}
	return tr
}

func do(t *testing.T, tr http.RoundTripper, method, body string) (int, error) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		// Hide the concrete type so net/http cannot set GetBody.
		reader = io.MultiReader(strings.NewReader(body))
	}
	req, err := http.NewRequestWithContext(t.Context(), method, "http://clickup.test/v2/x", reader)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

type failure struct {
	status int
	err    error
}

// sendWithOneFailure fails the first attempt and returns every body received.
func sendWithOneFailure(t *testing.T, method string, f failure) []string {
	t.Helper()
	var bodies []string
	var waits []time.Duration
	tr := newTransport(func(r *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		bodies = append(bodies, string(b))
		if len(bodies) > 1 {
			return response(http.StatusOK, nil), nil
		}
		if f.err != nil {
			return nil, f.err
		}
		return response(f.status, nil), nil
	}, &waits)
	_, _ = do(t, tr, method, `{"a":1}`)
	return bodies
}

func TestRetryByMethodAndFailure(t *testing.T) {
	failures := map[string]failure{
		"429": {status: 429}, "502": {status: 502}, "503": {status: 503}, "504": {status: 504},
		"dial": {err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}},
		"read": {err: &net.OpError{Op: "read", Net: "tcp", Err: errors.New("connection reset")}},
	}
	safeForAll := map[string]bool{"429": true, "dial": true}
	methods := map[string]bool{"GET": true, "PUT": true, "DELETE": true, "POST": false, "PATCH": false}

	for method, idempotent := range methods {
		for name, f := range failures {
			t.Run(method+"_"+name, func(t *testing.T) {
				want := []string{`{"a":1}`}
				if idempotent || safeForAll[name] {
					want = append(want, want[0])
				}
				if got := sendWithOneFailure(t, method, f); !slices.Equal(got, want) {
					t.Fatalf("bodies sent = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestPerAttemptTimeout(t *testing.T) {
	attempts := 0
	var waits []time.Duration
	tr := newTransport(func(r *http.Request) (*http.Response, error) {
		attempts++
		if attempts == 1 {
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
		return response(200, nil), nil
	}, &waits)
	tr.Policy.AttemptTimeout = time.Millisecond

	status, err := do(t, tr, http.MethodGet, "")
	if err != nil || status != 200 || attempts != 2 {
		t.Fatalf("status=%d attempts=%d err=%v", status, attempts, err)
	}
}

func TestCanceledContextStopsRetrying(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	attempts := 0
	tr := httpretry.New(roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts++
		cancel()
		return response(429, http.Header{"Retry-After": {"60"}}), nil
	}))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://clickup.test/", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, context.Canceled) || attempts != 1 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}
