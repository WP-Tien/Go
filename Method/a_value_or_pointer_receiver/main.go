package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

func (v *Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func (v *Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func main() {
	v := &Vertex{3, 4}
	fmt.Printf("Before scaling: %+v, Abs: %v\n", v, v.Abs())
	v.Scale(5)
	fmt.Printf("After scaling: %+v, Abs: %v\n", v, v.Abs())
}

/*
Có 2 lý do để sử dụng pointer receiver
- Đầu tiên là để phương pháp có thể sửa đổi giá trị mà người nhận của nó trỏ tới
- Thứ hai là tránh sao chép giá trị trên mỗi lần gọi phương thức. Điều này có thể hiệu quả hơn nếu người nhận là một cấu trúc lớn
*/
