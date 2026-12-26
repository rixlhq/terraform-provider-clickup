package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
)

type endpoint struct {
	method      string
	path        string
	operationID string
}

type endpointKey struct {
	method string
	path   string
}

var (
	placeholderRE = regexp.MustCompile(`\{[^}]+\}`)
	httpMethods   = map[string]struct{}{
		"get":    {},
		"post":   {},
		"put":    {},
		"patch":  {},
		"delete": {},
	}
)

// normalizePath replaces every path parameter placeholder with "{}" so that
// exact literal segments, segment count, and HTTP method must all match while
// tolerating placeholder spelling differences such as {parent_comment_id} vs {comment_id}.
func normalizePath(path string) string {
	norm := placeholderRE.ReplaceAllString(strings.TrimSpace(path), "{}")
	if len(norm) > 1 {
		norm = strings.TrimRight(norm, "/")
	}
	return norm
}

func loadSpecEndpoints(specPath string, skipOAuth bool) ([]endpoint, error) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return nil, fmt.Errorf("read spec %s: %w", specPath, err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, fmt.Errorf("decode spec %s: %w", specPath, err)
	}

	var out []endpoint
	for _, path := range slices.Sorted(maps.Keys(spec.Paths)) {
		if skipOAuth && path == "/v2/oauth/token" {
			continue
		}
		ops := spec.Paths[path]
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			if _, ok := httpMethods[strings.ToLower(method)]; !ok {
				continue
			}
			var op struct {
				OperationID string `json:"operationId"`
			}
			if err := json.Unmarshal(ops[method], &op); err != nil {
				continue
			}
			out = append(out, endpoint{
				method:      strings.ToUpper(method),
				path:        path,
				operationID: op.OperationID,
			})
		}
	}
	return out, nil
}

func classifyArea(path, operationID string) string {
	opLower := strings.ToLower(operationID)
	rules := []struct {
		match bool
		label string
	}{
		{strings.Contains(path, "/webhook") || strings.Contains(operationID, "Webhook"), "Webhooks"},
		{strings.Contains(path, "/time") || strings.Contains(opLower, "time"), "Time tracking"},
		{strings.Contains(path, "/goal") || strings.Contains(path, "/key_result") || strings.Contains(operationID, "Goal") || strings.Contains(operationID, "KeyResult"), "Goals / key results"},
		{strings.Contains(path, "/chat"), "Chat"},
		{strings.Contains(path, "/docs"), "Docs"},
		{strings.Contains(path, "/audit"), "Audit logs"},
		{strings.Contains(path, "/ai/") || strings.Contains(path, "/skills"), "AI & skills"},
		{strings.Contains(path, "/oidc"), "OIDC"},
		{strings.Contains(path, "/task"), "Tasks"},
		{strings.Contains(path, "/list"), "Lists"},
		{strings.Contains(path, "/folder"), "Folders"},
		{strings.Contains(path, "/space"), "Spaces"},
		{strings.Contains(path, "/view"), "Views"},
		{strings.Contains(path, "/comment"), "Comments"},
		{strings.Contains(path, "/team") || strings.Contains(path, "/group") || strings.Contains(path, "/user") || strings.Contains(path, "/guest"), "Users, teams, guests"},
		{strings.Contains(path, "/custom") || strings.Contains(path, "/field"), "Custom fields / items"},
		{strings.Contains(path, "/attachment"), "Attachments"},
		{strings.Contains(path, "/tag"), "Tags"},
		{strings.Contains(path, "/checklist"), "Checklists"},
	}
	for _, r := range rules {
		if r.match {
			return r.label
		}
	}
	return "Other"
}
