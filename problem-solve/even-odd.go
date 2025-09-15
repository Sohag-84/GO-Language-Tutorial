package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter the number: ")
	fmt.Scan(&n)
	if n%2 == 0 {
		fmt.Println("The number is Even")
	} else {
		fmt.Println("The number is Odd")
	}

	Multiplication(n)
}
