package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.ResourceWithModifyPlan = &genericResource{}

// clearRule describes how to clear an attribute that was removed from config.
type clearRule struct {
	// bodyKey is the update body key to send; empty means the attribute name.
	bodyKey string
	// value is the explicit clear value; nil is sent as JSON null.
	value any
	// unless names an attribute that, when configured, supersedes this one.
	unless string
	// followUp is set when updateFollowUp clears the attribute through its own
	// endpoint, so nothing is added to the update body.
	followUp bool
}

// pendingClears returns the attributes that were configured before and have
// since been removed from config.
func (r *genericResource) pendingClears(config tftypes.Value, configured map[string]bool) []string {
	obj, err := asObject(config)
	if err != nil {
		return nil
	}
	isNull := func(name string) bool {
		v, ok := obj[name]
		return !ok || v.IsNull()
	}
	var out []string
	for name, rule := range r.clearRules {
		if configured[name] && isNull(name) && (rule.unless == "" || isNull(rule.unless)) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// ModifyPlan plans removed clearable attributes as unknown so that removing
// them produces an update, and rejects changes to fixed attributes. Other computed attributes absent from config are
// also unknown, as they are for any other update.
func (r *genericResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	resp.Diagnostics.Append(r.fixedAttributeErrors(req.State.Raw, req.Plan.Raw)...)
	if len(r.clearRules) == 0 || resp.Diagnostics.HasError() {
		return
	}
	configured, diags := loadConfigured(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || len(r.pendingClears(req.Config.Raw, configured)) == 0 {
		return
	}

	config, err := asObject(req.Config.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Plan Error", err.Error())
		return
	}
	plan, err := asObject(req.Plan.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Plan Error", err.Error())
		return
	}
	for name, attr := range r.schema(ctx).Attributes {
		if v, ok := plan[name]; ok && attr.IsComputed() && config[name].IsNull() {
			plan[name] = tftypes.NewValue(v.Type(), tftypes.UnknownValue)
		}
	}
	resp.Plan.Raw = tftypes.NewValue(req.Plan.Raw.Type(), plan)
}

// addClears sets the explicit clear values on the update body.
func (r *genericResource) addClears(body map[string]any, clears []string) {
	for _, name := range clears {
		rule := r.clearRules[name]
		if rule.followUp {
			continue
		}
		key := rule.bodyKey
		if key == "" {
			key = name
		}
		body[key] = rule.value
	}
}

// withNullAttributes returns v with the named attributes set to null, so the
// follow-up read cannot fall back to the values that were just cleared.
func withNullAttributes(v tftypes.Value, names []string) tftypes.Value {
	obj, err := asObject(v)
	if err != nil {
		return v
	}
	for _, name := range names {
		if cur, ok := obj[name]; ok {
			obj[name] = tftypes.NewValue(cur.Type(), nil)
		}
	}
	return tftypes.NewValue(v.Type(), obj)
}

// uncleared returns the attributes that ClickUp still reports a value for.
func uncleared(v tftypes.Value, names []string) ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	obj, err := asObject(v)
	if err != nil {
		return nil, diags
	}
	var out []string
	for _, name := range names {
		cur, ok := obj[name]
		if !ok || cur.IsNull() || !cur.IsKnown() {
			continue
		}
		// ClickUp may report a cleared number as 0 and a cleared text as blank.
		if s, err := valueAsString(cur); err == nil && (strings.TrimSpace(s) == "" || (s == "0" && cur.Type().Is(tftypes.Number))) {
			continue
		}
		out = append(out, name)
		diags.AddWarning("Attribute Not Cleared", fmt.Sprintf("ClickUp still returns a value for %q; the next apply will try to clear it again.", name))
	}
	return out, diags
}
