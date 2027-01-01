package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	clickup "github.com/rixlhq/terraform-provider-clickup/internal/provider"
)

func TestConfigureRejectsUnknownValues(t *testing.T) {
	// An unknown value must not silently fall back to the environment.
	t.Setenv("CLICKUP_API_TOKEN", "pk_from_env")

	p := clickup.New("test")()
	var schema provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &schema)

	for _, name := range []string{"api_token", "base_url", "v3_base_url"} {
		t.Run(name, func(t *testing.T) {
			values := map[string]tftypes.Value{}
			for _, attr := range []string{"api_token", "base_url", "v3_base_url"} {
				values[attr] = tftypes.NewValue(tftypes.String, nil)
			}
			values[name] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
			config := tfsdk.Config{
				Schema: schema.Schema,
				Raw:    tftypes.NewValue(schema.Schema.Type().TerraformType(t.Context()), values),
			}

			var resp provider.ConfigureResponse
			p.Configure(t.Context(), provider.ConfigureRequest{Config: config}, &resp)

			errs := resp.Diagnostics.Errors()
			if len(errs) != 1 || resp.ResourceData != nil {
				t.Fatalf("diagnostics = %v, resource data = %v", errs, resp.ResourceData)
			}
			withPath, ok := errs[0].(diag.DiagnosticWithPath)
			if !ok || !withPath.Path().Equal(path.Root(name)) {
				t.Fatalf("expected an attribute error on %s, got %v", name, errs[0])
			}
		})
	}
}
