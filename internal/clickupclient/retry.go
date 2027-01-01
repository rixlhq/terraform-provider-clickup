package clickupclient

import "time"

// SetRetryPolicy configures the maximum retries and backoff limits for both
// transient errors and rate limits.
func (c *Client) SetRetryPolicy(maxRetries int, minWait, maxWait time.Duration) {
	c.transport.Policy.MaxRetries = max(0, maxRetries)
	c.transport.Policy.MinWait = minWait
	c.transport.Policy.MaxWait = maxWait
	c.transport.Policy.RateLimitRetries = max(0, maxRetries)
	c.transport.Policy.RateLimitMaxWait = maxWait
}
