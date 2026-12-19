//nolint:testpackage // tests for unexported description helpers
package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestDescriptionsNonEmpty(t *testing.T) {
	t.Parallel()

	for name, desc := range resourceDescriptions {
		if strings.TrimSpace(desc) == "" {
			t.Errorf("resource description for %q is empty", name)
		}
		if !strings.Contains(desc, "ClickUp") {
			t.Errorf("resource description for %q should mention ClickUp", name)
		}
	}
	for name, desc := range dataSourceDescriptions {
		if strings.TrimSpace(desc) == "" {
			t.Errorf("data source description for %q is empty", name)
		}
		if !strings.Contains(desc, "ClickUp") {
			t.Errorf("data source description for %q should mention ClickUp", name)
		}
	}
}

func TestRegisteredSchemasHaveDescriptions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := &ClickUpProvider{}

	for _, factory := range p.Resources(ctx) {
		res := factory()
		var resp resource.SchemaResponse
		res.Schema(ctx, resource.SchemaRequest{}, &resp)
		if strings.TrimSpace(resp.Schema.MarkdownDescription) == "" {
			t.Errorf("registered resource %T has an empty MarkdownDescription", res)
		}
	}

	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		if strings.TrimSpace(resp.Schema.MarkdownDescription) == "" {
			t.Errorf("registered data source %T has an empty MarkdownDescription", ds)
		}
	}
}
