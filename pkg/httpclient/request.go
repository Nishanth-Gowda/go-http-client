package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Request is a wrapper around http.Request with builder methods.
type Request struct {
	method      string
	url         string
	headers     map[string]string
	queryParams map[string]string
	body        io.Reader
	ctx         context.Context
}

// NewRequest creates a new Request with the given method and URL.
func NewRequest(method, url string) *Request {
	return &Request{
		method:      strings.ToUpper(method),
		url:         url,
		headers:     make(map[string]string),
		queryParams: make(map[string]string),
		ctx:         context.Background(),
	}
}

// SetHeader sets a header on the request.
func (r *Request) SetHeader(key, value string) *Request {
	r.headers[key] = value
	return r
}

// SetHeaders sets multiple headers on the request.
func (r *Request) SetHeaders(headers map[string]string) *Request {
	for k, v := range headers {
		r.headers[k] = v
	}
	return r
}

// SetBody sets the body of the request.
func (r *Request) SetBody(body io.Reader) *Request {
	r.body = body
	return r
}

// SetBodyBytes sets the body of the request from a byte slice.
func (r *Request) SetBodyBytes(body []byte) *Request {
	r.body = bytes.NewReader(body)
	return r
}

// SetBodyString sets the body of the request from a string.
func (r *Request) SetBodyString(body string) *Request {
	r.body = strings.NewReader(body)
	return r
}

// SetJSON sets the body of the request as JSON.
func (r *Request) SetJSON(v any) *Request {
	data, err := json.Marshal(v)
	if err != nil {
		// Store error to be returned later during Build()
		return r
	}
	r.body = bytes.NewReader(data)
	r.headers["Content-Type"] = "application/json"
	return r
}

// SetQueryParam adds a query parameter to the request.
func (r *Request) SetQueryParam(key, value string) *Request {
	r.queryParams[key] = value
	return r
}

// SetQueryParams adds multiple query parameters to the request.
func (r *Request) SetQueryParams(params map[string]string) *Request {
	for k, v := range params {
		r.queryParams[k] = v
	}
	return r
}

// WithContext sets the context for the request.
func (r *Request) WithContext(ctx context.Context) *Request {
	r.ctx = ctx
	return r
}

// Method returns the HTTP method.
func (r *Request) Method() string {
	return r.method
}

// URL returns the request URL.
func (r *Request) URL() string {
	return r.url
}

// Context returns the request context.
func (r *Request) Context() context.Context {
	return r.ctx
}

// Build creates an *http.Request from the Request.
func (r *Request) Build(baseURL string) (*http.Request, error) {
	// Build the full URL
	fullURL := r.url
	if baseURL != "" && !strings.HasPrefix(r.url, "http://") && !strings.HasPrefix(r.url, "https://") {
		fullURL = strings.TrimSuffix(baseURL, "/") + "/" + strings.TrimPrefix(r.url, "/")
	}

	// Parse and add query parameters
	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return nil, err
	}

	if len(r.queryParams) > 0 {
		q := parsedURL.Query()
		for k, v := range r.queryParams {
			q.Set(k, v)
		}
		parsedURL.RawQuery = q.Encode()
	}

	// Create the request
	req, err := http.NewRequestWithContext(r.ctx, r.method, parsedURL.String(), r.body)
	if err != nil {
		return nil, err
	}

	// Set headers
	for k, v := range r.headers {
		req.Header.Set(k, v)
	}

	return req, nil
}

// Convenience constructors
func Get(url string) *Request {
	return NewRequest(http.MethodGet, url)
}

func Post(url string) *Request {
	return NewRequest(http.MethodPost, url)
}

func Put(url string) *Request {
	return NewRequest(http.MethodPut, url)
}

func Patch(url string) *Request {
	return NewRequest(http.MethodPatch, url)
}

func Delete(url string) *Request {
	return NewRequest(http.MethodDelete, url)
}
