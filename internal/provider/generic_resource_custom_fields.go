package provider

import "github.com/hashicorp/terraform-plugin-go/tftypes"

// customField is one element of the task custom_fields attribute.
type customField struct {
	id      string
	value   string
	element tftypes.Value
}

// customFields returns the elements of the custom_fields attribute of v.
func customFields(v tftypes.Value) []customField {
	var elems []tftypes.Value
	if v.Type() == nil || !v.IsKnown() || v.IsNull() || v.As(&elems) != nil {
		return nil
	}
	out := make([]customField, 0, len(elems))
	for _, e := range elems {
		field := customField{element: e}
		if id, ok := attrAt(e, "id"); ok {
			field.id, _ = valueAsString(id)
		}
		if value, ok := attrAt(e, "value"); ok {
			field.value, _ = valueAsString(value)
		}
		out = append(out, field)
	}
	return out
}

func findCustomField(fields []customField, id string) (customField, bool) {
	for _, f := range fields {
		if f.id == id {
			return f, true
		}
	}
	return customField{}, false
}

// reconcileCustomFields keeps only the fields in base, in base order.
func reconcileCustomFields(base, value tftypes.Value, written bool) tftypes.Value {
	prior, ok := attrAt(base, "custom_fields")
	if !ok || !value.IsKnown() || value.IsNull() {
		return value
	}
	current := customFields(value)
	out := []tftypes.Value{}
	for _, want := range customFields(prior) {
		got, found := findCustomField(current, want.id)
		if !found {
			continue
		}
		if want.value != "" && (written || (got.value != "" && sameFieldValue(want.value, got.value))) {
			out = append(out, want.element)
			continue
		}
		out = append(out, got.element)
	}
	return tftypes.NewValue(value.Type(), out)
}
