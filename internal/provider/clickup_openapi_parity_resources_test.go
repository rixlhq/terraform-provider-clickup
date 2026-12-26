package provider_test

import (
	"net/http"
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

type resourceWriteCheck struct {
	resName string
	spec    string // "v2" or "v3"
	ops     []openAPIOp
}

const (
	specV2 = "v2"
	specV3 = "v3"
)

var (
	clickupResourceWriteChecks = []resourceWriteCheck{
		{"clickup_chat_channel", specV3, []openAPIOp{
			{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels"},
			{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}"},
		}},
		{"clickup_folder", specV2, []openAPIOp{
			{http.MethodPost, "/v2/space/{space_id}/folder"},
			{http.MethodPut, "/v2/folder/{folder_id}"},
			{http.MethodPut, "/v2/folder/{folder_id}/position"},
		}},
		{"clickup_space_tag", specV2, []openAPIOp{
			{http.MethodPost, "/v2/space/{space_id}/tag"},
			{http.MethodPut, "/v2/space/{space_id}/tag/{tag_name}"},
		}},
		{"clickup_user_group", specV2, []openAPIOp{
			{http.MethodPost, "/v2/team/{team_id}/group"},
			{http.MethodPut, "/v2/group/{group_id}"},
		}},
		{"clickup_webhook", specV2, []openAPIOp{
			{http.MethodPost, "/v2/team/{team_id}/webhook"},
			{http.MethodPut, "/v2/webhook/{webhook_id}"},
		}},
		{"clickup_team_user", specV2, []openAPIOp{
			{http.MethodPost, "/v2/team/{team_id}/user"},
			{http.MethodPut, "/v2/team/{team_id}/user/{user_id}"},
		}},
		{"clickup_team_guest", specV2, []openAPIOp{
			{http.MethodPost, "/v2/team/{team_id}/guest"},
			{http.MethodPut, "/v2/team/{team_id}/guest/{guest_id}"},
		}},
		{"clickup_task_checklist", specV2, []openAPIOp{
			{http.MethodPost, "/v2/task/{task_id}/checklist"},
			{http.MethodPut, "/v2/checklist/{checklist_id}"},
		}},
		{"clickup_checklist_item", specV2, []openAPIOp{
			{http.MethodPost, "/v2/checklist/{checklist_id}/checklist_item"},
			{http.MethodPut, "/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}"},
		}},
		{"clickup_key_result", specV2, []openAPIOp{
			{http.MethodPost, "/v2/goal/{goal_id}/key_result"},
			{http.MethodPut, "/v2/key_result/{key_result_id}"},
		}},
		{"clickup_task_time", specV2, []openAPIOp{
			{http.MethodPost, "/v2/task/{task_id}/time"},
			{http.MethodPut, "/v2/task/{task_id}/time/{interval_id}"},
		}},
		{"clickup_time_entry", specV2, []openAPIOp{
			{http.MethodPost, "/v2/team/{team_Id}/time_entries"},
			{http.MethodPut, "/v2/team/{team_id}/time_entries/{timer_id}"},
		}},
		{"clickup_task_comment", specV2, []openAPIOp{
			{http.MethodPost, "/v2/task/{task_id}/comment"},
			{http.MethodPut, pathV2Comment},
		}},
		{"clickup_list_comment", specV2, []openAPIOp{
			{http.MethodPost, "/v2/list/{list_id}/comment"},
			{http.MethodPut, pathV2Comment},
		}},
		{"clickup_view_comment", specV2, []openAPIOp{
			{http.MethodPost, "/v2/view/{view_id}/comment"},
			{http.MethodPut, pathV2Comment},
		}},
		{"clickup_comment_reply", specV2, []openAPIOp{
			{http.MethodPost, "/v2/comment/{comment_id}/reply"},
			{http.MethodPut, pathV2Comment},
		}},
		{"clickup_task_dependency", specV2, []openAPIOp{{http.MethodPost, "/v2/task/{task_id}/dependency"}}},
		{"clickup_task_custom_field", specV2, []openAPIOp{{http.MethodPost, "/v2/task/{task_id}/field/{field_id}"}}},
		{"clickup_task_guest", specV2, []openAPIOp{{http.MethodPost, "/v2/task/{task_id}/guest/{guest_id}"}}},
		{"clickup_folder_guest", specV2, []openAPIOp{{http.MethodPost, "/v2/folder/{folder_id}/guest/{guest_id}"}}},
		{"clickup_list_guest", specV2, []openAPIOp{{http.MethodPost, "/v2/list/{list_id}/guest/{guest_id}"}}},
	}

	// resourceFieldAliases maps OpenAPI request field names to intentional Terraform attribute names.
	resourceFieldAliases = map[string]string{
		"clickup_space_tag.tag.fg_color":     "tag_fg", // renamed via spaceTagUpdateColorNames on PUT
		"clickup_space_tag.tag.bg_color":     "tag_bg", // renamed via spaceTagUpdateColorNames on PUT
		"clickup_task_dependency.depends_on": "depends_on_id",
		"clickup_task_custom_field.value":    "value",
	}

	// excludedResourceOpenAPIFields lists OpenAPI request properties not currently in Terraform schemas.
	// Entries marked [GAP] are genuine discrepancies reported for follow-up; [PR #54] tracks open PR fixes.
	excludedResourceOpenAPIFields = map[string]string{
		"clickup_chat_channel.content_format":     "[GAP] PATCH supports content_format (text/md, text/plain); not yet exposed",
		"clickup_chat_channel.location":           "[GAP] PATCH supports location object (id, type); not yet exposed",
		"clickup_folder.position":                 "[INTENTIONAL] PUT /position ordering omitted; only parent_folder_id managed",
		"clickup_folder.custom_type_map":          "[INTENTIONAL] PUT /position custom task type remapping omitted",
		"clickup_time_entry.stop":                 "[INTENTIONAL] duration/end used instead of stop alias",
		"clickup_list_comment.group_assignee":     "[GAP] PUT /v2/comment/{comment_id} accepts group_assignee",
		"clickup_view_comment.assignee":           "[GAP] PUT /v2/comment/{comment_id} accepts assignee",
		"clickup_view_comment.group_assignee":     "[GAP] PUT /v2/comment/{comment_id} accepts group_assignee",
		"clickup_comment_reply.comment_markdown":  "[GAP] POST /v2/comment/{comment_id}/reply accepts comment_markdown",
		"clickup_comment_reply.notify_all":        "[GAP] POST /v2/comment/{comment_id}/reply accepts notify_all",
		"clickup_task_custom_field.value_options": "[INTENTIONAL] optional date-field metadata omitted",
	}

	// optionalRequiredResourceFields lists OpenAPI required request fields intentionally Optional/Optional+Computed in Terraform.
	optionalRequiredResourceFields = map[string]string{
		"clickup_user_group.members":        "defaults to {add: [], rem: []} on create",
		"clickup_user_group.members.add":    "Optional+Computed inside members object",
		"clickup_user_group.members.rem":    "Optional+Computed inside members object",
		"clickup_webhook.status":            "create does not require status; Optional+Computed",
		"clickup_team_user.username":        "create does not accept username; Optional+Computed",
		"clickup_team_user.custom_role_id":  "Optional+Computed on create and update",
		"clickup_key_result.task_ids":       "Optional in Terraform; only needed for automatic key results",
		"clickup_key_result.list_ids":       "Optional in Terraform; only needed for automatic key results",
		"clickup_key_result.steps_current":  "Optional+Computed; update-only progress field",
		"clickup_key_result.note":           "Optional; update-only note field",
		"clickup_time_entry.tags":           "Optional+Computed on create and update",
		"clickup_task_comment.notify_all":   "defaults to false on create",
		"clickup_task_comment.comment_text": "ExactlyOneOf with comment_markdown",
		"clickup_task_comment.assignee":     "Optional+Computed on create and update",
		"clickup_task_comment.resolved":     "Optional+Computed; update-only field",
		"clickup_list_comment.notify_all":   "defaults to false on create",
		"clickup_list_comment.assignee":     "Optional+Computed; [PR #54] also adds assignee to updateBodyFields",
		"clickup_list_comment.resolved":     "Optional+Computed; update-only field",
		"clickup_view_comment.notify_all":   "defaults to false on create",
		"clickup_view_comment.resolved":     "Optional+Computed; update-only field",
		"clickup_comment_reply.assignee":    "Optional+Computed on create and update",
		"clickup_comment_reply.resolved":    "Optional+Computed; update-only field",
	}
)

func TestClickUpOpenAPIResourceParity(t *testing.T) {
	t.Parallel()

	v2 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V2.json")
	v3 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	resources := collectRegisteredResources(t)

	for _, check := range clickupResourceWriteChecks {
		schema, ok := resources[check.resName]
		if !ok {
			t.Errorf("resource %s is not registered", check.resName)
			continue
		}
		spec := v2
		if check.spec == specV3 {
			spec = v3
		}
		for _, opKey := range check.ops {
			checkClickUpResourceWriteOp(t, spec, check.resName, opKey, schema.Attributes)
		}
	}

	// Verify V3 audit_logs data source request/query fields.
	ds := collectRegisteredDataSources(t)
	auditSchema, ok := ds["clickup_audit_logs"]
	if !ok {
		t.Fatal("clickup_audit_logs data source is not registered")
	}
	auditOp, ok := loadOperation(t, v3, http.MethodPost, "/api/v3/workspaces/{workspace_id}/auditlogs", "clickup_audit_logs")
	if !ok {
		return
	}
	for _, param := range auditOp.Parameters {
		if param.In == "query" {
			if _, exists := auditSchema.Attributes[param.Name]; !exists {
				t.Errorf("clickup_audit_logs missing query parameter attribute %q", param.Name)
			}
		}
	}
	if bodySchema, hasBody := extractRequestBodySchema(v3, auditOp); hasBody {
		props, _ := collectSchemaPropsAndRequired(v3, bodySchema)
		for name := range props {
			if name == "filter" {
				// [GAP] V3 auditlogs POST body supports structured filter object; not yet exposed.
				continue
			}
			if _, exists := auditSchema.Attributes[name]; !exists {
				t.Errorf("clickup_audit_logs missing request body attribute %q", name)
			}
		}
	}
}

func checkClickUpResourceWriteOp(t *testing.T, spec paritySpec, resName string, opKey openAPIOp, attrs map[string]rschema.Attribute) {
	t.Helper()
	op, ok := loadOperation(t, spec, opKey.method, opKey.path, resName)
	if !ok {
		return
	}
	bodySchema, ok := extractRequestBodySchema(spec, op)
	if !ok {
		t.Errorf("%s %s %s has no requestBody schema", resName, opKey.method, opKey.path)
		return
	}
	props, required := collectSchemaPropsAndRequired(spec, bodySchema)
	compareClickUpResourceProps(t, spec, resName, props, required, attrs)
}

func compareClickUpResourceProps(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, required map[string]bool, attrs map[string]rschema.Attribute) {
	t.Helper()
	for propName, propSchema := range props {
		full := prefix + "." + propName
		if _, excluded := excludedResourceOpenAPIFields[full]; excluded {
			continue
		}
		tfName := propName
		if alias, ok := resourceFieldAliases[full]; ok {
			tfName = alias
		}
		attr, ok := attrs[tfName]
		if !ok {
			t.Errorf("%s missing OpenAPI request field %q (expected attr %q)", prefix, propName, tfName)
			continue
		}
		if required[propName] && !attr.IsRequired() {
			if _, allowed := optionalRequiredResourceFields[full]; !allowed {
				t.Errorf("%s.%s (attr %q) is required in OpenAPI but not Required in Terraform", prefix, propName, tfName)
			}
		}
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, childReq := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareClickUpResourceProps(t, spec, full, childProps, childReq, nested)
			}
		}
	}
}
