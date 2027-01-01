package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

var _ resource.ResourceWithImportState = &genericResource{}

// ImportState imports an existing generic resource into Terraform state using its identifier.
// For resources with composite paths (e.g. space_id:tag_name), the ID can be provided
// as colon-separated components matching the required path parameters.
func (r *genericResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	fullType, ok := r.tfType(ctx).(tftypes.Object)
	if !ok {
		resp.Diagnostics.AddError("Import Error", "resource schema is not an object")
		return
	}

	vals := make(map[string]tftypes.Value, len(fullType.AttributeTypes))
	for k, at := range fullType.AttributeTypes {
		vals[k] = tftypes.NewValue(at, nil)
	}

	parent := r.parentAttr()
	if _, ok := fullType.AttributeTypes[parent]; !ok || parent == r.idParam() {
		r.populateSingleID(ctx, fullType, vals, req.ID, resp)
	} else {
		r.populateParentChildID(ctx, fullType, vals, req.ID, resp)
	}
	if !resp.Diagnostics.HasError() {
		resp.State.Raw = tftypes.NewValue(fullType, vals)
	}
}

// populateParentChildID handles "parent_id:child_id" import IDs. A bare child ID
// is only accepted when the parent can be recovered from the read response.
func (r *genericResource) populateParentChildID(ctx context.Context, fullType tftypes.Object, vals map[string]tftypes.Value, rawID string, resp *resource.ImportStateResponse) {
	parent, child := r.parentAttr(), r.idParam()
	parentID, childID, composite := strings.Cut(rawID, ":")
	if !composite {
		if _, ok := r.parentFromResponse[parent]; ok {
			r.populateSingleID(ctx, fullType, vals, rawID, resp)
			return
		}
	}
	if !composite || parentID == "" || childID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("expected %s:%s, got %q", parent, child, rawID))
		return
	}

	r.populateSingleID(ctx, fullType, vals, childID, resp)
	val, err := clickupcommon.JSONToTfValue(ctx, fullType.AttributeTypes[parent], parentID)
	if err != nil {
		resp.Diagnostics.AddError("ID Conversion Error", err.Error())
		return
	}
	vals[parent] = val
}

// populateSingleID assigns the import ID to the resource's primary identifier attribute.
func (r *genericResource) populateSingleID(ctx context.Context, fullType tftypes.Object, vals map[string]tftypes.Value, rawID string, resp *resource.ImportStateResponse) {
	param := r.idParam()
	attrType, ok := fullType.AttributeTypes[param]
	if !ok {
		if at, hasID := fullType.AttributeTypes["id"]; hasID {
			param = "id"
			attrType = at
		} else {
			resp.Diagnostics.AddError("Import Error", fmt.Sprintf("cannot find identifier attribute %q in schema", param))
			return
		}
	}

	newVal, err := clickupcommon.JSONToTfValue(ctx, attrType, rawID)
	if err != nil {
		resp.Diagnostics.AddError("ID Conversion Error", err.Error())
		return
	}
	vals[param] = newVal

	if param != "id" {
		if idType, hasID := fullType.AttributeTypes["id"]; hasID {
			if idVal, err := clickupcommon.JSONToTfValue(ctx, idType, rawID); err == nil {
				vals["id"] = idVal
			}
		}
	}
}
