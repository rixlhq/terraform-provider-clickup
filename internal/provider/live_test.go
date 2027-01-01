// Live acceptance tests against the real ClickUp API. They are skipped unless
// TF_ACC=1 and CLICKUP_LIVE_TEST=1 are set, and then require CLICKUP_API_TOKEN
// and CLICKUP_TEST_TEAM_ID (a dedicated test workspace). The provider reads the
// token from the environment, so it never appears in a configuration or log.
//
// Everything these tests create lives under one uniquely named space, so
// deleting that space cleans up after an interrupted run.
package provider_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// liveTeamID skips the test unless live testing is enabled and returns the ID of
// the test workspace.
func liveTeamID(t *testing.T) string {
	t.Helper()
	if os.Getenv("TF_ACC") != "1" || os.Getenv("CLICKUP_LIVE_TEST") != "1" {
		t.Skip("set TF_ACC=1 and CLICKUP_LIVE_TEST=1 to run live ClickUp tests")
	}
	for _, name := range []string{"CLICKUP_API_TOKEN", "CLICKUP_TEST_TEAM_ID"} {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set for live ClickUp tests", name)
		}
	}
	return os.Getenv("CLICKUP_TEST_TEAM_ID")
}

// TestLiveWorkspaceDataSources reads workspace-level data without changing it.
func TestLiveWorkspaceDataSources(t *testing.T) {
	teamID := liveTeamID(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "clickup" {}

data "clickup_authorized_user" "test" {}
data "clickup_authorized_teams" "test" {}
data "clickup_spaces" "test" {
  team_id = %q
}
`, teamID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.clickup_authorized_user.test", "user.id"),
					resource.TestCheckResourceAttrSet("data.clickup_authorized_teams.test", "teams.0.id"),
					resource.TestCheckResourceAttrSet("data.clickup_spaces.test", "spaces.#"),
				),
			},
		},
	})
}

// TestLiveHierarchy creates a space, folder, list and task, updates the task,
// checks that importing it would not replace it, and destroys everything.
func TestLiveHierarchy(t *testing.T) {
	teamID := liveTeamID(t)
	name := "tf-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: liveHierarchyConfig(teamID, name, name+"-task", "created by the live acceptance suite"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_space.test", "name", name),
					resource.TestCheckResourceAttrSet("clickup_folder.test", "folder_id"),
					resource.TestCheckResourceAttrSet("clickup_list.test", "id"),
					resource.TestCheckResourceAttrSet("clickup_task.test", "task_id"),
					resource.TestCheckResourceAttr("data.clickup_space.test", "name", name),
					resource.TestCheckResourceAttr("data.clickup_folders.test", "folders.0.name", name+"-folder"),
					resource.TestCheckResourceAttr("data.clickup_lists.test", "lists.0.name", name+"-list"),
					resource.TestMatchResourceAttr("data.clickup_task.test", "result", regexp.MustCompile(regexp.QuoteMeta(name+"-task"))),
				),
			},
			{
				Config: liveHierarchyConfig(teamID, name, name+"-task-updated", "updated by the live acceptance suite"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("clickup_task.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_task.test", "name", name+"-task-updated"),
					resource.TestCheckResourceAttr("clickup_task.test", "description", "updated by the live acceptance suite"),
				),
			},
			{
				// Plans an import block for the task against a copy of the
				// state. Some attributes cannot be read back, so an in-place
				// update is acceptable; a replacement is not.
				ResourceName:    "clickup_task.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["clickup_task.test"]
					if !ok {
						return "", errors.New("clickup_task.test is not in state")
					}
					return rs.Primary.Attributes["task_id"], nil
				},
				ExpectNonEmptyPlan: true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{expectNoReplacement{address: "clickup_task.test"}},
				},
			},
		},
	})
}

// expectNoReplacement fails when the plan would destroy the resource.
type expectNoReplacement struct{ address string }

// CheckPlan implements plancheck.PlanCheck.
func (e expectNoReplacement) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		if change.Address != e.address {
			continue
		}
		if actions := change.Change.Actions; actions.Replace() || actions.Delete() {
			resp.Error = fmt.Errorf("%s: expected no replacement, got actions %v (replace paths: %v)", e.address, actions, change.Change.ReplacePaths)
		}
		return
	}
	resp.Error = fmt.Errorf("%s: not found in plan", e.address)
}

func liveHierarchyConfig(teamID, name, taskName, taskDescription string) string {
	return fmt.Sprintf(`
provider "clickup" {}

resource "clickup_space" "test" {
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

resource "clickup_folder" "test" {
  space_id = clickup_space.test.id
  name     = "%[2]s-folder"
}

resource "clickup_list" "test" {
  folder_id = clickup_folder.test.folder_id
  name      = "%[2]s-list"
}

resource "clickup_task" "test" {
  list_id     = clickup_list.test.id
  name        = %[3]q
  description = %[4]q
}

data "clickup_space" "test" {
  space_id = clickup_space.test.id
}

data "clickup_folders" "test" {
  space_id = clickup_folder.test.space_id
}

data "clickup_lists" "test" {
  folder_id = clickup_list.test.folder_id
}

data "clickup_task" "test" {
  task_id = clickup_task.test.task_id
}
`, teamID, name, taskName, taskDescription)
}
