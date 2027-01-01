package provider_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func (m *updMock) check(ok func([]string) bool, want []string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if !ok(m.writes) {
			return fmt.Errorf("writes:\n%s\nwant:\n%s", strings.Join(m.writes, "\n"), strings.Join(want, "\n"))
		}
		return nil
	}
}

const (
	attrAssignee    = "assignee"
	attrDescription = "description"
)

// newTaskMock behaves like the ClickUp task endpoints, including returning
// custom fields that have no value.
func newTaskMock(t *testing.T) *updMock {
	t.Helper()
	values := map[string]any{"f9": nil}
	return newUpdMock(t, func(m *updMock, method, path string, body map[string]any) {
		switch {
		case strings.Contains(path, "/tag/"):
			m.taskTag(method, lastSegment(path))
		case strings.Contains(path, "/link/"):
			m.taskLink(method, lastSegment(path))
		case strings.Contains(path, "/field/"):
			values[lastSegment(path)] = body["value"]
		case method == http.MethodPost:
			maps.Copy(m.obj, body)
			m.obj["id"] = "abc"
			m.obj["linked_tasks"] = []any{}
			if to, ok := body["links_to"].(string); ok {
				m.taskLink(method, to)
			}
			delete(m.obj, "links_to") // not part of the response
			m.obj["assignees"] = objects("id", body["assignees"])
			m.obj["group_assignees"] = objects("id", body["group_assignees"])
			m.obj["watchers"] = []any{}
			m.obj["tags"] = objects("name", body["tags"])
			for _, f := range asList(body["custom_fields"]) {
				if field, ok := f.(map[string]any); ok {
					values[fmt.Sprint(field["id"])] = field["value"]
				}
			}
		case method == http.MethodPut:
			m.taskPut(body)
		}
		ids := make([]string, 0, len(values))
		for id := range values {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		fields := make([]any, 0, len(ids))
		for _, id := range ids {
			field := map[string]any{"id": id, "name": "field " + id}
			if values[id] != nil {
				field["value"] = values[id]
			}
			fields = append(fields, field)
		}
		m.obj["custom_fields"] = fields
	})
}

func (m *updMock) taskTag(method, name string) {
	tags := slices.DeleteFunc(asList(m.obj["tags"]), func(v any) bool {
		tag, ok := v.(map[string]any)
		return ok && tag["name"] == name
	})
	if method == http.MethodPost {
		tags = append(tags, map[string]any{"name": name})
	}
	m.obj["tags"] = tags
}

func (m *updMock) taskLink(method, to string) {
	links := slices.DeleteFunc(asList(m.obj["linked_tasks"]), func(v any) bool {
		link, ok := v.(map[string]any)
		return ok && link["link_id"] == to
	})
	if method == http.MethodPost {
		links = append(links, map[string]any{"task_id": "abc", "link_id": to})
	}
	m.obj["linked_tasks"] = links
}

func (m *updMock) taskPut(body map[string]any) {
	for k, v := range body {
		switch k {
		case "assignees", "group_assignees", "watchers":
			m.obj[k] = addRem(m.obj[k], v)
		case attrDescription:
			if v == " " {
				v = ""
			}
			m.obj[k] = v
		default:
			m.obj[k] = v
		}
	}
}

func taskConfig(m *updMock, attrs string) string {
	return m.config(`resource "clickup_task" "t" {
  list_id = "1"
  name    = "n"
` + attrs + `
}`)
}

func (m *updMock) step(config string, want ...string) resource.TestStep {
	return resource.TestStep{PreConfig: m.reset, Config: config, Check: m.wrote(want...)}
}

func runSteps(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
}
