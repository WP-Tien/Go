package main

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	mu        sync.Mutex
	count     int
	limit     int
	window    time.Duration
	resetTime time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:  limit,  // 3
		window: window, // 1s
	}
}

func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.After(rl.resetTime) { // first time is true
		rl.resetTime = now.Add(rl.window) // Add 1s
		rl.count = 0
	}

	if rl.count < rl.limit {
		rl.count++
		return true
	}
	return false
}

func main() {
	var wg sync.WaitGroup
	rateLimiter := NewRateLimiter(3, 1*time.Second)

	/*
		range 10 chạy 200 mỗi step, có 2s
		duration = 1 nên có 2 window
		allow: 3 = limit
	*/

	for range 10 {
		wg.Add(1)
		go func() {
			if rateLimiter.Allow() {
				fmt.Println("Request allowed.")
			} else {
				fmt.Println("Request denied.")
			}
			wg.Done()
		}()
		// time.Sleep(200 * time.Millisecond)
	}
	wg.Wait()
}
