package provider_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

func TestAccKeyDataSources_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	ts.Register("GET", "/v2/folder/456/field", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"fields":[{"id":"cf1","name":"Env","type":"drop_down"}]}`))
	})
	ts.Register("GET", "/v2/team", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"teams":[{"id":"123","name":"Acme"}]}`))
	})
	ts.Register("GET", "/v2/team/123/user/42", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"member":{"user":{"id":42,"email":"alice@example.com","role":3}}}`))
	})
	ts.Register("GET", "/v2/task/t1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"t1","name":"Ship it"}`))
	})

	cfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
data "clickup_folder_available_fields" "test" {
  folder_id = 456
}
data "clickup_authorized_teams" "test" {}
data "clickup_user" "test" {
  team_id = 123
  user_id = 42
}
data "clickup_task" "test" {
  task_id = "t1"
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.clickup_folder_available_fields.test", "fields.0.id", "cf1"),
					resource.TestCheckResourceAttr("data.clickup_folder_available_fields.test", "fields.0.name", "Env"),
					resource.TestCheckResourceAttr("data.clickup_authorized_teams.test", "teams.0.id", "123"),
					resource.TestCheckResourceAttr("data.clickup_authorized_teams.test", "teams.0.name", "Acme"),
					resource.TestCheckResourceAttr("data.clickup_user.test", "member.user.id", "42"),
					resource.TestCheckResourceAttr("data.clickup_user.test", "member.user.email", "alice@example.com"),
					resource.TestCheckResourceAttrSet("data.clickup_task.test", "result"),
				),
			},
		},
	})
}
