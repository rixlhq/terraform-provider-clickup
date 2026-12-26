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

//nolint:funlen,goconst // acceptance test uses repeated Terraform/map literals
func TestAccTaskComment_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	commentText := "hello"
	assignee := 1
	groupAssignee := "grp-1"
	resolved := false

	ts.Register("POST", "/v2/task/123/comment", func(w http.ResponseWriter, r *http.Request) {
		body, err := json.Marshal(map[string]any{
			"id":             "tc1",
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
	ts.Register("GET", "/v2/task/123/comment", func(w http.ResponseWriter, r *http.Request) {
		body, err := json.Marshal(map[string]any{
			"comments": []any{
				map[string]any{
					"id":             "tc1",
					"comment_text":   commentText,
					"assignee":       map[string]any{"id": assignee, "username": "one"},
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
	ts.Register("PUT", "/v2/comment/tc1", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			if text, ok := payload["comment_text"].(string); ok {
				commentText = text
			}
			if a, ok := payload["assignee"].(float64); ok {
				assignee = int(a)
			}
			if g, ok := payload["group_assignee"].(string); ok {
				groupAssignee = g
			}
			if r, ok := payload["resolved"].(bool); ok {
				resolved = r
			}
		}
		body, err := json.Marshal(map[string]any{
			"id":             "tc1",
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
	ts.Register("DELETE", "/v2/comment/tc1", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseConfig := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
`, ts.URL)

	createConfig := baseConfig + `
resource "clickup_task_comment" "test" {
  task_id        = "123"
  comment_text   = "hello"
  assignee       = 1
  group_assignee = "grp-1"
  notify_all     = false
}
`
	updateConfig := baseConfig + `
resource "clickup_task_comment" "test" {
  task_id        = "123"
  comment_text   = "hello2"
  assignee       = 2
  group_assignee = "grp-2"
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
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_id", "tc1"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_text", "hello"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "assignee", "1"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "group_assignee", "grp-1"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "resolved", "false"),
				),
			},
			{
				Config: updateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_text", "hello2"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "assignee", "2"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "group_assignee", "grp-2"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "resolved", "true"),
				),
			},
		},
	})
}

//nolint:funlen // acceptance test uses repeated Terraform/map literals
func TestAccTaskComment_markdown(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	var createPayload map[string]any
	commentText := ""

	ts.Register("POST", "/v2/task/123/comment", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)

		mu.Lock()
		createPayload = payload
		if markdown, ok := payload["comment_markdown"].(string); ok {
			commentText = "rendered: " + markdown
		}
		text := commentText
		mu.Unlock()

		resp, err := json.Marshal(map[string]any{
			"id":           "tc-md",
			"comment_text": text,
			"notify_all":   false,
			"resolved":     false,
			"date":         1234567890000,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(resp)
	})
	ts.Register("GET", "/v2/task/123/comment", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		text := commentText
		mu.Unlock()
		resp, err := json.Marshal(map[string]any{
			"comments": []any{
				map[string]any{
					"id":           "tc-md",
					"comment_text": text,
					"resolved":     false,
					"date":         1234567890000,
				},
			},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(resp)
	})
	ts.Register("DELETE", "/v2/comment/tc-md", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	config := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}

resource "clickup_task_comment" "test" {
  task_id          = "123"
  comment_markdown = "**bold**"
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_id", "tc-md"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_markdown", "**bold**"),
					resource.TestCheckResourceAttr("clickup_task_comment.test", "comment_text", "rendered: **bold**"),
				),
			},
		},
	})

	mu.Lock()
	payload := createPayload
	mu.Unlock()
	if payload["comment_markdown"] != "**bold**" {
		t.Fatalf("expected create body to contain comment_markdown, got %v", payload)
	}
	if _, ok := payload["comment_text"]; ok {
		t.Fatalf("expected create body to omit comment_text, got %v", payload)
	}
}
