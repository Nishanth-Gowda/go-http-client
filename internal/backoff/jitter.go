package backoff

import (
	"math/rand"
	"time"
)

// init seeds the random number generator.
func init() {
	rand.Seed(time.Now().UnixNano())
}

// AddJitter adds randomness to a duration based on the jitter factor.
// jitterFactor should be between 0.0 and 1.0.
// For example, with jitterFactor 0.3 and duration 10s,
// the result will be between 7s and 13s.
func AddJitter(duration time.Duration, jitterFactor float64) time.Duration {
	if jitterFactor <= 0 {
		return duration
	}
	if jitterFactor > 1.0 {
		jitterFactor = 1.0
	}

	// Calculate the jitter range
	jitterRange := float64(duration) * jitterFactor

	// Generate random jitter between -jitterRange and +jitterRange
	jitter := (rand.Float64()*2 - 1) * jitterRange

	result := time.Duration(float64(duration) + jitter)

	// Ensure we don't return a negative duration
	if result < 0 {
		return 0
	}

	return result
}

// FullJitter returns a random duration between 0 and the given duration.
// This is useful for decorrelated jitter strategies.
func FullJitter(duration time.Duration) time.Duration {
	if duration <= 0 {
		return 0
	}
	return time.Duration(rand.Int63n(int64(duration)))
}

// EqualJitter splits the duration in half and adds jitter to one half.
// Returns duration/2 + random(0, duration/2).
func EqualJitter(duration time.Duration) time.Duration {
	if duration <= 0 {
		return 0
	}
	half := duration / 2
	return half + FullJitter(half)
}
