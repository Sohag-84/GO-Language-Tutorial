package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("")

	arr := []string{"Go", "Dart", "Java"}
	for idx, val := range arr {
		fmt.Println(idx+1, "->", val)
	}
}
