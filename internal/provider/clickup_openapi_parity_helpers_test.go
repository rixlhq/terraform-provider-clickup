package provider_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider"
)

const testProviderType = "clickup"

var (
	parityPathParamRe    = regexp.MustCompile(`\{[^}]+\}`)
	supportedHTTPMethods = map[string]bool{
		"get":    true,
		"post":   true,
		"put":    true,
		"patch":  true,
		"delete": true,
	}
)

func normalizeOpenAPIPath(p string) string {
	norm := parityPathParamRe.ReplaceAllString(strings.TrimSpace(p), "{}")
	if len(norm) > 1 {
		norm = strings.TrimRight(norm, "/")
	}
	return norm
}

func collectRegisteredResources(t *testing.T) map[string]rschema.Schema {
	t.Helper()
	ctx := context.Background()
	p := provider.New("test")()
	out := make(map[string]rschema.Schema)
	for _, factory := range p.Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		out[meta.TypeName] = resp.Schema
	}
	return out
}

func collectRegisteredDataSources(t *testing.T) map[string]dschema.Schema {
	t.Helper()
	ctx := context.Background()
	p := provider.New("test")()
	out := make(map[string]dschema.Schema)
	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		out[meta.TypeName] = resp.Schema
	}
	return out
}

func resourceNestedAttrsOf(attr rschema.Attribute) map[string]rschema.Attribute {
	switch a := attr.(type) {
	case rschema.SingleNestedAttribute:
		return a.Attributes
	case rschema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.MapNestedAttribute:
		return a.NestedObject.Attributes
	default:
		return nil
	}
}

func datasourceNestedAttrsOf(attr dschema.Attribute) map[string]dschema.Attribute {
	switch a := attr.(type) {
	case dschema.SingleNestedAttribute:
		return a.Attributes
	case dschema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case dschema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case dschema.MapNestedAttribute:
		return a.NestedObject.Attributes
	default:
		return nil
	}
}

func assertStringValidatorCases(t *testing.T, label string, validators []validator.String, valid, invalid []string) {
	t.Helper()
	singleVals := make([]validator.String, 0, len(validators))
	for _, val := range validators {
		if isCrossAttrStringValidator(t.Context(), val) {
			continue
		}
		singleVals = append(singleVals, val)
	}
	for _, v := range valid {
		var vresp validator.StringResponse
		req := validator.StringRequest{Path: path.Root(label), ConfigValue: types.StringValue(v)}
		for _, val := range singleVals {
			val.ValidateString(t.Context(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() {
			t.Errorf("%s must accept %q: %v", label, v, vresp.Diagnostics.Errors())
		}
	}
	for _, v := range invalid {
		var vresp validator.StringResponse
		req := validator.StringRequest{Path: path.Root(label), ConfigValue: types.StringValue(v)}
		for _, val := range singleVals {
			val.ValidateString(t.Context(), req, &vresp)
		}
		if !vresp.Diagnostics.HasError() {
			t.Errorf("%s must reject %q", label, v)
		}
	}
}

func isCrossAttrStringValidator(ctx context.Context, val validator.String) bool {
	desc := strings.ToLower(val.Description(ctx))
	return strings.Contains(desc, "one and only one attribute") ||
		strings.Contains(desc, "cannot be configured together") ||
		strings.Contains(desc, "must be configured together") ||
		strings.Contains(desc, "at least one attribute")
}

func assertInt64Bounds(t *testing.T, label string, validators []validator.Int64, minVal, maxVal int64) {
	t.Helper()
	for _, okVal := range []int64{minVal, maxVal} {
		var vresp validator.Int64Response
		req := validator.Int64Request{Path: path.Root(label), ConfigValue: types.Int64Value(okVal)}
		for _, val := range validators {
			val.ValidateInt64(t.Context(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() {
			t.Errorf("%s must accept boundary value %d: %v", label, okVal, vresp.Diagnostics.Errors())
		}
	}
	for _, badVal := range []int64{minVal - 1, maxVal + 1} {
		var vresp validator.Int64Response
		req := validator.Int64Request{Path: path.Root(label), ConfigValue: types.Int64Value(badVal)}
		for _, val := range validators {
			val.ValidateInt64(t.Context(), req, &vresp)
		}
		if !vresp.Diagnostics.HasError() {
			t.Errorf("%s must reject out-of-range value %d (expected %d..%d)", label, badVal, minVal, maxVal)
		}
	}
}

func assertListSizeAtMost(t *testing.T, label string, validators []validator.List, maxItems int) {
	t.Helper()
	makeList := func(n int) types.List {
		elems := make([]attr.Value, n)
		for i := range n {
			elems[i] = types.StringValue("u")
		}
		return types.ListValueMust(types.StringType, elems)
	}
	var okResp validator.ListResponse
	okReq := validator.ListRequest{Path: path.Root(label), ConfigValue: makeList(maxItems)}
	for _, val := range validators {
		val.ValidateList(t.Context(), okReq, &okResp)
	}
	if okResp.Diagnostics.HasError() {
		t.Errorf("%s must accept list of size %d: %v", label, maxItems, okResp.Diagnostics.Errors())
	}
	var badResp validator.ListResponse
	badReq := validator.ListRequest{Path: path.Root(label), ConfigValue: makeList(maxItems + 1)}
	for _, val := range validators {
		val.ValidateList(t.Context(), badReq, &badResp)
	}
	if !badResp.Diagnostics.HasError() {
		t.Errorf("%s must reject list of size %d (max %d)", label, maxItems+1, maxItems)
	}
}

func assertListSizeAtLeast(t *testing.T, label string, validators []validator.List, minItems int) {
	t.Helper()
	makeList := func(n int) types.List {
		elems := make([]attr.Value, n)
		for i := range n {
			elems[i] = types.StringValue("taskCreated")
		}
		return types.ListValueMust(types.StringType, elems)
	}
	var okResp validator.ListResponse
	okReq := validator.ListRequest{Path: path.Root(label), ConfigValue: makeList(minItems)}
	for _, val := range validators {
		val.ValidateList(t.Context(), okReq, &okResp)
	}
	if okResp.Diagnostics.HasError() {
		t.Errorf("%s must accept list of size %d: %v", label, minItems, okResp.Diagnostics.Errors())
	}
	if minItems == 0 {
		return
	}
	var badResp validator.ListResponse
	badReq := validator.ListRequest{Path: path.Root(label), ConfigValue: makeList(minItems - 1)}
	for _, val := range validators {
		val.ValidateList(t.Context(), badReq, &badResp)
	}
	if !badResp.Diagnostics.HasError() {
		t.Errorf("%s must reject list of size %d (min %d)", label, minItems-1, minItems)
	}
}
