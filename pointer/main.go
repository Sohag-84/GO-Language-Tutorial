package main

import "fmt"

func updateValue(x *int) {
	result := 12
	fmt.Println(result)
	result = *x
	fmt.Println(result)
	*x = 20
}

type User struct {
	name string
	age  int
	add  string
}

func updateUser(user *User) {
	user.name = "Sohag"
	user.age = 23
	fmt.Println("Name:", user.name)
	fmt.Println("Age:", user.age)
	fmt.Println("Address:", user.add)
}

func main() {

	x := 10
	updateValue(&x)
	fmt.Println(x)

	user := User{name: "Raiyan",age: 7,add: "Kishoreganj"}

	updateUser(&user)

	
}
