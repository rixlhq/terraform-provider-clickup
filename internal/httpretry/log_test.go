package httpretry_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
	"github.com/rixlhq/terraform-provider-clickup/internal/httpretry"
)

func TestBothClientsLogCallsWithoutSecrets(t *testing.T) {
	const token = "pk_super_secret_token"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"secret":"response-secret"}`))
	}))
	defer srv.Close()

	var out bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &out)

	v2 := clickupclient.New(token, srv.URL, nil)
	v2.SetRetryPolicy(1, time.Millisecond, time.Millisecond)
	_, _ = v2.Post(ctx, "/v2/team/1/webhook", []byte(`{"secret":"request-secret"}`))

	v3, err := clickupv3.New(token, srv.URL, clickupv3.WithRetryPolicy(httpretry.Policy{}))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = v3.GetChatChannel(ctx, clickupv3.GetChatChannelParams{WorkspaceID: 123, ChannelID: "ch"})

	logs := out.String()
	for _, secret := range []string{token, "request-secret", "response-secret"} {
		if strings.Contains(logs, secret) {
			t.Errorf("log output contains %q:\n%s", secret, logs)
		}
	}

	entries, err := tflogtest.MultilineJSONDecode(&out)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(entries))
	for _, e := range entries {
		got = append(got, e["@message"].(string)+" "+e["method"].(string)+" "+e["path"].(string))
		for _, key := range []string{"attempt", "status"} {
			if _, ok := e[key]; !ok {
				t.Errorf("entry lacks %q: %v", key, e)
			}
		}
	}
	want := []string{
		"ClickUp API request POST /v2/team/1/webhook",
		"Retrying ClickUp API request POST /v2/team/1/webhook",
		"ClickUp API request POST /v2/team/1/webhook",
		"ClickUp API request GET /api/v3/workspaces/123/chat/channels/ch",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("log entries:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
