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

//nolint:funlen // acceptance test with mock handlers covering rename and move
func TestAccFolder_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	folderName := "test"
	parentFolderID := ""
	var moveCalls []map[string]any

	writeFolder := func(w http.ResponseWriter) {
		mu.Lock()
		n, p := folderName, parentFolderID
		mu.Unlock()
		payload := map[string]any{
			"id":    "456",
			"name":  n,
			"space": map[string]any{"id": "123"},
		}
		if p != "" {
			payload["parent_folder"] = p
		}
		body, err := json.Marshal(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}

	ts.Register("POST", "/v2/space/123/folder", func(w http.ResponseWriter, _ *http.Request) {
		writeFolder(w)
	})
	ts.Register("GET", "/v2/folder/456", func(w http.ResponseWriter, _ *http.Request) {
		writeFolder(w)
	})
	ts.Register("PUT", "/v2/folder/456", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			mu.Lock()
			if name, ok := payload["name"].(string); ok {
				folderName = name
			}
			mu.Unlock()
		}
		writeFolder(w)
	})
	ts.Register("PUT", "/v2/folder/456/position", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			mu.Lock()
			moveCalls = append(moveCalls, payload)
			if p, ok := payload["parent_folder_id"].(string); ok {
				parentFolderID = p
			} else if _, ok := payload["space_id"].(string); ok {
				parentFolderID = ""
			}
			mu.Unlock()
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/folder/456", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseConfig := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
`, ts.URL)

	createConfig := baseConfig + `
resource "clickup_folder" "test" {
  space_id = "123"
  name     = "test"
}
`
	updateConfig := baseConfig + `
resource "clickup_folder" "test" {
  space_id = "123"
  name     = "renamed"
}
`
	moveIntoParentConfig := baseConfig + `
resource "clickup_folder" "test" {
  space_id         = "123"
  name             = "renamed"
  parent_folder_id = "999"
}
`
	moveToRootConfig := baseConfig + `
resource "clickup_folder" "test" {
  space_id = "123"
  name     = "renamed"
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folder.test", "name", "test"),
					resource.TestCheckResourceAttr("clickup_folder.test", "folder_id", "456"),
					resource.TestCheckResourceAttr("clickup_folder.test", "space_id", "123"),
					resource.TestCheckNoResourceAttr("clickup_folder.test", "parent_folder_id"),
				),
			},
			{
				Config: updateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folder.test", "name", "renamed"),
					resource.TestCheckResourceAttr("clickup_folder.test", "folder_id", "456"),
				),
			},
			{
				Config: moveIntoParentConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folder.test", "name", "renamed"),
					resource.TestCheckResourceAttr("clickup_folder.test", "parent_folder_id", "999"),
				),
			},
			{
				Config: moveToRootConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_folder.test", "name", "renamed"),
					resource.TestCheckNoResourceAttr("clickup_folder.test", "parent_folder_id"),
				),
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	if len(moveCalls) != 2 {
		t.Fatalf("expected 2 move calls, got %d: %v", len(moveCalls), moveCalls)
	}
	if moveCalls[0]["parent_folder_id"] != "999" {
		t.Fatalf("expected first move to set parent_folder_id=999, got %v", moveCalls[0])
	}
	if moveCalls[1]["space_id"] != "123" {
		t.Fatalf("expected second move to set space_id=123, got %v", moveCalls[1])
	}
}
