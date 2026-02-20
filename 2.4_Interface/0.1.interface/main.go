/*
Trong Go, interface là một "hợp đồng" (contract).
Nó không quan tâm kiểu dữ liệu là gì, mà chỉ quan tâm:

|	Kiểu đó có những phương thức nào.

Nếu một kiểu (struct) có đầy đủ các phương thức mà interface yêu cầu, thì kiểu đó tự động implements interface (không cần từ khoá implements như Java).
*/
package main

import "fmt"

type Greeter interface {
	SayHi() string
}

/*
Interface này yêu cầu:
- Bất kỳ kiểu nào muốn được coi là Greeter
- Phải có phương thức SayHi()
- trả về string
*/

/*
Hai kiểu dữ liệu khác nhau
*/
type Person struct {
	Name string
}

type Animal struct {
	Sound string
}

/*
- Person có Name
- Animal có Sound
=> Hai struct hoàn toàn khác nhau
*/

/*
Mỗi kiểu tự cài đặt SayHi()
Với Person
*/
func (p Person) SayHi() string {
	return "Hello! My name is" + p.Name
}

// -> Con người chào bằng cách giới thiệu tên
// Với Animal
func (a Animal) SayHi() string {
	return a.Sound
}

// => Động vật chào bằng âm thanh

/*
Quan trọng:
- Cùng tên hàm SayHi()
- Cùng chữ ký () string
=> Cả Person và Animal đều implements Greeter
*/

// Hàm greet() dùng interface
func greet(i Greeter) {
	fmt.Println(i.SayHi())
}

/*
Hàm này:
- Không cần biết i là Person hay Animal
- Chỉ cần biết: i có SayHi()
-> Khi gọi i.SayHi():
- Nếu là Person -> gọi Person.SayHi()
- Nếu là Animal -> gọi Animal.SayHi()
Đây chính là đa hình (polymorphism) trong Go.
*/

func main() {
	man := Person{Name: "Bob Smith"}
	dog := Animal{Sound: "Woof! Woof!"}

	greet(man)
	greet(dog)

	// man và dog là 2 kiểu khác nhau
	// Nhưng đều truyền được vào greet()
	// Vì cả hai đều implements Greeter
}

/*
Tóm tắt ngắn gọn
_ Interface = định nghĩa hành vi
_ Struct = cài đặt chi tiết
_ Go tự động nhận biết implements
_ Giúp viết code đa hình, sạch và dễ bảo trì
*/
