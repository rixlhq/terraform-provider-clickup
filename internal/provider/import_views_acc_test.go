package provider_test

import (
	"fmt"
	"testing"
)

const importViewAttrs = `
  name = "E"
  type = "list"
  grouping = {
    field     = "status"
    dir       = 1
    collapsed = []
    ignore    = false
  }
  divide  = { collapsed = [] }
  sorting = { fields = [] }
  filters = {
    op          = "AND"
    fields      = []
    search      = ""
    show_closed = false
  }
  columns = { fields = [] }
  team_sidebar = {
    assignees         = []
    assigned_comments = false
    unassigned_tasks  = false
  }
  settings = {
    show_task_locations       = false
    show_subtasks             = 1
    show_subtask_parent_names = false
    show_closed_subtasks      = false
    show_assignees            = true
    show_images               = true
    collapse_empty_columns    = ""
    me_comments               = true
    me_subtasks               = true
    me_checklists             = true
  }`

func viewImport(typ, id, parentAttr, parentID string, parentType int) importCase {
	body := fmt.Sprintf(`{"view":{"id":"v1","name":"E","type":"list","parent":{"id":%q,"type":%d},
"grouping":{"field":"status","dir":1,"collapsed":[],"ignore":false},"divide":{"field":null,"dir":null,"collapsed":[]},
"sorting":{"fields":[]},"filters":{"op":"AND","fields":[],"search":"","show_closed":false},"columns":{"fields":[]},
"team_sidebar":{"assignees":[],"assigned_comments":false,"unassigned_tasks":false},
"settings":{"show_task_locations":false,"show_subtasks":1,"show_subtask_parent_names":false,"show_closed_subtasks":false,
"show_assignees":true,"show_images":true,"collapse_empty_columns":"","me_comments":true,"me_subtasks":true,"me_checklists":true}}}`,
		parentID, parentType)
	return importCase{
		typ: typ, id: id,
		attrs: fmt.Sprintf("%s = %q\n%s", parentAttr, parentID, importViewAttrs),
		gets:  map[string]string{"/v2/view/v1": body},
	}
}

func TestAccImport_views(t *testing.T) {
	wrongType := viewImport("list_view", "v1", "list_id", "5", 4)
	wrongType.wantErr = `import\s+it\s+as\s+clickup_space_view`

	runImportCases(t, map[string]importCase{
		"view":                viewImport("view", "v1", "team_id", "9", 7),
		"space_view":          viewImport("space_view", "v1", "space_id", "3", 4),
		"folder_view":         viewImport("folder_view", "v1", "folder_id", "2", 5),
		"list_view":           viewImport("list_view", "v1", "list_id", "1", 6),
		"list_view composite": viewImport("list_view", "1:v1", "list_id", "1", 6),
		"wrong view resource": wrongType,
	})
}
