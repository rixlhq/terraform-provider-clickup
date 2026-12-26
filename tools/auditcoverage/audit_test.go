package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditV2ExactMatchingNoFalsePositives(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	provDir := filepath.Join(dir, "provider")
	if err := os.MkdirAll(provDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	specPath := filepath.Join(dir, "v2.json")
	spec := `{
  "paths": {
    "/v2/oauth/token": {"post": {"operationId": "GetAccessToken"}},
    "/v2/task/{task_id}": {
      "get": {"operationId": "GetTask"},
      "put": {"operationId": "UpdateTask"},
      "delete": {"operationId": "DeleteTask"}
    },
    "/v2/task/{task_id}/comment": {
      "get": {"operationId": "GetTaskComments"},
      "post": {"operationId": "CreateTaskComment"}
    },
    "/v2/team/{team_id}/webhook": {
      "post": {"operationId": "CreateWebhook"},
      "get": {"operationId": "GetWebhooks"}
    },
    "/v2/comment/{comment_id}/reply": {
      "post": {"operationId": "CreateThreadedComment"}
    }
  }
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	src := `package provider
var manualFactories = []func() any{
	newRawJSONDataSource("task", "/v2/task/{task_id}"),
}
func example() {
	// Stray string literal must NOT mark any method as implemented.
	_ = "/v2/task/{task_id}"
	_ = &genericResource{
		createPath:   "/v2/comment/{parent_comment_id}/reply",
		updatePath:   "/v2/task/{task_id}",
		updateMethod: "put",
	}
	_ = &associationResource{
		createPath: "/v2/task/{task_id}/comment",
	}
}
func createHook(r *hook) {
	path := "/v2/team/" + r.teamID + "/webhook"
	_, _ = r.client.Post(nil, path, nil)
}
`
	if err := os.WriteFile(filepath.Join(provDir, "sample.go"), []byte(src), 0o644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}

	var stderr bytes.Buffer
	rep, err := auditV2(options{
		v2SpecPath:  specPath,
		configPath:  filepath.Join(dir, "missing_config.yml"),
		providerDir: provDir,
	}, &stderr)
	if err != nil {
		t.Fatalf("auditV2 failed: %v", err)
	}
	if !strings.Contains(stderr.String(), "warning:") {
		t.Errorf("expected warning for missing config, got %q", stderr.String())
	}
	// Total excludes /v2/oauth/token => 8 endpoints.
	// Implemented: GET /v2/task/{}, PUT /v2/task/{}, POST /v2/comment/{}/reply,
	// POST /v2/task/{}/comment, POST /v2/team/{}/webhook => 5.
	// Missing: DELETE /v2/task/{}, GET /v2/task/{}/comment, GET /v2/team/{}/webhook => 3.
	if rep.total != 8 || rep.implemented != 5 {
		t.Fatalf("got total=%d implemented=%d, want total=8 implemented=5; missing=%+v", rep.total, rep.implemented, rep.missing)
	}
}

func TestAuditV3MatchesClientCallsOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	provDir := filepath.Join(dir, "provider")
	if err := os.MkdirAll(provDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	specPath := filepath.Join(dir, "v3.json")
	spec := `{
  "paths": {
    "/v3/workspaces/{workspace_id}/chat/channels": {
      "get": {"operationId": "getChatChannels"},
      "post": {"operationId": "createChatChannel"}
    },
    "/v3/workspaces/{workspace_id}/auditlogs": {
      "post": {"operationId": "queryAuditLog"}
    }
  }
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	v3Src := `package provider
import "github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
func useV3(r *chatRes, d *auditDS) {
	_, _ = r.client.CreateChatChannel(nil, nil, clickupv3.CreateChatChannelParams{})
	_, _ = d.client.QueryAuditLog(nil, nil, clickupv3.QueryAuditLogParams{})
}
`
	v2Src := `package provider
func useV2(r *otherRes) {
	_, _ = r.client.GetChatChannels(nil)
}
`
	if err := os.WriteFile(filepath.Join(provDir, "v3.go"), []byte(v3Src), 0o644); err != nil {
		t.Fatalf("write v3.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(provDir, "v2.go"), []byte(v2Src), 0o644); err != nil {
		t.Fatalf("write v2.go: %v", err)
	}

	rep, err := auditV3(options{v3SpecPath: specPath, providerDir: provDir})
	if err != nil {
		t.Fatalf("auditV3 failed: %v", err)
	}
	if rep.total != 3 || rep.implemented != 2 {
		t.Fatalf("got total=%d implemented=%d, want total=3 implemented=2; missing=%+v", rep.total, rep.implemented, rep.missing)
	}
}

func TestRunAllAndInvalidTarget(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	provDir := filepath.Join(dir, "provider")
	if err := os.MkdirAll(provDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	v2 := filepath.Join(dir, "v2.json")
	v3 := filepath.Join(dir, "v3.json")
	if err := os.WriteFile(v2, []byte(`{"paths":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(v3, []byte(`{"paths":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--target", "all", "--v2-spec", v2, "--v3-spec", v3, "--config", "", "--provider-dir", provDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run failed (%d): %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "# ClickUp API V2") || !strings.Contains(stdout.String(), "# ClickUp API V3") {
		t.Fatalf("expected both V2 and V3 sections, got:\n%s", stdout.String())
	}
	if code := run([]string{"--target", "v9"}, &stdout, &stderr); code == 0 {
		t.Fatal("expected non-zero exit for invalid target")
	}
}
