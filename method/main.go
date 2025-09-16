package main

import "fmt"

type Car struct {
	driverName string
	baseFare   float64
	perKmFare  float64
}

func (car Car) calculateFare(distance float64) float64 {
	return car.baseFare + (car.perKmFare * distance)
}

func (car Car) driverInfo() {
	fmt.Println("Driver name: ", car.driverName)
}

func main() {
	ride := Car{
		driverName: "Sohag",
		baseFare:   50.0,
		perKmFare:  20.0,
	}

	ride.driverInfo()
	fmt.Println(ride.calculateFare(5))

}
