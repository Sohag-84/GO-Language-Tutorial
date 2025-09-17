//simulation link: https://miro.com/app/board/uXjVJQy-Yo0=/

package main

import "fmt"

func main() {
	// n := [6]int{1, 2, 3, 4, 5, 6}

	// s := n[1:3]
	// s1 := s[1:2]
	// fmt.Println("Length of s: ", len(s))
	// fmt.Println("Capacity of s: ", cap(s))
	// fmt.Println("Length of s1: ", len(s1))
	// fmt.Println("Capacity of s1: ", cap(s1))
	// fmt.Println(s)
	// fmt.Println(s1)

	// //slice literal
	// name := []string{"Injamul", "Haq", "Sohag"}

	// for _, val := range name {
	// 	fmt.Println(val)
	// }

	// //create slice using build in make function
	// number := make([]int,4)
	// for i:=0; i<len(number); i++{
	// 	number[i] = i
	// }
	// fmt.Println(number)

	// //empty slice or nill slice
	// var arr []int;
	// fmt.Println(arr)

	var s []int

	s = append(s, 1)
	s = append(s, 2)
	s = append(s, 3)

	y := s

	s = append(s, 4)
	y = append(y, 5)

	s[0] = 10

	fmt.Println(s)
	fmt.Println(y)

}
