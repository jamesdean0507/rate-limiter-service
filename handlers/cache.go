package handlers

import (
	"sync"
)

// In memory storage for Rate Limiter Instances.
// This data structure is a Map in which
// the key is the user id and value is an instance
// of the RateLimiter class.
var (
	cache sync.Map
)
