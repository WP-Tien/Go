package main

import (
	"builder/builder"
	"fmt"
)

func main() {
	manufacturingVehicle := builder.ManufacturingDirector{} // khởi tạo director
	bicycleBuilder := &builder.BicycleBuilder{}             // Khởi tạo Bicycle builder

	manufacturingVehicle.SetBuilder(bicycleBuilder) // connect bicycle process to bycycle builder
	manufacturingVehicle.Construct()                // set via train all functions into builder

	// Then get vehicle
	bicycle := bicycleBuilder.GetVehicle()
	fmt.Printf("Vehicle is %s has %d wheels, %d seats.", bicycle.Structure, bicycle.Wheels, bicycle.Seats)

}
