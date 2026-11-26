package ratelimiter

import (
	"sync"
	"time"
)

type FixedWindowRateLimiter struct {
	clients map[string]int
	limit   int
	window  time.Duration
	mu      sync.Mutex
}

func NewFixedWindowRateLimiter(limit int, window time.Duration) *FixedWindowRateLimiter {
	return &FixedWindowRateLimiter{
		clients: make(map[string]int),
		limit:   limit,
		window:  window,
	}
}

func (rl *FixedWindowRateLimiter) Allow(ip string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	count, exists := rl.clients[ip]
	if !exists || count < rl.limit {
		if !exists {
			time.AfterFunc(rl.window, func() {
				rl.resetCount(ip)
			})
		}
		rl.clients[ip]++
		return true, 0
	}

	return false, rl.window
}

func (rl *FixedWindowRateLimiter) resetCount(ip string) {
	rl.mu.Lock()
	delete(rl.clients, ip)
	rl.mu.Unlock()
}
