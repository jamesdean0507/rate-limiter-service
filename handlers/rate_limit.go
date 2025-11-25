package handlers

import (
	"net/http"
	"time"

	ratelimiter "example.com/rate_limiter"
	"github.com/gorilla/mux"
)

// This function handles the logic for the /user/{user_id}
// rest api. It's responsible for retrieving the RateLimiter
// class instance and calling IsAllowed to check the status.
func RateLimit(w http.ResponseWriter, r *http.Request) {
	// Extract user id from uri path variables
	vars := mux.Vars(r)
	userId := vars["user_id"]

	// Load user from cache
	var limiter ratelimiter.RateLimiter
	if val, ok := cache.Load(userId); ok {
		if rl, ok := val.(ratelimiter.RateLimiter); ok {
			// Call rate limiter and validate the request
			limiter = rl
			isAllowed := limiter.IsAllowed(userId, time.Now().Unix())
			if isAllowed {
				// Request is under rate limit
				w.WriteHeader(http.StatusOK) // 200
			} else {
				// Request is over rate limit
				w.WriteHeader(http.StatusTooManyRequests) // 429
			}
		} else {
			// Assertion failed, cannot retrieve rate limiter
			http.Error(w, "Rate limiter misconfigured", http.StatusInternalServerError) // 500
		}
	} else {
		// User not found
		http.Error(w, "User not found", http.StatusNotFound) // 404
	}
}
