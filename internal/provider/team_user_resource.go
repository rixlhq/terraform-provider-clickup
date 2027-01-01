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

// --- team_user (hand-written) ---
// Same pattern as team_guest: invite returns team.members array.

func newTeamUserResource() resource.Resource {
	return &teamUserResource{}
}

var _ resource.ResourceWithImportState = &teamUserResource{}

type teamUserResource struct {
	client *clickupclient.Client
}

type teamUserModel struct {
	UserID       types.String `tfsdk:"user_id"`
	TeamID       types.String `tfsdk:"team_id"`
	Email        types.String `tfsdk:"email"`
	Username     types.String `tfsdk:"username"`
	Admin        types.Bool   `tfsdk:"admin"`
	CustomRoleID types.Int64  `tfsdk:"custom_role_id"`
}

// Metadata sets the resource type name for clickup_team_user.
func (r *teamUserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_user"
}

// Schema sets the schema for clickup_team_user.
func (r *teamUserResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = teamUserSchema(ctx)
}

// Configure initializes the ClickUp client for the team user resource.
func (r *teamUserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create invites a user to the ClickUp team.
func (r *teamUserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var plan teamUserModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"email": plan.Email.ValueString(),
		"admin": plan.Admin.ValueBool(),
	}
	if !plan.CustomRoleID.IsNull() && !plan.CustomRoleID.IsUnknown() {
		body["custom_role_id"] = plan.CustomRoleID.ValueInt64()
	}

	apiPath := "/v2/team/" + url.PathEscape(plan.TeamID.ValueString()) + "/user"
	raw, err := r.client.Post(ctx, apiPath, mustJSON(body))
	if err != nil {
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}

	member, err := extractMemberFromTeamResponse(raw, plan.Email.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Create Response Error", fmt.Sprintf("could not extract user_id: %s", err))
		return
	}
	plan.UserID = types.StringValue(strconv.FormatInt(member.User.ID, 10))
	if plan.Username.IsUnknown() {
		if member.User.Username != "" {
			plan.Username = types.StringValue(member.User.Username)
		} else {
			plan.Username = types.StringNull()
		}
	}
	if plan.CustomRoleID.IsUnknown() {
		if member.User.CustomRole != nil && member.User.CustomRole.ID != nil {
			plan.CustomRoleID = types.Int64Value(*member.User.CustomRole.ID)
		} else {
			plan.CustomRoleID = types.Int64Null()
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the team user state from ClickUp.
func (r *teamUserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state teamUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiPath := "/v2/team/" + url.PathEscape(state.TeamID.ValueString()) + "/user/" + url.PathEscape(state.UserID.ValueString())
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
		Member teamMemberEntry `json:"member"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		resp.Diagnostics.AddError("Read Response Error", fmt.Sprintf("could not decode user response: %s", err))
		return
	}

	u := payload.Member.User
	if u.ID != 0 {
		state.UserID = types.StringValue(strconv.FormatInt(u.ID, 10))
	}
	if u.Email != "" {
		state.Email = types.StringValue(u.Email)
	}
	if u.Username != "" {
		state.Username = types.StringValue(u.Username)
	}
	if u.Role != nil {
		// Owner = 1, Admin = 2, Member = 3, Guest = 4
		state.Admin = types.BoolValue(*u.Role == 1 || *u.Role == 2)
	}
	if u.CustomRole != nil && u.CustomRole.ID != nil {
		state.CustomRoleID = types.Int64Value(*u.CustomRole.ID)
	} else {
		state.CustomRoleID = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update modifies an existing team user in ClickUp.
func (r *teamUserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state, plan teamUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"admin": plan.Admin.ValueBool(),
	}
	if !plan.Username.IsNull() && !plan.Username.IsUnknown() && plan.Username.ValueString() != "" {
		body["username"] = plan.Username.ValueString()
	}
	if !plan.CustomRoleID.IsNull() && !plan.CustomRoleID.IsUnknown() {
		body["custom_role_id"] = plan.CustomRoleID.ValueInt64()
	}

	apiPath := "/v2/team/" + url.PathEscape(plan.TeamID.ValueString()) + "/user/" + url.PathEscape(plan.UserID.ValueString())
	if _, err := r.client.Put(ctx, apiPath, mustJSON(body)); err != nil {
		resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		return
	}
	if plan.Username.IsUnknown() {
		if !state.Username.IsUnknown() {
			plan.Username = state.Username
		} else {
			plan.Username = types.StringNull()
		}
	}
	plan.CustomRoleID = resolveUnknownInt64WithState(plan.CustomRoleID, state.CustomRoleID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes a user from the ClickUp team.
func (r *teamUserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp Client", "Configure the provider with api_token.")
		return
	}
	var state teamUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiPath := "/v2/team/" + url.PathEscape(state.TeamID.ValueString()) + "/user/" + url.PathEscape(state.UserID.ValueString())
	if _, err := r.client.Delete(ctx, apiPath); err != nil {
		if !clickupclient.IsNotFound(err) {
			resp.Diagnostics.AddError("ClickUp API Error", err.Error())
		}
	}
}

// ImportState imports an existing team user using team_id:user_id format.
func (r *teamUserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected team_id:user_id format")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), parts[1])...)
}
