package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// TestLiveTaskLinksTo checks that links_to on create, update and removal shows
// up as a task link, which the API documentation leaves open.
func TestLiveTaskLinksTo(t *testing.T) {
	teamID := liveTeamID(t)
	name := "tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	step := func(attrs string, want ...string) resource.TestStep {
		return resource.TestStep{Config: liveTaskLinkConfig(teamID, name, attrs), Check: checkLiveLinks(want...)}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			step("links_to = clickup_task.a.task_id", "clickup_task.a"),
			step("links_to = clickup_task.b.task_id", "clickup_task.b"),
			step(""),
		},
	})
}

// checkLiveLinks asserts that the task is linked to exactly the given tasks.
func checkLiveLinks(want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resources := s.RootModule().Resources
		decoded, err := clickupcommon.DecodeJSONResponse([]byte(resources["data.clickup_task.t"].Primary.Attributes["result"]))
		if err != nil {
			return err
		}
		task, ok := decoded.(map[string]any)
		if !ok {
			return fmt.Errorf("unexpected task response %T", decoded)
		}
		links := asList(task["linked_tasks"])
		if len(links) != len(want) {
			return fmt.Errorf("linked_tasks is %v (dependencies %v), want links to %v", links, task["dependencies"], want)
		}
		for i, address := range want {
			link, _ := links[i].(map[string]any)
			if id := resources[address].Primary.Attributes["task_id"]; link["link_id"] != id && link["task_id"] != id {
				return fmt.Errorf("linked_tasks is %v, want a link to %s", links, id)
			}
		}
		return nil
	}
}

func liveTaskLinkConfig(teamID, name, attrs string) string {
	return fmt.Sprintf(`
provider "clickup" {}

resource "clickup_space" "t" {
  team_id            = %[1]q
  name               = %[2]q
  multiple_assignees = true

  features = {
    checklists         = { enabled = true }
    custom_fields      = { enabled = true }
    dependency_warning = { enabled = true }
    due_dates = {
      enabled               = true
      remap_closed_due_date = false
      remap_due_dates       = false
      start_date            = true
    }
    portfolios         = { enabled = false }
    remap_dependencies = { enabled = true }
    tags               = { enabled = true }
    time_estimates     = { enabled = true }
    time_tracking      = { enabled = true }
  }
}

resource "clickup_folderless_list" "t" {
  space_id = clickup_space.t.space_id
  name     = "links"
}

resource "clickup_task" "a" {
  list_id = clickup_folderless_list.t.list_id
  name    = "a"
}

resource "clickup_task" "b" {
  list_id = clickup_folderless_list.t.list_id
  name    = "b"
}

resource "clickup_task" "t" {
  list_id = clickup_folderless_list.t.list_id
  name    = "t"
  %[3]s
}

data "clickup_task" "t" {
  task_id    = clickup_task.t.task_id
  depends_on = [clickup_task.t]
}
`, teamID, name, attrs)
}
