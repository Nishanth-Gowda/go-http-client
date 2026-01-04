package errors

// ErrorCode represents a specific error type for the HTTP client.
type ErrorCode int

const (
	// ErrCodeUnknown represents an unknown error.
	ErrCodeUnknown ErrorCode = iota

	// Connection errors
	ErrCodeConnectionFailed
	ErrCodeConnectionTimeout
	ErrCodeDNSResolutionFailed

	// Timeout errors
	ErrCodeRequestTimeout
	ErrCodeResponseTimeout
	ErrCodeTLSHandshakeTimeout

	// Retry errors
	ErrCodeMaxRetriesExceeded
	ErrCodeRetryableError
	ErrCodeNonRetryableError

	// HTTP errors
	ErrCodeBadRequest          // 400
	ErrCodeUnauthorized        // 401
	ErrCodeForbidden           // 403
	ErrCodeNotFound            // 404
	ErrCodeTooManyRequests     // 429
	ErrCodeInternalServerError // 500
	ErrCodeBadGateway          // 502
	ErrCodeServiceUnavailable  // 503
	ErrCodeGatewayTimeout      // 504

	// Request errors
	ErrCodeInvalidRequest
	ErrCodeRequestCanceled
	ErrCodeContextDeadlineExceeded
)

// String returns a human-readable description of the error code.
func (c ErrorCode) String() string {
	switch c {
	case ErrCodeUnknown:
		return "unknown error"
	case ErrCodeConnectionFailed:
		return "connection failed"
	case ErrCodeConnectionTimeout:
		return "connection timeout"
	case ErrCodeDNSResolutionFailed:
		return "DNS resolution failed"
	case ErrCodeRequestTimeout:
		return "request timeout"
	case ErrCodeResponseTimeout:
		return "response timeout"
	case ErrCodeTLSHandshakeTimeout:
		return "TLS handshake timeout"
	case ErrCodeMaxRetriesExceeded:
		return "maximum retries exceeded"
	case ErrCodeRetryableError:
		return "retryable error"
	case ErrCodeNonRetryableError:
		return "non-retryable error"
	case ErrCodeBadRequest:
		return "bad request (400)"
	case ErrCodeUnauthorized:
		return "unauthorized (401)"
	case ErrCodeForbidden:
		return "forbidden (403)"
	case ErrCodeNotFound:
		return "not found (404)"
	case ErrCodeTooManyRequests:
		return "too many requests (429)"
	case ErrCodeInternalServerError:
		return "internal server error (500)"
	case ErrCodeBadGateway:
		return "bad gateway (502)"
	case ErrCodeServiceUnavailable:
		return "service unavailable (503)"
	case ErrCodeGatewayTimeout:
		return "gateway timeout (504)"
	case ErrCodeInvalidRequest:
		return "invalid request"
	case ErrCodeRequestCanceled:
		return "request canceled"
	case ErrCodeContextDeadlineExceeded:
		return "context deadline exceeded"
	default:
		return "unknown error code"
	}
}

// IsRetryable returns true if the error code represents a retryable error.
func (c ErrorCode) IsRetryable() bool {
	switch c {
	case ErrCodeConnectionFailed,
		ErrCodeConnectionTimeout,
		ErrCodeDNSResolutionFailed,
		ErrCodeRequestTimeout,
		ErrCodeResponseTimeout,
		ErrCodeTooManyRequests,
		ErrCodeInternalServerError,
		ErrCodeBadGateway,
		ErrCodeServiceUnavailable,
		ErrCodeGatewayTimeout,
		ErrCodeRetryableError:
		return true
	default:
		return false
	}
}
