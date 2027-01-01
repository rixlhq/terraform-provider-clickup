// Command patchcodespec post-processes provider_code_spec.json to fix
// terraform-plugin-codegen-openapi limitations for ClickUp task custom fields.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const (
	filePerm             = 0o644
	customFieldValueDesc = "JSON-encoded custom field value. Use jsonencode() for non-string values."
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		_, _ = fmt.Fprintf(stderr, "usage: patchcodespec <provider_code_spec.json>\n")
		return 1
	}
	path := args[0]

	raw, err := os.ReadFile(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: read %s: %v\n", path, err)
		return 1
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var spec map[string]any
	if err := dec.Decode(&spec); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: decode %s: %v\n", path, err)
		return 1
	}

	patchTaskCustomFields(spec)
	patchSensitiveFields(spec)

	out, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: marshal %s: %v\n", path, err)
		return 1
	}
	out = append(out, '\n')
	if err := os.WriteFile(path, out, filePerm); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: write %s: %v\n", path, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "patched %s\n", path)
	return 0
}

func patchTaskCustomFields(spec map[string]any) {
	resources, _ := spec["resources"].([]any)
	for _, item := range resources {
		resource, ok := item.(map[string]any)
		if !ok || resource["name"] != "task" {
			continue
		}
		schema, _ := resource["schema"].(map[string]any)
		attrs, _ := schema["attributes"].([]any)
		for _, attrItem := range attrs {
			attr, ok := attrItem.(map[string]any)
			if !ok || attr["name"] != "custom_fields" {
				continue
			}
			listNested, _ := attr["list_nested"].(map[string]any)
			nested, ok := listNested["nested_object"].(map[string]any)
			if !ok {
				continue
			}
			nested["attributes"] = rewriteCustomFieldAttrs(nested["attributes"])
		}
	}
}

func rewriteCustomFieldAttrs(raw any) []any {
	attrs, _ := raw.([]any)
	out := make([]any, 0, len(attrs))
	for _, item := range attrs {
		attr, ok := item.(map[string]any)
		if !ok {
			out = append(out, item)
			continue
		}
		switch attr["name"] {
		case "value":
			out = append(out, map[string]any{
				"name": "value",
				"string": map[string]any{
					"computed_optional_required": "computed_optional",
					"description":                customFieldValueDesc,
				},
			})
		case "value_options":
			// Drop the button-only value_options wrapper; it is not useful
			// through the generic resource and complicates the schema.
			continue
		case "id":
			// A required nested attribute makes Terraform plan a removal of
			// the unconfigured fields that the API returns.
			if str, ok := attr["string"].(map[string]any); ok {
				str["computed_optional_required"] = "computed_optional"
			}
			out = append(out, attr)
		default:
			out = append(out, attr)
		}
	}
	return out
}

type sensitiveFieldTarget struct {
	section string
	name    string
	path    []string
}

var sensitiveFieldTargets = []sensitiveFieldTarget{
	{section: "datasources", name: "webhooks", path: []string{"webhooks", "secret"}},
	{section: "datasources", name: "tasks", path: []string{"tasks", "sharing", "token"}},
}

func patchSensitiveFields(spec map[string]any) {
	for _, target := range sensitiveFieldTargets {
		items, _ := spec[target.section].([]any)
		for _, item := range items {
			entry, ok := item.(map[string]any)
			if !ok || entry["name"] != target.name {
				continue
			}
			schema, _ := entry["schema"].(map[string]any)
			attrs, _ := schema["attributes"].([]any)
			markSensitive(attrs, target.path)
		}
	}
}

func markSensitive(attrs []any, path []string) {
	if len(path) == 0 {
		return
	}
	for _, item := range attrs {
		attr, ok := item.(map[string]any)
		if !ok || attr["name"] != path[0] {
			continue
		}
		if len(path) == 1 {
			if strDef, ok := attr["string"].(map[string]any); ok {
				strDef["sensitive"] = true
			}
			return
		}
		if ln, ok := attr["list_nested"].(map[string]any); ok {
			if no, ok := ln["nested_object"].(map[string]any); ok {
				subAttrs, _ := no["attributes"].([]any)
				markSensitive(subAttrs, path[1:])
			}
		} else if sn, ok := attr["single_nested"].(map[string]any); ok {
			subAttrs, _ := sn["attributes"].([]any)
			markSensitive(subAttrs, path[1:])
		}
		return
	}
}
