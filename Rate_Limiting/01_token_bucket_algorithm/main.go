package main

import (
	"fmt"
	"time"
)

type RateLimiter struct {
	tokens     chan struct{}
	refillTime time.Duration
}

/*
 */
func NewRateLimiter(rateLimit int, refillTime time.Duration) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, rateLimit), // cap rateLimit
		refillTime: refillTime,
	}

	for range rateLimit {
		rl.tokens <- struct{}{} // đưa vào chan 1 struct khởi tạo
	}

	go rl.startRefill()
	return rl
}

func (rl *RateLimiter) startRefill() {
	// Giới hạn 1 request mỗi 1s
	ticker := time.NewTicker(rl.refillTime)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C: // Chờ đến khi ticker phát tín hiệu
			select {
			case rl.tokens <- struct{}{}:
			default:
			}
		}
	}
}

func (rl *RateLimiter) allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

func main() {
	rateLimiter := NewRateLimiter(5, time.Second)

	for range 20 {
		if rateLimiter.allow() {
			fmt.Println("Request allowed")
		} else {
			fmt.Println("Request denied")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// 1 0ms 	First Request Allowed 	5 tokens left
// 2 200ms	Second Request Allowed 	4 tokens left
// 3 400ms 	Third Request Allowed	3 tokens left
// 4 600ms	Fourth Request Allowed 	2 tokens left
// 5 800ms	Fifth Request Allowed	1 tokens left
// 6 1000ms	Sixthe Request Allowed  (not 0) 1 tokens left the startRefill function executes and adds one more token
// 7 1200ms Seven Request Denied	tokens left
// 8 1400ms Eight Request Denied	tokens left
// 9 1600ms Ninth Request Denied	tokens left
// 10 1800ms Tenth Request Denied
