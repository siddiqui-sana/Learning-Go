package main

import "fmt"

func main() {
	count := 0
	increment := func() int {
		count++
		return count
	}

	fmt.Println(increment()) // 1 //increament hold the inner returned function, but still that has access to outer variable counter and will increment its value.
	fmt.Println(increment()) // 2
}

// This has same concept as in javascript closures.
/*
A closure is a function that remembers the variables from the place where it was created, even after that place has finished running.

In Go, this means an inner function can use variables from its outer function, and those variables "stick around" as long as the inner function does.
*/
