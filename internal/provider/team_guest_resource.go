package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/providerdata"
)

// --- team_guest (hand-written) ---
// The invite POST returns { "team": { "members": [...] } }. The generic
// resource cannot extract the ID from this nested structure.

func newTeamGuestResource() resource.Resource {
	return &teamGuestResource{}
}

var _ resource.ResourceWithImportState = &teamGuestResource{}

type teamGuestResource struct {
	client *clickupclient.Client
}

type teamGuestModel struct {
	GuestID               types.String `tfsdk:"guest_id"`
	TeamID                types.String `tfsdk:"team_id"`
	Email                 types.String `tfsdk:"email"`
	CanEditTags           types.Bool   `tfsdk:"can_edit_tags"`
	CanSeeTimeSpent       types.Bool   `tfsdk:"can_see_time_spent"`
	CanSeeTimeEstimated   types.Bool   `tfsdk:"can_see_time_estimated"`
	CanCreateViews        types.Bool   `tfsdk:"can_create_views"`
	CanSeePointsEstimated types.Bool   `tfsdk:"can_see_points_estimated"`
	CustomRoleID          types.Int64  `tfsdk:"custom_role_id"`
}

// Metadata sets the resource type name for clickup_team_guest.
func (r *teamGuestResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_guest"
}

// Schema sets the schema for clickup_team_guest.
func (r *teamGuestResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = teamGuestSchema(ctx)
}

// Configure initializes the ClickUp client for the team guest resource.
func (r *teamGuestResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerdata.Data)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type", fmt.Sprintf("Expected *providerdata.Data, got %T", req.ProviderData))
		return
	}
	r.client = pd.ClickUp
}

func guestPermissionBody(plan teamGuestModel) map[string]any {
	body := map[string]any{}
	if !plan.CanEditTags.IsNull() && !plan.CanEditTags.IsUnknown() {
		body["can_edit_tags"] = plan.CanEditTags.ValueBool()
	}
	if !plan.CanSeeTimeSpent.IsNull() && !plan.CanSeeTimeSpent.IsUnknown() {
		body["can_see_time_spent"] = plan.CanSeeTimeSpent.ValueBool()
	}
	if !plan.CanSeeTimeEstimated.IsNull() && !plan.CanSeeTimeEstimated.IsUnknown() {
		body["can_see_time_estimated"] = plan.CanSeeTimeEstimated.ValueBool()
	}
	if !plan.CanCreateViews.IsNull() && !plan.CanCreateViews.IsUnknown() {
		body["can_create_views"] = plan.CanCreateViews.ValueBool()
	}
	if !plan.CanSeePointsEstimated.IsNull() && !plan.CanSeePointsEstimated.IsUnknown() {
		body["can_see_points_estimated"] = plan.CanSeePointsEstimated.ValueBool()
	}
	if !plan.CustomRoleID.IsNull() && !plan.CustomRoleID.IsUnknown() {
		body["custom_role_id"] = plan.CustomRoleID.ValueInt64()
	}
	return body
}

// Create invites a guest to the ClickUp team.
func (r *teamGuestResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var plan teamGuestModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := guestPermissionBody(plan)
	body["email"] = plan.Email.ValueString()

	apiPath := "/v2/team/" + url.PathEscape(plan.TeamID.ValueString()) + "/guest"
	raw, err := r.client.Post(ctx, apiPath, mustJSON(body))
	if err != nil {
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}

	member, err := extractMemberFromTeamResponse(raw, plan.Email.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Create Response Error", fmt.Sprintf("could not extract guest_id: %s", err))
		return
	}
	plan.GuestID = types.StringValue(strconv.FormatInt(member.User.ID, 10))
	plan.CanEditTags = resolveUnknownBool(plan.CanEditTags, member.CanEditTags)
	plan.CanSeeTimeSpent = resolveUnknownBool(plan.CanSeeTimeSpent, member.CanSeeTimeSpent)
	plan.CanSeeTimeEstimated = resolveUnknownBool(plan.CanSeeTimeEstimated, member.CanSeeTimeEstimated)
	plan.CanCreateViews = resolveUnknownBool(plan.CanCreateViews, member.CanCreateViews)
	plan.CanSeePointsEstimated = resolveUnknownBool(plan.CanSeePointsEstimated, member.CanSeePointsEstimated)
	if plan.CustomRoleID.IsUnknown() {
		if member.User.CustomRole != nil && member.User.CustomRole.ID != nil {
			plan.CustomRoleID = types.Int64Value(*member.User.CustomRole.ID)
		} else {
			plan.CustomRoleID = types.Int64Null()
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the team guest state from ClickUp.
func (r *teamGuestResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state teamGuestModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiPath := "/v2/team/" + url.PathEscape(state.TeamID.ValueString()) + "/guest/" + url.PathEscape(state.GuestID.ValueString())
	raw, err := r.client.Get(ctx, apiPath, nil)
	if err != nil {
		if clickupclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}

	var payload struct {
		Guest teamMemberEntry `json:"guest"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		resp.Diagnostics.AddError("Read Response Error", fmt.Sprintf("could not decode guest response: %s", err))
		return
	}

	g := payload.Guest
	if g.User.ID != 0 {
		state.GuestID = types.StringValue(strconv.FormatInt(g.User.ID, 10))
	}
	if g.User.Email != "" {
		state.Email = types.StringValue(g.User.Email)
	}
	state.CanEditTags = resolveUnknownBool(state.CanEditTags, g.CanEditTags)
	state.CanSeeTimeSpent = resolveUnknownBool(state.CanSeeTimeSpent, g.CanSeeTimeSpent)
	state.CanSeeTimeEstimated = resolveUnknownBool(state.CanSeeTimeEstimated, g.CanSeeTimeEstimated)
	state.CanCreateViews = resolveUnknownBool(state.CanCreateViews, g.CanCreateViews)
	state.CanSeePointsEstimated = resolveUnknownBool(state.CanSeePointsEstimated, g.CanSeePointsEstimated)
	if g.User.CustomRole != nil && g.User.CustomRole.ID != nil {
		state.CustomRoleID = types.Int64Value(*g.User.CustomRole.ID)
	} else {
		state.CustomRoleID = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update modifies permissions or role of an existing team guest in ClickUp.
func (r *teamGuestResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state, plan teamGuestModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := guestPermissionBody(plan)
	apiPath := "/v2/team/" + url.PathEscape(plan.TeamID.ValueString()) + "/guest/" + url.PathEscape(plan.GuestID.ValueString())
	if _, err := r.client.Put(ctx, apiPath, mustJSON(body)); err != nil {
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}
	plan.CanEditTags = resolveUnknownBoolWithState(plan.CanEditTags, state.CanEditTags)
	plan.CanSeeTimeSpent = resolveUnknownBoolWithState(plan.CanSeeTimeSpent, state.CanSeeTimeSpent)
	plan.CanSeeTimeEstimated = resolveUnknownBoolWithState(plan.CanSeeTimeEstimated, state.CanSeeTimeEstimated)
	plan.CanCreateViews = resolveUnknownBoolWithState(plan.CanCreateViews, state.CanCreateViews)
	plan.CanSeePointsEstimated = resolveUnknownBoolWithState(plan.CanSeePointsEstimated, state.CanSeePointsEstimated)
	plan.CustomRoleID = resolveUnknownInt64WithState(plan.CustomRoleID, state.CustomRoleID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes a guest from the ClickUp team.
func (r *teamGuestResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state teamGuestModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiPath := "/v2/team/" + url.PathEscape(state.TeamID.ValueString()) + "/guest/" + url.PathEscape(state.GuestID.ValueString())
	if _, err := r.client.Delete(ctx, apiPath); err != nil {
		if !clickupclient.IsNotFound(err) {
			resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		}
	}
}

// ImportState imports an existing team guest using team_id:guest_id format.
func (r *teamGuestResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected team_id:guest_id format")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("guest_id"), parts[1])...)
}
