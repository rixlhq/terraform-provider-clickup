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
func TestAccTeamUser_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	role := int64(3)
	displayName := "Alice"
	exists := true
	var gotPutBodies []map[string]any

	ts.Register("POST", "/v2/team/123/user", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Deliberately place alice BEFORE another member with mixed case to verify case-insensitive email matching.
		_, _ = w.Write([]byte(`{
			"team": {
				"members": [
					{"user": {"id": 42, "email": "ALICE@example.com", "username": "Alice", "role": 3}},
					{"user": {"id": 99, "email": "other@example.com", "username": "Other", "role": 2}}
				]
			}
		}`))
	})
	ts.Register("GET", "/v2/team/123/user/42", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		ok, r, u := exists, role, displayName
		mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body := fmt.Appendf(nil, `{"member":{"user":{"id":42,"email":"alice@example.com","username":%q,"role":%d}}}`, u, r)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("PUT", "/v2/team/123/user/42", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		gotPutBodies = append(gotPutBodies, payload)
		if admin, ok := payload["admin"].(bool); ok {
			if admin {
				role = 2
			} else {
				role = 3
			}
		}
		if u, ok := payload["username"].(string); ok {
			displayName = u
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/team/123/user/42", func(w http.ResponseWriter, _ *http.Request) {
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
resource "clickup_team_user" "test" {
  team_id = "123"
  email   = "alice@example.com"
  admin   = false
}
`
	updateNoUsernameCfg := base + `
resource "clickup_team_user" "test" {
  team_id = "123"
  email   = "alice@example.com"
  admin   = true
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_team_user.test", "user_id", "42"),
					resource.TestCheckResourceAttr("clickup_team_user.test", "email", "alice@example.com"),
					resource.TestCheckResourceAttr("clickup_team_user.test", "username", "Alice"),
					resource.TestCheckResourceAttr("clickup_team_user.test", "admin", "false"),
				),
			},
			{
				ResourceName:                         "clickup_team_user.test",
				ImportState:                          true,
				ImportStateId:                        "123:42",
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "user_id",
			},
			{
				Config: updateNoUsernameCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_team_user.test", "user_id", "42"),
					resource.TestCheckResourceAttr("clickup_team_user.test", "admin", "true"),
				),
			},
			{
				PreConfig: func() {
					mu.Lock()
					exists = false
					mu.Unlock()
				},
				Config:             updateNoUsernameCfg,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	if len(gotPutBodies) == 0 {
		t.Fatal("expected PUT /v2/team/123/user/42 to be called")
	}
}

func TestAccTeamUser_updateOmitsEmptyUsername(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	role := int64(3)
	var gotPut map[string]any

	ts.Register("POST", "/v2/team/123/user", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"team":{"members":[{"user":{"id":55,"email":"new@example.com","username":"","role":3}}]}}`))
	})
	ts.Register("GET", "/v2/team/123/user/55", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		r := role
		mu.Unlock()
		body := fmt.Appendf(nil, `{"member":{"user":{"id":55,"email":"new@example.com","username":"","role":%d}}}`, r)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("PUT", "/v2/team/123/user/55", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		gotPut = payload
		role = 2
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/team/123/user/55", func(w http.ResponseWriter, _ *http.Request) {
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
resource "clickup_team_user" "test" {
  team_id = "123"
  email   = "new@example.com"
  admin   = false
}`,
			},
			{
				Config: base + `
resource "clickup_team_user" "test" {
  team_id = "123"
  email   = "new@example.com"
  admin   = true
}`,
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	if gotPut == nil {
		t.Fatal("expected PUT /v2/team/123/user/55 to be called")
	}
	if _, hasUsername := gotPut["username"]; hasUsername {
		t.Fatalf("expected username to be omitted from PUT body, got %v", gotPut)
	}
}
