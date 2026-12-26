package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDataSourceNameAndCamelToSnake(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"GetWorkspaceplan":      "workspace_plan",
		"GetTeams1":             "user_groups",
		"GetTask'sTimeinStatus": "task_time_in_status",
		"GetCustomTaskTypes":    "custom_task_types",
		"SearchDocsPublic":      "docs",
		"getFilteredTeamTasks":  "filtered_team_tasks",
		"GetAuthorizedUser":     "authorized_user",
	}
	for in, want := range cases {
		if got := dataSourceName(in); got != want {
			t.Errorf("dataSourceName(%q) = %q, want %q", in, got, want)
		}
	}
}

func jsonObjResponse() map[string]any {
	return map[string]any{
		"200": map[string]any{
			"content": map[string]any{
				"application/json": map[string]any{"schema": map[string]any{"type": "object"}},
			},
		},
	}
}

func TestDiscoverDataSourcesAndResources(t *testing.T) {
	t.Parallel()
	const keyOpID = "operationId"
	spec := map[string]any{
		"paths": map[string]any{
			"/v2/team/{team_Id}/space": map[string]any{
				"post": map[string]any{keyOpID: "CreateSpace"},
			},
			"/v2/space/{space_id}": map[string]any{
				"get": map[string]any{
					keyOpID: "GetSpace",
					"parameters": []any{
						map[string]any{"name": "space_id", "in": "path"},
						map[string]any{"name": "next_cursor", "in": "query"},
					},
					"responses": jsonObjResponse(),
				},
				"put":    map[string]any{keyOpID: "UpdateSpace"},
				"delete": map[string]any{keyOpID: "DeleteSpace"},
			},
			"/v2/conflict/{id}": map[string]any{
				"get": map[string]any{
					keyOpID: "GetConflict",
					"parameters": []any{
						map[string]any{"name": "id", "in": "path"},
						map[string]any{"name": "ID", "in": "query"},
					},
					"responses": jsonObjResponse(),
				},
			},
			"/v2/empty": map[string]any{
				"get": map[string]any{keyOpID: "GetEmpty", "responses": map[string]any{}},
			},
			"/v2/folder/{folder_id}": map[string]any{
				"get": map[string]any{keyOpID: "GetFolder", "responses": jsonObjResponse()},
			},
		},
	}

	cfg := discover(spec)
	assertDiscoveredConfig(t, cfg)
}

func assertDiscoveredConfig(t *testing.T, cfg map[string]any) {
	t.Helper()
	ds := cfg["data_sources"].(map[string]any)
	if _, ok := ds["space"]; !ok {
		t.Fatalf("expected space data source, got %v", ds)
	}
	for _, skipped := range []string{"conflict", "empty", "folder"} {
		if _, ok := ds[skipped]; ok {
			t.Errorf("expected %s data source to be skipped", skipped)
		}
	}
	ignores := ds["space"].(map[string]any)["schema"].(map[string]any)["ignores"].([]string)
	if !slices.Equal(ignores, []string{"next_cursor"}) {
		t.Fatalf("unexpected ignores: %v", ignores)
	}
	res := cfg["resources"].(map[string]any)
	if _, ok := res["space"]; !ok {
		t.Fatalf("expected space resource, got %v", res)
	}
	if _, ok := res["folderless_list"]; !ok {
		t.Fatalf("expected manual folderless_list resource, got %v", res)
	}
	if got := res["space"].(map[string]any)["create"].(map[string]any)["path"]; got != "/v2/team/{team_id}/space" {
		t.Fatalf("expected normalized create path, got %v", got)
	}
}

func TestMergeUpdateIntoCreate(t *testing.T) {
	t.Parallel()
	spec := map[string]any{
		"paths": map[string]any{
			"/v2/list/{list_id}/task": map[string]any{
				"post": map[string]any{
					"requestBody": map[string]any{
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"required": []any{"name", "assignees", "parent"},
									"properties": map[string]any{
										"name":      map[string]any{"type": "string"},
										"assignees": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
										"parent":    map[string]any{"type": "integer"},
									},
								},
							},
						},
					},
				},
			},
			"/v2/task/{task_id}": map[string]any{
				"put": map[string]any{
					"requestBody": map[string]any{
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"properties": map[string]any{
										"assignees": map[string]any{
											"type":     "object",
											"required": []any{"add"},
											"properties": map[string]any{
												"add": map[string]any{"type": "array"},
												"rem": map[string]any{"type": "array"},
											},
										},
										"parent":   map[string]any{"type": "string"},
										"archived": map[string]any{"type": "boolean"},
										"watchers": map[string]any{"type": "object", "required": []any{"add"}, "properties": map[string]any{"add": map[string]any{}, "rem": map[string]any{}}},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	res := map[string]any{
		"create": map[string]any{"path": "/v2/list/{list_id}/task", "method": "post"},
		"update": map[string]any{"path": "/v2/task/{task_id}", "method": "put"},
	}

	mergeUpdateIntoCreate(spec, res)
	body := schemaBodyProperties(lookupOp(spec, res, "create"))
	props := body["properties"].(map[string]any)
	req := body["required"].([]any)
	if len(req) != 1 || req[0] != "name" {
		t.Fatalf("expected only 'name' required after promotion, got %v", req)
	}
	assignees := props["assignees"].(map[string]any)
	if assignees["type"] != "object" {
		t.Fatalf("expected assignees promoted to object, got %v", assignees)
	}
	if _, hasReq := assignees["required"]; hasReq {
		t.Fatalf("expected promoted add/rem object to drop required, got %v", assignees)
	}
	if props["parent"].(map[string]any)["type"] != "string" {
		t.Fatalf("expected parent promoted to string, got %v", props["parent"])
	}
	if _, ok := props["archived"]; !ok {
		t.Fatal("expected update-only field archived to be merged")
	}
	if _, hasReq := props["watchers"].(map[string]any)["required"]; hasReq {
		t.Fatal("expected update-only add/rem object watchers to drop required")
	}
}

func TestRunCLI(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "spec.json")
	cfgPath := filepath.Join(dir, "config.yml")
	mergedPath := filepath.Join(dir, "merged.json")
	if err := os.WriteFile(specPath, []byte(`{"openapi":"3.1.0","paths":{}}`), filePerm); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{specPath, cfgPath, mergedPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed (%d): %s", code, stderr.String())
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("unmarshal config: %v", err)
	}
	if _, ok := cfg["resources"].(map[string]any)["folderless_list"]; !ok {
		t.Fatalf("expected folderless_list in config, got %v", cfg)
	}
	if code := run([]string{"one", "two"}, &stdout, &stderr); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
}
