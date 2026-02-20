/*
Mục tiêu chương trình
Chương trình mô phỏng một pipline xử lý đơn hàng bằng goroutine + channel + WaitGroup:
	Sinh danh sách đơn hàng (generateOrders)
	Gửi đơn hàng vào channel
	Xử lý đơn hàng song song
	Nhận và in kết quả đã xử lý
	Đảm bảo tất cả goroutine kết thúc trước khi main thoát
*/

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Status string     // Status: trạng thái (Pending → Processed)
	mu     sync.Mutex // Mutex riêng cho từng Order
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)

	orderChan := make(chan *Order, 20)     // → truyền order chưa xử lý
	processedChan := make(chan *Order, 20) // → truyền order đã xử lý
	// Buffer = 20 để tránh block sớm

	// Goroutine1 - Sinh đơn hàng
	go func() {
		defer wg.Done()
		for _, order := range generateOrders(20) {
			orderChan <- order
		}

		close(orderChan) // close(orderChan) để báo ko còn dữ liệu

		fmt.Println("Done with generating orders")
	}()

	// Goroutine2 - Xử lý đơn hàng
	go processOrders(orderChan, processedChan, &wg)

	// Goroutine3 - Nhận kết quả + timeout
	go func() {
		defer wg.Done()

		for {
			select {
			case processedOrder, ok := <-processedChan:
				if !ok {
					fmt.Println(
						"Processing channel closed",
					)
					return
				}
				/*
					ok == false -> channel đã đóng
					In thông tin order đã xử lý
				*/
				fmt.Printf(
					"Processed order %d with status: %s\n",
					processedOrder.ID,
					processedOrder.Status,
				)
				// After receving <-chan Time

			/*
				Nếu 10s không nhận được order nào
				Goroutine kết thúc để tránh treo vô hạn
			*/
			case <-time.After(10 * time.Second):
				fmt.Println(
					"Timeout waiting for operation.",
				)
				return
			}
		}
	}()

	wg.Wait() // Chặn main đợi goroutine xong
	fmt.Println("All operations completed. Exiting.")
}

func processOrders(
	inChan <-chan *Order,
	outChan chan<- *Order,
	wg *sync.WaitGroup,
) {

	// Đóng processedChan -> Báo cho goroutine nhận biết là đã xong
	defer func() {
		wg.Done()
		close(outChan)
	}()

	// range inChan: đọc order cho đến khi channel bị đóng
	// Sleep ngẫu nhiên: mô phỏng xử lý tốn thời gian
	// Cập nhật trạng thái "Processed"
	// Gửi sang processChan
	for order := range inChan {
		time.Sleep(
			time.Duration(rand.Intn(500)) * time.Millisecond,
		)
		order.Status = "Processed"
		outChan <- order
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
