package provider

import (
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// carryInputs copies configured arguments into state wherever the response has
// no value for them; ClickUp rarely echoes path and query parameters.
func carryInputs(state, config tftypes.Value) (tftypes.Value, error) {
	configured, err := asObject(config)
	if err != nil {
		return state, err
	}
	merged, err := asObject(state)
	if err != nil {
		return state, err
	}
	for name, value := range configured {
		current, ok := merged[name]
		if ok && current.IsNull() && !value.IsNull() && value.IsKnown() {
			merged[name] = value
		}
	}
	return tftypes.NewValue(state.Type(), merged), nil
}
