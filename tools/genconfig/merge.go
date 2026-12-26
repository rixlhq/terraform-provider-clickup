package main

import (
	"maps"
	"slices"
)

func schemaBodyProperties(op map[string]any) map[string]any {
	rb, _ := op["requestBody"].(map[string]any)
	content, _ := rb["content"].(map[string]any)
	appJSON, _ := content["application/json"].(map[string]any)
	schema, _ := appJSON["schema"].(map[string]any)
	return schema
}

func isAddRemObject(schema map[string]any) bool {
	if schema["type"] != "object" {
		return false
	}
	props, _ := schema["properties"].(map[string]any)
	_, hasAdd := props["add"]
	_, hasRem := props["rem"]
	return hasAdd && hasRem
}

func deepCopy(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, elem := range val {
			out[k] = deepCopy(elem)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, elem := range val {
			out[i] = deepCopy(elem)
		}
		return out
	default:
		return v
	}
}

func removeString(list []any, target string) []any {
	out := make([]any, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok && s == target {
			continue
		}
		out = append(out, item)
	}
	return out
}

func mergeProps(createProps, updateProps map[string]any, createRequired *[]any) map[string]any {
	out, _ := deepCopy(createProps).(map[string]any)
	if out == nil {
		out = make(map[string]any)
	}

	for _, key := range slices.Sorted(maps.Keys(updateProps)) {
		updateSchema := updateProps[key]
		existingRaw, exists := out[key]
		if !exists {
			*createRequired = removeString(*createRequired, key)
			copied := deepCopy(updateSchema)
			if cm, ok := copied.(map[string]any); ok && isAddRemObject(cm) {
				delete(cm, "required")
			}
			out[key] = copied
			continue
		}

		existing, exOK := existingRaw.(map[string]any)
		upd, updOK := updateSchema.(map[string]any)
		if !exOK || !updOK {
			continue
		}

		mergeExistingProp(out, key, existing, upd, createRequired)
	}
	return out
}

func mergeExistingProp(out map[string]any, key string, existing, upd map[string]any, createRequired *[]any) {
	existingType, _ := existing["type"].(string)
	updateType, _ := upd["type"].(string)

	if existingType != updateType {
		// Promote array -> {add, rem} object or integer/number -> string so the
		// generated Terraform schema can represent both create and update shapes.
		if existingType == "array" && isAddRemObject(upd) {
			*createRequired = removeString(*createRequired, key)
			copied, _ := deepCopy(upd).(map[string]any)
			delete(copied, "required")
			out[key] = copied
			return
		}
		if (existingType == "integer" || existingType == "number") && updateType == "string" {
			*createRequired = removeString(*createRequired, key)
			out[key] = deepCopy(upd)
			return
		}
	}

	if existingType == "object" {
		if updProps, ok := upd["properties"].(map[string]any); ok {
			exProps, _ := existing["properties"].(map[string]any)
			if exProps == nil {
				exProps = make(map[string]any)
				existing["properties"] = exProps
			}
			exReq, _ := existing["required"].([]any)
			mergeProps(exProps, updProps, &exReq)
			existing["required"] = exReq
		}
	}
	if existingType == "array" {
		updItems, updOK := upd["items"].(map[string]any)
		exItems, exOK := existing["items"].(map[string]any)
		if updOK && exOK && exItems["type"] == "object" && updItems["type"] == "object" {
			exProps, _ := exItems["properties"].(map[string]any)
			if exProps == nil {
				exProps = make(map[string]any)
				exItems["properties"] = exProps
			}
			exReq, _ := exItems["required"].([]any)
			updProps, _ := updItems["properties"].(map[string]any)
			mergeProps(exProps, updProps, &exReq)
			exItems["required"] = exReq
		}
	}
}

func mergeUpdateIntoCreate(spec, resource map[string]any) {
	createOp := lookupOp(spec, resource, "create")
	updateOp := lookupOp(spec, resource, "update")
	if createOp == nil || updateOp == nil {
		return
	}
	createBody := schemaBodyProperties(createOp)
	updateBody := schemaBodyProperties(updateOp)
	if len(createBody) == 0 || len(updateBody) == 0 {
		return
	}
	_, hasCreateProps := createBody["properties"]
	_, hasUpdateProps := updateBody["properties"]
	if !hasCreateProps && !hasUpdateProps {
		return
	}

	createProps, _ := createBody["properties"].(map[string]any)
	if createProps == nil {
		createProps = make(map[string]any)
	}
	updateProps, _ := updateBody["properties"].(map[string]any)
	createReq, _ := createBody["required"].([]any)
	if createReq == nil {
		createReq = []any{}
	}
	createBody["properties"] = mergeProps(createProps, updateProps, &createReq)
	createBody["required"] = createReq
}

func lookupOp(spec, resource map[string]any, kind string) map[string]any {
	cfg, _ := resource[kind].(map[string]any)
	path, _ := cfg["path"].(string)
	method, _ := cfg["method"].(string)
	if path == "" || method == "" {
		return nil
	}
	paths, _ := spec["paths"].(map[string]any)
	item, _ := paths[path].(map[string]any)
	op, _ := item[method].(map[string]any)
	return op
}
