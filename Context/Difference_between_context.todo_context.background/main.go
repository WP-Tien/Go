package main

import (
	"context"
	"fmt"
)

func main() {
	todoContext := context.TODO()      // Dùng khi chưa biết nên dùng context gì
	contextBkg := context.Background() // Gốc thường dùng cho context ban đầu

	ctx := context.WithValue(todoContext, "name", "John")
	fmt.Println(ctx)
	fmt.Println(ctx.Value("name"))

	ctx1 := context.WithValue(contextBkg, "city", "New York")
	fmt.Println(ctx1)
	fmt.Println(ctx1.Value("city"))
}
