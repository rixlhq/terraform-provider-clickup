package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// Read detects drift by fetching the parent object. The resource is removed
// from state when the parent is gone (404) or when the parent response shows
// that the association no longer exists. Anything ambiguous keeps the state.
func (r *associationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token to use this resource.")
		return
	}

	parentPath, diags := r.buildPath(r.readPath, req.State.Raw)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	raw, err := r.client.Get(ctx, parentPath, nil)
	if err != nil {
		if clickupclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}
	if r.removed == nil {
		return
	}

	jsonVal, err := clickupcommon.DecodeJSONResponse(raw)
	if err != nil {
		resp.Diagnostics.AddError("Response Decode Error", err.Error())
		return
	}
	parent, ok := jsonVal.(map[string]any)
	if !ok {
		return
	}
	attrs, err := stringAttributes(req.State.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Invalid State", err.Error())
		return
	}
	if r.removed(parent, attrs) {
		resp.State.RemoveResource(ctx)
	}
}
