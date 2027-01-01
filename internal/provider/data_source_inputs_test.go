package provider_test

import (
	"net/http"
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
