/*
Trong Go, Regular Expresion (regex) được hỗ trợ bởi package regexp (thuộc standard library). Dưới đây là những cú pháp và hàm hay dùng nhất
*/
package main

import (
	"fmt"
	"regexp"
)

func main() {
	// Cách 1: Compile nên dùng
	// re := regexp.MustCompile(`abc`)
	// Nhanh, Panic nếu regex sai -> phù hợp khi regex là hằng số
	// Cách 2: Compile an toàn
	// re, err := regexp.Compile(`abc`)
	// Không panic, dùng khi regex do người dùng nhập

	/*
		Ký tự cơ bản
		Ký hiệu		Ý nghĩa
		.			Bất kỳ ký tự nào
		\d			Chữ số [0-9]
		\D			Không phải chữ số
		\w			Chữ, số, _
		\W			Không phải \w
		\s			Khoảng trắng
		\S			Không phải khoảng trắng
	*/
	// regexp.MustCompile(`\d+`) // 123

	/*
		Định lượng (quantifier)
		Ký hiệu		Ý nghĩa
		*			0 hoặc nhiều
		+			1 hoặc nhiều
		?			0 hoặc 1
		{n}			đúng n lần
		{n,}		ít nhất n
		{n,m}		từ n đến m
	*/
	// `\d{3}`   // đúng 3 số
	// `\d{3,5}` // 3 đến 5 số

	/*
		Anchor (rất hay dùng)
		Ký hiệu			Ý nghĩa
		^				đầu chuỗi
		$				cuối chuỗi
		\b				ranh giới từ
	*/
	// `^abc$` // đúng "abc", không thừa

	// Các hàm quan trọng trong regexp
	// 1. Match chuỗi
	re := regexp.MustCompile(`\w`)
	fmt.Println(re.MatchString("abc123")) // true
	// 2. Tìm chuỗi con
	re2 := regexp.MustCompile(`\w`)
	fmt.Println(re2.FindString("Huu"))        // H
	fmt.Println(re2.FindAllString("Huu", -1)) // [H u u]
	// 3. Lấy group(capture)
	re3 := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)
	match := re3.FindStringSubmatch("test@gmail.com")
	fmt.Println(match) // [test@gmail.com test gmail com]

	// 4. Replace (rất hay dùng)
	re4 := regexp.MustCompile(`\d`)
	result := re4.ReplaceAllString("a1b2c3", "*")
	fmt.Println(result) // a*b*c*

	// 5. Split
	re5 := regexp.MustCompile(`,\s*`)
	parts := re5.Split("a, b, c", -1)
	fmt.Println(parts) // [a b c]
}

/*
Email
`^[\w._%+-]+@[\w.-]+\.[a-zA-Z]{2,}$`
Số điện thoại (đơn giản)
`^(0|\+84)[0-9]{9}$`
Chỉ cho phép chữ & số
`^[a-zA-Z0-9]+$`
Kiểm tra URL
`^https?://`
....
*/
