// Package cases checks the project lint rules. Each line in Reported must be
// reported: nolintlint fails the lint run when its nolint comment is unused.
// Nothing in Allowed may be reported.
package cases

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Reported contains one violation per line.
func Reported(id, base string, raw []byte, req resource.ReadRequest, resp *resource.ReadResponse) []any {
	var (
		value  any
		object map[string]any
		list   []any
	)
	_ = json.Unmarshal(raw, &value)                //nolint:gocritic // must be reported
	_ = json.Unmarshal(raw, &object)               //nolint:gocritic // must be reported
	_ = json.Unmarshal(raw, &list)                 //nolint:gocritic // must be reported
	resp.State.Raw = req.State.Raw                 //nolint:gocritic // must be reported
	resp.Diagnostics.AddWarning("Not Found", base) //nolint:gocritic // must be reported

	return []any{
		"/v2/task/" + id,                             //nolint:gocritic // must be reported
		"/v2/task/" + id + "/tag",                    //nolint:gocritic // must be reported
		base + "/tag/" + id,                          //nolint:gocritic // must be reported
		base + "/" + id,                              //nolint:gocritic // must be reported
		fmt.Sprintf("/v2/task/%s", id),               //nolint:gocritic,perfsprint // must be reported
		strings.Replace(base, "{task_id}", id, 1),    //nolint:gocritic // must be reported
		strings.ReplaceAll(base, "{task_id}", id),    //nolint:gocritic // must be reported
		diag.NewWarningDiagnostic("Not Found", base), //nolint:gocritic // must be reported
		&http.Client{},                               //nolint:gocritic // must be reported
		http.DefaultTransport,                        //nolint:forbidigo // must be reported
		http.DefaultClient,                           //nolint:forbidigo // must be reported
		http.Get,                                     //nolint:forbidigo // must be reported
	}
}

// Allowed contains the accepted way of writing the same things.
func Allowed(id, base string, n int64, raw []byte, transport http.RoundTripper) []any {
	var typed struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &typed)

	return []any{
		"/v2/task/" + url.PathEscape(id) + "/tag/" + url.PathEscape(id),
		"/v2/team/" + strconv.FormatInt(n, 10) + "/webhook",
		base + "/position",
		"https://" + base,
		"terraform-provider-clickup/" + base,
		strings.Replace(base, "{task_id}", url.PathEscape(id), 1),
		fmt.Sprintf("%s failed: %s", base, id),
		&http.Client{Transport: transport},
		diag.NewErrorDiagnostic("Not Found", base),
	}
}
