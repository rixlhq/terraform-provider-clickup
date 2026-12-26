package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type transformer struct {
	spec     map[string]any
	cache    map[string]any
	visiting map[string]struct{}
}

func newTransformer(spec map[string]any) *transformer {
	return &transformer{
		spec:     spec,
		cache:    make(map[string]any),
		visiting: make(map[string]struct{}),
	}
}

func prepare(spec map[string]any) map[string]any {
	normalizePathParamsInSpec(spec)
	normalizeRefs(spec)
	uniquifyTitles(spec)

	if comps, ok := spec[keyComponents].(map[string]any); ok {
		schemas, _ := comps[keySchemas].(map[string]any)
		newSchemas := make(map[string]any, len(schemas))
		for _, name := range slices.Sorted(maps.Keys(schemas)) {
			newSchemas[name] = newTransformer(spec).transform(schemas[name])
		}
		comps[keySchemas] = newSchemas
	}

	paths, _ := spec[keyPaths].(map[string]any)
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		pathItem, ok := paths[path].(map[string]any)
		if !ok {
			continue
		}
		preparePathItem(spec, pathItem)
	}
	return spec
}

func (t *transformer) flattenOneOf(schemas []any) map[string]any {
	resolved := make([]any, len(schemas))
	types := make(map[string]struct{})
	allObjects := true
	for i, item := range schemas {
		rs := t.transform(item)
		resolved[i] = rs
		sm, ok := rs.(map[string]any)
		if !ok {
			continue
		}
		norm := normalizeType(sm[keyType])
		if norm != "" {
			types[norm] = struct{}{}
		}
		if norm != keyObject {
			allObjects = false
		}
	}
	if _, hasObj := types[keyObject]; hasObj || allObjects {
		return t.mergeSchemas(schemas)
	}
	if isStringNumericUnion(types) {
		return t.mergeStringEnums(schemas)
	}
	if len(resolved) > 0 {
		if first, ok := resolved[0].(map[string]any); ok {
			if out, ok := t.transform(first).(map[string]any); ok {
				return out
			}
		}
	}
	return map[string]any{keyType: keyString}
}

func isStringNumericUnion(types map[string]struct{}) bool {
	if len(types) != 2 {
		return false
	}
	_, hasStr := types[keyString]
	_, hasInt := types["integer"]
	_, hasNum := types["number"]
	return hasStr && (hasInt || hasNum)
}

func (t *transformer) mergeStringEnums(schemas []any) map[string]any {
	merged := map[string]any{keyType: keyString}
	var enums []any
	for _, item := range schemas {
		sm, ok := t.transform(item).(map[string]any)
		if !ok {
			continue
		}
		sEnum, ok := sm[keyEnum].([]any)
		if !ok {
			continue
		}
		for _, v := range sEnum {
			sv := fmt.Sprint(v)
			if !slices.Contains(enums, any(sv)) {
				enums = append(enums, sv)
			}
		}
	}
	if len(enums) > 0 {
		merged[keyEnum] = enums
	}
	return merged
}

func (t *transformer) transform(schema any) any {
	sm, ok := schema.(map[string]any)
	if !ok {
		return schema
	}
	if ref, ok := sm[keyRef].(string); ok {
		return t.transformRef(sm, ref)
	}
	if allOf, ok := sm["allOf"].([]any); ok {
		merged := t.mergeSchemas(allOf)
		for k, v := range sm {
			if k != "allOf" {
				merged[k] = v
			}
		}
		return t.transform(merged)
	}
	if alts := oneOfOrAnyOf(sm); alts != nil {
		merged := t.flattenOneOf(alts)
		for k, v := range sm {
			if k != "anyOf" && k != "oneOf" {
				merged[k] = v
			}
		}
		return t.transform(merged)
	}
	return t.transformFields(sm)
}

func (t *transformer) transformRef(sm map[string]any, ref string) any {
	if !strings.HasPrefix(ref, "#/") {
		return sm
	}
	if _, active := t.visiting[ref]; active {
		return map[string]any{keyType: keyObject}
	}
	if cached, hit := t.cache[ref]; hit {
		return cached
	}
	t.visiting[ref] = struct{}{}
	raw := resolveRef(sm, t.spec)
	out := t.transform(raw)
	delete(t.visiting, ref)
	t.cache[ref] = out
	return out
}

func oneOfOrAnyOf(sm map[string]any) []any {
	if anyOf, ok := sm["anyOf"].([]any); ok && len(anyOf) > 0 {
		return anyOf
	}
	if oneOf, ok := sm["oneOf"].([]any); ok && len(oneOf) > 0 {
		return oneOf
	}
	return nil
}

func (t *transformer) transformFields(sm map[string]any) map[string]any {
	out := make(map[string]any, len(sm))
	for _, k := range slices.Sorted(maps.Keys(sm)) {
		v := sm[k]
		if k == "allOf" || k == "anyOf" || k == "oneOf" {
			continue
		}
		if k == keyType {
			if norm := normalizeType(v); norm != "" {
				out[k] = norm
			}
			continue
		}
		switch val := v.(type) {
		case map[string]any:
			if k == keyProperties {
				props := make(map[string]any, len(val))
				for pk, pv := range val {
					props[pk] = t.transform(pv)
				}
				out[k] = props
			} else {
				out[k] = t.transform(val)
			}
		case []any:
			items := make([]any, len(val))
			for i, elem := range val {
				if _, isMap := elem.(map[string]any); isMap {
					items[i] = t.transform(elem)
				} else {
					items[i] = elem
				}
			}
			out[k] = items
		default:
			out[k] = v
		}
	}
	return out
}
