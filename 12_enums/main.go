package main

import "fmt"

/*
iota auto-increments values, so each constant gets a unique value.
You can add a String() method for readable output.
This is the idiomatic way to create enums in Go.
*/

// Go doesn't have true enums like some languages, but we use constants with iota for enum-like behavior.
type Day int

const (
	Sunday Day = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

func (d Day) String() string {
	return [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[d]
}

func main() {
	var today Day = Wednesday
	fmt.Println(today)                    // Output: Wednesday
	fmt.Println(Monday, Sunday, Saturday) // Output: 1 0 6
}
