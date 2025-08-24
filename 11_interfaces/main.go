package main

import "fmt"

// An interface defines a set of method signatures (behavior) that a type must have.
type Animal interface {
	Speak() string
}

// Dog type implements the Animal interface
type Dog struct{}

func (d Dog) Speak() string { //We dont explicitely mention that this struct implements the interface, rather in Go, we just need to make sure that the struct should have the method of the interface implemented with the same name.
	return "Woof!"
}

// Cat type implements the Animal interface
type Cat struct{}

func (c Cat) Speak() string {
	return "Meow!"
}

func main() {
	var a Animal

	a = Dog{}
	fmt.Println(a.Speak()) // Output: Woof!

	a = Cat{}
	fmt.Println(a.Speak()) // Output: Meow!
}

/*
What are interfaces?
- Interfaces in Go are types that specify a set of method signatures.
- Any type that implements those methods satisfies the interface.
- Interfaces let you write flexible and reusable code.
- For Open for extension, close for modification purpose.
*/
