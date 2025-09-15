package main

import "fmt"

func main() {
	age := 20
	if age >= 12 {
		fmt.Println("Age is greather than", age)
	} else {
		fmt.Println("Age under ", age)
	}

	x := 12
	switch x {
	case 1:
		fmt.Println("Value is 1")
	case 2:
		fmt.Println("Value is 2")
	default:
		fmt.Println("Number is ", x)
	}

}
