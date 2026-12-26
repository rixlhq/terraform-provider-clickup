package main

import "strings"

func hasResponseSchema(op map[string]any) bool {
	resps, _ := op["responses"].(map[string]any)
	okResp, _ := resps["200"].(map[string]any)
	content, _ := okResp["content"].(map[string]any)
	appJSON, _ := content["application/json"].(map[string]any)
	schema, exists := appJSON["schema"]
	if !exists || schema == nil {
		return false
	}
	if m, isMap := schema.(map[string]any); isMap && len(m) == 0 {
		return false
	}
	return true
}

func hasPathQueryConflict(params []any) bool {
	pathNames := make(map[string]struct{})
	for _, raw := range params {
		p, ok := raw.(map[string]any)
		if !ok || p["in"] != "path" {
			continue
		}
		if name, ok := p["name"].(string); ok {
			pathNames[strings.ToLower(name)] = struct{}{}
		}
	}
	for _, raw := range params {
		p, ok := raw.(map[string]any)
		if !ok || p["in"] != "query" {
			continue
		}
		if name, ok := p["name"].(string); ok {
			if _, conflict := pathNames[strings.ToLower(name)]; conflict {
				return true
			}
		}
	}
	return false
}

func collectQueryIgnores(params []any) []string {
	pathNames := make(map[string]struct{})
	for _, raw := range params {
		p, ok := raw.(map[string]any)
		if !ok || p["in"] != "path" {
			continue
		}
		if name, ok := p["name"].(string); ok {
			pathNames[name] = struct{}{}
		}
	}
	var ignores []string
	for _, raw := range params {
		p, ok := raw.(map[string]any)
		if !ok || p["in"] != "query" {
			continue
		}
		name, _ := p["name"].(string)
		if _, dup := pathNames[name]; dup || name == "next_cursor" || name == "channel_types" {
			ignores = append(ignores, name)
		}
	}
	return ignores
}
