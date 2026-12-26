package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

func TestAccCommentReply_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	text := "initial reply"
	resolved := false

	ts.Register("POST", "/v2/comment/c1/reply", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		if v, ok := payload["comment_text"].(string); ok {
			text = v
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"r1"}`))
	})
	ts.Register("GET", "/v2/comment/c1/reply", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		ct, res := text, resolved
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fmt.Appendf(nil, `{"comments":[{"id":"r1","comment_text":%q,"resolved":%t}]}`, ct, res))
	})
	ts.Register("PUT", "/v2/comment/r1", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		if v, ok := payload["comment_text"].(string); ok {
			text = v
		}
		if v, ok := payload["resolved"].(bool); ok {
			resolved = v
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/comment/r1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	base := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: base + `
resource "clickup_comment_reply" "test" {
  parent_comment_id = "c1"
  comment_text      = "initial reply"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_comment_reply.test", "comment_id", "r1"),
					resource.TestCheckResourceAttr("clickup_comment_reply.test", "comment_text", "initial reply"),
				),
			},
			{
				Config: base + `
resource "clickup_comment_reply" "test" {
  parent_comment_id = "c1"
  comment_text      = "edited reply"
  resolved          = true
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_comment_reply.test", "comment_id", "r1"),
					resource.TestCheckResourceAttr("clickup_comment_reply.test", "comment_text", "edited reply"),
					resource.TestCheckResourceAttr("clickup_comment_reply.test", "resolved", "true"),
				),
			},
		},
	})
}
