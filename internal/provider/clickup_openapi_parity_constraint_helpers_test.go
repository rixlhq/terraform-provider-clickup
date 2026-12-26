package provider_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func assertAutoDSParamConstraint(t *testing.T, label string, spec paritySpec, ps paritySchema, attr dschema.Attribute) {
	t.Helper()
	if _, relaxed := relaxedConstraintAllowlist[label]; relaxed {
		return
	}
	if enums := ps.stringEnums(); len(enums) > 0 {
		strAttr, ok := attr.(dschema.StringAttribute)
		if !ok {
			t.Errorf("%s expected StringAttribute for enum constraint %v, got %T", label, enums, attr)
			return
		}
		assertStringValidatorCases(t, label, strAttr.Validators, enums, []string{bogusEnumValue})
	}
	if ps.Minimum != nil && ps.Maximum != nil {
		intAttr, ok := attr.(dschema.Int64Attribute)
		if !ok {
			t.Errorf("%s expected Int64Attribute for range constraint %d..%d, got %T", label, *ps.Minimum, *ps.Maximum, attr)
			return
		}
		assertInt64Bounds(t, label, intAttr.Validators, *ps.Minimum, *ps.Maximum)
	}
	if ps.MaxLength != nil {
		if strAttr, ok := attr.(dschema.StringAttribute); ok {
			assertStringValidatorCases(t, label, strAttr.Validators,
				[]string{strings.Repeat("a", *ps.MaxLength)},
				[]string{strings.Repeat("a", *ps.MaxLength+1)})
		}
	}
	if ps.Pattern != "" {
		if strAttr, ok := attr.(dschema.StringAttribute); ok && len(strAttr.Validators) == 0 {
			t.Errorf("%s has OpenAPI pattern %q but no validators", label, ps.Pattern)
		}
	}
	if listAttr, ok := attr.(dschema.ListAttribute); ok {
		assertDSListConstraints(t, label, spec, ps, listAttr)
	}
}

func assertDSListConstraints(t *testing.T, label string, spec paritySpec, ps paritySchema, listAttr dschema.ListAttribute) {
	t.Helper()
	if ps.MinItems != nil && *ps.MinItems > 0 {
		assertListSizeAtLeast(t, label, listAttr.Validators, *ps.MinItems)
	}
	if ps.MaxItems != nil {
		assertListSizeAtMost(t, label, listAttr.Validators, *ps.MaxItems)
	}
	if ps.Items != nil {
		itemSchema := resolveSchema(spec, *ps.Items)
		if enums := itemSchema.stringEnums(); len(enums) > 0 {
			assertListEnumConstraint(t, label, listAttr.Validators, enums)
		}
	}
}

func assertAutoResourceAttrConstraint(t *testing.T, tfPath string, spec paritySpec, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	if listAttr, ok := attr.(rschema.ListAttribute); ok {
		assertResourceListConstraints(t, tfPath, spec, ps, listAttr)
		return
	}
	if intAttr, ok := attr.(rschema.Int64Attribute); ok {
		if ps.Minimum != nil && ps.Maximum != nil {
			assertInt64Bounds(t, tfPath, intAttr.Validators, *ps.Minimum, *ps.Maximum)
		}
		return
	}
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		return
	}
	if enums := ps.stringEnums(); len(enums) > 0 {
		assertStringValidatorCases(t, tfPath, strAttr.Validators, enums, []string{bogusEnumValue})
	}
	if ps.MaxLength != nil {
		assertStringValidatorCases(t, tfPath, strAttr.Validators,
			[]string{strings.Repeat("a", *ps.MaxLength)},
			[]string{strings.Repeat("a", *ps.MaxLength+1)})
	}
	if ps.Pattern != "" && len(strAttr.Validators) == 0 {
		t.Errorf("%s has OpenAPI pattern %q but no validators", tfPath, ps.Pattern)
	}
}

func assertResourceListConstraints(t *testing.T, tfPath string, spec paritySpec, ps paritySchema, listAttr rschema.ListAttribute) {
	t.Helper()
	if ps.MinItems != nil && *ps.MinItems > 0 {
		assertListSizeAtLeast(t, tfPath, listAttr.Validators, *ps.MinItems)
	}
	if ps.MaxItems != nil {
		assertListSizeAtMost(t, tfPath, listAttr.Validators, *ps.MaxItems)
	}
	if ps.Items != nil {
		itemSchema := resolveSchema(spec, *ps.Items)
		if enums := itemSchema.stringEnums(); len(enums) > 0 {
			assertListEnumConstraint(t, tfPath, listAttr.Validators, enums)
		}
	}
}

func assertListEnumConstraint(t *testing.T, key string, validators []validator.List, allowed []string) {
	t.Helper()
	for _, v := range allowed {
		req := validator.ListRequest{Path: path.Root(key), ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue(v)})}
		var vresp validator.ListResponse
		for _, val := range validators {
			val.ValidateList(t.Context(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() {
			t.Errorf("%s must accept enum value %q: %v", key, v, vresp.Diagnostics)
		}
	}
	badReq := validator.ListRequest{Path: path.Root(key), ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue(bogusEnumValue)})}
	var badResp validator.ListResponse
	for _, val := range validators {
		val.ValidateList(t.Context(), badReq, &badResp)
	}
	if !badResp.Diagnostics.HasError() {
		t.Errorf("%s must reject bogus enum value %q", key, bogusEnumValue)
	}
}
