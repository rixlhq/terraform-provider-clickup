package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaseConversions(t *testing.T) {
	t.Parallel()
	if got := snakeToPascal("folderless_list"); got != "FolderlessList" {
		t.Fatalf("unexpected pascal: %q", got)
	}
	if got := snakeToCamel("time_entry_HTTP"); got != "TimeEntryHTTP" {
		t.Fatalf("unexpected camel: %q", got)
	}
	if got := snakeToPascal("time_entry_HTTP"); got != "TimeEntryHttp" {
		t.Fatalf("unexpected pascal lowering: %q", got)
	}
}

func TestTransforms(t *testing.T) {
	t.Parallel()
	createOp := opDoc{
		requestBody: orderedSchema{
			keys: []string{"name", "assignees", "parent", "tags", "custom_fields"},
			properties: map[string]any{
				"name":      map[string]any{"type": "string"},
				"assignees": map[string]any{"type": "array"},
				"parent":    map[string]any{"type": "integer"},
				"tags":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"custom_fields": map[string]any{
					"type":  "array",
					"items": map[string]any{"properties": map[string]any{"value": map[string]any{}}},
				},
			},
		},
	}
	updateOp := opDoc{
		requestBody: orderedSchema{
			keys: []string{"assignees", "parent", "custom_fields"},
			properties: map[string]any{
				"assignees": map[string]any{
					"type":       "object",
					"properties": map[string]any{"add": map[string]any{}, "rem": map[string]any{}},
				},
				"parent": map[string]any{"type": "string"},
				"custom_fields": map[string]any{
					"type":  "array",
					"items": map[string]any{"properties": map[string]any{"value": map[string]any{}}},
				},
			},
		},
	}
	readOp := opDoc{
		readResponse: map[string]any{
			"assignees": map[string]any{"type": "array"},
			"status":    map[string]any{"type": "object"},
			"tags":      map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"custom_fields": map[string]any{
				"type":  "array",
				"items": map[string]any{"properties": map[string]any{"value": map[string]any{}}},
			},
		},
	}

	ct := buildCreateTransforms(createOp, updateOp)
	if ct["assignees"] != "extractAddList" || ct["parent"] != "stringToInt" || ct["custom_fields"] != "parseCustomFieldValues" {
		t.Fatalf("unexpected create transforms: %v", ct)
	}
	ut := buildUpdateTransforms(updateOp)
	if ut["custom_fields"] != "parseCustomFieldValues" {
		t.Fatalf("unexpected update transforms: %v", ut)
	}
	rt := buildReadTransforms(createOp, updateOp, readOp)
	if rt["assignees"] != "listToAddRemObject" || rt["custom_fields"] != "stringifyCustomFieldValues" || rt["tags"] != "tagObjectsToStrings" {
		t.Fatalf("unexpected read transforms: %v", rt)
	}
}

func TestEmitDataSourcesAndResources(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, pkg := range []string{"datasource_space", "resource_goal"} {
		if err := os.MkdirAll(filepath.Join(dir, pkg), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", pkg, err)
		}
	}
	const keyMethod = "method"
	cfg := map[string]any{
		"data_sources": map[string]any{
			"space":   map[string]any{"read": map[string]any{"path": "/v2/space/{space_Id}", keyMethod: "get"}},
			"missing": map[string]any{"read": map[string]any{"path": "/v2/missing", keyMethod: "get"}},
		},
		"resources": map[string]any{
			"goal": map[string]any{
				"create": map[string]any{"path": "/v2/team/{team_id}/goal", keyMethod: "post"},
				"read":   map[string]any{"path": "/v2/goal/{goal_id}", keyMethod: "get"},
				"update": map[string]any{"path": "/v2/goal/{goal_id}", keyMethod: "put"},
				"delete": map[string]any{"path": "/v2/goal/{goal_id}", keyMethod: "delete"},
			},
			"folder": map[string]any{},
		},
	}
	specRaw := []byte(`{"paths":{"/v2/team/{team_id}/goal":{"post":{"requestBody":{"content":{"application/json":{"schema":{"properties":{"zeta":{},"alpha":{}}}}}}}}}}`)
	spec, err := decodeSpecOrdered(specRaw)
	if err != nil {
		t.Fatalf("decodeSpecOrdered: %v", err)
	}

	var stderr bytes.Buffer
	dsCode := emitDataSources(cfg, dir, &stderr)
	if !strings.Contains(dsCode, `path:       "/v2/space/{space_id}"`) || !strings.Contains(stderr.String(), "missing") {
		t.Fatalf("unexpected datasource output:\n%s\nstderr:\n%s", dsCode, stderr.String())
	}

	resCode, err := emitResources(cfg, spec, dir, &stderr)
	if err != nil {
		t.Fatalf("emitResources: %v", err)
	}
	for _, want := range []string{
		`createBodyFields: []string{"zeta", "alpha"}`,
		`"owners": userObjectsToIntList`,
		`readResponseRoot: "goal"`,
		`newViewResource`,
	} {
		if !strings.Contains(resCode, want) {
			t.Errorf("expected resource output to contain %q, got:\n%s", want, resCode)
		}
	}
}

func TestValidateMethodsRejectsInvalid(t *testing.T) {
	t.Parallel()
	if err := validateMethods("x", "put", "get", "put", "delete"); err == nil {
		t.Fatal("expected error for non-post create method")
	}
	if err := validateMethods("x", "post", "get", "post", "delete"); err == nil {
		t.Fatal("expected error for invalid update method")
	}
	if err := validateMethods("x", "post", "get", "patch", "delete"); err != nil {
		t.Fatalf("unexpected error for patch update: %v", err)
	}
}
