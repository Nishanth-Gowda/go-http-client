package mocks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"
)

// Server is a mock HTTP server for testing.
type Server struct {
	server       *httptest.Server
	requestCount int64
	responses    map[string]ResponseConfig
}

// ResponseConfig configures how the mock server responds.
type ResponseConfig struct {
	StatusCode int
	Body       any
	Headers    map[string]string
	Delay      time.Duration
	FailCount  int // Number of times to fail before succeeding
}

// NewServer creates a new mock server.
func NewServer() *Server {
	s := &Server{
		responses: make(map[string]ResponseConfig),
	}

	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&s.requestCount, 1)

		// Get response config for this path
		config, ok := s.responses[r.Method+" "+r.URL.Path]
		if !ok {
			// Default response
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}

		// Apply delay if configured
		if config.Delay > 0 {
			time.Sleep(config.Delay)
		}

		// Set headers
		for k, v := range config.Headers {
			w.Header().Set(k, v)
		}

		// Check if we should fail
		if config.FailCount > 0 && atomic.LoadInt64(&s.requestCount) <= int64(config.FailCount) {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "simulated failure"})
			return
		}

		// Write response
		w.WriteHeader(config.StatusCode)
		if config.Body != nil {
			json.NewEncoder(w).Encode(config.Body)
		}
	}))

	return s
}

// URL returns the server's URL.
func (s *Server) URL() string {
	return s.server.URL
}

// Close shuts down the server.
func (s *Server) Close() {
	s.server.Close()
}

// SetResponse configures a response for a specific method and path.
func (s *Server) SetResponse(method, path string, config ResponseConfig) {
	s.responses[method+" "+path] = config
}

// RequestCount returns the total number of requests received.
func (s *Server) RequestCount() int64 {
	return atomic.LoadInt64(&s.requestCount)
}

// ResetRequestCount resets the request counter.
func (s *Server) ResetRequestCount() {
	atomic.StoreInt64(&s.requestCount, 0)
}

// Convenience methods for common scenarios

// RespondOK sets a 200 OK response with the given body.
func (s *Server) RespondOK(method, path string, body any) {
	s.SetResponse(method, path, ResponseConfig{
		StatusCode: http.StatusOK,
		Body:       body,
		Headers:    map[string]string{"Content-Type": "application/json"},
	})
}

// RespondError sets an error response.
func (s *Server) RespondError(method, path string, statusCode int, message string) {
	s.SetResponse(method, path, ResponseConfig{
		StatusCode: statusCode,
		Body:       map[string]string{"error": message},
		Headers:    map[string]string{"Content-Type": "application/json"},
	})
}

// RespondWithDelay sets a response with a delay.
func (s *Server) RespondWithDelay(method, path string, delay time.Duration, body any) {
	s.SetResponse(method, path, ResponseConfig{
		StatusCode: http.StatusOK,
		Body:       body,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Delay:      delay,
	})
}

// RespondFailThenSucceed fails for n requests then succeeds.
func (s *Server) RespondFailThenSucceed(method, path string, failCount int, body any) {
	s.SetResponse(method, path, ResponseConfig{
		StatusCode: http.StatusOK,
		Body:       body,
		Headers:    map[string]string{"Content-Type": "application/json"},
		FailCount:  failCount,
	})
}
