package main

/*
Generics in Go let you write functions and types that work with any data type, making your code reusable and type-safe.

Key points:
You use square brackets [] to define type parameters after the name of function/struct.
The comparable constraint allows only types that can be compared using == and !=.
*/

import "fmt"

// Generic function that returns the first of two values
func First[T any](a, b T) T { // So now T is of any type.
	return a
}

// Generic function to check if two values are equal
func IsEqual[T comparable](a, b T) bool {
	return a == b
}

func main() {
	fmt.Println(First(10, 20))       // int
	fmt.Println(First("go", "lang")) // string

	fmt.Println(IsEqual(5, 5))       // true
	fmt.Println(IsEqual("hi", "ds")) // false
}
