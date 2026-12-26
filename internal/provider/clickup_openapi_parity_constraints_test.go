package provider_test

import (
	"net/http"
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

const attrCommentText = "comment_text"

// missingValidatorAllowlist documents OpenAPI enum/bound constraints not yet enforced by validators.
var missingValidatorAllowlist = map[string]string{
	"data.clickup_audit_logs.applicability": "[GAP] V3 OpenAPI defines 7 enum values, but schema has no stringvalidator.OneOf",
}

func TestClickUpOpenAPIConstraintParity(t *testing.T) {
	t.Parallel()

	v3 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	dataSources := collectRegisteredDataSources(t)
	resources := collectRegisteredResources(t)

	checkAuditLogsV3Constraints(t, v3, dataSources["clickup_audit_logs"])
	checkChatChannelV3Constraints(t, v3, resources["clickup_chat_channel"])
	checkHandWrittenV2Constraints(t, resources)
}

func checkAuditLogsV3Constraints(t *testing.T, v3 paritySpec, schema dschema.Schema) {
	t.Helper()
	op, ok := loadOperation(t, v3, http.MethodPost, "/api/v3/workspaces/{workspace_id}/auditlogs", "clickup_audit_logs")
	if !ok {
		return
	}
	for _, param := range op.Parameters {
		if param.In != "query" || param.Name != "limit" {
			continue
		}
		ps := resolveSchema(v3, param.Schema)
		if ps.Minimum == nil || ps.Maximum == nil {
			t.Fatal("V3 auditlogs limit query param missing min/max bounds")
		}
		intAttr, ok := schema.Attributes["limit"].(dschema.Int64Attribute)
		if !ok {
			t.Fatalf("data.clickup_audit_logs.limit expected Int64Attribute, got %T", schema.Attributes["limit"])
		}
		assertInt64Bounds(t, "data.clickup_audit_logs.limit", intAttr.Validators, *ps.Minimum, *ps.Maximum)
	}
	bodySchema, ok := extractRequestBodySchema(v3, op)
	if !ok {
		t.Fatal("V3 auditlogs missing requestBody schema")
	}
	props, _ := collectSchemaPropsAndRequired(v3, bodySchema)
	appSchema := resolveSchema(v3, props["applicability"])
	appEnums := appSchema.stringEnums()
	if len(appEnums) == 0 {
		t.Fatal("V3 auditlogs applicability schema missing string enum")
	}
	if _, skipped := missingValidatorAllowlist["data.clickup_audit_logs.applicability"]; !skipped {
		strAttr, ok := schema.Attributes["applicability"].(dschema.StringAttribute)
		if !ok {
			t.Fatalf("data.clickup_audit_logs.applicability expected StringAttribute, got %T", schema.Attributes["applicability"])
		}
		assertStringValidatorCases(t, "data.clickup_audit_logs.applicability", strAttr.Validators, appEnums, []string{"__INVALID__"})
	}
}

func checkChatChannelV3Constraints(t *testing.T, v3 paritySpec, schema rschema.Schema) {
	t.Helper()
	op, ok := loadOperation(t, v3, http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels", "clickup_chat_channel")
	if !ok {
		return
	}
	bodySchema, ok := extractRequestBodySchema(v3, op)
	if !ok {
		t.Fatal("V3 createChatChannel missing requestBody schema")
	}
	props, _ := collectSchemaPropsAndRequired(v3, bodySchema)

	visSchema := resolveSchema(v3, props["visibility"])
	visEnums := visSchema.stringEnums()
	if len(visEnums) == 0 {
		t.Fatal("V3 createChatChannel visibility missing string enum")
	}
	visAttr, ok := schema.Attributes["visibility"].(rschema.StringAttribute)
	if !ok {
		t.Fatalf("clickup_chat_channel.visibility expected StringAttribute, got %T", schema.Attributes["visibility"])
	}
	assertStringValidatorCases(t, "clickup_chat_channel.visibility", visAttr.Validators, visEnums, []string{"__INVALID__"})

	userIDsSchema := resolveSchema(v3, props["user_ids"])
	if userIDsSchema.MaxItems == nil {
		t.Fatal("V3 createChatChannel user_ids missing maxItems")
	}
	userIDsAttr, ok := schema.Attributes["user_ids"].(rschema.ListAttribute)
	if !ok {
		t.Fatalf("clickup_chat_channel.user_ids expected ListAttribute, got %T", schema.Attributes["user_ids"])
	}
	assertListSizeAtMost(t, "clickup_chat_channel.user_ids", userIDsAttr.Validators, *userIDsSchema.MaxItems)

	nameAttr, ok := schema.Attributes["name"].(rschema.StringAttribute)
	if !ok {
		t.Fatalf("clickup_chat_channel.name expected StringAttribute, got %T", schema.Attributes["name"])
	}
	assertStringValidatorCases(t, "clickup_chat_channel.name", nameAttr.Validators, []string{"general"}, []string{""})
}

func checkHandWrittenV2Constraints(t *testing.T, resources map[string]rschema.Schema) {
	t.Helper()
	enumChecks := []struct {
		resName string
		attr    string
		valid   []string
		invalid []string
	}{
		{"clickup_task_guest", "permission_level", []string{"read", "comment", "edit", "create"}, []string{"admin", ""}},
		{"clickup_folder_guest", "permission_level", []string{"read", "comment", "edit", "create"}, []string{"admin", ""}},
		{"clickup_list_guest", "permission_level", []string{"read", "comment", "edit", "create"}, []string{"admin", ""}},
		{"clickup_key_result", "type", []string{"number", "currency", "boolean", "percentage", "automatic"}, []string{"invalid", ""}},
		{"clickup_time_entry", "tag_action", []string{"add", "remove", "replace"}, []string{"delete", ""}},
		{"clickup_team_user", "email", []string{"alice@example.com"}, []string{"not-an-email", ""}},
		{"clickup_team_guest", "email", []string{"guest@example.com"}, []string{"not-an-email", ""}},
		{"clickup_folder", "name", []string{"Sprint"}, []string{""}},
		{"clickup_task_checklist", "name", []string{"QA"}, []string{""}},
		{"clickup_checklist_item", "name", []string{"Step 1"}, []string{""}},
		{"clickup_key_result", "name", []string{"Ship v1"}, []string{""}},
		{"clickup_comment_reply", attrCommentText, []string{"Done"}, []string{""}},
		{"clickup_webhook", "endpoint", []string{"https://example.com/hook", "hooks.example.com/cb"}, []string{"ftp://bad", ""}},
		{"clickup_webhook", "status", []string{"active"}, []string{""}},
	}
	for _, tc := range enumChecks {
		s, ok := resources[tc.resName]
		if !ok {
			t.Errorf("resource %s not registered", tc.resName)
			continue
		}
		strAttr, ok := s.Attributes[tc.attr].(rschema.StringAttribute)
		if !ok {
			t.Errorf("%s.%s expected StringAttribute, got %T", tc.resName, tc.attr, s.Attributes[tc.attr])
			continue
		}
		assertStringValidatorCases(t, tc.resName+"."+tc.attr, strAttr.Validators, tc.valid, tc.invalid)
	}

	eventsAttr, ok := resources["clickup_webhook"].Attributes["events"].(rschema.ListAttribute)
	if !ok {
		t.Fatalf("clickup_webhook.events expected ListAttribute, got %T", resources["clickup_webhook"].Attributes["events"])
	}
	assertListSizeAtLeast(t, "clickup_webhook.events", eventsAttr.Validators, 1)
}
