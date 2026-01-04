package integration

import (
	"context"
	"testing"
	"time"

	"go-http-client/pkg/httpclient"
	"go-http-client/test/mocks"
)

func TestClientWithMockServer(t *testing.T) {
	// Create mock server
	server := mocks.NewServer()
	defer server.Close()

	// Configure responses
	server.RespondOK("GET", "/users", map[string]any{
		"users": []map[string]any{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
	})

	// Create client
	client := httpclient.New(
		httpclient.WithBaseURL(server.URL()),
	)
	defer client.Close()

	// Make request
	ctx := context.Background()
	resp, err := client.Get(ctx, "/users")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}

	var result map[string]any
	if err := resp.JSON(&result); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	users, ok := result["users"].([]any)
	if !ok {
		t.Fatal("expected users array")
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

func TestRetryOnServerError(t *testing.T) {
	server := mocks.NewServer()
	defer server.Close()

	// Fail 2 times, then succeed
	server.RespondFailThenSucceed("GET", "/flaky", 2, map[string]string{"status": "ok"})

	client := httpclient.New(
		httpclient.WithBaseURL(server.URL()),
		httpclient.WithMaxRetries(3),
	)
	defer client.Close()

	ctx := context.Background()
	resp, err := client.Get(ctx, "/flaky")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if resp.StatusCode() != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode())
	}

	// Should have made 3 requests (2 failures + 1 success)
	if count := server.RequestCount(); count < 3 {
		t.Errorf("expected at least 3 requests, got %d", count)
	}
}

func TestDelayedResponse(t *testing.T) {
	server := mocks.NewServer()
	defer server.Close()

	server.RespondWithDelay("GET", "/slow", 100*time.Millisecond, map[string]string{"status": "ok"})

	client := httpclient.New(
		httpclient.WithBaseURL(server.URL()),
		httpclient.WithNoRetry(),
	)
	defer client.Close()

	start := time.Now()
	ctx := context.Background()
	resp, err := client.Get(ctx, "/slow")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Close()

	if elapsed < 100*time.Millisecond {
		t.Errorf("expected request to take at least 100ms, took %v", elapsed)
	}
}
