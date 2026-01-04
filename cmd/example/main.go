package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go-http-client/pkg/httpclient"
)

func main() {
	fmt.Println("=== Go HTTP Client Example ===")
	fmt.Println()

	// Example 1: Simple GET request
	simpleGet()

	// Example 2: POST with JSON body
	postJSON()

	// Example 3: Custom configuration
	customConfig()

	// Example 4: Using request builder
	requestBuilder()
}

func simpleGet() {
	fmt.Println("1. Simple GET Request")
	fmt.Println("---------------------")

	client := httpclient.New()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.Get(ctx, "https://httpbin.org/get")
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}
	defer resp.Close()

	fmt.Printf("Status: %d %s\n", resp.StatusCode(), resp.Status())
	fmt.Printf("Content-Type: %s\n", resp.ContentType())
	fmt.Println()
}

func postJSON() {
	fmt.Println("2. POST with JSON Body")
	fmt.Println("----------------------")

	client := httpclient.New(
		httpclient.WithUserAgent("go-http-client-example/1.0"),
	)
	defer client.Close()

	ctx := context.Background()

	payload := map[string]any{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	resp, err := client.PostJSON(ctx, "https://httpbin.org/post", payload)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}
	defer resp.Close()

	fmt.Printf("Status: %d\n", resp.StatusCode())
	fmt.Printf("Success: %v\n", resp.IsSuccess())
	fmt.Println()
}

func customConfig() {
	fmt.Println("3. Custom Configuration")
	fmt.Println("-----------------------")

	// Create client with custom config
	cfg := httpclient.DefaultConfig().
		WithTimeout(5*time.Second).
		WithRetries(3).
		WithHeader("Authorization", "Bearer token123")

	client := httpclient.NewWithConfig(cfg)
	defer client.Close()

	ctx := context.Background()

	resp, err := client.Get(ctx, "https://httpbin.org/headers")
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}
	defer resp.Close()

	body, _ := resp.String()
	fmt.Printf("Response: %s\n", body[:min(len(body), 200)])
	fmt.Println()
}

func requestBuilder() {
	fmt.Println("4. Request Builder")
	fmt.Println("------------------")

	client := httpclient.New()
	defer client.Close()

	// Build a complex request
	req := httpclient.Get("https://httpbin.org/anything").
		SetHeader("X-Custom-Header", "custom-value").
		SetQueryParam("page", "1").
		SetQueryParam("limit", "10").
		WithContext(context.Background())

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}
	defer resp.Close()

	// Parse JSON response
	var result map[string]any
	if err := resp.JSON(&result); err != nil {
		log.Printf("Error parsing JSON: %v\n", err)
		return
	}

	fmt.Printf("URL: %v\n", result["url"])
	fmt.Printf("Method: %v\n", result["method"])
	fmt.Println()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
