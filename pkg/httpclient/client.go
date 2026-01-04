package httpclient

import (
	"context"
	"io"
	"net/http"
	"time"

	"go-http-client/internal/errors"
	"go-http-client/internal/retry"
	"go-http-client/internal/transport"
)

// Client is the main HTTP client with retries and timeouts.
type Client struct {
	config     *Config
	httpClient *http.Client
	retry      *retry.Retry
}

// New creates a new Client with the given options.
func New(opts ...Option) *Client {
	c := &Client{
		config: DefaultConfig(),
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// Initialize HTTP client if not set
	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Transport: transport.NewTransport(*c.config.TransportConfig),
			Timeout:   c.config.RequestTimeout,
		}
	}

	// Initialize retry handler
	c.retry = retry.New(c.config.RetryPolicy)

	return c
}

// NewWithConfig creates a new Client with the given configuration.
func NewWithConfig(cfg *Config) *Client {
	return New(WithConfig(cfg))
}

// Do executes the request with retries.
func (c *Client) Do(req *Request) (*Response, error) {
	// Build the http.Request
	httpReq, err := req.Build(c.config.BaseURL)
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInvalidRequest, "failed to build request", err)
	}

	// Apply default headers
	for k, v := range c.config.DefaultHeaders {
		if httpReq.Header.Get(k) == "" {
			httpReq.Header.Set(k, v)
		}
	}

	// Set User-Agent if not already set
	if c.config.UserAgent != "" && httpReq.Header.Get("User-Agent") == "" {
		httpReq.Header.Set("User-Agent", c.config.UserAgent)
	}

	// Execute with retries
	result := c.retry.Do(req.Context(), req.Method(), func() (*http.Response, error) {
		return c.httpClient.Do(httpReq)
	})

	if result.Error != nil {
		return nil, result.Error
	}

	return NewResponse(result.Response), nil
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, url string) (*Response, error) {
	req := Get(url).WithContext(ctx)
	return c.Do(req)
}

// Post performs a POST request with the given body.
func (c *Client) Post(ctx context.Context, url string, body io.Reader) (*Response, error) {
	req := Post(url).SetBody(body).WithContext(ctx)
	return c.Do(req)
}

// PostJSON performs a POST request with a JSON body.
func (c *Client) PostJSON(ctx context.Context, url string, v any) (*Response, error) {
	req := Post(url).SetJSON(v).WithContext(ctx)
	return c.Do(req)
}

// Put performs a PUT request with the given body.
func (c *Client) Put(ctx context.Context, url string, body io.Reader) (*Response, error) {
	req := Put(url).SetBody(body).WithContext(ctx)
	return c.Do(req)
}

// PutJSON performs a PUT request with a JSON body.
func (c *Client) PutJSON(ctx context.Context, url string, v any) (*Response, error) {
	req := Put(url).SetJSON(v).WithContext(ctx)
	return c.Do(req)
}

// Patch performs a PATCH request with the given body.
func (c *Client) Patch(ctx context.Context, url string, body io.Reader) (*Response, error) {
	req := Patch(url).SetBody(body).WithContext(ctx)
	return c.Do(req)
}

// PatchJSON performs a PATCH request with a JSON body.
func (c *Client) PatchJSON(ctx context.Context, url string, v any) (*Response, error) {
	req := Patch(url).SetJSON(v).WithContext(ctx)
	return c.Do(req)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, url string) (*Response, error) {
	req := Delete(url).WithContext(ctx)
	return c.Do(req)
}

// SetTimeout sets the request timeout.
func (c *Client) SetTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}

// Close releases any resources used by the client.
func (c *Client) Close() {
	// Close idle connections
	if t, ok := c.httpClient.Transport.(*http.Transport); ok {
		t.CloseIdleConnections()
	}
}
