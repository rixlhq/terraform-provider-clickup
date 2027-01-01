package clickupclient_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/version"
)

func TestClientDefaultUserAgent(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.UserAgent()
	}))
	defer server.Close()

	if _, err := clickupclient.New("pk_token", server.URL, nil).Get(context.Background(), "/v2/user", nil); err != nil {
		t.Fatal(err)
	}
	if want := "terraform-provider-clickup/" + version.Version; got != want {
		t.Fatalf("User-Agent = %q, want %q", got, want)
	}
}
