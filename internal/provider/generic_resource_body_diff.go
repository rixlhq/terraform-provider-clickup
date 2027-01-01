package provider

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const ownersAttr = "owners"

// diffUpdateBody rewrites the update body for the endpoints that take changes
// rather than desired values, and adds the clear values.
func (r *genericResource) diffUpdateBody(ctx context.Context, raw []byte, state, plan, config tftypes.Value, clears []string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	body := map[string]any{}
	if err := dec.Decode(&body); err != nil {
		return nil, err
	}
	for _, field := range r.updateBodyFields {
		if isAddRem(plan, field) {
			diffAddRem(ctx, body, field, state, plan, config)
		}
	}
	switch r.name {
	case "goal":
		diffGoalOwners(ctx, body, state, plan, config)
	case timeEntryName:
		completeTimeEntryUpdate(body)
	}
	r.addClears(body, clears)
	return json.Marshal(body)
}

// isAddRem reports whether the attribute is an { add, rem } object.
func isAddRem(v tftypes.Value, field string) bool {
	obj, err := asObject(v)
	if err != nil {
		return false
	}
	attr, ok := obj[field]
	if !ok {
		return false
	}
	typ, ok := attr.Type().(tftypes.Object)
	if !ok || len(typ.AttributeTypes) != 2 {
		return false
	}
	_, hasAdd := typ.AttributeTypes["add"]
	_, hasRem := typ.AttributeTypes["rem"]
	return hasAdd && hasRem
}

// diffAddRem treats "add" as the desired members and "rem" as extra removals.
func diffAddRem(ctx context.Context, body map[string]any, field string, state, plan, config tftypes.Value) {
	delete(body, field)
	add := []any{}
	rem, _ := listAt(ctx, config, field, "rem")
	if want, ok := listAt(ctx, plan, field, "add"); ok {
		have, _ := listAt(ctx, state, field, "add")
		add = without(want, have)
		rem = union(without(have, want), rem)
	}
	if len(add) > 0 || len(rem) > 0 {
		body[field] = map[string]any{"add": add, "rem": append([]any{}, rem...)}
	}
}

// diffGoalOwners derives add_owners/rem_owners from the owners change.
func diffGoalOwners(ctx context.Context, body map[string]any, state, plan, config tftypes.Value) {
	add, _ := listAt(ctx, config, "add_owners")
	rem, _ := listAt(ctx, config, "rem_owners")
	if want, ok := listAt(ctx, plan, ownersAttr); ok {
		have, _ := listAt(ctx, state, ownersAttr)
		add = union(without(want, have), add)
		rem = union(without(have, want), rem)
	}
	delete(body, "add_owners")
	delete(body, "rem_owners")
	if len(add) > 0 {
		body["add_owners"] = add
	}
	if len(rem) > 0 {
		body["rem_owners"] = rem
	}
}
