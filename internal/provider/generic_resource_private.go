package provider

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// configuredKey is the private state key listing the attributes that were set
// in configuration at the last successful create or update.
const configuredKey = "configured"

type privateState interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// loadConfigured returns the recorded attribute names. States written without
// the record yield an empty set.
func loadConfigured(ctx context.Context, private privateState) (map[string]bool, diag.Diagnostics) {
	raw, diags := private.GetKey(ctx, configuredKey)
	if diags.HasError() || len(raw) == 0 {
		return nil, diags
	}
	var names []string
	if err := json.Unmarshal(raw, &names); err != nil {
		diags.AddError("Invalid Private State", err.Error())
		return nil, diags
	}
	out := make(map[string]bool, len(names))
	for _, name := range names {
		out[name] = true
	}
	return out, diags
}

// recordConfigured stores the non-null config attributes, plus keep.
func recordConfigured(ctx context.Context, private privateState, config tftypes.Value, keep []string) diag.Diagnostics {
	var diags diag.Diagnostics
	obj, err := asObject(config)
	if err != nil {
		diags.AddError("Invalid Configuration", err.Error())
		return diags
	}
	names := make(map[string]bool, len(obj))
	for name, value := range obj {
		if !value.IsNull() {
			names[name] = true
		}
	}
	for _, name := range keep {
		names[name] = true
	}
	raw, err := json.Marshal(slices.Sorted(maps.Keys(names)))
	if err != nil {
		diags.AddError("Invalid Private State", err.Error())
		return diags
	}
	return private.SetKey(ctx, configuredKey, raw)
}
