package provider

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	timeEntryName       = "time_entry"
	tagActionAttr       = "tag_action"
	tagActionReplace    = "replace"
	timeEntryTagDefault = "#000000"
)

// tagNamesToObjects converts tag names to the objects the time entry endpoints
// require. The schema has no colors, so the spec's example color is sent.
func tagNamesToObjects(v any) any {
	names, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]any, 0, len(names))
	for _, name := range names {
		out = append(out, map[string]any{"name": name, "tag_fg": timeEntryTagDefault, "tag_bg": timeEntryTagDefault})
	}
	return out
}

// completeTimeEntryUpdate fills the fields ClickUp requires alongside others:
// tags need an action, and start must be accompanied by end.
func completeTimeEntryUpdate(body map[string]any) {
	if _, ok := body["tags"]; ok && body[tagActionAttr] == nil {
		body[tagActionAttr] = tagActionReplace
	}
	if body["end"] != nil {
		return
	}
	start, startOK := body["start"].(json.Number)
	duration, durationOK := body["duration"].(json.Number)
	if !startOK || !durationOK {
		return
	}
	s, startErr := start.Int64()
	d, durationErr := duration.Int64()
	if startErr == nil && durationErr == nil && d >= 0 {
		body["end"] = s + d
	}
}

// tagsAreDelta reports whether tags holds a change ("add" or "remove") rather
// than the full list, in which case it cannot be compared with the API value.
func tagsAreDelta(base tftypes.Value) bool {
	v, ok := attrAt(base, tagActionAttr)
	if !ok {
		return false
	}
	action, err := valueAsString(v)
	return err == nil && action != tagActionReplace
}
