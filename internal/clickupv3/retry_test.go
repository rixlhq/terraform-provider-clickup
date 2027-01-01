package clickupv3_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
	"github.com/rixlhq/terraform-provider-clickup/internal/httpretry"
	"github.com/rixlhq/terraform-provider-clickup/internal/version"
)

func fastPolicy() httpretry.Policy {
	return httpretry.Policy{
		MaxRetries: 2, MinWait: time.Millisecond, MaxWait: time.Millisecond,
		RateLimitRetries: 2, RateLimitMaxWait: time.Millisecond,
		AttemptTimeout: time.Second,
	}
}

// requestsUntilGiveUp returns the bodies received by a server answering status.
func requestsUntilGiveUp(t *testing.T, status int, call func(*clickupv3.Client)) []string {
	t.Helper()
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if got, want := r.UserAgent(), "terraform-provider-clickup/"+version.Version; got != want {
			t.Errorf("User-Agent = %q, want %q", got, want)
		}
		bodies = append(bodies, string(b))
		w.WriteHeader(status)
	}))
	defer srv.Close()

	client, err := clickupv3.New("pk_test", srv.URL, clickupv3.WithRetryPolicy(fastPolicy()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	call(client)
	return bodies
}

func TestRetryPolicy(t *testing.T) {
	create := func(c *clickupv3.Client) {
		_, _ = c.CreateChatChannel(t.Context(), &clickupv3.ChatCreateChatChannel{Name: "general"},
			clickupv3.CreateChatChannelParams{WorkspaceID: 123})
	}
	get := func(c *clickupv3.Client) {
		_, _ = c.GetChatChannel(t.Context(), clickupv3.GetChatChannelParams{WorkspaceID: 123, ChannelID: "ch"})
	}

	if got := requestsUntilGiveUp(t, http.StatusGatewayTimeout, create); len(got) != 1 {
		t.Errorf("POST on 504: %d attempts, want 1", len(got))
	}
	if got := requestsUntilGiveUp(t, http.StatusServiceUnavailable, get); len(got) != 3 {
		t.Errorf("GET on 503: %d attempts, want 3", len(got))
	}
	got := requestsUntilGiveUp(t, http.StatusTooManyRequests, create)
	if len(got) != 3 || !strings.Contains(got[0], "general") || got[2] != got[0] {
		t.Errorf("POST on 429: bodies = %q, want the same body 3 times", got)
	}
}
