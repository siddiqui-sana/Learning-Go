package main

import (
	"fmt"
	"time"
)

func main() {
	// simple values
	//int
	fmt.Println(1 + 1)

	//string
	fmt.Print("Go lang string")

	//bool
	fmt.Println(true) //Or false

	//floats
	fmt.Println(10.5)

	// variables
	var a int = 5
	var b string = "Hello, Go!"
	var c bool = false
	var d float64 = 3.14

	fmt.Println("a:", a)
	fmt.Println("b:", b)
	fmt.Println("c:", c)
	fmt.Println("d:", d)

	// short variable declaration syntax can be used when we want to initialize and declare a variable at the same time.
	e := 42
	f := "Short declaration"
	g := true
	h := 2.718

	fmt.Println("e:", e)
	fmt.Println("f:", f)
	fmt.Println("g:", g)
	fmt.Println("h:", h)

	// const keyword used to give a variable a permanent value that cannot be changed.
	const age = 25
	/* we can declare it both outside and inside the function.
	But can't use shorthand declaration outside the function.

	const coping: Used to group together multiple const variables initialization.
	*/
	// Example of const coping (grouped constants)
	const (
		pi       = 3.14159
		language = "Go"
		year     = 2025
	)

	fmt.Println("pi:", pi)
	fmt.Println("language:", language)
	fmt.Println("year:", year)

	//for loops:
	for i := 0; i <= 3; i++ {
		fmt.Print(i)
		i = i + 1
	}
	//to run while loop we use the for loop itself.
	j := 4
	for j < 10 {
		fmt.Print(j)
		j += 1
	}

	//Making an infintite loop
	/*
		for {
			print(10)
		}
	*/

	// Use continue and break as way as used in other languages.
	// We can directly declare a variable inside the if block.

	if age := 11; age >= 18 { //First declared than checking it and var can be used inside teh blocks.
		fmt.Printf("\n Person is an adult of the age: ", age)
	} else if age < 18 {
		fmt.Printf("\n Person is a child")
	} else {
		fmt.Printf("I am not sure of the slab")
	}

	// Switch also it supports multiple statements switch.

	// Simple switch example
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Another day")
	}

	// Multi-statement switch using time library

	now := time.Now()
	switch weekday := now.Weekday(); weekday {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	case time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday:
		fmt.Println("It's a weekday.")
	default:
		fmt.Println("Unknown day")
	}

}
