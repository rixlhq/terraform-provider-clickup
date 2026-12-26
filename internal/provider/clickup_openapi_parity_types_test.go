package provider_test

import (
	"maps"
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// rawJSONDataSources return raw JSON strings in a "result" attribute instead of typed schemas.
var rawJSONDataSources = map[string]bool{
	"clickup_audit_logs":          true,
	"clickup_bulk_time_in_status": true,
	"clickup_folder":              true,
	"clickup_goals":               true,
	"clickup_task":                true,
	"clickup_task_time_in_status": true,
	"clickup_time_entries":        true,
	"clickup_view":                true,
	"clickup_view_tasks":          true,
}

const (
	exclRawQueryParamString = "raw JSON data source passes query/path parameters as strings"
	exclRawQueryParamList   = "raw JSON data source serializes list as repeated query parameters"
)

// excludedDSTypeParityFields lists data source attributes whose Terraform type
// intentionally differs from the raw OpenAPI schema type.
var excludedDSTypeParityFields = map[string]string{
	"clickup_audit_logs.workspace_id":               "V3 spec declares number; workspace IDs are numeric strings parsed in Read",
	"clickup_bulk_time_in_status.team_id":           exclRawQueryParamString,
	"clickup_bulk_time_in_status.custom_task_ids":   exclRawQueryParamString,
	"clickup_bulk_time_in_status.task_ids":          exclRawQueryParamList,
	"clickup_folder.folder_id":                      exclRawQueryParamString,
	"clickup_goals.team_id":                         exclRawQueryParamString,
	"clickup_task.team_id":                          exclRawQueryParamString,
	"clickup_task.custom_task_ids":                  exclRawQueryParamString,
	"clickup_task_time_in_status.team_id":           exclRawQueryParamString,
	"clickup_task_time_in_status.custom_task_ids":   exclRawQueryParamString,
	"clickup_time_entries.team_id":                  exclRawQueryParamString,
	"clickup_time_entries.start_date":               exclRawQueryParamString,
	"clickup_time_entries.end_date":                 exclRawQueryParamString,
	"clickup_time_entries.assignee":                 exclRawQueryParamString,
	"clickup_time_entries.space_id":                 exclRawQueryParamString,
	"clickup_time_entries.folder_id":                exclRawQueryParamString,
	"clickup_time_entries.list_id":                  exclRawQueryParamString,
	"clickup_time_entries.custom_task_ids":          exclRawQueryParamString,
	"clickup_time_entries.is_billable":              exclRawQueryParamString,
	"clickup_time_entries.include_task_tags":        exclRawQueryParamString,
	"clickup_time_entries.include_location_names":   exclRawQueryParamString,
	"clickup_time_entries.include_approval_history": exclRawQueryParamString,
	"clickup_time_entries.include_approval_details": exclRawQueryParamString,
}

func TestClickUpOpenAPIDataSourceTypeParity(t *testing.T) {
	t.Parallel()

	v2 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V2.json")
	v3 := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	dataSources := collectRegisteredDataSources(t)

	checkDSTypeParityMap(t, v2, clickupV2DataSourceOps, dataSources)
	checkDSTypeParityMap(t, v3, clickupV3DataSourceOps, dataSources)
}

func checkDSTypeParityMap(t *testing.T, spec paritySpec, dsOps map[string]openAPIOp, schemas map[string]dschema.Schema) {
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
		checkDataSourceTypeParity(t, dsName, spec, op, schema)
	}
}

func checkDataSourceTypeParity(t *testing.T, dsName string, spec paritySpec, op parityOperation, schema dschema.Schema) {
	t.Helper()
	paramSchemas := collectDSParamSchemas(op)
	if bodySchema, hasBody := extractRequestBodySchema(spec, op); hasBody {
		props, _ := collectSchemaPropsAndRequired(spec, bodySchema)
		for k, v := range props {
			paramSchemas[clickupcommon.TerraformIdentifier(k)] = v
		}
	}
	if rawJSONDataSources[dsName] {
		compareDSObjectTypes(t, dsName, spec, paramSchemas, schema.Attributes)
		return
	}
	respSchema, isArray := extract200Schema(spec, op)
	if isArray {
		compareDSObjectTypes(t, dsName, spec, paramSchemas, schema.Attributes)
		return
	}
	expected, _ := collectSchemaPropsAndRequired(spec, respSchema)
	maps.Copy(expected, paramSchemas)
	compareDSObjectTypes(t, dsName, spec, expected, schema.Attributes)
}

func collectDSParamSchemas(op parityOperation) map[string]paritySchema {
	out := make(map[string]paritySchema, len(op.Parameters))
	for _, p := range op.Parameters {
		if p.In != "query" && p.In != "path" {
			continue
		}
		out[clickupcommon.TerraformIdentifier(p.Name)] = p.Schema
	}
	return out
}

func compareDSObjectTypes(t *testing.T, prefix string, spec paritySpec, expected map[string]paritySchema, actual map[string]dschema.Attribute) {
	t.Helper()
	for name, propSchema := range expected {
		full := prefix + "." + name
		attr, ok := actual[name]
		if !ok {
			continue
		}
		checkDSAttrType(t, full, spec, propSchema, attr)
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _ := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := datasourceNestedAttrsOf(attr); nested != nil {
				compareDSObjectTypes(t, full, spec, childProps, nested)
			}
		}
	}
}

func checkDSAttrType(t *testing.T, full string, spec paritySpec, ps paritySchema, attr dschema.Attribute) {
	t.Helper()
	if _, excluded := excludedDSTypeParityFields[full]; excluded {
		return
	}
	resolved := resolveSchema(spec, ps)
	jsonTypes := nonNullJSONTypes(spec, resolved)
	if len(jsonTypes) == 0 {
		return
	}
	for _, jt := range jsonTypes {
		if isCompatibleDSTFType(jt, attr) {
			return
		}
	}
	t.Errorf("%s has incompatible type: OpenAPI %v vs Terraform %T", full, jsonTypes, attr)
}

func isCompatibleDSTFType(jsonType string, attr dschema.Attribute) bool {
	switch jsonType {
	case "string":
		_, ok := attr.(dschema.StringAttribute)
		return ok
	case "integer":
		switch attr.(type) {
		case dschema.Int64Attribute, dschema.NumberAttribute:
			return true
		}
	case "number":
		switch attr.(type) {
		case dschema.NumberAttribute, dschema.Float64Attribute, dschema.Int64Attribute:
			return true
		}
	case "boolean":
		_, ok := attr.(dschema.BoolAttribute)
		return ok
	case "array":
		switch attr.(type) {
		case dschema.ListAttribute, dschema.SetAttribute, dschema.ListNestedAttribute, dschema.SetNestedAttribute:
			return true
		}
	case "object":
		switch attr.(type) {
		case dschema.SingleNestedAttribute, dschema.MapAttribute, dschema.MapNestedAttribute:
			return true
		}
	}
	return false
}

func extract200Schema(spec paritySpec, op parityOperation) (paritySchema, bool) {
	for _, status := range []string{"200", "201"} {
		resp, ok := op.Responses[status]
		if !ok || len(resp.Content) == 0 {
			continue
		}
		if c, ok := resp.Content["application/json"]; ok {
			s := resolveSchema(spec, c.Schema)
			if s.isArray() && s.Items != nil {
				return resolveSchema(spec, *s.Items), true
			}
			return s, false
		}
	}
	return paritySchema{}, false
}

func nonNullJSONTypes(spec paritySpec, s paritySchema) []string {
	var out []string
	for _, jt := range s.jsonTypes() {
		if jt != "null" {
			out = append(out, jt)
		}
	}
	if len(out) == 0 && (len(s.Properties) > 0 || len(s.AllOf) > 0) {
		return []string{"object"}
	}
	if len(out) == 0 {
		for _, sub := range s.AnyOf {
			out = append(out, nonNullJSONTypes(spec, resolveSchema(spec, sub))...)
		}
		for _, sub := range s.OneOf {
			out = append(out, nonNullJSONTypes(spec, resolveSchema(spec, sub))...)
		}
	}
	return out
}
