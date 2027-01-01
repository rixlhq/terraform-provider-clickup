package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// reconcileOpts tunes how a read result is aligned with the prior value.
type reconcileOpts struct {
	// managedFields restricts custom_fields to the IDs in the prior value.
	managedFields bool
	// written keeps the custom field values that were just sent.
	written bool
}

// reconcile aligns a read result with the planned or prior value: ClickUp does
// not keep list order, does not return "rem", and returns every custom field
// available on a task.
func reconcile(ctx context.Context, base, final tftypes.Value, opts reconcileOpts) tftypes.Value {
	obj, err := asObject(final)
	if err != nil {
		return final
	}
	for name, value := range obj {
		switch {
		case isAddRem(final, name):
			obj[name] = reconcileAddRem(ctx, base, value, name)
		case name == "tags" && tagsAreDelta(base):
			obj[name], _ = attrAt(base, name)
		case name == "tags" || name == ownersAttr:
			obj[name] = keepOrder(ctx, base, final, value, name)
		case name == "custom_fields" && opts.managedFields:
			obj[name] = reconcileCustomFields(base, value, opts.written)
		}
	}
	return tftypes.NewValue(final.Type(), obj)
}

// keepOrder returns the base list when it has the same members as final's.
func keepOrder(ctx context.Context, base, final, value tftypes.Value, path ...string) tftypes.Value {
	prior, ok := listAt(ctx, base, path...)
	if !ok {
		return value
	}
	if cur, ok := listAt(ctx, final, path...); ok && sameMembers(prior, cur) {
		v, _ := attrAt(base, path...)
		return v
	}
	return value
}

func reconcileAddRem(ctx context.Context, base, value tftypes.Value, name string) tftypes.Value {
	obj, err := asObject(value)
	if err != nil {
		return value
	}
	if prior, ok := attrAt(base, name, "add"); ok {
		priorList, _ := listAt(ctx, base, name, "add")
		cur, isList := listAt(ctx, value, "add")
		if isList && sameMembers(priorList, cur) {
			obj["add"] = prior
		}
	}
	if prior, ok := attrAt(base, name, "rem"); ok {
		obj["rem"] = prior
	}
	return tftypes.NewValue(value.Type(), obj)
}
