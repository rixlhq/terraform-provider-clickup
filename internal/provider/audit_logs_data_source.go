package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
	"github.com/rixlhq/terraform-provider-clickup/internal/providerdata"
)

type auditLogsDataSource struct {
	client *clickupv3.Client
}

// newAuditLogsDataSource returns a data source instance for clickup_audit_logs.
func newAuditLogsDataSource() datasource.DataSource {
	return &auditLogsDataSource{}
}

// Metadata sets the data source type name for clickup_audit_logs.
func (d *auditLogsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "clickup_audit_logs"
}

// Schema defines the schema for clickup_audit_logs.
func (d *auditLogsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Queries ClickUp audit logs via the V3 API. Returns the JSON response; use `jsondecode()` to parse.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the Workspace to query audit logs for.",
				Required:            true,
			},
			"applicability": schema.StringAttribute{
				MarkdownDescription: "Type of logs to filter by. Options: `agent-settings-activity`, `auth-and-security`, `chat-activity`, `custom-fields`, `hierarchy-activity`, `user-activity`, `other-activity`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						"agent-settings-activity",
						"auth-and-security",
						"chat-activity",
						"custom-fields",
						"hierarchy-activity",
						"user-activity",
						"other-activity",
					),
				},
			},
			"cursor": schema.StringAttribute{
				MarkdownDescription: "The cursor to use to fetch the next page of results.",
				Optional:            true,
			},
			"limit": schema.Int64Attribute{
				MarkdownDescription: "The maximum number of results to fetch for this page (1–100).",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"next_cursor": schema.StringAttribute{
				MarkdownDescription: "The next cursor returned by the API for pagination.",
				Computed:            true,
			},
			"result": schema.StringAttribute{
				MarkdownDescription: "The JSON response from the ClickUp V3 API. Use `jsondecode()` to parse it.",
				Computed:            true,
			},
		},
	}
}

// Configure initializes the ClickUp V3 client for the audit logs data source.
func (d *auditLogsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerdata.Data)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *providerdata.Data, got %T", req.ProviderData))
		return
	}
	d.client = pd.ClickUpV3
}

type auditLogsModel struct {
	WorkspaceID   types.String `tfsdk:"workspace_id"`
	Applicability types.String `tfsdk:"applicability"`
	Cursor        types.String `tfsdk:"cursor"`
	Limit         types.Int64  `tfsdk:"limit"`
	NextCursor    types.String `tfsdk:"next_cursor"`
	Result        types.String `tfsdk:"result"`
}

// Read queries audit logs from ClickUp via POST /api/v3/workspaces/{workspace_id}/auditlogs.
func (d *auditLogsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Missing ClickUp V3 Client", "Configure the provider with api_token to use this data source.")
		return
	}

	var data auditLogsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wsID, err := strconv.ParseInt(data.WorkspaceID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace_id", "workspace_id must be a numeric string")
		return
	}

	body := clickupv3.AutoAuditlogAuditLogQueryRequest{}
	if !data.Applicability.IsNull() && data.Applicability.ValueString() != "" {
		body.Applicability = clickupv3.NewOptAutoAuditlogAuditLogQueryRequestApplicability(
			clickupv3.AutoAuditlogAuditLogQueryRequestApplicability(data.Applicability.ValueString()),
		)
	}

	params := clickupv3.QueryAuditLogParams{
		WorkspaceID: clickupv3.AutoAuditlogWorkspaceAuditLogPublicControllerQueryAuditLogWorkspaceIdPath(wsID),
	}
	if !data.Cursor.IsNull() && data.Cursor.ValueString() != "" {
		params.Cursor = clickupv3.NewOptString(data.Cursor.ValueString())
	}
	if !data.Limit.IsNull() && !data.Limit.IsUnknown() {
		params.Limit = clickupv3.NewOptAutoAuditlogWorkspaceAuditLogPublicControllerQueryAuditLogLimitQuery(
			clickupv3.AutoAuditlogWorkspaceAuditLogPublicControllerQueryAuditLogLimitQuery(data.Limit.ValueInt64()),
		)
	}

	auditResp, err := d.client.QueryAuditLog(ctx, &body, params)
	if err != nil {
		resp.Diagnostics.AddError("ClickUp V3 API Error", err.Error())
		return
	}

	compact, err := json.Marshal(auditResp)
	if err != nil {
		resp.Diagnostics.AddError("Response Encode Error", err.Error())
		return
	}

	data.NextCursor = types.StringValue(auditResp.NextCursor)
	data.Result = types.StringValue(string(compact))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
