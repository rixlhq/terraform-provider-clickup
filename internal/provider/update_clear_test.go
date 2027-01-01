package provider_test

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccTaskUpdate_clearRemovedAttributes(t *testing.T) {
	m := newTaskMock(t)
	cfg := func(attrs string) string { return taskConfig(m, attrs) }
	runSteps(t,
		m.step(cfg(`
  description   = "old"
  due_date      = 100
  start_date    = 50
  priority      = 2
  points        = 3
  time_estimate = 10`),
			`POST /v2/list/1/task {"description":"old","due_date":100,"name":"n","points":3,"priority":2,"start_date":50,"time_estimate":10}`),
		m.step(cfg(``),
			`PUT /v2/task/abc {"description":" ","due_date":null,"name":"n","points":null,"priority":null,"start_date":null,"time_estimate":null}`),
		m.step(cfg(`status = "open"`), `PUT /v2/task/abc {"name":"n","status":"open"}`),
	)
}

func newListMock(t *testing.T) *updMock {
	t.Helper()
	return newUpdMock(t, func(m *updMock, method, _ string, body map[string]any) {
		if method == http.MethodGet {
			return
		}
		m.obj["id"] = "456"
		for k, v := range body {
			switch {
			case k == "unset_status":
				m.obj["status"] = nil
			case k == attrAssignee && v == "none":
				m.obj[k] = nil
			default:
				m.obj[k] = v
			}
		}
	})
}

func TestAccListUpdate_clearRemovedAttributes(t *testing.T) {
	for name, parent := range map[string]string{"list": "folder_id", "folderless_list": "space_id"} {
		t.Run(name, func(t *testing.T) {
			m := newListMock(t)
			path := map[string]string{"list": "/v2/folder/1/list", "folderless_list": "/v2/space/1/list"}[name]
			cfg := func(attrs string) string {
				return m.config(`resource "clickup_` + name + `" "t" {
  ` + parent + ` = "1"
  name = "n"
` + attrs + `
}`)
			}
			runSteps(t,
				m.step(cfg(`
  content  = "c"
  due_date = 100
  priority = 2
  assignee = "5"
  status   = "red"`),
					`POST `+path+` {"assignee":5,"content":"c","due_date":100,"name":"n","priority":2,"status":"red"}`),
				m.step(cfg(``),
					`PUT /v2/list/456 {"assignee":"none","content":"","due_date":null,"name":"n","priority":null,"unset_status":true}`),
			)
		})
	}
}

// Attributes the practitioner never configured, such as on an imported task,
// are neither cleared nor reported as drift.
func TestAccTaskUpdate_importedAttributesAreKept(t *testing.T) {
	m := newTaskMock(t)
	m.obj = map[string]any{"id": "abc", "name": "n", attrDescription: "keep", "priority": 2, "list": map[string]any{"id": "1"}}
	runSteps(t,
		resource.TestStep{
			Config: taskConfig(m, ``) + `
import {
  to = clickup_task.t
  id = "abc"
}`,
			ResourceName: "clickup_task.t",
			ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{
				plancheck.ExpectEmptyPlan(),
			}},
		},
		m.step(taskConfig(m, `status = "open"`), `PUT /v2/task/abc {"name":"n","status":"open"}`),
	)
}
