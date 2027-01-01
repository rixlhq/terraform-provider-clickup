package provider_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Responses rarely echo the request arguments; they must survive in state.
func TestAccDataSourceKeepsInputs(t *testing.T) {
	m := newRequestLog(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tasks":[],"folders":[],"comments":[],"members":[],"data":{"id":"e1"}}`))
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: m.config(`
data "clickup_tasks" "a" {
  list_id  = 456
  page     = 2
  statuses = ["open"]
}
data "clickup_folders" "a" {
  space_id = 7
  archived = true
}
data "clickup_list_comments" "a" {
  list_id = 456
}
data "clickup_task_members" "a" {
  task_id = "abc"
}
data "clickup_time_entry" "a" {
  team_id  = 9
  timer_id = "e1"
}
`),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.clickup_tasks.a", "list_id", "456"),
				resource.TestCheckResourceAttr("data.clickup_tasks.a", "page", "2"),
				resource.TestCheckResourceAttr("data.clickup_tasks.a", "statuses.0", "open"),
				resource.TestCheckResourceAttr("data.clickup_folders.a", "space_id", "7"),
				resource.TestCheckResourceAttr("data.clickup_folders.a", "archived", "true"),
				resource.TestCheckResourceAttr("data.clickup_list_comments.a", "list_id", "456"),
				resource.TestCheckResourceAttr("data.clickup_task_members.a", "task_id", "abc"),
				resource.TestCheckResourceAttr("data.clickup_time_entry.a", "team_id", "9"),
				resource.TestCheckResourceAttr("data.clickup_time_entry.a", "timer_id", "e1"),
			),
		}},
	})
}

// A mistyped ID must fail the plan instead of yielding silent nulls.
func TestAccDataSourceNotFoundIsError(t *testing.T) {
	m := newRequestLog(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"err":"nope"}`))
	})

	for name, tc := range map[string]struct{ config, want string }{
		"generic": {
			"data \"clickup_list\" \"a\" {\n list_id = \"456\"\n}",
			`(?s)clickup_list\b.*/v2/list/456`,
		},
		"raw": {
			"data \"clickup_task\" \"a\" {\n task_id = \"nope1\"\n}",
			`(?s)clickup_task\b.*/v2/task/nope1`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      m.config(tc.config),
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
