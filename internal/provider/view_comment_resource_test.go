package provider_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

//nolint:funlen,goconst // acceptance test uses repeated Terraform/map literals
func TestAccViewComment_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	commentText := "hello"
	var assignee *int
	var groupAssignee *int
	resolved := false

	ts.Register("POST", "/v2/view/123/comment", func(w http.ResponseWriter, r *http.Request) {
		body, err := json.Marshal(map[string]any{
			"id":             "vc1",
			"comment_text":   commentText,
			"assignee":       assignee,
			"group_assignee": groupAssignee,
			"notify_all":     false,
			"resolved":       resolved,
			"date":           1234567890000,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("GET", "/v2/view/123/comment", func(w http.ResponseWriter, r *http.Request) {
		body, err := json.Marshal(map[string]any{
			"comments": []any{
				map[string]any{
					"id":             "vc1",
					"comment_text":   commentText,
					"assignee":       assigneeObj(assignee),
					"group_assignee": groupAssignee,
					"notify_all":     false,
					"resolved":       resolved,
					"date":           1234567890000,
				},
			},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("PUT", "/v2/comment/vc1", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			if text, ok := payload["comment_text"].(string); ok {
				commentText = text
			}
			if a, ok := payload["assignee"].(float64); ok {
				v := int(a)
				assignee = &v
			}
			if ga, ok := payload["group_assignee"].(float64); ok {
				v := int(ga)
				groupAssignee = &v
			}
			if r, ok := payload["resolved"].(bool); ok {
				resolved = r
			}
		}
		body, err := json.Marshal(map[string]any{
			"id":             "vc1",
			"comment_text":   commentText,
			"assignee":       assignee,
			"group_assignee": groupAssignee,
			"resolved":       resolved,
			"date":           1234567890000,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("DELETE", "/v2/comment/vc1", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseConfig := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
`, ts.URL)

	createConfig := baseConfig + `
resource "clickup_view_comment" "test" {
  view_id      = "123"
  comment_text = "hello"
  notify_all   = false
}
`
	updateConfig := baseConfig + `
resource "clickup_view_comment" "test" {
  view_id        = "123"
  comment_text   = "hello2"
  assignee       = 3
  group_assignee = 7
  notify_all     = false
  resolved       = true
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_view_comment.test", "comment_id", "vc1"),
					resource.TestCheckResourceAttr("clickup_view_comment.test", "comment_text", "hello"),
					resource.TestCheckResourceAttr("clickup_view_comment.test", "resolved", "false"),
				),
			},
			{
				Config: updateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_view_comment.test", "comment_text", "hello2"),
					resource.TestCheckResourceAttr("clickup_view_comment.test", "assignee", "3"),
					resource.TestCheckResourceAttr("clickup_view_comment.test", "group_assignee", "7"),
					resource.TestCheckResourceAttr("clickup_view_comment.test", "resolved", "true"),
				),
			},
		},
	})
}

//nolint:goconst // matches mock ClickUp assignee payload key
func assigneeObj(id *int) any {
	if id == nil {
		return nil
	}
	return map[string]any{"id": *id, "username": "user"}
}
