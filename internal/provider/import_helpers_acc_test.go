package provider_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

// importCase describes one `import` block against a mock ClickUp API.
type importCase struct {
	typ     string            // resource type without the clickup_ prefix
	id      string            // documented import ID
	attrs   string            // resource configuration body
	gets    map[string]string // GET path to response body
	action  plancheck.ResourceActionType
	wantErr string
}

// run imports the resource and asserts the planned action, NoOp by default, so
// that a lost parent (a delete/create replacement) fails the test.
func (c importCase) run(t *testing.T) {
	t.Helper()
	ts := clickupclient.NewTestServer()
	t.Cleanup(ts.Close)
	for path, body := range c.gets {
		ts.Register(http.MethodGet, path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		})
		ts.Register(http.MethodPut, path, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) })
		ts.Register(http.MethodDelete, path, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	}

	addr := "clickup_" + c.typ + ".t"
	step := resource.TestStep{Config: fmt.Sprintf(`
provider "clickup" {
  base_url    = %[1]q
  v3_base_url = %[1]q
  api_token   = "pk_test"
}
import {
  to = %[2]s
  id = %[3]q
}
resource "clickup_%[4]s" "t" {
%[5]s
}
`, ts.URL, addr, c.id, c.typ, c.attrs)}

	if c.wantErr != "" {
		step.ExpectError = regexp.MustCompile(c.wantErr)
	} else {
		action := c.action
		if action == "" {
			action = plancheck.ResourceActionNoop
		}
		step.ConfigPlanChecks = resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, action)},
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{step},
	})
}

func runImportCases(t *testing.T, cases map[string]importCase) {
	t.Helper()
	for name, c := range cases {
		t.Run(name, c.run)
	}
}
