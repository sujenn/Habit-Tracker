package main

import (
	"fmt"
)

func main() {
	name := "Olivia"
	var age int = 24
	var color string

	fmt.Printf("Hello there %s!", name)
	fmt.Println()
	fmt.Printf("Your age is %d", age)
	fmt.Println()
	fmt.Println("What is your favourite color?")
	fmt.Scanln(&color)
	fmt.Printf("%s is a nice color!", color)
}
