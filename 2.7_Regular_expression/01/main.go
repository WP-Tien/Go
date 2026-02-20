package main

import (
	"fmt"
	"regexp"
)

func main() {

	fmt.Println("He said, \"I am great \"")
	fmt.Println(`He said, "I am great"`)

	// Compile a regex pattern to match email address
	re := regexp.MustCompile(`[a-zA-Z0-9._+%-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

	// Test strings
	email1 := "user@email.com"
	email2 := "invalid_email"

	// Match
	fmt.Println("Email1:", re.MatchString(email1))
	fmt.Println("Email2:", re.MatchString(email2))

	// Capturing Group
	// Compile a regex pattern to capture date components
	re2 := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)

	// Test string
	date := "2024-07-30"

	// Find all submatches
	submatches := re2.FindStringSubmatch(date)
	fmt.Println(submatches)
	fmt.Println(submatches[0])
	fmt.Println(submatches[1])
	fmt.Println(submatches[2])
	fmt.Println(submatches[3])

	// i - case insensitive
	// m - multi line model
	// s - dot matches all

	// re3 := regexp.MustCompile(`(?i)go`)
	re3 := regexp.MustCompile(`go`)

	// Test string
	text := "Golang is great"

	// Match
	fmt.Println("Match:", re3.MatchString(text))
}
