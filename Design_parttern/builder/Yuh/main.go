package main

import (
	"builder/builder"
	"fmt"
)

func main() {
	normalBuilder := builder.GetBuilder("normal")
	iglooBuilder := builder.GetBuilder("igloo")

	director := builder.NewDirector(normalBuilder)
	normalHouse := director.BuildHouse()

	fmt.Printf("Normal House Door Type: %s \n", normalHouse.GetDoorType())
	fmt.Printf("Normal House Window Type: %s \n", normalHouse.GetWindowType())
	fmt.Printf("Normal House Num Type: %d \n", normalHouse.GetNumFloor())

	director.SetBuilder(iglooBuilder)
	iglooHouse := director.BuildHouse()

	fmt.Printf("Normal House Door Type: %s \n", iglooHouse.GetDoorType())
	fmt.Printf("Normal House Window Type: %s \n", iglooHouse.GetWindowType())
	fmt.Printf("Normal House Num Type: %d \n", iglooHouse.GetNumFloor())
}
