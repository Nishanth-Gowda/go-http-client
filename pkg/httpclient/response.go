package httpclient

import (
	"encoding/json"
	"io"
	"net/http"
)

// Response wraps an http.Response with helper methods.
type Response struct {
	raw      *http.Response
	body     []byte
	bodyRead bool
}

// NewResponse creates a new Response wrapper.
func NewResponse(resp *http.Response) *Response {
	return &Response{
		raw: resp,
	}
}

// Raw returns the underlying *http.Response.
func (r *Response) Raw() *http.Response {
	return r.raw
}

// StatusCode returns the HTTP status code.
func (r *Response) StatusCode() int {
	if r.raw == nil {
		return 0
	}
	return r.raw.StatusCode
}

// Status returns the HTTP status string (e.g., "200 OK").
func (r *Response) Status() string {
	if r.raw == nil {
		return ""
	}
	return r.raw.Status
}

// IsSuccess returns true if the status code is 2xx.
func (r *Response) IsSuccess() bool {
	code := r.StatusCode()
	return code >= 200 && code < 300
}

// IsError returns true if the status code is 4xx or 5xx.
func (r *Response) IsError() bool {
	code := r.StatusCode()
	return code >= 400
}

// IsClientError returns true if the status code is 4xx.
func (r *Response) IsClientError() bool {
	code := r.StatusCode()
	return code >= 400 && code < 500
}

// IsServerError returns true if the status code is 5xx.
func (r *Response) IsServerError() bool {
	code := r.StatusCode()
	return code >= 500
}

// Header returns the value of the specified header.
func (r *Response) Header(key string) string {
	if r.raw == nil {
		return ""
	}
	return r.raw.Header.Get(key)
}

// Headers returns all response headers.
func (r *Response) Headers() http.Header {
	if r.raw == nil {
		return nil
	}
	return r.raw.Header
}

// ContentType returns the Content-Type header value.
func (r *Response) ContentType() string {
	return r.Header("Content-Type")
}

// ContentLength returns the Content-Length header value.
func (r *Response) ContentLength() int64 {
	if r.raw == nil {
		return 0
	}
	return r.raw.ContentLength
}

// Body returns the response body as io.ReadCloser.
// Note: This can only be read once unless you use Bytes() first.
func (r *Response) Body() io.ReadCloser {
	if r.raw == nil {
		return nil
	}
	return r.raw.Body
}

// Bytes reads and returns the entire response body as bytes.
// The body is cached for subsequent calls.
func (r *Response) Bytes() ([]byte, error) {
	if r.bodyRead {
		return r.body, nil
	}
	if r.raw == nil || r.raw.Body == nil {
		return nil, nil
	}

	defer r.raw.Body.Close()
	body, err := io.ReadAll(r.raw.Body)
	if err != nil {
		return nil, err
	}

	r.body = body
	r.bodyRead = true
	return body, nil
}

// String reads and returns the response body as a string.
func (r *Response) String() (string, error) {
	body, err := r.Bytes()
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// JSON decodes the response body into the provided struct.
func (r *Response) JSON(v any) error {
	body, err := r.Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

// Close closes the response body.
func (r *Response) Close() error {
	if r.raw != nil && r.raw.Body != nil && !r.bodyRead {
		return r.raw.Body.Close()
	}
	return nil
}
