package retry

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"

	clienterrors "go-http-client/internal/errors"
)

// Classifier determines whether an error or response is retryable.
type Classifier interface {
	// Classify determines if the request should be retried.
	// Returns true if retryable, false otherwise.
	Classify(resp *http.Response, err error) bool
}

// DefaultClassifier implements standard retry classification logic.
type DefaultClassifier struct {
	retryableStatusCodes map[int]bool
}

// NewDefaultClassifier creates a classifier with default retryable status codes.
func NewDefaultClassifier() *DefaultClassifier {
	return NewClassifierWithCodes([]int{
		http.StatusRequestTimeout,      // 408
		http.StatusTooManyRequests,     // 429
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout,      // 504
	})
}

// NewClassifierWithCodes creates a classifier with custom retryable status codes.
func NewClassifierWithCodes(codes []int) *DefaultClassifier {
	codeMap := make(map[int]bool, len(codes))
	for _, code := range codes {
		codeMap[code] = true
	}
	return &DefaultClassifier{
		retryableStatusCodes: codeMap,
	}
}

// Classify determines if the request should be retried based on the response or error.
func (c *DefaultClassifier) Classify(resp *http.Response, err error) bool {
	// Check error first
	if err != nil {
		return c.isRetryableError(err)
	}

	// Check response status code
	if resp != nil {
		return c.isRetryableStatusCode(resp.StatusCode)
	}

	return false
}

// isRetryableError checks if an error is retryable.
func (c *DefaultClassifier) isRetryableError(err error) bool {
	// Check for our custom client errors
	var clientErr *clienterrors.ClientError
	if errors.As(err, &clientErr) {
		return clientErr.Retryable
	}

	// Check for context cancellation (not retryable)
	if errors.Is(err, context.Canceled) {
		return false
	}

	// Check for context deadline exceeded (not retryable - user-set timeout)
	if errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// Check for network errors (generally retryable)
	var netErr net.Error
	if errors.As(err, &netErr) {
		// Timeout errors are retryable
		if netErr.Timeout() {
			return true
		}
	}

	// Check for DNS errors (retryable)
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return dnsErr.Temporary()
	}

	// Check for connection refused (retryable)
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		// Connection refused, reset, etc. are retryable
		if opErr.Op == "dial" || opErr.Op == "read" || opErr.Op == "write" {
			return true
		}
	}

	// Check for URL errors
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// Recursively check the underlying error
		return c.isRetryableError(urlErr.Err)
	}

	// Check for specific syscall errors
	if errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ETIMEDOUT) ||
		errors.Is(err, syscall.EPIPE) {
		return true
	}

	// Check for common retryable error messages
	errMsg := strings.ToLower(err.Error())
	retryableMessages := []string{
		"connection refused",
		"connection reset",
		"no such host",
		"timeout",
		"temporary failure",
		"try again",
		"eof",
	}
	for _, msg := range retryableMessages {
		if strings.Contains(errMsg, msg) {
			return true
		}
	}

	return false
}

// isRetryableStatusCode checks if an HTTP status code is retryable.
func (c *DefaultClassifier) isRetryableStatusCode(statusCode int) bool {
	return c.retryableStatusCodes[statusCode]
}

// IsIdempotent checks if an HTTP method is idempotent (safe to retry).
func IsIdempotent(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	case http.MethodPut, http.MethodDelete:
		// PUT and DELETE are idempotent by definition
		return true
	case http.MethodPost, http.MethodPatch:
		// POST and PATCH are NOT idempotent
		return false
	default:
		return false
	}
}
