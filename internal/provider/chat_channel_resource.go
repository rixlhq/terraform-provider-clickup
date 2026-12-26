package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
)

// Create creates a new chat channel in the specified ClickUp workspace via the V3 API.
func (r *chatChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp V3 Client", "Configure the provider with api_token to use this resource.")
		return
	}

	var plan chatChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wsID, err := strconv.Atoi(plan.WorkspaceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace_id", "workspace_id must be a numeric string")
		return
	}

	body := clickupv3.ChatCreateChatChannel{
		Name:    plan.Name.ValueString(),
		UserIds: stringListValue(plan.UserIDs),
	}
	if !plan.Description.IsNull() {
		body.Description = clickupv3.NewOptString(plan.Description.ValueString())
	}
	if !plan.Topic.IsNull() {
		body.Topic = clickupv3.NewOptString(plan.Topic.ValueString())
	}
	if !plan.Visibility.IsNull() {
		body.Visibility = clickupv3.NewOptChatCreateChatChannelVisibility(clickupv3.ChatCreateChatChannelVisibility(plan.Visibility.ValueString()))
	}

	res, err := r.client.CreateChatChannel(ctx, &body, clickupv3.CreateChatChannelParams{
		WorkspaceID: clickupv3.ChatPublicApiChatChannelsControllerCreateChatChannelWorkspaceIdPath(wsID),
	})
	if err != nil {
		resp.Diagnostics.AddError("ClickUp V3 API Error", err.Error())
		return
	}

	switch v := res.(type) {
	case *clickupv3.ChatPublicApiChatChannelsControllerCreateChatChannel201Response:
		r.applyChannelToModel(&plan, v.Data)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	case *clickupv3.ChatPublicApiErrorResponseStatusCode:
		resp.Diagnostics.AddError("ClickUp V3 API Error", formatChatAPIError(v.StatusCode, v.Response))
	default:
		resp.Diagnostics.AddError("Create Chat Channel Error", fmt.Sprintf("unexpected response type %T", res))
	}
}

// Read refreshes the chat channel state from the ClickUp V3 API.
func (r *chatChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp V3 Client", "Configure the provider with api_token to use this resource.")
		return
	}

	var state chatChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wsID, err := strconv.Atoi(state.WorkspaceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace_id", "workspace_id must be a numeric string")
		return
	}

	res, err := r.client.GetChatChannel(ctx, clickupv3.GetChatChannelParams{
		WorkspaceID: clickupv3.ChatPublicApiChatChannelsControllerGetChatChannelWorkspaceIdPath(wsID),
		ChannelID:   state.ChannelID.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("ClickUp V3 API Error", err.Error())
		return
	}

	switch v := res.(type) {
	case *clickupv3.ChatPublicApiChatChannelsControllerGetChatChannel200Response:
		r.applyChannelToModel(&state, v.Data)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	case *clickupv3.ChatPublicApiErrorResponse:
		resp.State.RemoveResource(ctx)
		return
	case *clickupv3.ChatPublicApiErrorResponseStatusCode:
		if v.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("ClickUp V3 API Error", formatChatAPIError(v.StatusCode, v.Response))
	default:
		resp.Diagnostics.AddError("Read Chat Channel Error", fmt.Sprintf("unexpected response type %T", res))
	}
}

// Update updates an existing chat channel in ClickUp via the V3 API.
func (r *chatChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp V3 Client", "Configure the provider with api_token to use this resource.")
		return
	}

	var plan chatChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state chatChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wsID, err := strconv.Atoi(plan.WorkspaceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace_id", "workspace_id must be a numeric string")
		return
	}

	body := clickupv3.ChatUpdateChatChannel{}
	if !plan.Name.IsNull() {
		body.Name = clickupv3.NewOptString(plan.Name.ValueString())
	}
	if !plan.Description.IsNull() {
		body.Description = clickupv3.NewOptString(plan.Description.ValueString())
	}
	if !plan.Topic.IsNull() {
		body.Topic = clickupv3.NewOptString(plan.Topic.ValueString())
	}
	if !plan.Visibility.IsNull() {
		body.Visibility = clickupv3.NewOptChatUpdateChatChannelVisibility(clickupv3.ChatUpdateChatChannelVisibility(plan.Visibility.ValueString()))
	}

	res, err := r.client.UpdateChatChannel(ctx, &body, clickupv3.UpdateChatChannelParams{
		WorkspaceID: clickupv3.ChatPublicApiChatChannelsControllerUpdateChatChannelWorkspaceIdPath(wsID),
		ChannelID:   state.ChannelID.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("ClickUp V3 API Error", err.Error())
		return
	}

	switch v := res.(type) {
	case *clickupv3.ChatPublicApiChatChannelsControllerUpdateChatChannel200Response:
		r.applyChannelToModel(&plan, v.Data)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	case *clickupv3.UpdateChatChannelBadRequest:
		resp.Diagnostics.AddError("ClickUp V3 API Error", formatChatAPIError(http.StatusBadRequest, clickupv3.ChatPublicApiErrorResponse(*v)))
	case *clickupv3.UpdateChatChannelNotFound:
		resp.Diagnostics.AddError("ClickUp V3 API Error", formatChatAPIError(http.StatusNotFound, clickupv3.ChatPublicApiErrorResponse(*v)))
	case *clickupv3.ChatPublicApiErrorResponseStatusCode:
		resp.Diagnostics.AddError("ClickUp V3 API Error", formatChatAPIError(v.StatusCode, v.Response))
	default:
		resp.Diagnostics.AddError("Update Chat Channel Error", fmt.Sprintf("unexpected response type %T", res))
	}
}

// Delete removes a chat channel from ClickUp via the V3 API.
func (r *chatChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp V3 Client", "Configure the provider with api_token to use this resource.")
		return
	}

	var state chatChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wsID, err := strconv.Atoi(state.WorkspaceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace_id", "workspace_id must be a numeric string")
		return
	}

	res, err := r.client.DeleteChatChannel(ctx, clickupv3.DeleteChatChannelParams{
		WorkspaceID: clickupv3.ChatPublicApiChatChannelsControllerDeleteChatChannelWorkspaceIdPath(wsID),
		ChannelID:   state.ChannelID.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("ClickUp V3 API Error", err.Error())
		return
	}

	switch v := res.(type) {
	case *clickupv3.DeleteChatChannelNoContentApplicationJSON, *clickupv3.ChatPublicApiErrorResponse:
		return
	case *clickupv3.ChatPublicApiErrorResponseStatusCode:
		if v.StatusCode == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("ClickUp V3 API Error",
			"delete chat channel failed: "+formatChatAPIError(v.StatusCode, v.Response))
		return
	default:
		resp.Diagnostics.AddError("Delete Chat Channel Error", fmt.Sprintf("unexpected response type %T", res))
	}
}

// ImportState imports an existing chat channel using workspace_id:channel_id format.
func (r *chatChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: workspace_id:channel_id
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid Import ID",
			"expected format: workspace_id:channel_id")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("channel_id"), parts[1])...)
}

func formatChatAPIError(statusCode int, e clickupv3.ChatPublicApiErrorResponse) string {
	if !e.TraceID.IsNull() && e.TraceID.Value != "" {
		return fmt.Sprintf("status %d: %s (trace_id: %s)", statusCode, e.Message, e.TraceID.Value)
	}
	return fmt.Sprintf("status %d: %s", statusCode, e.Message)
}
