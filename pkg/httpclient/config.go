package httpclient

import (
	"errors"
	"net/url"
	"time"

	"go-http-client/internal/retry"
	"go-http-client/internal/transport"
)

// Config holds the configuration for the HTTP client.
type Config struct {
	// BaseURL is the base URL for all requests (optional).
	BaseURL string

	// RequestTimeout is the total timeout for a single request (including retries).
	RequestTimeout time.Duration

	// Transport configuration (connection pool, timeouts).
	TransportConfig *transport.TransportConfig

	// Retry configuration.
	RetryPolicy *retry.Policy

	// DefaultHeaders are added to every request.
	DefaultHeaders map[string]string

	// UserAgent is the User-Agent header value.
	UserAgent string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		RequestTimeout:  30 * time.Second,
		TransportConfig: transport.DefaultTransportConfig(),
		RetryPolicy:     retry.DefaultPolicy(),
		DefaultHeaders:  make(map[string]string),
		UserAgent:       "go-http-client/1.0",
	}
}

// NewConfig creates a new config, using defaults if nil is passed.
func NewConfig(config *Config) *Config {
	if config == nil {
		return DefaultConfig()
	}
	// Fill in any missing values with defaults
	if config.TransportConfig == nil {
		config.TransportConfig = transport.DefaultTransportConfig()
	}
	if config.RetryPolicy == nil {
		config.RetryPolicy = retry.DefaultPolicy()
	}
	if config.DefaultHeaders == nil {
		config.DefaultHeaders = make(map[string]string)
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}
	return config
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.BaseURL != "" {
		if _, err := url.Parse(c.BaseURL); err != nil {
			return errors.New("invalid base URL: " + err.Error())
		}
	}
	if c.RequestTimeout < 0 {
		return errors.New("request timeout must be non-negative")
	}
	if c.TransportConfig != nil && c.TransportConfig.Pool != nil {
		if err := c.TransportConfig.Pool.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// WithBaseURL sets the base URL for all requests.
func (c *Config) WithBaseURL(baseURL string) *Config {
	c.BaseURL = baseURL
	return c
}

// WithTimeout sets the request timeout.
func (c *Config) WithTimeout(timeout time.Duration) *Config {
	c.RequestTimeout = timeout
	return c
}

// WithRetries sets the maximum number of retries.
func (c *Config) WithRetries(maxRetries int) *Config {
	if c.RetryPolicy == nil {
		c.RetryPolicy = retry.DefaultPolicy()
	}
	c.RetryPolicy = c.RetryPolicy.WithMaxRetries(maxRetries)
	return c
}

// WithHeader adds a default header to all requests.
func (c *Config) WithHeader(key, value string) *Config {
	if c.DefaultHeaders == nil {
		c.DefaultHeaders = make(map[string]string)
	}
	c.DefaultHeaders[key] = value
	return c
}

// WithHeaders sets multiple default headers.
func (c *Config) WithHeaders(headers map[string]string) *Config {
	if c.DefaultHeaders == nil {
		c.DefaultHeaders = make(map[string]string)
	}
	for k, v := range headers {
		c.DefaultHeaders[k] = v
	}
	return c
}

// WithUserAgent sets the User-Agent header.
func (c *Config) WithUserAgent(userAgent string) *Config {
	c.UserAgent = userAgent
	return c
}

// WithTransportConfig sets a custom transport configuration.
func (c *Config) WithTransportConfig(tc *transport.TransportConfig) *Config {
	c.TransportConfig = tc
	return c
}

// WithRetryPolicy sets a custom retry policy.
func (c *Config) WithRetryPolicy(policy *retry.Policy) *Config {
	c.RetryPolicy = policy
	return c
}
