package httpretry

import (
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Only the method, path and outcome are logged. Headers carry the API token and
// bodies can carry webhook secrets, so neither is ever logged.

func logAttempt(req *http.Request, attempt int, took time.Duration, resp *http.Response, err error) {
	fields := requestFields(req, attempt, resp)
	fields["duration_ms"] = took.Milliseconds()
	if err != nil {
		fields["error"] = err.Error()
	}
	tflog.Debug(req.Context(), "ClickUp API request", fields)
}

func logRetry(req *http.Request, attempt int, wait time.Duration, resp *http.Response) {
	fields := requestFields(req, attempt, resp)
	fields["wait_ms"] = wait.Milliseconds()
	tflog.Debug(req.Context(), "Retrying ClickUp API request", fields)
}

// requestFields builds the common log fields; status is 0 without a response.
func requestFields(req *http.Request, attempt int, resp *http.Response) map[string]any {
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	return map[string]any{
		"method":  req.Method,
		"path":    req.URL.Path,
		"attempt": attempt,
		"status":  status,
	}
}
