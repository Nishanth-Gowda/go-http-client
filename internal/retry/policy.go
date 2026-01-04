package retry

import (
	"time"

	"go-http-client/config"
	"go-http-client/internal/backoff"
)

// Policy defines the retry behavior.
type Policy struct {
	// MaxRetries is the maximum number of retry attempts (0 = no retries).
	MaxRetries int

	// Backoff strategy for calculating wait times between retries.
	Backoff backoff.Strategy

	// Classifier determines if an error/response is retryable.
	Classifier Classifier

	// RetryOnlyIdempotent only retries idempotent HTTP methods (GET, PUT, DELETE, etc.)
	RetryOnlyIdempotent bool
}

// DefaultPolicy returns a Policy with sensible defaults.
func DefaultPolicy() *Policy {
	return &Policy{
		MaxRetries: config.DefaultMaxRetries,
		Backoff: backoff.NewExponential(backoff.Config{
			InitialInterval: config.DefaultRetryWaitMin,
			MaxInterval:     config.DefaultRetryWaitMax,
			Multiplier:      config.DefaultRetryMultiplier,
			JitterFactor:    config.DefaultJitterFactor,
		}),
		Classifier:          NewDefaultClassifier(),
		RetryOnlyIdempotent: true,
	}
}

// NoRetryPolicy returns a policy that disables retries.
func NoRetryPolicy() *Policy {
	return &Policy{
		MaxRetries: 0,
	}
}

// NewPolicy creates a new policy with custom settings.
func NewPolicy(maxRetries int, backoffStrategy backoff.Strategy, classifier Classifier) *Policy {
	return &Policy{
		MaxRetries:          maxRetries,
		Backoff:             backoffStrategy,
		Classifier:          classifier,
		RetryOnlyIdempotent: true,
	}
}

// WithMaxRetries sets the maximum number of retries.
func (p *Policy) WithMaxRetries(n int) *Policy {
	p.MaxRetries = n
	return p
}

// WithBackoff sets the backoff strategy.
func (p *Policy) WithBackoff(b backoff.Strategy) *Policy {
	p.Backoff = b
	return p
}

// WithClassifier sets the error classifier.
func (p *Policy) WithClassifier(c Classifier) *Policy {
	p.Classifier = c
	return p
}

// WithRetryOnlyIdempotent sets whether to only retry idempotent methods.
func (p *Policy) WithRetryOnlyIdempotent(only bool) *Policy {
	p.RetryOnlyIdempotent = only
	return p
}

// ShouldRetry determines if the request should be retried.
func (p *Policy) ShouldRetry(method string, attempt int) bool {
	// Check if we've exceeded max retries
	if attempt > p.MaxRetries {
		return false
	}

	// Check idempotency if required
	if p.RetryOnlyIdempotent && !IsIdempotent(method) {
		return false
	}

	return true
}

// GetBackoffDuration returns the duration to wait before the next retry.
func (p *Policy) GetBackoffDuration(attempt int) time.Duration {
	if p.Backoff == nil {
		return 0
	}
	return p.Backoff.NextBackoff(attempt)
}
