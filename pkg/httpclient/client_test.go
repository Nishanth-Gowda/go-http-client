package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := New()
	if client == nil {
		t.Fatal("expected client to be non-nil")
	}
	defer client.Close()
}

func TestClientWithOptions(t *testing.T) {
	client := New(
		WithBaseURL("https://api.example.com"),
		WithUserAgent("test-agent/1.0"),
		WithMaxRetries(5),
	)
	defer client.Close()

	if client.config.BaseURL != "https://api.example.com" {
		t.Errorf("expected BaseURL to be 'https://api.example.com', got '%s'", client.config.BaseURL)
	}
	if client.config.UserAgent != "test-agent/1.0" {
		t.Errorf("expected UserAgent to be 'test-agent/1.0', got '%s'", client.config.UserAgent)
	}
}

func TestGet(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "hello"}`))
	}))
	defer server.Close()

	client := New(WithNoRetry())
	defer client.Close()

	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}

	if !resp.IsSuccess() {
		t.Error("expected IsSuccess() to be true")
	}

	body, err := resp.String()
	if err != nil {
		t.Fatalf("unexpected error reading body: %v", err)
	}

	if !strings.Contains(body, "hello") {
		t.Errorf("expected body to contain 'hello', got '%s'", body)
	}
}

func TestPostJSON(t *testing.T) {
	type RequestBody struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("expected Content-Type 'application/json', got '%s'", ct)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 123}`))
	}))
	defer server.Close()

	client := New(WithNoRetry())
	defer client.Close()

	resp, err := client.PostJSON(context.Background(), server.URL, RequestBody{Name: "test", Value: 42})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != http.StatusCreated {
		t.Errorf("expected status 201, got %d", resp.StatusCode())
	}
}

func TestResponseJSON(t *testing.T) {
	type ResponseBody struct {
		ID      int    `json:"id"`
		Message string `json:"message"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 42, "message": "success"}`))
	}))
	defer server.Close()

	client := New(WithNoRetry())
	defer client.Close()

	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	var body ResponseBody
	if err := resp.JSON(&body); err != nil {
		t.Fatalf("unexpected error parsing JSON: %v", err)
	}

	if body.ID != 42 {
		t.Errorf("expected ID 42, got %d", body.ID)
	}
	if body.Message != "success" {
		t.Errorf("expected message 'success', got '%s'", body.Message)
	}
}

func TestRequestBuilder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check custom header
		if h := r.Header.Get("X-Custom-Header"); h != "custom-value" {
			t.Errorf("expected X-Custom-Header 'custom-value', got '%s'", h)
		}
		// Check query param
		if q := r.URL.Query().Get("key"); q != "value" {
			t.Errorf("expected query param 'key=value', got 'key=%s'", q)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(WithNoRetry())
	defer client.Close()

	req := Get(server.URL).
		SetHeader("X-Custom-Header", "custom-value").
		SetQueryParam("key", "value").
		WithContext(context.Background())

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}
}

func TestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Create client with short timeout
	cfg := DefaultConfig().WithTimeout(100 * time.Millisecond)
	client := NewWithConfig(cfg)
	client.config.RetryPolicy = nil // Disable retries
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Get(ctx, server.URL)
	if err == nil {
		t.Error("expected timeout error, got nil")
	}
}

func TestConfigValidation(t *testing.T) {
	// Valid config
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Errorf("expected valid config, got error: %v", err)
	}

	// Invalid timeout
	cfg = DefaultConfig()
	cfg.RequestTimeout = -1
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for negative timeout")
	}
}
