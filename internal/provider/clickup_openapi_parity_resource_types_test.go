package provider_test

import (
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// excludedResourceTypeParityFields lists resource attributes whose Terraform type
// intentionally differs from the raw OpenAPI request schema type.
var excludedResourceTypeParityFields = map[string]string{
	"clickup_user_group.members":           "POST takes user ID array; PUT takes {add, rem} object; createTransforms converts it",
	"clickup_webhook.list_id":              "V2 spec declares integer; ClickUp IDs are modeled as strings in Terraform",
	"clickup_webhook.space_id":             "V2 spec declares integer; ClickUp IDs are modeled as strings in Terraform",
	"clickup_webhook.folder_id":            "V2 spec declares integer; ClickUp IDs are modeled as strings in Terraform",
	"clickup_webhook.events":               "V2 PUT spec erroneously declares string; POST declares array of strings",
	"clickup_checklist_item.assignee":      "V2 POST declares integer while PUT declares string|null; modeled as string",
	"clickup_task_comment.group_assignee":  "V2 POST declares string (UUID) while PUT /v2/comment declares integer",
	"clickup_comment_reply.group_assignee": "V2 POST /reply refs POST /task/comment (string) while PUT /v2/comment declares integer",
	"clickup_task_custom_field.value":      "polymorphic field modeled as JSON-encoded string via parseCustomFieldValues",
}

func TestClickUpOpenAPIResourceTypeParity(t *testing.T) {
	t.Parallel()

	v2 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V2.json")
	v3 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	resources := collectRegisteredResources(t)

	for _, check := range clickupResourceWriteChecks {
		schema, ok := resources[check.resName]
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
			compareResourceTypes(t, spec, check.resName, props, schema.Attributes)
		}
	}
}

func compareResourceTypes(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, attrs map[string]rschema.Attribute) {
	t.Helper()
	for propName, propSchema := range props {
		full := prefix + "." + propName
		if _, excluded := excludedResourceOpenAPIFields[full]; excluded {
			continue
		}
		if _, excluded := excludedResourceTypeParityFields[full]; excluded {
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
		checkResourceAttrType(t, full, spec, propSchema, attr)
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _ := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareResourceTypes(t, spec, full, childProps, nested)
			}
		}
	}
}

func checkResourceAttrType(t *testing.T, full string, spec paritySpec, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	resolved := resolveSchema(spec, ps)
	jsonTypes := nonNullJSONTypes(spec, resolved)
	if len(jsonTypes) == 0 {
		return
	}
	for _, jt := range jsonTypes {
		if isCompatibleResourceTFType(jt, attr) {
			return
		}
	}
	t.Errorf("%s has incompatible type: OpenAPI %v vs Terraform %T", full, jsonTypes, attr)
}

func isCompatibleResourceTFType(jsonType string, attr rschema.Attribute) bool {
	switch jsonType {
	case "string":
		_, ok := attr.(rschema.StringAttribute)
		return ok
	case "integer":
		switch attr.(type) {
		case rschema.Int64Attribute, rschema.NumberAttribute:
			return true
		}
	case "number":
		switch attr.(type) {
		case rschema.NumberAttribute, rschema.Float64Attribute, rschema.Int64Attribute:
			return true
		}
	case "boolean":
		_, ok := attr.(rschema.BoolAttribute)
		return ok
	case "array":
		switch attr.(type) {
		case rschema.ListAttribute, rschema.SetAttribute, rschema.ListNestedAttribute, rschema.SetNestedAttribute:
			return true
		}
	case "object":
		switch attr.(type) {
		case rschema.SingleNestedAttribute, rschema.MapAttribute, rschema.MapNestedAttribute:
			return true
		}
	}
	return false
}
