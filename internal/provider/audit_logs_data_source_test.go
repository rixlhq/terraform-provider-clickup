package provider_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

func TestAccAuditLogs_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	// ogen serializes the float64 workspace ID as "123.0000000000" in the path.
	ts.Register("POST", "/api/v3/workspaces/123.0000000000/auditlogs", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("cursor"); got != "cur-1" {
			t.Errorf("expected cursor=cur-1, got %q", got)
		}
		if got := r.URL.Query().Get("limit"); got != "50" {
			t.Errorf("expected limit=50, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"data":[{"appName":"auth","auditEventId":"log-1","endTime":"2026-01-01T00:00:01Z","endTimestamp":1767225601000,"eventStatus":"success","eventType":"USER_LOGIN","startTime":"2026-01-01T00:00:00Z","startTimestamp":1767225600000,"traceId":"tr-1","workspaceId":123}],"next_cursor":"cur-2"}`)
	})

	providerConfig := fmt.Sprintf(`
provider "clickup" {
  api_token   = "pk_test"
  base_url    = "%s"
  v3_base_url = "%s"
}
`, ts.URL, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
data "clickup_audit_logs" "test" {
  workspace_id  = "123"
  applicability = "chat-activity"
  cursor        = "cur-1"
  limit         = 50
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.clickup_audit_logs.test", "workspace_id", "123"),
					resource.TestCheckResourceAttr("data.clickup_audit_logs.test", "next_cursor", "cur-2"),
					resource.TestCheckResourceAttrSet("data.clickup_audit_logs.test", "result"),
				),
			},
		},
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
data "clickup_audit_logs" "test" {
  workspace_id  = "123"
  applicability = "invalid-activity"
}
`,
				ExpectError: regexp.MustCompile(`Attribute applicability value must be one of`),
			},
		},
	})
}
