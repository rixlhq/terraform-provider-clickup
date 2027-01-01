package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

//nolint:funlen // acceptance test covering all untested association resources
func TestAccAssociationResources_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	seen := map[string]bool{}
	var customFieldValue any

	record := func(key string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			mu.Lock()
			seen[key] = true
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}

	ts.Register("POST", "/v2/folder/f1/guest/g1", record("POST folder_guest"))
	ts.Register("DELETE", "/v2/folder/f1/guest/g1", record("DELETE folder_guest"))
	ts.Register("POST", "/v2/list/l1/guest/g1", record("POST list_guest"))
	ts.Register("DELETE", "/v2/list/l1/guest/g1", record("DELETE list_guest"))
	ts.Register("POST", "/v2/task/t1/guest/g1", record("POST task_guest"))
	ts.Register("DELETE", "/v2/task/t1/guest/g1", record("DELETE task_guest"))
	ts.Register("POST", "/v2/list/l1/task/t1", record("POST list_task"))
	ts.Register("DELETE", "/v2/list/l1/task/t1", record("DELETE list_task"))
	ts.Register("POST", "/v2/task/t1/link/t2", record("POST task_link"))
	ts.Register("DELETE", "/v2/task/t1/link/t2", record("DELETE task_link"))
	ts.Register("POST", "/v2/task/t1/field/cf1", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		seen["POST task_custom_field"] = true
		customFieldValue = payload["value"]
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/task/t1/field/cf1", record("DELETE task_custom_field"))

	ts.RegisterStatic("GET", "/v2/folder/f1", http.StatusOK, map[string]any{"id": "f1"})
	ts.RegisterStatic("GET", "/v2/list/l1", http.StatusOK, map[string]any{"id": "l1"})
	ts.RegisterStatic("GET", "/v2/task/t1", http.StatusOK, map[string]any{
		"id":            "t1",
		"list":          map[string]any{"id": "l1"},
		"linked_tasks":  []any{map[string]any{"task_id": "t1", "link_id": "t2"}},
		"custom_fields": []any{map[string]any{"id": "cf1", "value": "hello"}},
	})

	cfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
resource "clickup_folder_guest" "test" {
  folder_id        = "f1"
  guest_id         = "g1"
  permission_level = "read"
}
resource "clickup_list_guest" "test" {
  list_id          = "l1"
  guest_id         = "g1"
  permission_level = "comment"
}
resource "clickup_task_guest" "test" {
  task_id          = "t1"
  guest_id         = "g1"
  permission_level = "edit"
}
resource "clickup_list_task" "test" {
  list_id = "l1"
  task_id = "t1"
}
resource "clickup_task_link" "test" {
  task_id  = "t1"
  links_to = "t2"
}
resource "clickup_task_custom_field" "test" {
  task_id  = "t1"
  field_id = "cf1"
  value    = "hello"
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folder_guest.test", "permission_level", "read"),
					resource.TestCheckResourceAttr("clickup_list_guest.test", "permission_level", "comment"),
					resource.TestCheckResourceAttr("clickup_task_guest.test", "permission_level", "edit"),
					resource.TestCheckResourceAttr("clickup_list_task.test", "task_id", "t1"),
					resource.TestCheckResourceAttr("clickup_task_link.test", "links_to", "t2"),
					resource.TestCheckResourceAttr("clickup_task_custom_field.test", "value", "hello"),
				),
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	for _, want := range []string{
		"POST folder_guest", "DELETE folder_guest",
		"POST list_guest", "DELETE list_guest",
		"POST task_guest", "DELETE task_guest",
		"POST list_task", "DELETE list_task",
		"POST task_link", "DELETE task_link",
		"POST task_custom_field", "DELETE task_custom_field",
	} {
		if !seen[want] {
			t.Fatalf("expected request %q to be recorded", want)
		}
	}
	if customFieldValue != "hello" {
		t.Fatalf("expected custom field value %q, got %v", "hello", customFieldValue)
	}
}
