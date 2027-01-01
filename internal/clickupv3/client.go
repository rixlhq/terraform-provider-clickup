// Package clickupv3 wraps the ogen-generated ClickUp V3 API client.
// The generated code lives in the same package (oas_*.go) and is not modified.

package clickupv3

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/rixlhq/terraform-provider-clickup/internal/httpretry"
	"github.com/rixlhq/terraform-provider-clickup/internal/version"
)

const defaultV3BaseURL = "https://api.clickup.com/"

// apiKeySecuritySource implements ogen SecuritySource for the Authorization
// header scheme used by every V3 operation.
type apiKeySecuritySource struct {
	apiToken string
}

// AuthHeader provides the Authorization header value for V3 operations.
func (s *apiKeySecuritySource) AuthHeader(_ context.Context, _ OperationName) (AuthHeader, error) {
	return AuthHeader{APIKey: s.apiToken}, nil
}

// v3ResponseTransport wraps an http.RoundTripper to normalize ClickUp V3
// responses before ogen's strict decoders run:
//   - HTTP 204 responses receive a "null" JSON body because ogen's generated
//     decoder for 204 responses expects an application/json body.
//   - 2xx JSON responses from /chat/channels endpoints have null-valued fields
//     stripped from "data" because the V3 OpenAPI spec omits nullable: true on
//     optional ChatChannel fields (such as description and topic) that the live
//     API may return as null.
type v3ResponseTransport struct {
	base      http.RoundTripper
	userAgent string
}

func (t *v3ResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", t.userAgent)

	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNoContent {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(strings.NewReader("null"))
		resp.Header.Set("Content-Type", MediaTypeApplicationJSON)
		resp.ContentLength = 4
		return resp, nil
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 && strings.Contains(req.URL.Path, "/chat/channels") {
		if ct, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err == nil && ct == MediaTypeApplicationJSON {
			normalizeChatChannelNulls(resp)
		}
	}

	return resp, nil
}

func normalizeChatChannelNulls(resp *http.Response) {
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return
	}

	var envelope map[string]any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&envelope); err != nil {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return
	}

	data, ok := envelope["data"]
	if !ok {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return
	}

	stripNullValues(data)

	normalized, err := json.Marshal(envelope)
	if err != nil {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return
	}

	resp.Body = io.NopCloser(bytes.NewReader(normalized))
	resp.ContentLength = int64(len(normalized))
}

func stripNullValues(v any) {
	switch val := v.(type) {
	case map[string]any:
		for k, item := range val {
			if item == nil {
				delete(val, k)
				continue
			}
			stripNullValues(item)
		}
	case []any:
		for _, item := range val {
			stripNullValues(item)
		}
	}
}

// TransportOption customizes the client built by New.
type TransportOption func(*v3ResponseTransport, *httpretry.Transport)

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(userAgent string) TransportOption {
	return func(t *v3ResponseTransport, _ *httpretry.Transport) { t.userAgent = userAgent }
}

// WithRetryPolicy overrides the retry policy.
func WithRetryPolicy(policy httpretry.Policy) TransportOption {
	return func(_ *v3ResponseTransport, t *httpretry.Transport) { t.Policy = policy }
}

// New wraps the ogen-generated NewClient with the provider's API token
// and an optional base-URL override. The base URL defaults to
// https://api.clickup.com/ (V3 routes are under /api/v3/...). Retries and the
// per-attempt timeout are handled by httpretry, as in the V2 client.
func New(apiToken, baseURL string, opts ...TransportOption) (*Client, error) {
	if apiToken == "" {
		return nil, errors.New("ClickUp V3 API token must not be empty")
	}
	if baseURL == "" {
		baseURL = defaultV3BaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	retry := httpretry.New(nil)
	transport := &v3ResponseTransport{base: retry, userAgent: "terraform-provider-clickup/" + version.Version}
	for _, opt := range opts {
		opt(transport, retry)
	}

	httpClient := &http.Client{Transport: transport}

	return NewClient(baseURL, &apiKeySecuritySource{apiToken: apiToken}, WithClient(httpClient))
}
