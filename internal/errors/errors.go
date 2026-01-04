package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ClientError represents an HTTP client error with additional context.
type ClientError struct {
	Code       ErrorCode
	Message    string
	StatusCode int
	Cause      error
	Retryable  bool
	Attempt    int
}

// Error implements the error interface.
func (e *ClientError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (attempt %d): %v", e.Code.String(), e.Message, e.Attempt, e.Cause)
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("%s: %s (status %d, attempt %d)", e.Code.String(), e.Message, e.StatusCode, e.Attempt)
	}
	return fmt.Sprintf("%s: %s (attempt %d)", e.Code.String(), e.Message, e.Attempt)
}

// Unwrap returns the underlying cause of the error.
func (e *ClientError) Unwrap() error {
	return e.Cause
}

// Is checks if the target error matches this error's code.
func (e *ClientError) Is(target error) bool {
	var clientErr *ClientError
	if errors.As(target, &clientErr) {
		return e.Code == clientErr.Code
	}
	return false
}

// New creates a new ClientError with the given code and message.
func New(code ErrorCode, message string) *ClientError {
	return &ClientError{
		Code:      code,
		Message:   message,
		Retryable: code.IsRetryable(),
		Attempt:   1,
	}
}

// Wrap wraps an existing error with a ClientError.
func Wrap(code ErrorCode, message string, cause error) *ClientError {
	return &ClientError{
		Code:      code,
		Message:   message,
		Cause:     cause,
		Retryable: code.IsRetryable(),
		Attempt:   1,
	}
}

// WithStatusCode adds an HTTP status code to the error.
func (e *ClientError) WithStatusCode(statusCode int) *ClientError {
	e.StatusCode = statusCode
	return e
}

// WithAttempt sets the retry attempt number.
func (e *ClientError) WithAttempt(attempt int) *ClientError {
	e.Attempt = attempt
	return e
}

// FromHTTPStatus creates a ClientError from an HTTP status code.
func FromHTTPStatus(statusCode int, message string) *ClientError {
	code := statusCodeToErrorCode(statusCode)
	return &ClientError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Retryable:  code.IsRetryable(),
		Attempt:    1,
	}
}

// statusCodeToErrorCode maps HTTP status codes to error codes.
func statusCodeToErrorCode(statusCode int) ErrorCode {
	switch statusCode {
	case http.StatusBadRequest:
		return ErrCodeBadRequest
	case http.StatusUnauthorized:
		return ErrCodeUnauthorized
	case http.StatusForbidden:
		return ErrCodeForbidden
	case http.StatusNotFound:
		return ErrCodeNotFound
	case http.StatusTooManyRequests:
		return ErrCodeTooManyRequests
	case http.StatusInternalServerError:
		return ErrCodeInternalServerError
	case http.StatusBadGateway:
		return ErrCodeBadGateway
	case http.StatusServiceUnavailable:
		return ErrCodeServiceUnavailable
	case http.StatusGatewayTimeout:
		return ErrCodeGatewayTimeout
	default:
		if statusCode >= 500 {
			return ErrCodeInternalServerError
		}
		if statusCode >= 400 {
			return ErrCodeBadRequest
		}
		return ErrCodeUnknown
	}
}

// IsRetryableError checks if an error is retryable.
func IsRetryableError(err error) bool {
	var clientErr *ClientError
	if errors.As(err, &clientErr) {
		return clientErr.Retryable
	}
	return false
}

// GetErrorCode extracts the error code from an error.
func GetErrorCode(err error) ErrorCode {
	var clientErr *ClientError
	if errors.As(err, &clientErr) {
		return clientErr.Code
	}
	return ErrCodeUnknown
}
