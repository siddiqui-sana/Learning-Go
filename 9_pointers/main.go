package main

import "fmt"

//Pointers in Go are variables that store the memory address of another variable.
//They let you directly access and modify the value stored at that address.

/*
Allow functions to modify variables outside their scope (pass by reference).
Help manage memory efficiently, especially with large data structures.
Avoid copying large values when passing to functions.
*/

/*
Pointers to pointers (**T) are pointers that store the address of another pointer.
They are useful when you need to change the pointer itself (not just the value it points to), such as updating a pointer inside a function.
*/

func main() {
	a := 10
	p := &a  // pointer to a
	pp := &p // pointer to pointer

	fmt.Println(a)    // 10
	fmt.Println(*p)   // 10
	fmt.Println(**pp) // 10

	*p = 20
	fmt.Println(a) // 20
}
