package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func sampleCompositionSpec() map[string]any {
	return map[string]any{
		"openapi": "3.1.0",
		"components": map[string]any{
			"schemas": map[string]any{
				"Cycle": map[string]any{"$ref": "#/components/schemas/Cycle"},
				"Tag": map[string]any{
					"type":  "object",
					"title": "Shared",
					"properties": map[string]any{
						"label": map[string]any{"type": []any{keyString, "null"}},
						"empty": map[string]any{"type": []any{"null"}},
					},
				},
			},
		},
		"paths": map[string]any{
			"/v2/team/{team_Id}/task": map[string]any{
				"parameters": []any{
					map[string]any{"name": "team_Id", "in": "path", "schema": map[string]any{"type": keyString}},
					map[string]any{"name": "shared", "in": "query", "schema": map[string]any{"type": keyString}},
				},
				"post": map[string]any{
					"parameters": []any{
						map[string]any{"name": "shared", "in": "query", "description": "override", "schema": map[string]any{"type": "integer"}},
					},
					"requestBody": map[string]any{
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"type":  "object",
									"title": "Shared",
									"allOf": []any{
										map[string]any{"$ref": "#/components/schemas/Tag"},
										map[string]any{
											"type":       "object",
											"required":   []any{"name"},
											"properties": map[string]any{"name": map[string]any{"type": keyString}},
										},
									},
									"properties": map[string]any{
										"priority": map[string]any{
											"oneOf": []any{
												map[string]any{"type": "integer", "enum": []any{1}},
												map[string]any{"type": keyString, "enum": []any{"none"}},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func TestPrepareNormalizesPathsRefsTitlesAndComposition(t *testing.T) {
	t.Parallel()
	got := prepare(sampleCompositionSpec())
	paths := got["paths"].(map[string]any)
	pathItem, ok := paths["/v2/team/{team_id}/task"].(map[string]any)
	if !ok {
		t.Fatalf("expected normalized path key, got %v", paths)
	}
	if _, stillHas := pathItem["parameters"]; stillHas {
		t.Fatal("expected path-level parameters to be removed after merging")
	}
	post := pathItem["post"].(map[string]any)
	params := post["parameters"].([]any)
	if len(params) != 2 || params[1].(map[string]any)["description"] != "override" {
		t.Fatalf("unexpected merged parameters: %v", params)
	}
	assertPreparedSchemas(t, got, post)
}

func assertPreparedSchemas(t *testing.T, got, post map[string]any) {
	t.Helper()
	schemas := got["components"].(map[string]any)["schemas"].(map[string]any)
	if cycle := schemas["Cycle"].(map[string]any); cycle["type"] != "object" {
		t.Fatalf("expected cycle to collapse to object, got %v", cycle)
	}
	tag := schemas["Tag"].(map[string]any)
	if tag["title"] != "Shared" {
		t.Fatalf("unexpected Tag title: %v", tag["title"])
	}
	tagProps := tag["properties"].(map[string]any)
	if tagProps["label"].(map[string]any)["type"] != keyString || tagProps["empty"].(map[string]any)["type"] != keyString {
		t.Fatalf("unexpected normalized nullable types: %v", tagProps)
	}
	bodySchema := post["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	if bodySchema["title"] != "Shared_1" || bodySchema["type"] != "object" {
		t.Fatalf("unexpected body schema title/type: %v", bodySchema)
	}
	if props := bodySchema["properties"].(map[string]any); props["priority"].(map[string]any)["type"] != keyString {
		t.Fatalf("expected int|string oneOf to normalize to string, got %v", props["priority"])
	}
}

func TestRunCLI(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.json")
	outPath := filepath.Join(dir, "out.json")
	raw := `{"openapi":"3.1.0","components":{"schemas":{}},"paths":{"/v2/team/{team_Id}":{"get":{"parameters":[{"name":"team_Id","in":"path"}]}}}}`
	if err := os.WriteFile(inPath, []byte(raw), filePerm); err != nil {
		t.Fatalf("write input: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{inPath, outPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed (%d): %s", code, stderr.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	paths := parsed["paths"].(map[string]any)
	if _, ok := paths["/v2/team/{team_id}"]; !ok {
		t.Fatalf("expected normalized path in output, got %v", paths)
	}
	if code := run([]string{"only-one-arg"}, &stdout, &stderr); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
}

func TestDecodeJSONPointerAndNormalizeRefs(t *testing.T) {
	t.Parallel()
	if got := decodeJSONPointer("a~1b~0c"); got != "a/b~c" {
		t.Fatalf("unexpected decoded pointer: %q", got)
	}
	spec := map[string]any{
		"paths": map[string]any{
			"/v2/team/{team_id}": map[string]any{
				"get": map[string]any{
					"responses": map[string]any{
						"200": map[string]any{"$ref": "#/paths/~1v2~1team~1{team_Id}/schema"},
					},
				},
			},
		},
	}
	normalizeRefs(spec)
	ref := spec["paths"].(map[string]any)["/v2/team/{team_id}"].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["$ref"].(string)
	if ref != "#/paths/~1v2~1team~1{team_id}/schema" {
		t.Fatalf("unexpected normalized ref: %q", ref)
	}
}
