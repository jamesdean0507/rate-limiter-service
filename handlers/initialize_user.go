package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	ratelimiter "example.com/rate_limiter"
	"github.com/google/uuid"
)

// Input for the InitializeUser rest API
type RequestBody struct {
	Rate       int `json:"rate"`
	TimeWindow int `json:"time_window"`
}

// Output for the InitializeUser success case
type ResponseBody struct {
	Id string `json:"id"`
}

// This function implements the handler logic for the /user
// rest api. It consumes the request, creates a uniique id,
// initializes the rate limiter, caches the rate limiter,
// and returns an id for the new user.
func InitializeUser(w http.ResponseWriter, r *http.Request) {
	// Decode the JSON body into the struct
	var reqData RequestBody
	err := json.NewDecoder(r.Body).Decode(&reqData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Generate Id
	id := uuid.New().String()

	// Call rate limiter constructor
	// Uses environment variables to determine which algorithm to use
	var limiter ratelimiter.RateLimiter
	timeWindow := time.Duration(reqData.TimeWindow) * time.Second
	switch os.Getenv("RATE_LIMIT_ALGORITHM") {
	case "sliding-window":
		limiter = ratelimiter.NewSlidingWindowLimiter(reqData.Rate, timeWindow)
	default:
		limiter = ratelimiter.NewSlidingWindowLimiter(reqData.Rate, timeWindow)
	}

	// Add class instance to local cache
	cache.Store(id, limiter)

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ResponseBody{Id: id})
}
