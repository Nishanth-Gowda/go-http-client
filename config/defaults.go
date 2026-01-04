package config

import "time"

// Default timeout values for the HTTP client.
const (
	// DefaultRequestTimeout is the total timeout for a single request attempt.
	DefaultRequestTimeout = 30 * time.Second

	// DefaultConnectionTimeout is the timeout for establishing a connection.
	DefaultConnectionTimeout = 10 * time.Second

	// DefaultTLSHandshakeTimeout is the timeout for TLS handshake.
	DefaultTLSHandshakeTimeout = 10 * time.Second

	// DefaultResponseHeaderTimeout is the timeout for receiving response headers.
	DefaultResponseHeaderTimeout = 10 * time.Second

	// DefaultIdleConnTimeout is how long idle connections stay in the pool.
	DefaultIdleConnTimeout = 90 * time.Second

	// DefaultKeepAlive is the keep-alive period for active connections.
	DefaultKeepAlive = 30 * time.Second
)

// Default retry values.
const (
	// DefaultMaxRetries is the default maximum number of retry attempts.
	DefaultMaxRetries = 3

	// DefaultRetryWaitMin is the minimum wait time between retries.
	DefaultRetryWaitMin = 1 * time.Second

	// DefaultRetryWaitMax is the maximum wait time between retries.
	DefaultRetryWaitMax = 30 * time.Second

	// DefaultRetryMultiplier is the multiplier for exponential backoff.
	DefaultRetryMultiplier = 2.0

	// DefaultJitterFactor is the maximum jitter factor (0.0 - 1.0).
	DefaultJitterFactor = 0.3
)

// Default connection pool values.
const (
	// DefaultMaxIdleConns is the maximum number of idle connections across all hosts.
	DefaultMaxIdleConns = 100

	// DefaultMaxIdleConnsPerHost is the maximum idle connections per host.
	DefaultMaxIdleConnsPerHost = 10

	// DefaultMaxConnsPerHost is the maximum total connections per host (0 = no limit).
	DefaultMaxConnsPerHost = 0
)

// Default HTTP status codes that trigger a retry.
var DefaultRetryableStatusCodes = []int{
	408, // Request Timeout
	429, // Too Many Requests
	500, // Internal Server Error
	502, // Bad Gateway
	503, // Service Unavailable
	504, // Gateway Timeout
}
