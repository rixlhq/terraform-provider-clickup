package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

var _ resource.ResourceWithValidateConfig = &genericResource{}

// ValidateConfig requires both id and value on every custom_fields element.
// The schema attributes are computed so that unconfigured fields do not diff.
func (r *genericResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	list, ok := attrAt(req.Config.Raw, "custom_fields")
	if !ok {
		return
	}
	for _, field := range customFields(list) {
		obj, err := asObject(field.element)
		if err != nil {
			continue
		}
		if obj["id"].IsNull() || obj["value"].IsNull() {
			resp.Diagnostics.AddError("Invalid custom_fields", "Each custom_fields element requires both id and value.")
			return
		}
	}
}

// createFollowUp applies the task settings the create endpoint does not accept.
func (r *genericResource) createFollowUp(ctx context.Context, id string, plan tftypes.Value) diag.Diagnostics {
	var diags diag.Diagnostics
	watchers, ok := listAt(ctx, plan, "watchers", "add")
	if r.name != "task" || !ok || len(watchers) == 0 {
		return diags
	}
	body, err := json.Marshal(map[string]any{"watchers": map[string]any{"add": watchers, "rem": []any{}}})
	if err == nil {
		_, err = r.client.Put(ctx, "/v2/task/"+url.PathEscape(id), body)
	}
	if err != nil {
		diags.AddError("ClickUp API Error", fmt.Sprintf("set task watchers: %s", err))
	}
	return diags
}

// updateFollowUp applies the task changes that have their own endpoints.
// managed reports whether custom_fields was configured at the last apply; only
// then are the values of fields removed from config deleted. clears lists the
// attributes that were removed from config.
func (r *genericResource) updateFollowUp(ctx context.Context, id string, state, plan tftypes.Value, managed bool, clears []string) diag.Diagnostics {
	var diags diag.Diagnostics
	if r.name != "task" {
		return diags
	}
	base := "/v2/task/" + url.PathEscape(id)
	err := r.updateTaskTags(ctx, base, state, plan)
	if err == nil {
		err = r.updateTaskFields(ctx, base, state, plan, managed)
	}
	if err == nil {
		err = r.updateTaskLink(ctx, id, state, plan, slices.Contains(clears, linksToAttr))
	}
	if err != nil {
		diags.AddError("ClickUp API Error", err.Error())
	}
	return diags
}

func (r *genericResource) updateTaskTags(ctx context.Context, base string, state, plan tftypes.Value) error {
	want, ok := listAt(ctx, plan, "tags")
	if !ok {
		return nil
	}
	have, _ := listAt(ctx, state, "tags")
	for _, tag := range without(want, have) {
		if _, err := r.client.Post(ctx, base+"/tag/"+url.PathEscape(fmt.Sprint(tag)), []byte("{}")); err != nil {
			return fmt.Errorf("add tag %q: %w", tag, err)
		}
	}
	for _, tag := range without(have, want) {
		if _, err := r.client.Delete(ctx, base+"/tag/"+url.PathEscape(fmt.Sprint(tag))); err != nil && !clickupclient.IsNotFound(err) {
			return fmt.Errorf("remove tag %q: %w", tag, err)
		}
	}
	return nil
}

func (r *genericResource) updateTaskFields(ctx context.Context, base string, state, plan tftypes.Value, managed bool) error {
	list, ok := attrAt(plan, "custom_fields")
	if !ok {
		return nil
	}
	want := customFields(list)
	var have []customField
	if prior, ok := attrAt(state, "custom_fields"); ok {
		have = customFields(prior)
	}
	for _, f := range want {
		old, found := findCustomField(have, f.id)
		if f.value == "" || (found && old.value != "" && sameFieldValue(old.value, f.value)) {
			continue
		}
		body, err := json.Marshal(map[string]any{"value": parseJSONText(f.value)})
		if err != nil {
			return err
		}
		if _, err := r.client.Post(ctx, base+"/field/"+url.PathEscape(f.id), body); err != nil {
			return fmt.Errorf("set custom field %s: %w", f.id, err)
		}
	}
	if !managed {
		return nil
	}
	return r.removeTaskFields(ctx, base, have, want)
}

func (r *genericResource) removeTaskFields(ctx context.Context, base string, have, want []customField) error {
	for _, f := range have {
		if _, keep := findCustomField(want, f.id); keep || f.value == "" {
			continue
		}
		if _, err := r.client.Delete(ctx, base+"/field/"+url.PathEscape(f.id)); err != nil && !clickupclient.IsNotFound(err) {
			return fmt.Errorf("remove custom field %s: %w", f.id, err)
		}
	}
	return nil
}
