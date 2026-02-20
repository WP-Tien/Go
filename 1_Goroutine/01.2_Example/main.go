package main

import "fmt"

func main() {
	myChannel := make(chan string)
	anotherChannel := make(chan string)

	go func() {
		myChannel <- "data"
	}()

	go func() {
		anotherChannel <- "cow"
	}()

	// msg := <-myChannel
	// fmt.Println(msg)

	select {
	case msgFromMyChannel := <-myChannel:
		fmt.Println(msgFromMyChannel)
	case msgFromAnitherChannel := <-anotherChannel:
		fmt.Println(msgFromAnitherChannel)
	}

}
