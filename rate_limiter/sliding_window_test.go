package ratelimiter

import (
	"testing"
	"time"
)

// Unit test for sliding window implementation of
// the rate limiter class with multiple users
func TestSlidingWindowRateLimiter(t *testing.T) {
	limiter := NewSlidingWindowLimiter(3, 10*time.Second)
	now := time.Now().Unix()

	// Define multiple user IDs
	userIDs := []string{"user-A", "user-B", "user-C"}

	for _, userID := range userIDs {
		// Simulate 3 allowed requests per user
		for i := 0; i < 3; i++ {
			if !limiter.IsAllowed(userID, now) {
				t.Errorf("Expected request %d for %s to be allowed", i+1, userID)
			}
		}

		// The 4th request should be denied
		if limiter.IsAllowed(userID, now) {
			t.Errorf("Expected 4th request for %s to be denied due to rate limit", userID)
		}
	}

	// Advance time to simulate window expiration
	later := now + 11

	for _, userID := range userIDs {
		// Request after window should be allowed again
		if !limiter.IsAllowed(userID, later) {
			t.Errorf("Expected request for %s to be allowed after window expired", userID)
		}
	}
}
