package main

import "fmt"

//normal function
func normal() {
	fmt.Println("I am from Normal Function")
}

//return function with parameter
func add(a int, b int) int {
	result := a + b
	return result
}

//return named function
func substraction(a int, b int) (result int) {
	result = a - b
	return
}

//multiple value return function
func divide(a int, b int) (int, int) {
	qoutient := a / b
	remainder := a % b
	return qoutient, remainder
}

//variadic function
func sum(numbers ...int) int {
	result := 0
	for _, n := range numbers {
		result += n
	}
	return result
}

//Anonymous Function / Lambda
func anonymous(name string) {
	func() {
		fmt.Printf("Hey %s, I am from anonymous function\n", name)
	}()

	greet := func(a string) {
		fmt.Printf("Hey %s, I am from parameterized anonymous function\n", a)
	}
	greet(name)
}

//Higher-Order Function
func operator(x int, y int, f func(int, int) int) int {
	return f(x, y)
}

//init function
func init() {
	fmt.Println("I am from init function")
}

func main() {
	normal()
	fmt.Println("Addition: ", add(12, 4))
	fmt.Println("Substraction Result: ", substraction(30, 13))
	q, r := divide(12, 5)
	fmt.Println("Qoutient: ", q, "Remainder: ", r)
	fmt.Println("Sumation: ", sum(1, 2, 3, 4, 5, 6))
	anonymous("Sohag")

	fmt.Println("Addition: ", operator(12, 3, add))
	fmt.Println("Substraction: ", operator(3, 4, substraction))

}
