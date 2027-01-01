package clickupclient

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/rixlhq/terraform-provider-clickup/internal/httpretry"
	"github.com/rixlhq/terraform-provider-clickup/internal/version"
)

// ClickUp V2 API endpoints are hosted under /api/v2 (not at the root domain).
const defaultBaseURL = "https://api.clickup.com/api"

// Client interacts with the ClickUp API.
type Client struct {
	baseURL    string
	apiToken   string
	userAgent  string
	httpClient *http.Client
	transport  *httpretry.Transport
}

// New creates a ClickUp API client with sensible default timeouts, user agent, and retry policies.
// A timeout set on httpClient applies to each attempt rather than to the whole retried request.
func New(apiToken, baseURL string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	var hc http.Client
	if httpClient != nil {
		hc = *httpClient
	}
	transport := httpretry.New(hc.Transport)
	if hc.Timeout > 0 {
		transport.Policy.AttemptTimeout = hc.Timeout
		hc.Timeout = 0
	}
	hc.Transport = transport
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiToken:   apiToken,
		userAgent:  "terraform-provider-clickup/" + version.Version,
		httpClient: &hc,
		transport:  transport,
	}
}

// SetUserAgent configures a custom User-Agent header value for API requests.
func (c *Client) SetUserAgent(ua string) {
	c.userAgent = ua
}

// Get performs a GET request against the ClickUp API and returns the response body.
func (c *Client) Get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, query, nil)
}

// Post performs a POST request against the ClickUp API and returns the response body.
func (c *Client) Post(ctx context.Context, path string, body []byte) ([]byte, error) {
	return c.do(ctx, http.MethodPost, path, nil, body)
}

// Patch performs a PATCH request against the ClickUp API and returns the response body.
func (c *Client) Patch(ctx context.Context, path string, body []byte) ([]byte, error) {
	return c.do(ctx, http.MethodPatch, path, nil, body)
}

// Put performs a PUT request against the ClickUp API and returns the response body.
func (c *Client) Put(ctx context.Context, path string, body []byte) ([]byte, error) {
	return c.do(ctx, http.MethodPut, path, nil, body)
}

// Delete performs a DELETE request against the ClickUp API and returns the response body.
func (c *Client) Delete(ctx context.Context, path string, query ...url.Values) ([]byte, error) {
	var q url.Values
	if len(query) > 0 {
		q = query[0]
	}
	return c.do(ctx, http.MethodDelete, path, q, nil)
}

// do executes an HTTP request with authentication and standard ClickUp headers.
// Retries happen in the client's transport.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body []byte) ([]byte, error) {
	reqURL, err := c.buildURL(path, query)
	if err != nil {
		return nil, err
	}

	statusCode, respBody, err := c.executeHTTP(ctx, method, reqURL, body)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if statusCode >= 300 {
		return nil, &APIError{StatusCode: statusCode, Body: string(respBody)}
	}
	return respBody, nil
}

// buildURL joins the client baseURL with path and encodes any query parameters.
func (c *Client) buildURL(path string, query url.Values) (string, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return "", err
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

// executeHTTP issues the HTTP request, closes the response body, and returns the status and body.
func (c *Client) executeHTTP(ctx context.Context, method, reqURL string, body []byte) (int, []byte, error) {
	req, err := c.buildRequest(ctx, method, reqURL, body)
	if err != nil {
		return 0, nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, respBody, nil
}

// buildRequest creates an authorized http.Request with JSON headers.
func (c *Client) buildRequest(ctx context.Context, method, reqURL string, body []byte) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return nil, err
	}
	if c.apiToken != "" {
		req.Header.Set("Authorization", c.apiToken)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	return req, nil
}
