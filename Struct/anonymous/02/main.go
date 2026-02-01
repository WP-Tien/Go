package main

import "fmt"

func main() {
	pet := struct {
		name string
		kind string
	}{
		name: "Fido",
		kind: "dog",
	}

	fmt.Println(pet)
}

/*
The first is when you translate external data into a struct or a struct into exter‐nal data (like JSON or protocol buffers).

Second is Writing tests is another place where anonymous structs pop up. We’ll use a slice of
anonymous structsw
*/
