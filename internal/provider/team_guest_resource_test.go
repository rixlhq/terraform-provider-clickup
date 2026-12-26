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

//nolint:funlen // acceptance test with mock handlers
func TestAccTeamGuest_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	canEditTags := false
	exists := true

	ts.Register("POST", "/v2/team/123/guest", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Deliberately place guest BEFORE another member with mixed case to verify case-insensitive email matching.
		_, _ = w.Write([]byte(`{
			"team": {
				"members": [
					{"user": {"id": 77, "email": "GUEST@example.com"}, "can_edit_tags": false},
					{"user": {"id": 88, "email": "other@example.com"}, "can_edit_tags": true}
				]
			}
		}`))
	})
	ts.Register("GET", "/v2/team/123/guest/77", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		ok, cet := exists, canEditTags
		mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, err := json.Marshal(map[string]any{
			"guest": map[string]any{
				"user": map[string]any{
					"id":    77,
					"email": "guest@example.com",
				},
				"can_edit_tags": cet,
			},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("PUT", "/v2/team/123/guest/77", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		if v, ok := payload["can_edit_tags"].(bool); ok {
			canEditTags = v
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/team/123/guest/77", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		exists = false
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})

	base := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
`, ts.URL)

	createCfg := base + `
resource "clickup_team_guest" "test" {
  team_id       = "123"
  email         = "guest@example.com"
  can_edit_tags = false
}
`
	updateCfg := base + `
resource "clickup_team_guest" "test" {
  team_id       = "123"
  email         = "guest@example.com"
  can_edit_tags = true
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_team_guest.test", "guest_id", "77"),
					resource.TestCheckResourceAttr("clickup_team_guest.test", "email", "guest@example.com"),
					resource.TestCheckResourceAttr("clickup_team_guest.test", "can_edit_tags", "false"),
				),
			},
			{
				ResourceName:                         "clickup_team_guest.test",
				ImportState:                          true,
				ImportStateId:                        "123:77",
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "guest_id",
			},
			{
				Config: updateCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_team_guest.test", "guest_id", "77"),
					resource.TestCheckResourceAttr("clickup_team_guest.test", "can_edit_tags", "true"),
				),
			},
			{
				PreConfig: func() {
					mu.Lock()
					exists = false
					mu.Unlock()
				},
				Config:             updateCfg,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
