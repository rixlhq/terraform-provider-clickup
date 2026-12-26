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

//nolint:funlen // acceptance test with mock handlers
func TestAccChecklistItem_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	var sawGet bool
	var gotUpdatedName string
	var gotResolved bool
	var deleted bool

	ts.Register("POST", "/v2/checklist/cl1/checklist_item", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"checklist": {
				"id": "cl1",
				"items": [
					{"id": "item-old", "name": "existing"},
					{"id": "item-new", "name": "first item", "resolved": false}
				]
			}
		}`))
	})
	ts.Register("GET", "/v2/checklist/cl1/checklist_item", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		sawGet = true
		mu.Unlock()
		w.WriteHeader(http.StatusNotFound)
	})
	ts.Register("PUT", "/v2/checklist/cl1/checklist_item/item-new", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		if n, ok := payload["name"].(string); ok {
			gotUpdatedName = n
		}
		if res, ok := payload["resolved"].(bool); ok {
			gotResolved = res
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"checklist":{"id":"cl1","items":[{"id":"item-new"}]}}`))
	})
	ts.Register("DELETE", "/v2/checklist/cl1/checklist_item/item-new", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		deleted = true
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})

	createCfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
resource "clickup_checklist_item" "test" {
  checklist_id = "cl1"
  name         = "first item"
}
`, ts.URL)

	updateCfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
resource "clickup_checklist_item" "test" {
  checklist_id = "cl1"
  name         = "updated item"
  resolved     = true
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "checklist_item_id", "item-new"),
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "checklist_id", "cl1"),
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "name", "first item"),
				),
			},
			{
				Config: updateCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "checklist_item_id", "item-new"),
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "name", "updated item"),
					resource.TestCheckResourceAttr("clickup_checklist_item.test", "resolved", "true"),
				),
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	if sawGet {
		t.Fatal("expected NO GET request to /v2/checklist/cl1/checklist_item")
	}
	if gotUpdatedName != "updated item" || !gotResolved {
		t.Fatalf("unexpected PUT payload: name=%q resolved=%v", gotUpdatedName, gotResolved)
	}
	if !deleted {
		t.Fatal("expected DELETE /v2/checklist/cl1/checklist_item/item-new to be called")
	}
}
