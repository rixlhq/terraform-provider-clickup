package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// notFoundDiagnostic fails the read so that a mistyped ID cannot silently
// produce null attributes downstream.
func notFoundDiagnostic(name, path string, err error) diag.Diagnostic {
	return diag.NewErrorDiagnostic("Not Found",
		fmt.Sprintf("Data source clickup_%s: ClickUp API returned 404 for GET %s: %s", name, path, err))
}
