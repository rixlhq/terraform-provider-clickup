package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPatchTaskCustomFields(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "provider_code_spec.json")
	input := `{
  "resources": [
    {
      "name": "task",
      "schema": {
        "attributes": [
          {
            "name": "custom_fields",
            "list_nested": {
              "nested_object": {
                "attributes": [
                  {"name": "id", "string": {"computed_optional_required": "required"}},
                  {"name": "value", "bool": {"computed_optional_required": "optional"}},
                  {"name": "value_options", "single_nested": {}}
                ]
              }
            }
          }
        ]
      }
    },
    {
      "name": "list",
      "schema": {
        "attributes": [
          {"name": "custom_fields", "list_nested": {"nested_object": {"attributes": [{"name": "value_options", "single_nested": {}}]}}}
        ]
      }
    }
  ]
}`
	if err := os.WriteFile(path, []byte(input), filePerm); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed (%d): %s", code, stderr.String())
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	resources := spec["resources"].([]any)
	taskAttrs := resources[0].(map[string]any)["schema"].(map[string]any)["attributes"].([]any)[0].(map[string]any)["list_nested"].(map[string]any)["nested_object"].(map[string]any)["attributes"].([]any)
	if len(taskAttrs) != 2 {
		t.Fatalf("expected 2 task custom_field attrs (value_options removed), got %d: %v", len(taskAttrs), taskAttrs)
	}
	idDef := taskAttrs[0].(map[string]any)["string"].(map[string]any)
	if idDef["computed_optional_required"] != "computed_optional" {
		t.Fatalf("unexpected patched id attr: %v", idDef)
	}
	valAttr := taskAttrs[1].(map[string]any)
	strDef, ok := valAttr["string"].(map[string]any)
	if !ok || strDef["computed_optional_required"] != "computed_optional" || strDef["description"] != customFieldValueDesc {
		t.Fatalf("unexpected patched value attr: %v", valAttr)
	}

	listAttrs := resources[1].(map[string]any)["schema"].(map[string]any)["attributes"].([]any)[0].(map[string]any)["list_nested"].(map[string]any)["nested_object"].(map[string]any)["attributes"].([]any)
	if len(listAttrs) != 1 {
		t.Fatalf("expected non-task resource to remain untouched, got %v", listAttrs)
	}
}

func TestPatchSensitiveFields(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "provider_code_spec.json")
	input := `{
  "datasources": [
    {
      "name": "webhooks",
      "schema": {
        "attributes": [
          {
            "name": "webhooks",
            "list_nested": {
              "nested_object": {
                "attributes": [
                  {"name": "secret", "string": {"computed_optional_required": "computed"}},
                  {"name": "endpoint", "string": {"computed_optional_required": "computed"}}
                ]
              }
            }
          }
        ]
      }
    },
    {
      "name": "tasks",
      "schema": {
        "attributes": [
          {
            "name": "tasks",
            "list_nested": {
              "nested_object": {
                "attributes": [
                  {
                    "name": "sharing",
                    "single_nested": {
                      "attributes": [
                        {"name": "token", "string": {"computed_optional_required": "computed"}}
                      ]
                    }
                  }
                ]
              }
            }
          }
        ]
      }
    }
  ]
}`
	if err := os.WriteFile(path, []byte(input), filePerm); err != nil {
		t.Fatalf("write input: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed (%d): %s", code, stderr.String())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	ds := spec["datasources"].([]any)
	whAttrs := ds[0].(map[string]any)["schema"].(map[string]any)["attributes"].([]any)[0].(map[string]any)["list_nested"].(map[string]any)["nested_object"].(map[string]any)["attributes"].([]any)
	if whAttrs[0].(map[string]any)["string"].(map[string]any)["sensitive"] != true {
		t.Fatalf("expected webhooks.secret to be sensitive, got %v", whAttrs[0])
	}
	if _, has := whAttrs[1].(map[string]any)["string"].(map[string]any)["sensitive"]; has {
		t.Fatalf("expected webhooks.endpoint to remain untouched, got %v", whAttrs[1])
	}
	tokAttr := ds[1].(map[string]any)["schema"].(map[string]any)["attributes"].([]any)[0].(map[string]any)["list_nested"].(map[string]any)["nested_object"].(map[string]any)["attributes"].([]any)[0].(map[string]any)["single_nested"].(map[string]any)["attributes"].([]any)[0].(map[string]any)
	if tokAttr["string"].(map[string]any)["sensitive"] != true {
		t.Fatalf("expected tasks.sharing.token to be sensitive, got %v", tokAttr)
	}
}

func TestRunMissingArgs(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code == 0 {
		t.Fatal("expected non-zero exit when path argument is missing")
	}
}
