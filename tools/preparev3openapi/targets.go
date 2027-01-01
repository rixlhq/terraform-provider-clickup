package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

const schemaRefPrefix = "#/components/schemas/"

// targetSchemas returns the JSON pointers of the schemas to rewrite: numeric
// schemas of "*_id" path parameters. A component schema qualifies only when
// nothing but such parameters references it.
func targetSchemas(spec map[string]any) []string {
	var targets []string
	components := object(object(spec["components"])["schemas"])
	pathRefs := map[string]int{}

	for path, item := range object(spec["paths"]) {
		for pointer, param := range parameters(item, "/paths/"+escape(path)) {
			name, _ := param["name"].(string)
			if param["in"] != "path" || !strings.HasSuffix(name, "_id") {
				continue
			}
			schema := object(param["schema"])
			if ref, ok := schema["$ref"].(string); ok {
				pathRefs[strings.TrimPrefix(ref, schemaRefPrefix)]++
			} else if isPlainNumber(schema) {
				targets = append(targets, pointer+"/schema")
			}
		}
	}

	allRefs := map[string]int{}
	countRefs(spec, allRefs)
	for name, uses := range pathRefs {
		if allRefs[name] == uses && isPlainNumber(object(components[name])) {
			targets = append(targets, "/components/schemas/"+escape(name))
		}
	}
	return targets
}

// parameters maps JSON pointers to the parameters of a path item and its operations.
func parameters(item any, pointer string) map[string]map[string]any {
	out := map[string]map[string]any{}
	collect := func(owner any, pointer string) {
		list, _ := object(owner)["parameters"].([]any)
		for i, param := range list {
			out[pointer+"/parameters/"+strconv.Itoa(i)] = object(param)
		}
	}
	collect(item, pointer)
	for method, operation := range object(item) {
		collect(operation, pointer+"/"+escape(method))
	}
	return out
}

func countRefs(v any, counts map[string]int) {
	switch value := v.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok {
			counts[strings.TrimPrefix(ref, schemaRefPrefix)]++
		}
		for _, child := range value {
			countRefs(child, counts)
		}
	case []any:
		for _, child := range value {
			countRefs(child, counts)
		}
	}
}

func isPlainNumber(schema map[string]any) bool {
	_, hasFormat := schema["format"]
	return schema["type"] == "number" && !hasFormat
}

func object(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return m
}

// escape encodes a JSON pointer token.
func escape(token string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(token)
}

func decode(raw []byte) (map[string]any, error) {
	var spec map[string]any
	err := json.Unmarshal(raw, &spec)
	return spec, err
}
