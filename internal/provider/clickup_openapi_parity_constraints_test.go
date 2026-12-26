package provider_test

import (
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

const (
	bogusEnumValue  = "__INVALID__"
	attrCommentText = "comment_text"
)

// relaxedConstraintAllowlist documents intentional validator relaxations or
// upstream ClickUp OpenAPI constraint quirks where a strict validator is omitted.
var relaxedConstraintAllowlist = map[string]string{}

func TestClickUpOpenAPIConstraintParity(t *testing.T) {
	t.Parallel()

	v2 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V2.json")
	v3 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	dataSources := collectRegisteredDataSources(t)
	resources := collectRegisteredResources(t)

	checkAutoDSConstraints(t, v2, clickupV2DataSourceOps, dataSources)
	checkAutoDSConstraints(t, v3, clickupV3DataSourceOps, dataSources)
	checkAutoResourceConstraints(t, v2, v3, resources)
	checkHandWrittenV2Constraints(t, resources)
}

func checkAutoDSConstraints(t *testing.T, spec paritySpec, dsOps map[string]openAPIOp, schemas map[string]dschema.Schema) {
	t.Helper()
	for dsName, opKey := range dsOps {
		schema, ok := schemas[dsName]
		if !ok {
			continue
		}
		op, ok := loadOperation(t, spec, opKey.method, opKey.path, dsName)
		if !ok {
			continue
		}
		for _, param := range op.Parameters {
			if param.In != "query" && param.In != "path" {
				continue
			}
			ps := resolveSchema(spec, param.Schema)
			tfName := clickupcommon.TerraformIdentifier(param.Name)
			attr, ok := schema.Attributes[tfName]
			if !ok {
				continue
			}
			assertAutoDSParamConstraint(t, "data."+dsName+"."+tfName, spec, ps, attr)
		}
		if bodySchema, hasBody := extractRequestBodySchema(spec, op); hasBody {
			props, _ := collectSchemaPropsAndRequired(spec, bodySchema)
			for propName, propSchema := range props {
				tfName := clickupcommon.TerraformIdentifier(propName)
				attr, ok := schema.Attributes[tfName]
				if !ok {
					continue
				}
				assertAutoDSParamConstraint(t, "data."+dsName+"."+tfName, spec, resolveSchema(spec, propSchema), attr)
			}
		}
	}
}

func checkAutoResourceConstraints(t *testing.T, v2, v3 paritySpec, schemas map[string]rschema.Schema) {
	t.Helper()
	for _, check := range clickupResourceWriteChecks {
		schema, ok := schemas[check.resName]
		if !ok {
			continue
		}
		spec := v2
		if check.spec == specV3 {
			spec = v3
		}
		for _, opKey := range check.ops {
			op, ok := loadOperation(t, spec, opKey.method, opKey.path, check.resName)
			if !ok {
				continue
			}
			bodySchema, ok := extractRequestBodySchema(spec, op)
			if !ok {
				continue
			}
			props, _ := collectSchemaPropsAndRequired(spec, bodySchema)
			compareResourceConstraints(t, spec, check.resName, props, schema.Attributes)
		}
	}
}

func compareResourceConstraints(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, attrs map[string]rschema.Attribute) {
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
			continue
		}
		tfPath := prefix + "." + tfName
		ps := resolveSchema(spec, propSchema)
		if _, relaxed := relaxedConstraintAllowlist[tfPath]; !relaxed {
			assertAutoResourceAttrConstraint(t, tfPath, spec, ps, attr)
		}
		childSchema := ps
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _ := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareResourceConstraints(t, spec, full, childProps, nested)
			}
		}
	}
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
		{"clickup_chat_channel", "name", []string{"general"}, []string{""}},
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
