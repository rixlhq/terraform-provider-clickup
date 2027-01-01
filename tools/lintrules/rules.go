//go:build ruleguard

// Package gorules holds lint rules for mistakes this provider has made before.
// golangci-lint runs them through gocritic's ruleguard checker; the build tag
// keeps them out of normal builds. internal/cases holds code that must and must
// not be reported.
package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

// unescapedPathSegment reports values joined into a URL path as-is. An ID or
// name containing "/", "?" or "#" then addresses a different endpoint.
func unescapedPathSegment(m dsl.Matcher) {
	m.Match(`$path + $value`).
		Where(!m.File().Name.Matches(`_test\.go$`) && m.File().PkgPath.Matches(`/internal/`) &&
			m["path"].Text.Matches(`"/([^" ]*/)?"$`) &&
			!m["value"].Const &&
			!m["value"].Text.Matches(`^(url\.PathEscape|strconv\.(FormatInt|Itoa))\(`)).
		At(m["value"]).
		Report(`path segment $value is not escaped; wrap it in url.PathEscape`)

	m.Match(`fmt.Sprintf($format, $*_)`).
		Where(!m.File().Name.Matches(`_test\.go$`) && m.File().PkgPath.Matches(`/internal/`) &&
			m["format"].Text.Matches("^[\"`]/.*%")).
		Report(`do not format URL paths; concatenate segments wrapped in url.PathEscape`)

	m.Match(`strings.Replace($_, $param, $value, $_)`, `strings.ReplaceAll($_, $param, $value)`).
		Where(!m.File().Name.Matches(`_test\.go$`) && m.File().PkgPath.Matches(`/internal/`) &&
			m["param"].Text.Matches("^(match\\[|[\"`]\\{)") &&
			!m["value"].Text.Matches(`^url\.PathEscape\(`)).
		At(m["value"]).
		Report(`path parameter $value is not escaped; wrap it in url.PathEscape`)
}

// untypedJSONDecode reports decoding into any, which turns numbers into
// float64 and corrupts IDs above 2^53.
func untypedJSONDecode(m dsl.Matcher) {
	m.Match(`json.Unmarshal($_, $dst)`).
		Where(!m.File().Name.Matches(`_test\.go$`) && m.File().PkgPath.Matches(`/internal/`) &&
			(m["dst"].Type.Is(`*interface{}`) ||
				m["dst"].Type.Is(`*map[string]interface{}`) ||
				m["dst"].Type.Is(`*[]interface{}`))).
		Report(`json.Unmarshal into $dst loses precision on large numbers; use clickupcommon.DecodeJSONResponse`)
}

// plainHTTPClient reports clients without the shared retrying transport, which
// miss the timeout and the rate-limit handling.
func plainHTTPClient(m dsl.Matcher) {
	m.Match(`http.Client{$*_}`).
		Where(!m.File().Name.Matches(`_test\.go$`) && m.File().PkgPath.Matches(`/internal/`) &&
			!m["$$"].Text.Matches(`\bTransport:`)).
		Report(`set Transport to one built with httpretry.New so requests are retried and time out`)
}

// stateKeptOnRead reports a Read that copies the prior state, which hides
// every change made outside Terraform.
func stateKeptOnRead(m dsl.Matcher) {
	m.Match(`$resp.State.Raw = $req.State.Raw`).
		Report(`copying the prior state hides drift; read the object from ClickUp`)
}

// dataSourceNotFoundWarning reports data sources that only warn when the object
// does not exist, which lets dependent resources plan with empty values.
func dataSourceNotFoundWarning(m dsl.Matcher) {
	m.Match(`$_.AddWarning("Not Found", $*_)`, `diag.NewWarningDiagnostic("Not Found", $*_)`).
		Where(m.File().Name.Matches(`data_?source`)).
		Report(`a missing object must fail a data source; use notFoundDiagnostic`)
}
