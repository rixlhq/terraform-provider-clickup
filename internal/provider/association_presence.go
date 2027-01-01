package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// associationRemoved reports whether the parent object positively shows that
// the association described by attrs no longer exists. It must return false
// when the relevant key is absent or has an unexpected shape.
type associationRemoved func(parent map[string]any, attrs map[string]string) bool

// stringAttributes returns the configured scalar attributes of a state object.
func stringAttributes(v tftypes.Value) (map[string]string, error) {
	obj, err := asObject(v)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(obj))
	for k, val := range obj {
		if s, err := valueAsString(val); err == nil {
			out[k] = s
		}
	}
	return out, nil
}

// objectList returns parent[key] when it is an array in which every item is an
// object carrying all of the given string fields.
func objectList(parent map[string]any, key string, fields ...string) ([]map[string]any, bool) {
	items, ok := parent[key].([]any)
	if !ok {
		return nil, false
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, false
		}
		for _, field := range fields {
			if _, ok := obj[field].(string); !ok {
				return nil, false
			}
		}
		out = append(out, obj)
	}
	return out, true
}

// taskTagRemoved compares names case-insensitively because ClickUp normalises them.
func taskTagRemoved(task map[string]any, attrs map[string]string) bool {
	tags, ok := objectList(task, "tags", "name")
	if !ok {
		return false
	}
	for _, tag := range tags {
		if name, _ := tag["name"].(string); strings.EqualFold(name, attrs["tag_name"]) {
			return false
		}
	}
	return true
}

// taskLinkRemoved accepts the link in either direction.
func taskLinkRemoved(task map[string]any, attrs map[string]string) bool {
	links, ok := objectList(task, "linked_tasks", "task_id", "link_id")
	if !ok {
		return false
	}
	from, to := attrs["task_id"], attrs["links_to"]
	for _, link := range links {
		a, b := link["task_id"], link["link_id"]
		if (a == from && b == to) || (a == to && b == from) {
			return false
		}
	}
	return true
}

// taskDependencyRemoved looks for the "task_id depends on depends_on" pair:
// depends_on_id makes this task the dependant, dependency_of the prerequisite.
func taskDependencyRemoved(task map[string]any, attrs map[string]string) bool {
	deps, ok := objectList(task, "dependencies", "task_id", "depends_on")
	if !ok {
		return false
	}
	dependant, prerequisite := attrs["task_id"], attrs["depends_on_id"]
	if of := attrs["dependency_of"]; of != "" {
		dependant, prerequisite = of, attrs["task_id"]
	}
	for _, dep := range deps {
		if dep["task_id"] == dependant && dep["depends_on"] == prerequisite {
			return false
		}
	}
	return true
}

// listTaskRemoved checks the task's home list and its additional locations.
func listTaskRemoved(task map[string]any, attrs map[string]string) bool {
	home, _ := task["list"].(map[string]any)
	if id, ok := home["id"].(string); !ok || id == attrs["list_id"] {
		return false
	}
	locations, ok := objectList(task, "locations", "id")
	if !ok {
		return false
	}
	for _, location := range locations {
		if location["id"] == attrs["list_id"] {
			return false
		}
	}
	return true
}

// taskCustomFieldRemoved only checks that the field still has a value. Values
// are not compared: the API returns other representations than it accepts.
func taskCustomFieldRemoved(task map[string]any, attrs map[string]string) bool {
	fields, ok := objectList(task, "custom_fields", "id")
	if !ok {
		return false
	}
	for _, field := range fields {
		if field["id"] == attrs["field_id"] {
			return field["value"] == nil
		}
	}
	return true
}
