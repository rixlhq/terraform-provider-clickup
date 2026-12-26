package main

import (
	"maps"
	"slices"
)

type paramKey struct {
	name string
	in   string
}

func preparePathItem(spec, pathItem map[string]any) {
	rawPathParams, _ := pathItem[keyParameters].([]any)
	delete(pathItem, keyParameters)

	pathParams := make([]map[string]any, 0, len(rawPathParams))
	for _, p := range rawPathParams {
		if pm, ok := p.(map[string]any); ok {
			if tp, ok := newTransformer(spec).transform(pm).(map[string]any); ok {
				pathParams = append(pathParams, tp)
			}
		}
	}

	for _, method := range slices.Sorted(maps.Keys(pathItem)) {
		op, ok := pathItem[method].(map[string]any)
		if !ok {
			continue
		}
		mergeOperationParams(spec, op, pathParams)
		if rb, exists := op["requestBody"]; exists {
			op["requestBody"] = newTransformer(spec).transform(rb)
		}
		if resps, ok := op["responses"].(map[string]any); ok {
			newResps := make(map[string]any, len(resps))
			for code, resp := range resps {
				newResps[code] = newTransformer(spec).transform(resp)
			}
			op["responses"] = newResps
		}
	}
}

func mergeOperationParams(spec, op map[string]any, pathParams []map[string]any) {
	rawOpParams, _ := op[keyParameters].([]any)
	opParams := make([]any, 0, len(rawOpParams))
	opKeys := make(map[paramKey]struct{}, len(rawOpParams))
	for _, p := range rawOpParams {
		pm, ok := p.(map[string]any)
		if !ok {
			continue
		}
		tp, ok := newTransformer(spec).transform(pm).(map[string]any)
		if !ok {
			continue
		}
		opParams = append(opParams, tp)
		name, _ := tp["name"].(string)
		in, _ := tp["in"].(string)
		opKeys[paramKey{name: name, in: in}] = struct{}{}
	}
	merged := make([]any, 0, len(pathParams)+len(opParams))
	for _, pp := range pathParams {
		name, _ := pp["name"].(string)
		in, _ := pp["in"].(string)
		if _, overridden := opKeys[paramKey{name: name, in: in}]; !overridden {
			merged = append(merged, pp)
		}
	}
	merged = append(merged, opParams...)
	if len(merged) > 0 {
		op[keyParameters] = merged
	}
}
