package main

import (
	"maps"
	"slices"
)

type mergeState struct {
	merged   map[string]any
	props    map[string]any
	required []any
	enums    []any
}

func (t *transformer) mergeSchemas(schemas []any) map[string]any {
	st := &mergeState{
		merged: map[string]any{keyType: keyObject},
		props:  make(map[string]any),
	}
	for _, item := range schemas {
		if s, ok := t.transform(item).(map[string]any); ok {
			t.mergeOneSchema(st, s)
		}
	}
	if len(st.props) > 0 {
		st.merged[keyProperties] = st.props
	}
	if len(st.required) > 0 {
		st.merged[keyRequired] = st.required
	}
	if len(st.enums) > 0 {
		st.merged[keyEnum] = st.enums
	}
	return st.merged
}

func (t *transformer) mergeOneSchema(st *mergeState, s map[string]any) {
	if desc, exists := s["description"]; exists {
		st.merged["description"] = desc
	}
	if typ, exists := s[keyType]; exists {
		st.merged[keyType] = normalizeType(typ)
	}
	if sProps, ok := s[keyProperties].(map[string]any); ok {
		for _, prop := range slices.Sorted(maps.Keys(sProps)) {
			st.props[prop] = t.transform(sProps[prop])
		}
	}
	if sReq, ok := s[keyRequired].([]any); ok {
		st.required = appendUnique(st.required, sReq)
	}
	if sEnum, ok := s[keyEnum].([]any); ok {
		st.enums = appendUnique(st.enums, sEnum)
	}
	if ap, exists := s["additionalProperties"]; exists {
		if apBool, isBool := ap.(bool); isBool && !apBool {
			st.merged["additionalProperties"] = false
		} else if !isBool {
			st.merged["additionalProperties"] = t.transform(ap)
		}
	}
}

func appendUnique(dst, src []any) []any {
	for _, v := range src {
		if !slices.Contains(dst, v) {
			dst = append(dst, v)
		}
	}
	return dst
}
