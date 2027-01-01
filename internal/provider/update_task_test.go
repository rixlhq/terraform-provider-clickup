package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTaskUpdate_membership(t *testing.T) {
	m := newTaskMock(t)
	cfg := func(attrs string) string { return taskConfig(m, attrs) }
	runSteps(t,
		m.step(cfg(`
  assignees       = { add = [1, 2] }
  group_assignees = { add = ["g1"] }
  watchers        = { add = [7, 8] }`),
			`POST /v2/list/1/task {"assignees":[1,2],"group_assignees":["g1"],"name":"n"}`,
			`PUT /v2/task/abc {"watchers":{"add":[7,8],"rem":[]}}`),
		m.step(cfg(`
  assignees       = { add = [3, 2] }
  group_assignees = { add = ["g2"] }
  watchers        = { add = [8] }`),
			`PUT /v2/task/abc {"assignees":{"add":[3],"rem":[1]},"group_assignees":{"add":["g2"],"rem":["g1"]},"name":"n","watchers":{"add":[],"rem":[7]}}`),
		// An explicit rem is sent and does not make the apply inconsistent.
		m.step(cfg(`
  assignees = { add = [3], rem = [2, 9] }`),
			`PUT /v2/task/abc {"assignees":{"add":[],"rem":[2,9]},"name":"n"}`),
		// Membership that is not configured is left alone.
		m.step(cfg(`
  priority = 2`),
			`PUT /v2/task/abc {"name":"n","priority":2}`),
	)
}

func TestAccTaskUpdate_tags(t *testing.T) {
	m := newTaskMock(t)
	cfg := func(attrs string) string { return taskConfig(m, attrs) }
	runSteps(t,
		m.step(cfg(`tags = ["a", "ui/ux c#"]`), `POST /v2/list/1/task {"name":"n","tags":["a","ui/ux c#"]}`),
		m.step(cfg(`tags = ["z", "a"]`),
			`PUT /v2/task/abc {"name":"n"}`,
			`POST /v2/task/abc/tag/z {}`,
			`DELETE /v2/task/abc/tag/ui%2Fux%20c%23 {}`),
		m.step(cfg(`priority = 2`), `PUT /v2/task/abc {"name":"n","priority":2}`),
	)
}

func TestAccTaskUpdate_customFields(t *testing.T) {
	m := newTaskMock(t)
	cfg := func(attrs string) string { return taskConfig(m, attrs) }
	runSteps(t,
		m.step(cfg(`custom_fields = [{ id = "f2", value = "1" }, { id = "f1", value = "hello" }]`),
			`POST /v2/list/1/task {"custom_fields":[{"id":"f2","value":1},{"id":"f1","value":"hello"}],"name":"n"}`),
		m.step(cfg(`custom_fields = [{ id = "f1", value = "hello" }, { id = "f3", value = jsonencode(["x"]) }]`),
			`PUT /v2/task/abc {"name":"n"}`,
			`POST /v2/task/abc/field/f3 {"value":["x"]}`,
			`DELETE /v2/task/abc/field/f2 {}`),
		m.step(cfg(`custom_fields = [{ id = "f1", value = "bye" }, { id = "f3", value = jsonencode(["x"]) }]`),
			`PUT /v2/task/abc {"name":"n"}`,
			`POST /v2/task/abc/field/f1 {"value":"bye"}`),
	)
}

func TestAccTaskUpdate_partialFailureConverges(t *testing.T) {
	m := newTaskMock(t)
	cfg := func(attrs string) string { return taskConfig(m, attrs) }
	runSteps(t,
		resource.TestStep{Config: cfg(`
  tags          = ["a"]
  custom_fields = [{ id = "f1", value = "1" }]`)},
		resource.TestStep{
			PreConfig: func() { m.fail = "DELETE /v2/task/abc/tag/a" },
			Config: cfg(`
  tags          = ["b"]
  custom_fields = [{ id = "f1", value = "2" }]`),
			ExpectError: regexp.MustCompile("boom"),
		},
		m.step(cfg(`
  tags          = ["b"]
  custom_fields = [{ id = "f1", value = "2" }]`),
			`PUT /v2/task/abc {"name":"n"}`,
			`DELETE /v2/task/abc/tag/a {}`,
			`POST /v2/task/abc/field/f1 {"value":2}`),
	)
}
