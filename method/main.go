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

type Player struct {
	name   string
	health int64
	x      int
	y      int
}

func (player Player) move(dx, dy int) {
	player.x = dx
	player.y = dy
	fmt.Printf("%s is move to position ( %d, %d)\n", player.name, player.x, player.y)
}

func (player Player) attack(target *Player) {
	damage := 10
	target.health -= int64(damage)
	fmt.Printf("%s attacked %s! %s's health is now %d\n", player.name, target.name, target.name, target.health)
}

func main() {
	ride := Car{
		driverName: "Sohag",
		baseFare:   50.0,
		perKmFare:  20.0,
	}

	ride.driverInfo()
	fmt.Println(ride.calculateFare(5))

	player1 := Player{
		name:   "Sohag",
		health: 100,
		x:      0,
		y:      0,
	}
	player2 := Player{
		name:   "Jamil",
		health: 100,
		x:      10,
		y:      -3,
	}

	player1.move(5, -3)
	player2.attack(&player1)

}
