package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	sampleBaseline = `{
  "openapi": "3.0.0",
  "info": {"title": "ClickUp Public API v3", "version": "2.0"},
  "paths": {
    "/api/v3/workspaces/{workspace_id}/tasks": {
      "get": {
        "summary": "List tasks",
        "parameters": [
          {"name": "limit", "in": "query", "required": false, "schema": {"type": "integer", "maximum": 100}}
        ],
        "responses": {"200": {"description": "OK"}}
      }
    },
    "/api/v3/old": {
      "delete": {"summary": "Old endpoint", "responses": {"204": {"description": "Deleted"}}}
    }
  },
  "components": {
    "schemas": {
      "Task": {
        "type": "object",
        "required": ["id"],
        "properties": {
          "id": {"type": "string"},
          "legacyName": {"type": "string"},
          "status": {"type": "string", "enum": ["OPEN", "CLOSED"]}
        }
      }
    }
  }
}`

	sampleReordered = `{
  "paths": {
    "/api/v3/old": {"delete": {"responses": {"204": {"description": "Deleted"}}, "summary": "Old endpoint"}},
    "/api/v3/workspaces/{workspace_id}/tasks": {
      "get": {
        "responses": {"200": {"description": "OK"}},
        "parameters": [
          {"schema": {"maximum": 100, "type": "integer"}, "required": false, "in": "query", "name": "limit"}
        ],
        "summary": "List tasks"
      }
    }
  },
  "components": {
    "schemas": {
      "Task": {
        "properties": {
          "status": {"enum": ["OPEN", "CLOSED"], "type": "string"},
          "legacyName": {"type": "string"},
          "id": {"type": "string"}
        },
        "required": ["id"],
        "type": "object"
      }
    }
  },
  "info": {"version": "2.1", "title": "ClickUp Public API v3"},
  "openapi": "3.0.0"
}`

	sampleDrifted = `{
  "openapi": "3.0.0",
  "info": {"title": "ClickUp Public API v3", "version": "2.2"},
  "paths": {
    "/api/v3/workspaces/{workspace_id}/tasks": {
      "get": {
        "summary": "List tasks",
        "deprecated": true,
        "parameters": [
          {"name": "limit", "in": "query", "required": false, "schema": {"type": "integer", "maximum": 50}}
        ],
        "responses": {"200": {"description": "OK"}}
      }
    },
    "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags": {
      "get": {"summary": "Get task tags", "responses": {"200": {"description": "OK"}}}
    }
  },
  "components": {
    "schemas": {
      "Task": {
        "type": "object",
        "required": ["id", "name"],
        "properties": {
          "id": {"type": "string"},
          "name": {"type": "string"},
          "status": {"type": "string", "enum": ["OPEN", "CLOSED", "BLOCKED"], "deprecated": true}
        }
      }
    }
  }
}`
)

func TestDiffVersionOnlyBumpAndKeyOrder(t *testing.T) {
	t.Parallel()
	report, err := diffSpecs([]byte(sampleBaseline), []byte(sampleReordered))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if report.HasDrift {
		t.Fatalf("expected no drift for version-only bump, got: %s", renderMarkdown(report))
	}
	if report.LiveVersion != "2.1" {
		t.Fatalf("expected live version 2.1, got %q", report.LiveVersion)
	}
}

func TestDiffEndpointsAndConstraintsAndEnums(t *testing.T) {
	t.Parallel()
	report, err := diffSpecs([]byte(sampleBaseline), []byte(sampleDrifted))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if !report.HasDrift {
		t.Fatal("expected drift to be detected")
	}
	report.Target = "v3"
	report.DisplayName = "ClickUp API v3"

	assertContains(t, report.AddedEndpoints, "GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags")
	assertContains(t, report.RemovedEndpoints, "DELETE /api/v3/old")

	md := renderMarkdown(report)
	assertReportContains(t, md,
		"<!-- openapi-drift-report:v3 -->",
		"<!-- openapi-drift-fingerprint:"+reportFingerprint(report)+" -->",
		"## ClickUp API v3 OpenAPI Drift Report",
		"2.2",
		"GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags",
		"DELETE /api/v3/old",
		"marked deprecated",
		"constraint `maximum` changed: `100` -> `50`",
		"Property `name` added",
		"Property `legacyName` removed",
		"Property `status`: marked deprecated",
		"enum values added: `\"BLOCKED\"`",
		"required fields added: `name`",
		"go run ./tools/openapidrift --target v3 --update-baseline",
	)
}

func TestDiffOtherTopLevelChanges(t *testing.T) {
	t.Parallel()
	live := strings.Replace(sampleBaseline, `"title": "ClickUp Public API v3"`, `"title": "ClickUp API"`, 1)
	report, err := diffSpecs([]byte(sampleBaseline), []byte(live))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if !report.HasDrift {
		t.Fatal("expected drift when info.title changes")
	}
	assertContains(t, report.OtherChanges, "Top-level `info` changed")
}

func TestParseSpecRejectsMissingOpenAPIField(t *testing.T) {
	t.Parallel()
	if _, _, err := parseSpec([]byte(`{"info":{"version":"1.0"}}`)); err == nil {
		t.Fatal("expected error for document without openapi field")
	}
}

func assertContains(t *testing.T, items []string, want string) {
	t.Helper()
	if !slices.Contains(items, want) {
		t.Fatalf("expected %q in %v", want, items)
	}
}

func assertReportContains(t *testing.T, report string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(report, want) {
			t.Errorf("expected report to contain %q\nfull report:\n%s", want, report)
		}
	}
}
