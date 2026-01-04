package retry

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-http-client/internal/errors"
)

// DoFunc is the function signature for the operation to retry.
type DoFunc func() (*http.Response, error)

// Retry holds the retry state and executes retries.
type Retry struct {
	policy *Policy
}

// New creates a new Retry with the given policy.
func New(policy *Policy) *Retry {
	if policy == nil {
		policy = DefaultPolicy()
	}
	return &Retry{
		policy: policy,
	}
}

// Result contains the outcome of a retry operation.
type Result struct {
	Response  *http.Response
	Error     error
	Attempts  int
	TotalTime time.Duration
}

// Do executes the function with retries according to the policy.
func (r *Retry) Do(ctx context.Context, method string, fn DoFunc) *Result {
	startTime := time.Now()
	result := &Result{}

	for attempt := 1; ; attempt++ {
		result.Attempts = attempt

		// Check context before attempting
		if err := ctx.Err(); err != nil {
			result.Error = errors.Wrap(errors.ErrCodeRequestCanceled, "context error before attempt", err)
			result.TotalTime = time.Since(startTime)
			return result
		}

		// Execute the function
		resp, err := fn()

		// Check if we should retry
		shouldRetry := false
		if r.policy.Classifier != nil {
			shouldRetry = r.policy.Classifier.Classify(resp, err)
		}

		// If no error and no retryable status, we're done
		if err == nil && !shouldRetry {
			result.Response = resp
			result.TotalTime = time.Since(startTime)
			return result
		}

		// If error is not retryable, return immediately
		if err != nil && !shouldRetry {
			result.Error = wrapError(err, attempt)
			result.TotalTime = time.Since(startTime)
			return result
		}

		// Check if we can retry
		if !r.policy.ShouldRetry(method, attempt) {
			// Max retries exceeded
			if err != nil {
				result.Error = errors.Wrap(
					errors.ErrCodeMaxRetriesExceeded,
					fmt.Sprintf("max retries (%d) exceeded", r.policy.MaxRetries),
					err,
				).WithAttempt(attempt)
			} else if resp != nil {
				result.Response = resp
				result.Error = errors.FromHTTPStatus(resp.StatusCode, "max retries exceeded").WithAttempt(attempt)
			}
			result.TotalTime = time.Since(startTime)
			return result
		}

		// Close the response body if we're going to retry
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}

		// Calculate backoff duration
		backoffDuration := r.policy.GetBackoffDuration(attempt)

		// Wait for backoff or context cancellation
		select {
		case <-ctx.Done():
			result.Error = errors.Wrap(errors.ErrCodeRequestCanceled, "context canceled during backoff", ctx.Err())
			result.TotalTime = time.Since(startTime)
			return result
		case <-time.After(backoffDuration):
			// Continue to next attempt
		}
	}
}

// DoWithCallback executes with retries and calls the callback before each retry.
func (r *Retry) DoWithCallback(ctx context.Context, method string, fn DoFunc, onRetry func(attempt int, err error, waitTime time.Duration)) *Result {
	startTime := time.Now()
	result := &Result{}

	for attempt := 1; ; attempt++ {
		result.Attempts = attempt

		if err := ctx.Err(); err != nil {
			result.Error = errors.Wrap(errors.ErrCodeRequestCanceled, "context error before attempt", err)
			result.TotalTime = time.Since(startTime)
			return result
		}

		resp, err := fn()

		shouldRetry := false
		if r.policy.Classifier != nil {
			shouldRetry = r.policy.Classifier.Classify(resp, err)
		}

		if err == nil && !shouldRetry {
			result.Response = resp
			result.TotalTime = time.Since(startTime)
			return result
		}

		if err != nil && !shouldRetry {
			result.Error = wrapError(err, attempt)
			result.TotalTime = time.Since(startTime)
			return result
		}

		if !r.policy.ShouldRetry(method, attempt) {
			if err != nil {
				result.Error = errors.Wrap(
					errors.ErrCodeMaxRetriesExceeded,
					fmt.Sprintf("max retries (%d) exceeded", r.policy.MaxRetries),
					err,
				).WithAttempt(attempt)
			} else if resp != nil {
				result.Response = resp
				result.Error = errors.FromHTTPStatus(resp.StatusCode, "max retries exceeded").WithAttempt(attempt)
			}
			result.TotalTime = time.Since(startTime)
			return result
		}

		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}

		backoffDuration := r.policy.GetBackoffDuration(attempt)

		// Call the retry callback
		if onRetry != nil {
			onRetry(attempt, err, backoffDuration)
		}

		select {
		case <-ctx.Done():
			result.Error = errors.Wrap(errors.ErrCodeRequestCanceled, "context canceled during backoff", ctx.Err())
			result.TotalTime = time.Since(startTime)
			return result
		case <-time.After(backoffDuration):
		}
	}
}

// wrapError wraps an error with client error type if it isn't already.
func wrapError(err error, attempt int) error {
	if clientErr, ok := err.(*errors.ClientError); ok {
		return clientErr.WithAttempt(attempt)
	}
	return errors.Wrap(errors.ErrCodeUnknown, "request failed", err).WithAttempt(attempt)
}
