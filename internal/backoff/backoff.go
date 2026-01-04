package backoff

import "time"

// Strategy defines the interface for backoff strategies.
type Strategy interface {
	// NextBackoff returns the duration to wait before the next retry attempt.
	// The attempt parameter is 1-indexed (first retry is attempt 1).
	NextBackoff(attempt int) time.Duration

	// Reset resets the backoff state to initial values.
	Reset()
}

// Config holds the configuration for backoff strategies.
type Config struct {
	// InitialInterval is the first wait interval.
	InitialInterval time.Duration

	// MaxInterval is the maximum wait interval.
	MaxInterval time.Duration

	// Multiplier is the factor by which the interval increases.
	Multiplier float64

	// JitterFactor adds randomness to prevent thundering herd (0.0 to 1.0).
	JitterFactor float64
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
		JitterFactor:    0.3,
	}
}


