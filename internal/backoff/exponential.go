package backoff

import (
	"math"
	"time"
)

// Exponential implements an exponential backoff strategy.
type Exponential struct {
	config Config
}

// NewExponential creates a new exponential backoff with the given config.
func NewExponential(config Config) *Exponential {
	return &Exponential{
		config: config,
	}
}

// NewExponentialDefault creates a new exponential backoff with default config.
func NewExponentialDefault() *Exponential {
	return NewExponential(DefaultConfig())
}

// NextBackoff calculates the next backoff duration using exponential growth.
// Formula: min(initialInterval * multiplier^(attempt-1), maxInterval) + jitter
func (e *Exponential) NextBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		attempt = 1
	}

	// Calculate exponential backoff
	multiplier := math.Pow(e.config.Multiplier, float64(attempt-1))
	backoff := float64(e.config.InitialInterval) * multiplier

	// Cap at max interval
	if backoff > float64(e.config.MaxInterval) {
		backoff = float64(e.config.MaxInterval)
	}

	duration := time.Duration(backoff)

	// Apply jitter if configured
	if e.config.JitterFactor > 0 {
		duration = AddJitter(duration, e.config.JitterFactor)
	}

	return duration
}

// Reset resets the backoff to its initial state.
// For stateless exponential backoff, this is a no-op.
func (e *Exponential) Reset() {
	// Exponential backoff is stateless, nothing to reset
}

// Config returns the current configuration.
func (e *Exponential) Config() Config {
	return e.config
}

// Constant implements a constant backoff strategy (fixed delay).
type Constant struct {
	interval     time.Duration
	jitterFactor float64
}

// NewConstant creates a new constant backoff.
func NewConstant(interval time.Duration, jitterFactor float64) *Constant {
	return &Constant{
		interval:     interval,
		jitterFactor: jitterFactor,
	}
}

// NextBackoff returns the constant interval with optional jitter.
func (c *Constant) NextBackoff(attempt int) time.Duration {
	if c.jitterFactor > 0 {
		return AddJitter(c.interval, c.jitterFactor)
	}
	return c.interval
}

// Reset is a no-op for constant backoff.
func (c *Constant) Reset() {}

// Linear implements a linear backoff strategy.
type Linear struct {
	initialInterval time.Duration
	increment       time.Duration
	maxInterval     time.Duration
	jitterFactor    float64
}

// NewLinear creates a new linear backoff.
func NewLinear(initial, increment, max time.Duration, jitterFactor float64) *Linear {
	return &Linear{
		initialInterval: initial,
		increment:       increment,
		maxInterval:     max,
		jitterFactor:    jitterFactor,
	}
}

// NextBackoff calculates linear backoff: initial + (attempt-1) * increment.
func (l *Linear) NextBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		attempt = 1
	}

	backoff := l.initialInterval + time.Duration(attempt-1)*l.increment

	if backoff > l.maxInterval {
		backoff = l.maxInterval
	}

	if l.jitterFactor > 0 {
		backoff = AddJitter(backoff, l.jitterFactor)
	}

	return backoff
}

// Reset is a no-op for linear backoff.
func (l *Linear) Reset() {}
