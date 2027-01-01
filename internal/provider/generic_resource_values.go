package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// attrAt returns the nested attribute at path; false when any step is missing,
// null or unknown.
func attrAt(v tftypes.Value, path ...string) (tftypes.Value, bool) {
	for _, name := range path {
		obj, err := asObject(v)
		if err != nil {
			return tftypes.Value{}, false
		}
		next, ok := obj[name]
		if !ok {
			return tftypes.Value{}, false
		}
		v = next
	}
	return v, v.Type() != nil && v.IsKnown() && !v.IsNull()
}

// listAt returns the JSON form of the list at path.
func listAt(ctx context.Context, v tftypes.Value, path ...string) ([]any, bool) {
	cur, ok := attrAt(v, path...)
	if !ok {
		return nil, false
	}
	j, err := clickupcommon.TfValueToJSON(ctx, cur)
	if err != nil {
		return nil, false
	}
	list, ok := j.([]any)
	return list, ok
}

// itemKey identifies a list item. ClickUp lowercases tag names, so strings
// compare case-insensitively.
func itemKey(v any) string {
	return strings.ToLower(fmt.Sprint(v))
}

// without returns the items of a that are not in b.
func without(a, b []any) []any {
	out := []any{}
	for _, item := range a {
		if !slices.ContainsFunc(b, func(o any) bool { return itemKey(o) == itemKey(item) }) {
			out = append(out, item)
		}
	}
	return out
}

func union(a, b []any) []any {
	return append(a, without(b, a)...)
}

func sameMembers(a, b []any) bool {
	return len(a) == len(b) && len(without(a, b)) == 0 && len(without(b, a)) == 0
}

// parseJSONText decodes a custom field value; text that is not JSON is kept.
func parseJSONText(s string) any {
	dec := json.NewDecoder(bytes.NewReader([]byte(s)))
	dec.UseNumber()
	var out any
	if !json.Valid([]byte(s)) || dec.Decode(&out) != nil {
		return s
	}
	return out
}

// sameFieldValue compares two custom field value strings by meaning, treating
// the number-as-string form ClickUp returns as equal to the number.
func sameFieldValue(a, b string) bool {
	canon := func(s string) string {
		v := parseJSONText(s)
		if text, ok := v.(string); ok {
			return text
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return s
		}
		return string(raw)
	}
	return canon(a) == canon(b)
}
