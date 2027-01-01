package provider_test

import (
	"net/http"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	webhookCreated = `{"id":"w1","webhook":{"id":"w1","secret":"s3cret","client_id":"cid","userid":7,` +
		`"health":{"status":"active","fail_count":0}}}`
	webhookListed = `{"webhooks":[{"id":"w1","endpoint":"https://x.example","events":["*"],"team_id":9}]}`
	webhookConfig = `
resource "clickup_webhook" "w" {
  team_id  = 9
  endpoint = "https://x.example"
  events   = ["*"]
}
`
)

// A failed follow-up read must not lose the ID of the webhook just created.
func TestAccWebhookCreateReadFailureKeepsID(t *testing.T) {
	for name, failure := range map[string]struct {
		status int
		body   string
		err    string
	}{
		"list fails":     {http.StatusBadRequest, `{"err":"boom"}`, "boom"},
		"not listed yet": {http.StatusOK, `{"webhooks":[]}`, "not found in list"},
	} {
		t.Run(name, func(t *testing.T) {
			var healthy atomic.Bool
			m := newRequestLog(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodPost:
					_, _ = w.Write([]byte(webhookCreated))
				case r.Method != http.MethodGet:
					_, _ = w.Write([]byte(`{}`))
				case healthy.Load():
					_, _ = w.Write([]byte(webhookListed))
				default:
					w.WriteHeader(failure.status)
					_, _ = w.Write([]byte(failure.body))
				}
			})

			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: m.config(webhookConfig), ExpectError: regexp.MustCompile(failure.err)},
					{PreConfig: func() { healthy.Store(true) }, Config: m.config("")},
				},
			})

			m.assertSeen(t, "DELETE /v2/webhook/w1")
		})
	}
}

// The create response carries the secret; a list without it must not wipe it.
func TestAccWebhookSecretPreserved(t *testing.T) {
	m := newRequestLog(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			_, _ = w.Write([]byte(webhookCreated))
		case http.MethodGet:
			_, _ = w.Write([]byte(webhookListed))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})

	check := resource.TestCheckResourceAttr("clickup_webhook.w", "secret", "s3cret")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: m.config(webhookConfig), Check: check},
			{RefreshState: true, Check: check},
		},
	})
}
