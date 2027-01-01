package provider_test

import (
	"maps"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccTaskUpdate_linksTo(t *testing.T) {
	m := newTaskMock(t)
	const empty = `PUT /v2/task/abc {"name":"n"}`
	retried := resource.TestStep{
		PreConfig:   func() { m.reset(); m.fail = "DELETE /v2/task/abc/link/t%2F3" },
		Config:      taskConfig(m, `links_to = "t4"`),
		ExpectError: regexp.MustCompile(`unlink task t/3`),
	}
	runSteps(t,
		m.step(taskConfig(m, `links_to = "t2"`), `POST /v2/list/1/task {"links_to":"t2","name":"n"}`),
		m.step(taskConfig(m, `links_to = "t/3"`), empty, `POST /v2/task/abc/link/t%2F3 {}`, `DELETE /v2/task/abc/link/t2 {}`),
		retried,
		// The link added by the failed apply is not added again.
		m.step(taskConfig(m, `links_to = "t4"`), empty, `DELETE /v2/task/abc/link/t%2F3 {}`),
		m.step(taskConfig(m, ``), empty, `DELETE /v2/task/abc/link/t4 {}`),
		m.step(taskConfig(m, `links_to = "t2"`), empty, `POST /v2/task/abc/link/t2 {}`),
		// A link already removed in ClickUp is not removed again.
		resource.TestStep{
			PreConfig: func() { m.reset(); m.obj["linked_tasks"] = []any{} },
			Config:    taskConfig(m, ``),
			Check:     m.wrote(empty),
		},
	)
}

// A link that was never configured is not touched by other updates.
func TestAccTaskUpdate_unmanagedLink(t *testing.T) {
	m := newTaskMock(t)
	runSteps(t,
		m.step(taskConfig(m, ``), `POST /v2/list/1/task {"name":"n"}`),
		resource.TestStep{
			PreConfig: func() { m.reset(); m.taskLink(http.MethodPost, "t2") },
			Config:    taskConfig(m, `description = "d"`),
			Check:     m.wrote(`PUT /v2/task/abc {"description":"d","name":"n"}`),
		},
	)
}

func TestAccTimeEntry_assignee(t *testing.T) {
	m := newUpdMock(t, func(m *updMock, method, _ string, body map[string]any) {
		if method == http.MethodGet || method == http.MethodDelete {
			return
		}
		entry, ok := m.obj["data"].(map[string]any)
		if !ok || method == http.MethodPost {
			entry = map[string]any{"id": "te1", "user": map[string]any{"id": 7}}
			m.obj["data"] = entry
		}
		for k, v := range body {
			if k == attrAssignee {
				entry["user"] = map[string]any{"id": v}
				continue
			}
			entry[k] = v
		}
	})
	const addr = "clickup_time_entry.t"
	step := func(attrs string, action plancheck.ResourceActionType, assignee string) resource.TestStep {
		return resource.TestStep{
			Config: m.config("resource \"clickup_time_entry\" \"t\" {\n team_id = \"9\"\n start = 1000\n" + attrs + "\n}"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, action)},
			},
			Check: resource.TestCheckResourceAttr(addr, attrAssignee, assignee),
		}
	}
	runSteps(t,
		step("duration = 500", plancheck.ResourceActionCreate, "7"),
		step("duration = 500\n assignee = 7", plancheck.ResourceActionNoop, "7"),
		step("duration = 500\n assignee = 8", plancheck.ResourceActionReplace, "8"),
		step("duration = 600\n assignee = 8", plancheck.ResourceActionUpdate, "8"),
		step("duration = 700", plancheck.ResourceActionUpdate, "8"),
	)
}

func TestAccGoalUpdate_multipleOwnersRejected(t *testing.T) {
	goal := map[string]any{}
	m := newUpdMock(t, func(m *updMock, method, _ string, body map[string]any) {
		if method == http.MethodPost {
			clear(goal)
			maps.Copy(goal, body)
			goal["id"], goal["team_id"], goal["owners"] = "g1", "9", objects("id", body["owners"])
		}
		m.obj["goal"] = goal
	})
	config := func(team, multiple string) string {
		return m.config(`resource "clickup_goal" "g" {
  team_id         = "` + team + `"
  name            = "g"
  description     = "d"
  color           = "#fff"
  due_date        = 1
  owners          = [1]
  multiple_owners = ` + multiple + `
}`)
	}
	changed := resource.TestStep{Config: config("9", "false"), ExpectError: regexp.MustCompile(`Attribute Cannot Be Changed`)}
	recreated := resource.TestStep{
		Config: config("9", "false"),
		Taint:  []string{"clickup_goal.g"},
		Check:  resource.TestCheckResourceAttr("clickup_goal.g", "multiple_owners", "false"),
	}
	replaced := resource.TestStep{
		Config:             config("8", "true"),
		PlanOnly:           true,
		ExpectNonEmptyPlan: true,
	}
	runSteps(t, resource.TestStep{Config: config("9", "true")}, changed, recreated, replaced)
}
