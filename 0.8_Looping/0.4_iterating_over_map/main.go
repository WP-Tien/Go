package main

import "fmt"

func main() {
	m := map[string]int{
		"a": 1,
		"b": 3,
		"c": 2,
	}

	for i := 0; i < 3; i++ {
		fmt.Println("Loop", i)
		for k, v := range m {
			fmt.Println(k, v)
		}
	}
}

/*
	Loop 0
	a 1
	b 3
	c 2
	Loop 1
	a 1
	b 3
	c 2
	Loop 2
	a 1
	b 3
	c 2

	Vì sao map trong Go không có thứ tự ?
	Trong Go:
	- map Không bảo toàn thứ tự chèn
	- Khi bạn range qua map, thứ tự các phần tử là ngẫu nhiên
	- Từ Go 1.12 trở đi, thứ tự này còn được cố tình làm ngẫu nhiên giữa các lần lặp để:
		- Tránh lập trình viên phụ thuộc sai vào thứ tự
		- Giúp phát hiện bug sớm
*/
