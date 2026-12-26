package provider_test

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

func TestAccBulkTimeInStatusDataSource_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var gotPath string
	var gotTaskIDs []string
	ts.Register("GET", "/v2/task/bulk_time_in_status/task_ids", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotTaskIDs = r.URL.Query()["task_ids"]
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"t1":{"current_status":{"status":"open"}},"t2":{"current_status":{"status":"closed"}}}`))
	})

	cfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
data "clickup_bulk_time_in_status" "test" {
  task_ids = ["t1", "t2"]
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.clickup_bulk_time_in_status.test", "task_ids.#", "2"),
					resource.TestCheckResourceAttrSet("data.clickup_bulk_time_in_status.test", "result"),
				),
			},
		},
	})

	if gotPath != "/v2/task/bulk_time_in_status/task_ids" {
		t.Fatalf("expected request path /v2/task/bulk_time_in_status/task_ids, got %q", gotPath)
	}
	wantIDs := []string{"t1", "t2"}
	if !reflect.DeepEqual(gotTaskIDs, wantIDs) {
		t.Fatalf("expected task_ids=%v, got %v", wantIDs, gotTaskIDs)
	}
}
