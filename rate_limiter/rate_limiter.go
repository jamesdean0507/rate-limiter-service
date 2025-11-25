package ratelimiter

// Abstract data type for Rate Limiter implementation.
type RateLimiter interface {
	IsAllowed(customer_id string, current_time int64) bool
}
