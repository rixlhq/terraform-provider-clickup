package provider_test

import "testing"

const importSpaceAttrs = `
  team_id            = "9"
  name               = "E"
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
  }`

const importSpaceBody = `{"id":"3","name":"E","private":false,"multiple_assignees":true,"statuses":[],"features":{
"checklists":{"enabled":true},"custom_fields":{"enabled":true},"dependency_warning":{"enabled":true},
"due_dates":{"enabled":true,"remap_closed_due_date":false,"remap_due_dates":false,"start_date":true},
"portfolios":{"enabled":false},"remap_dependencies":{"enabled":true},"tags":{"enabled":true},
"time_estimates":{"enabled":true},"time_tracking":{"enabled":true}}}`

func TestAccImport_hierarchy(t *testing.T) {
	task := map[string]string{"/v2/task/abc": `{"id":"abc","name":"E","list":{"id":"1"},"team_id":"9"}`}
	list := map[string]string{"/v2/list/4": `{"id":"4","name":"E","folder":{"id":"2"},"space":{"id":"3"}}`}
	space := map[string]string{"/v2/space/3": importSpaceBody}
	taskAttrs := "list_id = \"1\"\nname = \"E\""
	listAttrs := "folder_id = \"2\"\nname = \"E\""
	folderlessAttrs := "space_id = \"3\"\nname = \"E\""

	runImportCases(t, map[string]importCase{
		"task":                      {typ: "task", id: "abc", attrs: taskAttrs, gets: task},
		"task composite":            {typ: "task", id: "1:abc", attrs: taskAttrs, gets: task},
		"list":                      {typ: "list", id: "4", attrs: listAttrs, gets: list},
		"list composite":            {typ: "list", id: "2:4", attrs: listAttrs, gets: list},
		"folderless_list":           {typ: "folderless_list", id: "4", attrs: folderlessAttrs, gets: list},
		"folderless_list composite": {typ: "folderless_list", id: "3:4", attrs: folderlessAttrs, gets: list},
		"folder": {
			typ: "folder", id: "2", attrs: "space_id = \"3\"\nname = \"E\"",
			gets: map[string]string{"/v2/folder/2": `{"id":"2","name":"E","orderindex":1,"override_statuses":false,"hidden":false,"task_count":"0","space":{"id":"3"}}`},
		},
		"space":         {typ: "space", id: "9:3", attrs: importSpaceAttrs, gets: space},
		"space bare id": {typ: "space", id: "3", attrs: importSpaceAttrs, gets: space, wantErr: `expected\s+team_id:space_id`},
		"task without list in response": {
			typ: "task", id: "abc", attrs: taskAttrs,
			gets:    map[string]string{"/v2/task/abc": `{"id":"abc","name":"E"}`},
			wantErr: `import\s+it\s+as\s+list_id:task_id`,
		},
	})
}
