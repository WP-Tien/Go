package main

import (
	"fmt"
	"time"
)

type LeakyBucket struct {
	capacity int
	queue    chan func()
	interval time.Duration
}

func NewLeakyBucket(capacity int, interval time.Duration) *LeakyBucket {
	lb := &LeakyBucket{
		capacity: capacity,
		queue:    make(chan func(), capacity),
		interval: interval,
	}

	go lb.leak()
	return lb
}

func (lb *LeakyBucket) leak() {
	ticker := time.NewTicker(lb.interval)
	defer ticker.Stop()

	for task := range lb.queue {
		<-ticker.C
		go task() // xử lý yêu cầu
	}
}

func (lb *LeakyBucket) Add(task func()) bool {
	select {
	case lb.queue <- task:
		return true
	default:
		return false // xô đầy -> từ chối yêu cầu
	}
}

// ------------------

func main() {
	bucket := NewLeakyBucket(5, 500*time.Millisecond)

	for i := 0; i < 10; i++ {
		n := i

		ok := bucket.Add(func() {
			fmt.Println("Xử lý yêu cầu", n, "lúc", time.Now().Format("15:04:05"))
		})

		if !ok {
			fmt.Println("Từ chối yêu cầu", n, "(xô đầy)", time.Now().Format("15:04:05"))
		}

		time.Sleep(200 * time.Millisecond) // yêu cầu đến mỗi 200ms
	}

	time.Sleep(5 * time.Second) // đợi xử lý xong
}

/*
- queue là channel đại diện cho xô chứa yêu cầu.
- leak() là goroutine xử lý từng yêu cầu theo interval đều đặn.
- Nếu channel đầy, Add() sẽ từ chối yêu cầu mới.
*/
