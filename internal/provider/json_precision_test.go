//nolint:testpackage // tests unexported body transforms
package provider

import (
	"encoding/json"
	"testing"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

// TestCustomFieldValuesKeepNumbersAndText sends JSON-encoded values unchanged
// and leaves text that only starts like JSON alone.
func TestCustomFieldValuesKeepNumbersAndText(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{
		"9007199254740993":   `[{"value":9007199254740993}]`,
		"[9007199254740993]": `[{"value":[9007199254740993]}]`,
		"123 Main St":        `[{"value":"123 Main St"}]`,
		"true":               `[{"value":true}]`,
	} {
		got, err := json.Marshal(parseCustomFieldValues([]any{map[string]any{"value": value}}))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("value %q sent as %s, want %s", value, got, want)
		}
	}
}

func TestDecodeJSONResponseRejectsTrailingData(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"123 Main St", `{} {}`, `{}]`, ""} {
		if v, err := clickupcommon.DecodeJSONResponse([]byte(body)); err == nil {
			t.Errorf("%q decoded to %v, want an error", body, v)
		}
	}
	if _, err := clickupcommon.DecodeJSONResponse([]byte("{\"a\":1}\n ")); err != nil {
		t.Errorf("trailing whitespace: %v", err)
	}
}
