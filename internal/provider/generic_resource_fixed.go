package provider

import (
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// fixedAttributes are attributes that ClickUp only accepts on create, on
// resources too valuable to replace automatically. The value says what
// recreating the resource would delete.
var fixedAttributes = map[string]map[string]string{
	"goal": {"multiple_owners": "its key results and history"},
}

// fixedAttributeErrors rejects a changed fixed attribute while planning, unless
// a new parent replaces the resource anyway.
func (r *genericResource) fixedAttributeErrors(state, plan tftypes.Value) diag.Diagnostics {
	var diags diag.Diagnostics
	fixed := fixedAttributes[r.name]
	if len(fixed) == 0 {
		return diags
	}
	oldParent, _ := attrAt(state, r.parentAttr())
	newParent, _ := attrAt(plan, r.parentAttr())
	if !oldParent.Equal(newParent) {
		return diags
	}
	for _, name := range slices.Sorted(maps.Keys(fixed)) {
		have, known := attrAt(state, name)
		want, planned := attrAt(plan, name)
		if !known || !planned || have.Equal(want) {
			continue
		}
		diags.AddAttributeError(path.Root(name), "Attribute Cannot Be Changed",
			"ClickUp only accepts "+name+" when the "+r.name+" is created, so it cannot be changed afterwards. "+
				"Restore the previous value. To recreate the "+r.name+" with the new value instead, which deletes "+
				fixed[name]+`, run "terraform taint" on this resource and apply again.`)
	}
	return diags
}
