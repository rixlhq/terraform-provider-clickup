package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// viewParentTypes maps each view resource to the ClickUp hierarchy level its
// parent.type must report.
var viewParentTypes = map[string]string{
	"view":        "7", // Workspace (Everything level)
	"space_view":  "4",
	"folder_view": "5",
	"list_view":   "6",
}

// parentAttr returns the attribute naming the parent under which the resource is
// created, or "" when the create path has no parameter.
func (r *genericResource) parentAttr() string {
	match := pathParamRegex.FindStringSubmatch(r.createPath)
	if match == nil {
		return ""
	}
	return clickupcommon.TerraformIdentifier(match[1])
}

// finishRead completes a state read for attributes that the prior state did not
// know, which happens after an import: parents are taken from the response, and
// empty lists stay null for attributes the API never computes.
func (r *genericResource) finishRead(ctx context.Context, base tftypes.Value, jv any, final tftypes.Value, diags diag.Diagnostics) (tftypes.Value, diag.Diagnostics) {
	prior, err := asObject(base)
	if err != nil {
		diags.AddError("Invalid State", err.Error())
		return tftypes.Value{}, diags
	}
	vals, err := asObject(final)
	if err != nil {
		diags.AddError("Invalid State", err.Error())
		return tftypes.Value{}, diags
	}

	r.keepOmittedListsNull(ctx, prior, vals)
	diags.Append(r.fillParent(ctx, prior, jv, vals)...)
	if diags.HasError() {
		return tftypes.Value{}, diags
	}
	return tftypes.NewValue(final.Type(), vals), diags
}

// keepOmittedListsNull restores null for optional, non-computed lists that were
// unset before the read and that the API reports as empty.
func (r *genericResource) keepOmittedListsNull(ctx context.Context, prior, vals map[string]tftypes.Value) {
	for name, attr := range r.schema(ctx).Attributes {
		if !attr.IsOptional() || attr.IsComputed() || !isUnset(prior[name]) {
			continue
		}
		var elems []tftypes.Value
		if v := vals[name]; !isUnset(v) && v.As(&elems) == nil && len(elems) == 0 {
			vals[name] = tftypes.NewValue(v.Type(), nil)
		}
	}
}

// fillParent sets the parent attribute from the response when the prior state
// does not know it. A known value is never overwritten.
func (r *genericResource) fillParent(ctx context.Context, prior map[string]tftypes.Value, jv any, vals map[string]tftypes.Value) diag.Diagnostics {
	var diags diag.Diagnostics
	parent := r.parentAttr()
	current, ok := vals[parent]
	if !ok || !isUnset(prior[parent]) {
		return diags
	}

	if err := r.checkViewParentType(jv); err != nil {
		diags.AddError("Wrong View Resource", err.Error())
		return diags
	}

	if raw := lookupPath(jv, r.parentFromResponse[parent]); raw != nil {
		val, err := clickupcommon.JSONToTfValue(ctx, current.Type(), raw)
		if err != nil {
			diags.AddError("State Conversion Error", fmt.Sprintf("%q: %s", parent, err))
			return diags
		}
		vals[parent] = val
	}

	if isUnset(vals[parent]) {
		diags.AddError("Incomplete Import", fmt.Sprintf(
			"could not determine %s of this %s from the ClickUp API; import it as %s:%s",
			parent, r.name, parent, r.idParam()))
	}
	return diags
}

// checkViewParentType rejects a view imported through the resource for another
// hierarchy level, which would record a parent the view does not have.
func (r *genericResource) checkViewParentType(jv any) error {
	want, isView := viewParentTypes[r.name]
	raw := lookupPath(jv, "parent.type")
	if !isView || raw == nil || valueToIDString(raw) == want {
		return nil
	}
	got := valueToIDString(raw)
	for name, level := range viewParentTypes {
		if level == got {
			return fmt.Errorf("this view has parent type %s; import it as clickup_%s instead of clickup_%s", got, name, r.name)
		}
	}
	return fmt.Errorf("this view has parent type %s, which clickup_%s does not manage", got, r.name)
}

// lookupPath returns the value at a dotted path of a decoded JSON object.
func lookupPath(v any, path string) any {
	if path == "" {
		return nil
	}
	for key := range strings.SplitSeq(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}
	return v
}

// isUnset reports whether a value is absent, unknown or null.
func isUnset(v tftypes.Value) bool {
	return v.Type() == nil || !v.IsKnown() || v.IsNull()
}
