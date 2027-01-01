//nolint:testpackage // inspects unexported resource wiring
package provider

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	resource_schema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/clickupv3"
	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
	"github.com/rixlhq/terraform-provider-clickup/internal/providerdata"
)

// The tests in this file check rules that every resource must follow and that
// lint cannot see. The maps list the exceptions with their reason; an entry
// that no longer applies fails the test too.

const (
	createOption = "option of the create request, not a property of the object"
	followUp     = "updated by a follow-up request or derived fields"
	knownGap     = "KNOWN GAP: ClickUp cannot update it, so changing it fails the apply"
)

// createOnlyFields are sent on create but not on update, and do not force a
// replacement.
var createOnlyFields = map[string]string{
	"comment_reply.notify_all":          createOption,
	"list_comment.notify_all":           createOption,
	"task_comment.notify_all":           createOption,
	"view_comment.notify_all":           createOption,
	"task.check_required_custom_fields": createOption,
	"task.notify_all":                   createOption,
	"task.custom_fields":                followUp,
	"task.tags":                         followUp,
	"goal.owners":                       followUp,
	"goal.multiple_owners":              knownGap,
	"task.links_to":                     knownGap,
	"time_entry.assignee":               knownGap,
}

// undetectedRemovals are associations whose parent does not reveal whether the
// association still exists.
var undetectedRemovals = map[string]string{
	"folder_guest": "the folder response does not list guests",
	"list_guest":   "the list response does not list guests",
	"task_guest":   "the task response does not list guests",
}

// unreadable are resources without an endpoint to read them from.
var unreadable = map[string]string{
	"checklist_item": "ClickUp has no endpoint to get a checklist",
}

func TestCreateOnlyFieldsAreDeclared(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	for _, r := range resourcesOf[*genericResource](t) {
		attrs := r.schema(t.Context()).Attributes
		for _, field := range r.createBodyFields {
			if !slices.Contains(r.updateBodyFields, field) && !requiresReplace(attrs[field]) {
				found[r.name+"."+field] = true
			}
		}
	}
	compareExceptions(t, found, createOnlyFields,
		"is sent on create but never on update: add it to updateBodyFields, or use RequiresReplace")
}

func TestAssociationsDetectRemoval(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	for _, r := range resourcesOf[*associationResource](t) {
		if r.removed == nil {
			found[r.name] = true
		}
	}
	compareExceptions(t, found, undetectedRemovals, "does not detect removal outside Terraform: set removed")
}

// TestPathParametersAreImportable checks that an import ID, which carries a
// parent and an own ID at most, fills every path parameter.
func TestPathParametersAreImportable(t *testing.T) {
	t.Parallel()
	for _, r := range resourcesOf[*genericResource](t) {
		known := []string{r.parentAttr(), clickupcommon.TerraformIdentifier(r.idParam())}
		for _, path := range []string{r.createPath, r.readPath, r.updatePath, r.deletePath} {
			for _, match := range pathParamRegex.FindAllStringSubmatch(path, -1) {
				if param := clickupcommon.TerraformIdentifier(match[1]); !slices.Contains(known, param) {
					t.Errorf("%s: an import cannot fill %q of %s", r.name, param, path)
				}
			}
		}
	}
}

// TestReadRemovesMissingResources reads every resource from an API that has no
// objects, which must remove the resource from state.
func TestReadRemovesMissingResources(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(req.URL.Path, "/webhook") { // only readable as a list
			_, _ = w.Write([]byte(`{"webhooks":[]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"err":"not found","message":"not found","status":404,"timestamp":1,"trace_id":"1"}`))
	}))
	t.Cleanup(server.Close)
	v3, err := clickupv3.New("pk_test", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	data := &providerdata.Data{ClickUp: clickupclient.New("pk_test", server.URL, nil), ClickUpV3: v3}

	kept := map[string]bool{}
	for _, r := range resourcesOf[resource.Resource](t) {
		var meta resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{ProviderTypeName: "clickup"}, &meta)
		name := strings.TrimPrefix(meta.TypeName, "clickup_")

		configurable, ok := r.(resource.ResourceWithConfigure)
		if !ok {
			t.Errorf("%s does not take the configured client", name)
			continue
		}
		configurable.Configure(t.Context(), resource.ConfigureRequest{ProviderData: data}, &resource.ConfigureResponse{})

		state := sampleState(t, r)
		resp := resource.ReadResponse{State: state}
		r.Read(t.Context(), resource.ReadRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%s: %v", name, resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			kept[name] = true
		}
	}
	compareExceptions(t, kept, unreadable, "stays in state when ClickUp no longer has it: call resp.State.RemoveResource")
}

// resourcesOf returns the registered resources of type T.
func resourcesOf[T resource.Resource](t *testing.T) []T {
	t.Helper()
	var out []T
	for _, factory := range (&ClickUpProvider{}).Resources(t.Context()) {
		if r, ok := factory().(T); ok {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		t.Fatal("no resources of this type are registered")
	}
	return out
}

func compareExceptions(t *testing.T, found map[string]bool, exceptions map[string]string, problem string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if exceptions[name] == "" {
			t.Errorf("%s %s, or list it as an exception with the reason", name, problem)
		}
	}
	for name := range exceptions {
		if !found[name] {
			t.Errorf("%s no longer needs an exception; remove it", name)
		}
	}
}

// requiresReplace reports whether an attribute has a RequiresReplace modifier.
// Every attribute type keeps its modifiers in a differently typed field.
func requiresReplace(attr resource_schema.Attribute) bool {
	modifiers := reflect.ValueOf(attr).FieldByName("PlanModifiers")
	for i := range modifiers.Len() {
		if strings.Contains(modifiers.Index(i).Elem().Type().Name(), "equiresReplace") {
			return true
		}
	}
	return false
}

// sampleState returns a state with every string and number set to 1.
func sampleState(t *testing.T, r resource.Resource) tfsdk.State {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &resp)
	typ, ok := resp.Schema.Type().TerraformType(t.Context()).(tftypes.Object)
	if !ok {
		t.Fatalf("%T: schema is not an object", r)
	}
	values := map[string]tftypes.Value{}
	for name, attrType := range typ.AttributeTypes {
		switch {
		case attrType.Is(tftypes.String):
			values[name] = tftypes.NewValue(attrType, "1")
		case attrType.Is(tftypes.Number):
			values[name] = tftypes.NewValue(attrType, 1)
		default:
			values[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tfsdk.State{Schema: resp.Schema, Raw: tftypes.NewValue(typ, values)}
}
