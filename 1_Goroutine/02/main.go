package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Status string
	mu     sync.Mutex // Mutex riêng cho từng Order
}

var (
	totalUpdates int
	updateMutex  sync.Mutex // Khoá để bảo vệ biến này
)

// Vì nhiều goroutine cùng tăng totalUpdates, nếu không khoá -> race condition

func main() {
	var wg sync.WaitGroup
	wg.Add(3)

	orders := generateOrders(20)

	// go func() {
	// 	defer wg.Done()
	// 	processOrders(orders)
	// }()

	// go func() {
	// 	defer wg.Done()
	// 	updateOrderStatuses(orders)
	// }()

	// go func() {
	// 	defer wg.Done()
	// 	reportOrderStatus(orders)
	// }()

	for i := 0; i < 3; i++ {
		go func() {
			defer wg.Done()
			for _, order := range orders {
				updateOrderStatus(order)
			}
		}()
	}
	/*
		Có 3 goroutine
		Mỗi goroutine
		- Duyệt toàn bộ 20 đơn hàng
		- Gọi updateOrderStatus
		3 goroutine x 20 order = 60 updates
	*/

	wg.Wait() // Chặn main cho đến khi 3 goroutine xong việc

	reportOrderStatus(orders)
	fmt.Println("All operations completed. Exiting.")
	fmt.Println(totalUpdates)
}

func processOrders(orders []*Order) {
	for _, order := range orders {
		time.Sleep(
			time.Duration(rand.Intn(500)) * time.Millisecond,
		)
		fmt.Printf("Processing order %d\n", order.ID)
	}
}

func updateOrderStatus(order *Order) {
	order.mu.Lock() // Chỉ 1 goroutine được sửa 1 Order tại một thời điểm

	time.Sleep(
		time.Duration(rand.Intn(300)) * time.Millisecond,
	)
	status := []string{
		"Processing", "Shipped", "Delivered",
	}[rand.Intn(3)]
	order.Status = status
	fmt.Printf(
		"Updated order %d status: %s\n",
		order.ID, status,
	)
	order.mu.Unlock() // Mở khoá Order

	updateMutex.Lock()
	defer updateMutex.Unlock()
	currentUpdates := totalUpdates
	time.Sleep(5 * time.Millisecond)
	totalUpdates = currentUpdates + 1
}

func updateOrderStatuses(orders []*Order) {
	for _, order := range orders {
		time.Sleep(
			time.Duration(rand.Intn(300)) * time.Millisecond,
		)
		status := []string{
			"Processing", "Shipped", "Delivered",
		}[rand.Intn(3)]
		order.Status = status
		fmt.Printf(
			"Updated order %d status: %s\n",
			order.ID, status,
		)
	}
}

func reportOrderStatus(orders []*Order) {
	for i := 0; i < 5; i++ {
		time.Sleep(1 * time.Second)
		fmt.Println("\n--- Order Status Report ---")
		for _, order := range orders {
			fmt.Printf(
				"Order %d: %s\n",
				order.ID, order.Status,
			)
		}
		fmt.Println("----------------------")
	}
}

// []*Order -> slice chứa con trỏ đến Order
// -> nghĩa là mỗi phần tử là một địa chỉ (pointer) của Order
func generateOrders(count int) []*Order {
	orders := make([]*Order, count)
	for i := 0; i < count; i++ {
		orders[i] = &Order{
			ID: i + 1, Status: "Pending",
		}
	}
	return orders
}
