package main

import "fmt"

func main() {
	var name string
	fmt.Print("Enter your name: ")
	fmt.Scanln(&name)
	var age int
	fmt.Print("Enter your age: ")
	fmt.Scanln(&age)
	fmt.Println("Your name is: ", name)

	if age >= 18 {
		fmt.Println("Your adult")
	} else {
		fmt.Println("Your are not adult")
	}

}
