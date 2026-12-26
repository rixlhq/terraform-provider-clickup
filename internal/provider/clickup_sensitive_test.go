package provider_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider"
)

// sensitiveNamePatterns matches attribute names that normally carry secrets.
var sensitiveNamePatterns = []string{
	"password",
	"secret",
	"token",
	"api_key",
	"private_key",
	"credential",
	"authorization",
}

// nonSensitiveAllowlist lists attribute paths matching sensitiveNamePatterns
// that are currently unmarked. Generated-code findings are tracked explicitly
// here rather than hand-edited under internal/provider/generated/.
var nonSensitiveAllowlist = map[string]string{
	"data.clickup_webhooks.webhooks.secret":  "[GENERATED GAP] webhook signing secret in internal/provider/generated/datasource_webhooks/webhooks_data_source_gen.go",
	"data.clickup_tasks.tasks.sharing.token": "[GENERATED GAP] public share token in internal/provider/generated/datasource_tasks/tasks_data_source_gen.go",
}

func TestAllSchemasSensitiveAttributes(t *testing.T) {
	t.Parallel()

	p := provider.New("test")()
	ctx := context.Background()

	var pResp frameworkprovider.SchemaResponse
	p.Schema(ctx, frameworkprovider.SchemaRequest{}, &pResp)
	checkProviderAttrsSensitive(t, "provider.clickup", pResp.Schema.Attributes)

	for _, factory := range p.Resources(ctx) {
		res := factory()
		var meta resource.MetadataResponse
		res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp resource.SchemaResponse
		res.Schema(ctx, resource.SchemaRequest{}, &resp)
		checkResourceAttrsSensitive(t, "resource."+meta.TypeName, resp.Schema.Attributes)
	}

	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		checkDataSourceAttrsSensitive(t, "data."+meta.TypeName, resp.Schema.Attributes)
	}
}

func checkProviderAttrsSensitive(t *testing.T, prefix string, attrs map[string]pschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		full := prefix + "." + name
		if shouldBeSensitive(full, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", full)
		}
		switch a := attr.(type) {
		case pschema.SingleNestedAttribute:
			checkProviderAttrsSensitive(t, full, a.Attributes)
		case pschema.ListNestedAttribute:
			checkProviderAttrsSensitive(t, full, a.NestedObject.Attributes)
		case pschema.SetNestedAttribute:
			checkProviderAttrsSensitive(t, full, a.NestedObject.Attributes)
		case pschema.MapNestedAttribute:
			checkProviderAttrsSensitive(t, full, a.NestedObject.Attributes)
		}
	}
}

func checkResourceAttrsSensitive(t *testing.T, prefix string, attrs map[string]rschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		full := prefix + "." + name
		if shouldBeSensitive(full, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", full)
		}
		switch a := attr.(type) {
		case rschema.SingleNestedAttribute:
			checkResourceAttrsSensitive(t, full, a.Attributes)
		case rschema.ListNestedAttribute:
			checkResourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		case rschema.SetNestedAttribute:
			checkResourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		case rschema.MapNestedAttribute:
			checkResourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		}
	}
}

func checkDataSourceAttrsSensitive(t *testing.T, prefix string, attrs map[string]dschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		full := prefix + "." + name
		if shouldBeSensitive(full, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", full)
		}
		switch a := attr.(type) {
		case dschema.SingleNestedAttribute:
			checkDataSourceAttrsSensitive(t, full, a.Attributes)
		case dschema.ListNestedAttribute:
			checkDataSourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		case dschema.SetNestedAttribute:
			checkDataSourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		case dschema.MapNestedAttribute:
			checkDataSourceAttrsSensitive(t, full, a.NestedObject.Attributes)
		}
	}
}

func shouldBeSensitive(fullPath, attrName string) bool {
	if _, allowed := nonSensitiveAllowlist[fullPath]; allowed {
		return false
	}
	lower := strings.ToLower(attrName)
	for _, pat := range sensitiveNamePatterns {
		if strings.Contains(lower, pat) {
			return true
		}
	}
	return false
}
