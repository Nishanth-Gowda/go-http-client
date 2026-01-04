package httpclient

import (
	"net/http"

	"go-http-client/internal/retry"
	"go-http-client/internal/transport"
)

// Option is a function that configures the Client.
type Option func(*Client)

// WithConfig applies the given configuration to the client.
func WithConfig(cfg *Config) Option {
	return func(c *Client) {
		c.config = NewConfig(cfg)
	}
}

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithTransport sets a custom http.Transport.
func WithTransport(t *http.Transport) Option {
	return func(c *Client) {
		if c.httpClient != nil {
			c.httpClient.Transport = t
		}
	}
}

// WithTransportConfig sets a custom transport configuration.
func WithTransportConfig(tc *transport.TransportConfig) Option {
	return func(c *Client) {
		c.config.TransportConfig = tc
	}
}

// WithRetryPolicy sets a custom retry policy.
func WithRetryPolicy(p *retry.Policy) Option {
	return func(c *Client) {
		c.config.RetryPolicy = p
	}
}

// WithBaseURL sets the base URL for all requests.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.config.BaseURL = baseURL
	}
}

// WithDefaultHeaders sets default headers for all requests.
func WithDefaultHeaders(headers map[string]string) Option {
	return func(c *Client) {
		if c.config.DefaultHeaders == nil {
			c.config.DefaultHeaders = make(map[string]string)
		}
		for k, v := range headers {
			c.config.DefaultHeaders[k] = v
		}
	}
}

// WithUserAgent sets the User-Agent header for all requests.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		c.config.UserAgent = ua
	}
}

// WithMaxRetries sets the maximum number of retry attempts.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if c.config.RetryPolicy == nil {
			c.config.RetryPolicy = retry.DefaultPolicy()
		}
		c.config.RetryPolicy = c.config.RetryPolicy.WithMaxRetries(n)
	}
}

// WithNoRetry disables retries.
func WithNoRetry() Option {
	return func(c *Client) {
		c.config.RetryPolicy = retry.NoRetryPolicy()
	}
}
