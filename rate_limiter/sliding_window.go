package ratelimiter

import (
	"sync"
	"time"
)

// This object is implicit to the class' implementation
// of sliding window. It holds values for the rate limit,
// window size, mutex lock, and request log
type SlidingWindowRateLimiter struct {
	limit       int
	windowSize  time.Duration
	mu          sync.Mutex
	requestLogs map[string][]int64
}

// Class constructor for the sliding window implementation. This method
// takes in a rate limit and time window and returns an instance of SlidingWindowRateLimiter
func NewSlidingWindowLimiter(limit int, windowSize time.Duration) *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		limit:       limit,
		windowSize:  windowSize,
		requestLogs: make(map[string][]int64),
	}
}

// IsAllowed checks if the customer is allowed to make a request at current_time (Unix seconds).
// While executing the parent object will be locked via mutex. This is to avoid a race condition.
// This method takes in a customer id and the current time. It returns a boolean value.
func (r *SlidingWindowRateLimiter) IsAllowed(customer_id string, current_time int64) bool {
	// Lock the instance of this class
	r.mu.Lock()
	defer r.mu.Unlock()

	// Derrive start time for the window
	windowStart := current_time - int64(r.windowSize.Seconds())

	// Fetch request log
	log := r.requestLogs[customer_id]

	// Remove requests older than the start of the window
	for _, t := range log {
		if windowStart > t {
			r.requestLogs[customer_id] = r.requestLogs[customer_id][1:]
		} else {
			break
		}
	}

	// Check if under the limit
	if len(r.requestLogs[customer_id]) < r.limit {
		r.requestLogs[customer_id] = append(r.requestLogs[customer_id], current_time)
		return true
	}

	return false
}
