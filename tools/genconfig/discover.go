package main

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

var (
	pathParamRE    = regexp.MustCompile(`\{(\w+)\}`)
	camelStep1RE   = regexp.MustCompile(`(.)([A-Z][a-z]+)`)
	camelStep2RE   = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	readPrefixRE   = regexp.MustCompile(`^(Get|get|Search|search)`)
	resPrefixRE    = regexp.MustCompile(`^(Create|create|Get|get|Update|update|Patch|patch|Delete|delete|Remove|remove)`)
	nonIdentRE     = regexp.MustCompile(`[^a-z0-9_]`)
	multiUnderRE   = regexp.MustCompile(`_+`)
	publicSuffixRE = regexp.MustCompile(`_public$`)

	// Data sources whose generated schemas are unusable or intentionally raw JSON.
	// They are implemented by hand in internal/provider/datasources_manual.go.
	handWrittenDataSources = map[string]struct{}{
		"folder":              {},
		"goals":               {},
		"task":                {},
		"view":                {},
		"view_tasks":          {},
		"task_time_in_status": {},
		"bulk_time_in_status": {},
		"time_entries":        {},
	}

	// Resources implemented by hand-written Go files instead of tfplugingen-framework.
	handWrittenResources = map[string]struct{}{
		"folder":     {},
		"user_group": {},
		"view":       {},
	}

	// OperationId-to-provider-name overrides for apostrophes, camelCase
	// concatenations, and ClickUp's internal numbering (e.g. Teams1).
	dataSourceNameOverrides = map[string]string{
		"GetTask'sTimeinStatus":     "task_time_in_status",
		"GetBulkTasks'TimeinStatus": "bulk_time_in_status",
		"GetWorkspaceplan":          "workspace_plan",
		"GetWorkspaceseats":         "workspace_seats",
		"GetTeams1":                 "user_groups",
		"Gettrackedtime":            "tracked_time",
		"Getsingulartimeentry":      "time_entry",
		"Gettimeentryhistory":       "time_entry_history",
		"Getrunningtimeentry":       "running_time_entry",
		"Getalltagsfromtimeentries": "time_entry_tags",
	}

	crudMethods = map[string]struct{}{
		"get":    {},
		"post":   {},
		"put":    {},
		"patch":  {},
		"delete": {},
	}
)

type opCandidate struct {
	path   string
	method string
	opID   string
}

const keyMethod = "method"

func manualResources() map[string]any {
	return map[string]any{
		"folderless_list": map[string]any{
			"create": map[string]any{"path": "/v2/space/{space_id}/list", keyMethod: "post"},
			"read":   map[string]any{"path": "/v2/list/{list_id}", keyMethod: "get"},
			"update": map[string]any{"path": "/v2/list/{list_id}", keyMethod: "put"},
			"delete": map[string]any{"path": "/v2/list/{list_id}", keyMethod: "delete"},
			"schema": map[string]any{},
		},
	}
}

func normalizePathParams(path string) string {
	return pathParamRE.ReplaceAllStringFunc(path, strings.ToLower)
}

func camelToSnake(name string) string {
	name = camelStep1RE.ReplaceAllString(name, "${1}_${2}")
	name = camelStep2RE.ReplaceAllString(name, "${1}_${2}")
	return strings.ToLower(name)
}

func dataSourceName(operationID string) string {
	if override, ok := dataSourceNameOverrides[operationID]; ok {
		return override
	}
	cleaned := readPrefixRE.ReplaceAllString(operationID, "")
	cleaned = camelToSnake(cleaned)
	cleaned = nonIdentRE.ReplaceAllString(cleaned, "_")
	cleaned = strings.Trim(multiUnderRE.ReplaceAllString(cleaned, "_"), "_")
	return publicSuffixRE.ReplaceAllString(cleaned, "")
}

func resourceBase(operationID string) string {
	return resPrefixRE.ReplaceAllString(operationID, "")
}

func pickShortest(candidates []opCandidate) opCandidate {
	best := candidates[0]
	for _, c := range candidates[1:] {
		if len(c.path) < len(best.path) || (len(c.path) == len(best.path) && c.path < best.path) {
			best = c
		}
	}
	return best
}

func buildResources(spec map[string]any) map[string]any {
	paths, _ := spec["paths"].(map[string]any)
	groups := make(map[string]map[string][]opCandidate)

	for _, path := range slices.Sorted(maps.Keys(paths)) {
		item, ok := paths[path].(map[string]any)
		if !ok {
			continue
		}
		for _, method := range slices.Sorted(maps.Keys(item)) {
			if _, ok := crudMethods[method]; !ok {
				continue
			}
			op, ok := item[method].(map[string]any)
			if !ok {
				continue
			}
			opID, _ := op["operationId"].(string)
			base := resourceBase(opID)
			if opID == "" || base == "" {
				continue
			}
			if groups[base] == nil {
				groups[base] = make(map[string][]opCandidate)
			}
			groups[base][method] = append(groups[base][method], opCandidate{
				path:   path,
				method: method,
				opID:   opID,
			})
		}
	}

	resources := make(map[string]any)
	for _, base := range slices.Sorted(maps.Keys(groups)) {
		methods := groups[base]
		if len(methods["post"]) == 0 || len(methods["get"]) == 0 || len(methods["delete"]) == 0 {
			continue
		}
		updateCandidates := methods["patch"]
		if len(updateCandidates) == 0 {
			updateCandidates = methods["put"]
		}
		if len(updateCandidates) == 0 {
			continue
		}
		create := pickShortest(methods["post"])
		read := pickShortest(methods["get"])
		update := pickShortest(updateCandidates)
		del := pickShortest(methods["delete"])

		name := dataSourceName(read.opID)
		if name == "" {
			name = strings.Trim(camelToSnake(base), "_")
		}
		if _, excluded := handWrittenResources[name]; excluded {
			continue
		}
		resources[name] = map[string]any{
			"create": map[string]any{"path": normalizePathParams(create.path), keyMethod: create.method},
			"read":   map[string]any{"path": normalizePathParams(read.path), keyMethod: read.method},
			"update": map[string]any{"path": normalizePathParams(update.path), keyMethod: update.method},
			"delete": map[string]any{"path": normalizePathParams(del.path), keyMethod: del.method},
			"schema": map[string]any{},
		}
	}
	return resources
}

func discover(spec map[string]any) map[string]any {
	dataSources := make(map[string]any)
	paths, _ := spec["paths"].(map[string]any)

	for _, path := range slices.Sorted(maps.Keys(paths)) {
		item, ok := paths[path].(map[string]any)
		if !ok {
			continue
		}
		op, ok := item["get"].(map[string]any)
		if !ok {
			continue
		}
		if name, entry, keep := discoverDataSource(path, op); keep {
			dataSources[name] = entry
		}
	}

	resources := buildResources(spec)
	for name, res := range manualResources() {
		if _, exists := resources[name]; !exists {
			resources[name] = res
		}
	}

	return map[string]any{
		"provider":     map[string]any{"name": "clickup"},
		"data_sources": dataSources,
		"resources":    resources,
	}
}

func discoverDataSource(path string, op map[string]any) (string, map[string]any, bool) {
	opID, _ := op["operationId"].(string)
	if opID == "" || !hasResponseSchema(op) {
		return "", nil, false
	}
	allParams, _ := op["parameters"].([]any)
	if hasPathQueryConflict(allParams) {
		return "", nil, false
	}
	name := dataSourceName(opID)
	if _, manual := handWrittenDataSources[name]; manual {
		return "", nil, false
	}
	ignores := collectQueryIgnores(allParams)
	schema := map[string]any{}
	if len(ignores) > 0 {
		schema["ignores"] = ignores
	}
	return name, map[string]any{
		"read":   map[string]any{"path": normalizePathParams(path), keyMethod: "get"},
		"schema": schema,
	}, true
}
