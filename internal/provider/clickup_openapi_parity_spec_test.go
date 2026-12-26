package provider_test

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

type openAPIOp struct {
	method string
	path   string
}

type paritySpec struct {
	raw        map[string]any
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		Schemas map[string]paritySchema `json:"schemas"`
	} `json:"components"`
}

type parityOperation struct {
	Deprecated  bool              `json:"deprecated"`
	Parameters  []parityParameter `json:"parameters"`
	RequestBody struct {
		Content map[string]struct {
			Schema paritySchema `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content map[string]struct {
			Schema paritySchema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

type parityParameter struct {
	Name       string       `json:"name"`
	In         string       `json:"in"`
	Required   bool         `json:"required"`
	Deprecated bool         `json:"deprecated"`
	Schema     paritySchema `json:"schema"`
}

type paritySchema struct {
	Ref        string                  `json:"$ref"`
	Type       json.RawMessage         `json:"type"`
	Format     string                  `json:"format"`
	Pattern    string                  `json:"pattern"`
	Deprecated bool                    `json:"deprecated"`
	Required   []string                `json:"required"`
	Enum       []json.RawMessage       `json:"enum"`
	MaxLength  *int                    `json:"maxLength"`
	MinLength  *int                    `json:"minLength"`
	MinItems   *int                    `json:"minItems"`
	MaxItems   *int                    `json:"maxItems"`
	Minimum    *int64                  `json:"minimum"`
	Maximum    *int64                  `json:"maximum"`
	Properties map[string]paritySchema `json:"properties"`
	Items      *paritySchema           `json:"items"`
	AllOf      []paritySchema          `json:"allOf"`
	AnyOf      []paritySchema          `json:"anyOf"`
	OneOf      []paritySchema          `json:"oneOf"`
}

func (s paritySchema) jsonTypes() []string {
	if len(s.Type) == 0 {
		return nil
	}
	var single string
	if err := json.Unmarshal(s.Type, &single); err == nil {
		return []string{single}
	}
	var multi []string
	if err := json.Unmarshal(s.Type, &multi); err == nil {
		return multi
	}
	return nil
}

func (s paritySchema) stringEnums() []string {
	var out []string
	for _, raw := range s.Enum {
		var str string
		if err := json.Unmarshal(raw, &str); err == nil {
			out = append(out, str)
		}
	}
	return out
}

func (s paritySchema) isArray() bool {
	return slices.Contains(s.jsonTypes(), "array")
}

func loadParitySpec(t *testing.T, relPath string) paritySpec {
	t.Helper()
	rawBytes, err := os.ReadFile(relPath)
	if err != nil {
		t.Fatalf("read OpenAPI spec %s: %v", relPath, err)
	}
	var spec paritySpec
	if err := json.Unmarshal(rawBytes, &spec); err != nil {
		t.Fatalf("decode OpenAPI spec %s: %v", relPath, err)
	}
	if err := json.Unmarshal(rawBytes, &spec.raw); err != nil {
		t.Fatalf("decode raw OpenAPI spec %s: %v", relPath, err)
	}
	return spec
}

func collectAllSpecOps(spec paritySpec) map[openAPIOp]string {
	ops := make(map[openAPIOp]string)
	for path, item := range spec.Paths {
		for method := range item {
			upper := strings.ToUpper(method)
			if !supportedHTTPMethods[strings.ToLower(method)] {
				continue
			}
			key := openAPIOp{method: upper, path: normalizeOpenAPIPath(path)}
			ops[key] = path
		}
	}
	return ops
}

func loadOperation(t *testing.T, spec paritySpec, method, path, owner string) (parityOperation, bool) {
	t.Helper()
	rawPath := findRawSpecPath(spec, path)
	if rawPath == "" {
		t.Errorf("OpenAPI spec missing path %s for %s", path, owner)
		return parityOperation{}, false
	}
	pathItem := spec.Paths[rawPath]
	rawOp, ok := pathItem[strings.ToLower(method)]
	if !ok {
		t.Errorf("OpenAPI spec missing %s %s for %s", strings.ToUpper(method), rawPath, owner)
		return parityOperation{}, false
	}
	var op parityOperation
	if err := json.Unmarshal(rawOp, &op); err != nil {
		t.Errorf("decode %s %s for %s: %v", strings.ToUpper(method), rawPath, owner, err)
		return parityOperation{}, false
	}
	if rawParams, hasParams := pathItem["parameters"]; hasParams {
		var pathParams []parityParameter
		if err := json.Unmarshal(rawParams, &pathParams); err != nil {
			t.Errorf("decode path parameters for %s: %v", rawPath, err)
			return parityOperation{}, false
		}
		combined := make([]parityParameter, 0, len(pathParams)+len(op.Parameters))
		combined = append(combined, pathParams...)
		combined = append(combined, op.Parameters...)
		op.Parameters = combined
	}
	return op, true
}

func findRawSpecPath(spec paritySpec, path string) string {
	if _, ok := spec.Paths[path]; ok {
		return path
	}
	norm := normalizeOpenAPIPath(path)
	for candidate := range spec.Paths {
		if normalizeOpenAPIPath(candidate) == norm {
			return candidate
		}
	}
	return ""
}

func extractRequestBodySchema(spec paritySpec, op parityOperation) (paritySchema, bool) {
	if len(op.RequestBody.Content) == 0 {
		return paritySchema{}, false
	}
	for _, ct := range []string{"application/json", "application/merge-patch+json"} {
		if c, ok := op.RequestBody.Content[ct]; ok {
			return resolveSchema(spec, c.Schema), true
		}
	}
	for _, c := range op.RequestBody.Content {
		return resolveSchema(spec, c.Schema), true
	}
	return paritySchema{}, false
}

// resolveRef resolves an RFC 6901 JSON Pointer inside spec.raw, supporting
// both V2 path-local refs (#/paths/~1v2~1...) and V3 component refs.
func resolveRef(spec paritySpec, ref string) (paritySchema, bool) {
	if !strings.HasPrefix(ref, "#/") {
		return paritySchema{}, false
	}
	var cur any = spec.raw
	for part := range strings.SplitSeq(strings.TrimPrefix(ref, "#/"), "/") {
		token := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		m, ok := cur.(map[string]any)
		if !ok {
			return paritySchema{}, false
		}
		next, ok := m[token]
		if !ok {
			return paritySchema{}, false
		}
		cur = next
	}
	encoded, err := json.Marshal(cur)
	if err != nil {
		return paritySchema{}, false
	}
	var resolved paritySchema
	if err := json.Unmarshal(encoded, &resolved); err != nil {
		return paritySchema{}, false
	}
	return resolved, true
}

func resolveSchema(spec paritySpec, s paritySchema) paritySchema {
	seen := make(map[string]bool)
	for strings.HasPrefix(s.Ref, "#/") && !seen[s.Ref] {
		seen[s.Ref] = true
		dep := s.Deprecated
		var next paritySchema
		var found bool
		if name, ok := strings.CutPrefix(s.Ref, "#/components/schemas/"); ok {
			next, found = spec.Components.Schemas[name]
		} else {
			next, found = resolveRef(spec, s.Ref)
		}
		if !found {
			break
		}
		s = next
		s.Deprecated = dep || next.Deprecated
	}
	return s
}

func collectSchemaPropsAndRequired(spec paritySpec, s paritySchema) (map[string]paritySchema, map[string]bool) {
	props := make(map[string]paritySchema)
	required := make(map[string]bool)
	mergeSchemaProps(spec, s, props, required, make(map[string]bool))
	return props, required
}

func mergeSchemaProps(spec paritySpec, s paritySchema, props map[string]paritySchema, req, visiting map[string]bool) {
	if strings.HasPrefix(s.Ref, "#/") {
		if visiting[s.Ref] {
			return
		}
		visiting[s.Ref] = true
		defer delete(visiting, s.Ref)
	}
	resolved := resolveSchema(spec, s)
	for _, r := range resolved.Required {
		req[r] = true
	}
	maps.Copy(props, resolved.Properties)
	for _, sub := range slices.Concat(resolved.AllOf, resolved.AnyOf, resolved.OneOf) {
		mergeSchemaProps(spec, sub, props, req, visiting)
	}
}
