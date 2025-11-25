package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	ratelimiter "example.com/rate_limiter"
	"github.com/gorilla/mux"
)

// Unit test for rate limit rest api
func TestRateLimit(t *testing.T) {
	// Set the rate limiting algorithm via environment variable
	// This mimics the production setting used in handler logic
	os.Setenv("RATE_LIMIT_ALGORITHM", "sliding-window")

	// Create a test user ID and manually initialize a rate limiter instance
	id := "user-123"
	limiter := ratelimiter.NewSlidingWindowLimiter(1, 2*time.Second)

	// Store the limiter in the shared in-memory cache to simulate user setup
	cache.Store(id, limiter)

	// --- First request: should succeed ---

	// Create an HTTP GET request to /user/{user_id}
	req1 := httptest.NewRequest(http.MethodGet, "/user/"+id, nil)

	// Simulate setting URL path variables, as Gorilla Mux would normally do
	req1 = mux.SetURLVars(req1, map[string]string{"user_id": id})

	// Create a response recorder to capture the output of the handler
	w1 := httptest.NewRecorder()

	// Invoke the rate limiting handler with the request
	RateLimit(w1, req1)

	// Validate the response code is 200 OK
	if w1.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", w1.Code)
	}

	// --- Second request: should be rate-limited and fail ---

	// Create a second request immediately after the first
	req2 := httptest.NewRequest(http.MethodGet, "/user/"+id, nil)
	req2 = mux.SetURLVars(req2, map[string]string{"user_id": id})
	w2 := httptest.NewRecorder()

	// Call the rate limiter again; this request should exceed the rate limit
	RateLimit(w2, req2)

	// Expect a 429 Too Many Requests response due to limit being hit
	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("Expected 429 Too Many Requests, got %d", w2.Code)
	}
}
