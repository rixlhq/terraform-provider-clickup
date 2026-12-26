package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	keyType       = "type"
	keyObject     = "object"
	keyString     = "string"
	keyProperties = "properties"
	keyRequired   = "required"
	keyEnum       = "enum"
	keyRef        = "$ref"
	keyPaths      = "paths"
	keyComponents = "components"
	keySchemas    = "schemas"
	keyParameters = "parameters"
)

var pathParamRE = regexp.MustCompile(`\{(\w+)\}`)

func decodeSpec(raw []byte, path string) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var spec map[string]any
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return spec, nil
}

func decodeJSONPointer(part string) string {
	part = strings.ReplaceAll(part, "~1", "/")
	return strings.ReplaceAll(part, "~0", "~")
}

func normalizePathKey(path string) string {
	return pathParamRE.ReplaceAllStringFunc(path, strings.ToLower)
}

func normalizePathParamsInSpec(spec map[string]any) {
	paths, ok := spec[keyPaths].(map[string]any)
	if !ok {
		return
	}
	newPaths := make(map[string]any, len(paths))
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		pathItem := paths[path]
		newPaths[normalizePathKey(path)] = pathItem
		itemMap, ok := pathItem.(map[string]any)
		if !ok {
			continue
		}
		for _, opVal := range itemMap {
			op, ok := opVal.(map[string]any)
			if !ok {
				continue
			}
			params, _ := op[keyParameters].([]any)
			for _, pVal := range params {
				param, ok := pVal.(map[string]any)
				if !ok || param["in"] != "path" {
					continue
				}
				if name, ok := param["name"].(string); ok {
					param["name"] = strings.ToLower(name)
				}
			}
		}
	}
	spec[keyPaths] = newPaths
}

func normalizeRefValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		for k, elem := range val {
			if k == keyRef {
				if ref, ok := elem.(string); ok {
					val[k] = normalizePathKey(ref)
					continue
				}
			}
			val[k] = normalizeRefValue(elem)
		}
		return val
	case []any:
		for i, elem := range val {
			val[i] = normalizeRefValue(elem)
		}
		return val
	default:
		return v
	}
}

func normalizeRefs(spec map[string]any) {
	if paths, ok := spec[keyPaths].(map[string]any); ok {
		for _, pathItem := range paths {
			normalizeRefValue(pathItem)
		}
	}
	if schemas := componentSchemas(spec); schemas != nil {
		for name, schema := range schemas {
			schemas[name] = normalizeRefValue(schema)
		}
	}
}

func componentSchemas(spec map[string]any) map[string]any {
	comps, ok := spec[keyComponents].(map[string]any)
	if !ok {
		return nil
	}
	schemas, ok := comps[keySchemas].(map[string]any)
	if !ok {
		return nil
	}
	return schemas
}

func resolveRef(refOrSchema any, spec map[string]any) any {
	schema, ok := refOrSchema.(map[string]any)
	if !ok {
		return refOrSchema
	}
	if _, hasRef := schema[keyRef]; !hasRef {
		return refOrSchema
	}

	seen := make(map[string]struct{})
	var current any = schema
	for {
		currMap, ok := current.(map[string]any)
		if !ok {
			return current
		}
		ref, ok := currMap[keyRef].(string)
		if !ok {
			return current
		}
		if !strings.HasPrefix(ref, "#/") {
			return map[string]any{keyType: keyObject}
		}
		if _, dup := seen[ref]; dup {
			return map[string]any{keyType: keyObject}
		}
		seen[ref] = struct{}{}

		if strings.HasPrefix(ref, "#/components/schemas/") {
			name := ref[strings.LastIndex(ref, "/")+1:]
			if schemas := componentSchemas(spec); schemas != nil {
				current = schemas[name]
				if current == nil {
					current = map[string]any{}
				}
			} else {
				current = map[string]any{}
			}
			continue
		}
		current = walkPointer(spec, ref)
	}
}

func walkPointer(spec map[string]any, ref string) any {
	trimmed := strings.TrimLeft(ref, "#/")
	var current any = spec
	for part := range strings.SplitSeq(trimmed, "/") {
		if part == "" {
			continue
		}
		m, ok := current.(map[string]any)
		if !ok {
			return map[string]any{}
		}
		next, exists := m[decodeJSONPointer(part)]
		if !exists {
			return map[string]any{}
		}
		current = next
	}
	return current
}

func normalizeType(t any) string {
	switch val := t.(type) {
	case string:
		return val
	case []any:
		for _, cand := range val {
			if s, ok := cand.(string); ok && s != "null" {
				return s
			}
		}
		return keyString
	default:
		return ""
	}
}

func uniquifyTitles(spec map[string]any) {
	seen := make(map[string]struct{})
	var walk func(v any)
	walk = func(v any) {
		switch val := v.(type) {
		case map[string]any:
			if normalizeType(val[keyType]) == keyObject {
				if title, ok := val["title"].(string); ok {
					orig := title
					for counter := 1; ; counter++ {
						if _, exists := seen[title]; !exists {
							break
						}
						title = fmt.Sprintf("%s_%d", orig, counter)
					}
					seen[title] = struct{}{}
					val["title"] = title
				}
			}
			for _, k := range slices.Sorted(maps.Keys(val)) {
				walk(val[k])
			}
		case []any:
			for _, item := range val {
				walk(item)
			}
		}
	}
	if schemas := componentSchemas(spec); schemas != nil {
		walk(schemas)
	}
	if paths, ok := spec[keyPaths].(map[string]any); ok {
		walk(paths)
	}
}
