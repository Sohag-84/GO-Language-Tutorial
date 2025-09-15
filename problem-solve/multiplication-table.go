package main

import "fmt"

func Multiplication(n int) {
	for i := 1; i < 10; i++ {
		fmt.Println(n, " * ", i, " = ", n*i)
	}
}
