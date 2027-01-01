package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// clearRule describes how an attribute removed from config is cleared.
type clearRule struct {
	bodyKey string // update body key; empty means the attribute name
	value   string // Go literal of the clear value; empty means null
	unless  string // attribute that supersedes this one when configured
	// followUp marks an attribute cleared through its own endpoint.
	followUp bool
}

func listClearRules() map[string]clearRule {
	return map[string]clearRule{
		"assignee": {value: `"none"`},
		"content":  {value: `""`, unless: "markdown_content"},
		"due_date": {},
		"priority": {},
		"status":   {bodyKey: "unset_status", value: "true"},
	}
}

// clearRuleOverrides is the per-resource allowlist of clearable attributes.
var clearRuleOverrides = map[string]map[string]clearRule{
	"folderless_list": listClearRules(),
	"list":            listClearRules(),
	"task": {
		// The spec clears a task description with a single space.
		"description":   {value: `" "`, unless: "markdown_content"},
		"due_date":      {},
		"links_to":      {followUp: true},
		"points":        {},
		"priority":      {},
		"start_date":    {},
		"time_estimate": {},
	},
}

// supportedClearRules drops rules whose body key the update endpoint lacks.
func supportedClearRules(name string, updateBody []string) map[string]clearRule {
	out := map[string]clearRule{}
	for attr, rule := range clearRuleOverrides[name] {
		key := rule.bodyKey
		if key == "" {
			key = attr
		}
		if rule.followUp || slices.Contains(updateBody, key) {
			out[attr] = rule
		}
	}
	return out
}

func goClearRules(rules map[string]clearRule) string {
	var b strings.Builder
	b.WriteString("map[string]clearRule{\n")
	for _, attr := range slices.Sorted(maps.Keys(rules)) {
		rule := rules[attr]
		var fields []string
		if rule.bodyKey != "" {
			fields = append(fields, fmt.Sprintf("bodyKey: %q", rule.bodyKey))
		}
		if rule.value != "" {
			fields = append(fields, "value: "+rule.value)
		}
		if rule.unless != "" {
			fields = append(fields, fmt.Sprintf("unless: %q", rule.unless))
		}
		if rule.followUp {
			fields = append(fields, "followUp: true")
		}
		fmt.Fprintf(&b, "\t\t\t%q: {%s},\n", attr, strings.Join(fields, ", "))
	}
	b.WriteString("\t\t}")
	return b.String()
}
