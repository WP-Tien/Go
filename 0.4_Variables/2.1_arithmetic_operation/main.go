package main

import "fmt"

func main() {
	s1 := 15
	s2 := 4

	tong := s1 + s2
	hieu := s1 - s2
	tich := s1 * s2

	thuong := float32(s1) / float32(s2)
	chialaydu := s1 % s2

	// Addition
	fmt.Printf("Tong cua %d va %d la %d \n", s1, s2, tong)

	// Subtraction
	fmt.Printf("Hieu cua %d va %d la %d \n", s1, s2, hieu)

	// Multiplication
	fmt.Printf("Tich cua %d va %d la %d \n", s1, s2, tich)

	// Division
	fmt.Printf("Thuong cua %d và %d la %.2f \n", s1, s2, thuong)

	// Remainder
	fmt.Printf("Thuong cua %d va %d là %d \n", s1, s2, chialaydu)

	s3 := 15
	s3 %= 4
	fmt.Printf("S3: %d \n", s3)

	//
	const p float64 = 22 / 7
	fmt.Println(p)
}
