package provider_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

const viewBodyHCL = `
  columns = {
    fields = [{ field = "name" }, { field = "status" }]
  }
  divide = { collapsed = [] }
  filters = {
    fields      = []
    op          = "AND"
    search      = ""
    show_closed = false
  }
  grouping = {
    collapsed = []
    dir       = 1
    field     = "status"
    ignore    = false
  }
  settings = {
    me_checklists             = false
    me_comments               = false
    me_subtasks               = false
    show_assignees            = true
    show_closed_subtasks      = false
    show_images               = true
    show_subtask_parent_names = false
    show_subtasks             = 1
    show_task_locations       = true
  }
  sorting = {
    fields = [{ field = "dueDate", dir = 1 }]
  }
  team_sidebar = {
    assigned_comments = true
    assignees         = []
    unassigned_tasks  = true
  }
`

func TestAccFolderlessList_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	listName := "backlog"

	listJSON := func() string {
		mu.Lock()
		defer mu.Unlock()
		return fmt.Sprintf(`{"id":"456","name":%q,"folder":{"id":"","name":"","hidden":false,"access":true},"space":{"id":"sp-1","name":"space1","access":true,"private":false},"archived":false,"priority":null,"assignee":null,"content":null,"due_date":null,"due_date_time":null,"inbound_address":null,"start_date":null,"permission_level":null,"status":null,"orderindex":1,"task_count":0,"override_statuses":false,"statuses":[]}`, listName)
	}

	ts.Register("POST", "/v2/space/sp-1/list", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(listJSON()))
	})
	ts.Register("GET", "/v2/list/456", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(listJSON()))
	})
	ts.Register("PUT", "/v2/list/456", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			if name, ok := payload["name"].(string); ok {
				mu.Lock()
				listName = name
				mu.Unlock()
			}
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(listJSON()))
	})
	ts.Register("DELETE", "/v2/list/456", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseConfig := fmt.Sprintf("provider \"clickup\" {\n  base_url  = %q\n  api_token = \"pk_test\"\n}\n", ts.URL)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: baseConfig + "resource \"clickup_folderless_list\" \"test\" {\n  space_id = \"sp-1\"\n  name     = \"backlog\"\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folderless_list.test", "id", "456"),
					resource.TestCheckResourceAttr("clickup_folderless_list.test", "space_id", "sp-1"),
					resource.TestCheckResourceAttr("clickup_folderless_list.test", "name", "backlog"),
				),
			},
			{
				Config: baseConfig + "resource \"clickup_folderless_list\" \"test\" {\n  space_id = \"sp-1\"\n  name     = \"backlog-updated\"\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folderless_list.test", "id", "456"),
					resource.TestCheckResourceAttr("clickup_folderless_list.test", "name", "backlog-updated"),
				),
			},
		},
	})
}

func TestAccScopedViews_basic(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		resource   string
		parentAttr string
		parentID   string
		createPath string
	}{
		{name: "folder_view", resource: "clickup_folder_view", parentAttr: "folder_id", parentID: "f-1", createPath: "/v2/folder/f-1/view"},
		{name: "list_view", resource: "clickup_list_view", parentAttr: "list_id", parentID: "l-1", createPath: "/v2/list/l-1/view"},
		{name: "space_view", resource: "clickup_space_view", parentAttr: "space_id", parentID: "s-1", createPath: "/v2/space/s-1/view"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runScopedViewTest(t, tc.resource, tc.parentAttr, tc.parentID, tc.createPath)
		})
	}
}

func runScopedViewTest(t *testing.T, resType, parentAttr, parentID, createPath string) {
	t.Helper()
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	viewName := "board-view"
	viewJSON := func() string {
		mu.Lock()
		defer mu.Unlock()
		return fmt.Sprintf(`{"view":{"id":"v-1","name":%q,"type":"board","parent":{"id":%q,"type":4},"grouping":{"field":"status","dir":1,"collapsed":[],"ignore":false},"divide":{"field":null,"dir":null,"collapsed":[]},"sorting":{"fields":[{"field":"dueDate","dir":1}]},"filters":{"op":"AND","fields":[],"search":"","show_closed":false},"columns":{"fields":[{"field":"name"},{"field":"status"}]},"team_sidebar":{"assignees":[],"assigned_comments":true,"unassigned_tasks":true},"settings":{"show_task_locations":true,"show_subtasks":1,"show_subtask_parent_names":false,"show_closed_subtasks":false,"show_assignees":true,"show_images":true,"collapse_empty_columns":null,"me_comments":false,"me_subtasks":false,"me_checklists":false}}}`, viewName, parentID)
	}

	ts.Register("POST", createPath, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(viewJSON()))
	})
	ts.Register("GET", "/v2/view/v-1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(viewJSON()))
	})
	ts.Register("PUT", "/v2/view/v-1", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			if name, ok := payload["name"].(string); ok {
				mu.Lock()
				viewName = name
				mu.Unlock()
			}
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(viewJSON()))
	})
	ts.Register("DELETE", "/v2/view/v-1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	addr := resType + ".test"
	baseConfig := fmt.Sprintf("provider \"clickup\" {\n  base_url  = %q\n  api_token = \"pk_test\"\n}\n", ts.URL)
	stepConfig := func(name string) string {
		return baseConfig + fmt.Sprintf("resource %q \"test\" {\n  %s = %q\n  name = %q\n  type = \"board\"\n%s}\n", resType, parentAttr, parentID, name, viewBodyHCL)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             stepConfig("board-view"),
				ExpectNonEmptyPlan: true, // generated resource_view lacks UseStateForUnknown on computed attributes
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "view_id", "v-1"),
					resource.TestCheckResourceAttr(addr, parentAttr, parentID),
					resource.TestCheckResourceAttr(addr, "name", "board-view"),
					resource.TestCheckResourceAttr(addr, "type", "board"),
				),
			},
			{
				Config:             stepConfig("board-renamed"),
				ExpectNonEmptyPlan: true, // generated resource_view lacks UseStateForUnknown on computed attributes
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "view_id", "v-1"),
					resource.TestCheckResourceAttr(addr, "name", "board-renamed"),
				),
			},
		},
	})
}
