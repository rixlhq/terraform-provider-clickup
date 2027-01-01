package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

// The single time entry endpoint wraps the entry in a "data" array and takes
// and returns tags as objects.
func TestAccTimeEntry_envelopeTagsAndDrift(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	entry := map[string]any{"id": "te1"}
	var sent map[string]any
	reply := func(w http.ResponseWriter, data any) {
		if err := json.NewEncoder(w).Encode(map[string]any{"data": data}); err != nil {
			t.Error(err)
		}
	}
	write := func(w http.ResponseWriter, r *http.Request) {
		sent = map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&sent)
		for _, key := range []string{"description", "start", "duration", "tags"} {
			if v, ok := sent[key]; ok {
				entry[key] = v
			}
		}
		reply(w, entry)
	}
	ts.Register(http.MethodPost, "/v2/team/9/time_entries", write)
	ts.Register(http.MethodPut, "/v2/team/9/time_entries/te1", write)
	ts.Register(http.MethodGet, "/v2/team/9/time_entries/te1", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, []any{entry})
	})
	ts.Register(http.MethodDelete, "/v2/team/9/time_entries/te1", func(http.ResponseWriter, *http.Request) {})

	config := func(tags string) string {
		return `provider "clickup" {
  base_url  = "` + ts.URL + `"
  api_token = "pk_test"
}
resource "clickup_time_entry" "t" {
  team_id     = "9"
  description = "work"
  start       = 1000
  duration    = 500
  ` + tags + `
}`
	}
	const addr = "clickup_time_entry.t"

	runSteps(t,
		resource.TestStep{Config: config(`tags = ["a"]`), Check: resource.TestCheckResourceAttr(addr, "tags.0", "a")},
		resource.TestStep{
			Config: config(`tags = ["b"]`),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "tags.0", "b"),
				checkJSON(&sent, `{"description":"work","duration":500,"end":1500,"start":1000,"tag_action":"replace","tags":[{"name":"b","tag_bg":"#000000","tag_fg":"#000000"}]}`),
			),
		},
		resource.TestStep{
			PreConfig:          func() { entry["description"] = "edited in ClickUp" },
			Config:             config(`tags = ["b"]`),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
		// With "add" or "remove", tags is a change rather than the full list.
		resource.TestStep{
			PreConfig: func() { entry["tags"] = []any{} },
			Config:    config("tags = [\"b\"]\n  tag_action = \"remove\""),
			Check:     resource.TestCheckResourceAttr(addr, "tags.0", "b"),
		},
	)
}

// checkJSON compares the JSON encoding of got with want.
func checkJSON(got *map[string]any, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		raw, err := json.Marshal(*got)
		if err != nil {
			return err
		}
		if string(raw) != want {
			return fmt.Errorf("sent %s, want %s", raw, want)
		}
		return nil
	}
}
