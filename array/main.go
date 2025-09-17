package main

import "fmt"

func main() {
	name := [3]string{"Injamul", "Haq", "Sohag"}

	fmt.Println("Capacity: ", cap(name))
	fmt.Println("Length: ", len(name))

	for _, val := range name {
		fmt.Println(val)
	}

	fmt.Println(name)
}
