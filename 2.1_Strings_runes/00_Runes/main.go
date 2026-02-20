/*
Trong Golang, rune là một kiểu dữ liệu dùng để biểu diễn một ký tự Unicode.
Rune thực chất là alias của int32

	type rune = int32

Nó đại diện cho một Unicode code point (ví dụ: chữ cái, ký tự đặc biệt, emoji ...)

Vì sao Go cần rune ?
Trong Go
- string là chuỗi byte( []byte ), không phải chuỗi ký tự.
- Một ký tự Unicode có thể chiếm 1-4 byte(UTF-8)

Ví dụ:
s := "Xin chào"

fmt.Println(len(s)) // số byte
fmt.Println(len([]rune(s))) // số ký tự

Kết quả:
9	// byte
7	// ký tự

=> Chữ "à" chiếm 2 byte, nên số byte ≠ số ký tự.

byte → 1 byte (uint8)
rune → 1 ký tự Unicode (int32)
string → chuỗi byte UTF-8
*/
package main

import "fmt"

func main() {
	s := "Xin chào"

	fmt.Println(len(s))         // 9 // byte
	fmt.Println(len([]rune(s))) // 8 // số ký tự

	// Duyệt chuỗi bằng rune
	// // Sai (theo byte)
	for i := 0; i < len(s); i++ {
		fmt.Println(s[i])
	}

	/*
		88
		105
		110
		32
		99
		104
		195
		160
		111
	*/

	// // Đúng (theo ký tự Unicode)
	for _, r := range s {
		fmt.Println(r)
		fmt.Printf("%c\n", r) // in ra ký tự
	}

	/*
		88
		X
		105
		i
		110
		n
		32

		99
		c
		104
		h
		224
		à
		111
		o
	*/
}

/*
Khi nào dùng rune?

	Dùng rune khi:
	Xử lý ký tự Unicode
	Đếm số ký tự thật trong chuỗi
	Cắt chuỗi theo ký tự (không vỡ chữ)
	Làm việc với tiếng Việt, tiếng Trung, emoji 😄
	Dùng byte khi:
	Làm việc với dữ liệu nhị phân
	Chuỗi ASCII thuần
*/
